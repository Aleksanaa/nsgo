package main

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func seedCachedAppleWebSession(t *testing.T, cacheDir, email string, opts appleWebClientOptions, cookies []*http.Cookie) string {
	t.Helper()
	t.Setenv(appleWebAuthSessionDirEnv, cacheDir)
	t.Setenv(appleWebIDEnv, "")
	t.Setenv(appleWebProviderEnv, "")
	jar, err := newAppleWebCookieJar()
	if err != nil {
		t.Fatalf("newAppleWebCookieJar: %v", err)
	}
	ep := opts.endpoints.normalized()
	u, err := url.Parse(ep.appStoreURL)
	if err != nil {
		t.Fatalf("parse appStoreURL: %v", err)
	}
	jar.SetCookies(u, cookies)
	sess := &appleWebAuthSession{
		Client:           newAppleWebHTTPClient(jar, opts),
		Endpoints:        ep,
		UserEmail:        email,
		ProviderID:       101,
		PublicProviderID: "TEAM101AAA",
		ProviderName:     "Primary Team",
		ServiceKey:       "transient-service-key",
		AppleIDSessionID: "transient-session-id",
		SCNT:             "transient-scnt",
	}
	if err := saveAppleWebAuthSession(t.Context(), sess); err != nil {
		t.Fatalf("saveAppleWebAuthSession: %v", err)
	}
	return filepath.Join(cacheDir, "session-"+appleWebAuthSessionKey(email)+".json")
}

func assertAppleWebDiagnostic(t *testing.T, err error, wantKind appleWebDiagnosticKind, wantSentinel error) *appleWebDiagnosticError {
	t.Helper()
	if err == nil {
		t.Fatalf("expected *appleWebDiagnosticError(%s), got nil", wantKind)
	}
	diag, ok := errors.AsType[*appleWebDiagnosticError](err)
	if !ok {
		t.Fatalf("expected *appleWebDiagnosticError(%s), got %T: %v", wantKind, err, err)
	}
	if diag.Kind != wantKind {
		t.Fatalf("diagnostic kind = %q, want %q (err=%v)", diag.Kind, wantKind, err)
	}
	if wantSentinel != nil && !errors.Is(err, wantSentinel) {
		t.Fatalf("errors.Is(%v, %v) = false", err, wantSentinel)
	}
	if !strings.Contains(err.Error(), "App Store Connect") {
		t.Fatalf("diagnostic message should mention App Store Connect fallback: %v", err)
	}
	return diag
}

func TestAppleWebSessionDrift_HTTP401AndStaleCookieCleanup(t *testing.T) {
	for _, status := range []int{http.StatusUnauthorized, http.StatusForbidden} {
		t.Run(http.StatusText(status), func(t *testing.T) {
			srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("X-Apple-Request-UUID", "req-401-uuid")
				w.WriteHeader(status)
				_, _ = w.Write([]byte(`{"errors":[{"code":"UNAUTHORIZED"}]}`))
			}))
			defer srv.Close()

			zero := time.Duration(0)
			opts := appleWebClientOptions{
				endpoints: appleWebEndpoints{
					authURL:            srv.URL + "/appleauth/auth",
					appStoreURL:        srv.URL,
					developerPortalURL: srv.URL,
				},
				transport:          srv.Client().Transport,
				minRequestInterval: &zero,
			}

			cacheDir := t.TempDir()
			sessionFile := seedCachedAppleWebSession(t, cacheDir, "dev@example.com", opts, []*http.Cookie{
				{Name: "myacinfo", Value: "stale-token", Path: "/", Secure: true},
			})
			lastFile := filepath.Join(cacheDir, "last.json")

			_, err := loadAppleWebSession(t.Context(), "", opts)
			diag := assertAppleWebDiagnostic(t, err, appleWebDiagnosticSessionExpired, errAppleWebSessionExpired)
			if diag.HTTPStatus != status {
				t.Fatalf("HTTPStatus = %d, want %d", diag.HTTPStatus, status)
			}
			if !strings.Contains(err.Error(), "nsgo publish apple login") {
				t.Fatalf("expected re-login instructions in %v", err)
			}

			// Stale cached cookie file and last.json pointer must be evicted atomically.
			if _, statErr := os.Stat(sessionFile); !errors.Is(statErr, os.ErrNotExist) {
				t.Fatalf("expected stale session file to be deleted, stat err = %v", statErr)
			}
			if _, statErr := os.Stat(lastFile); !errors.Is(statErr, os.ErrNotExist) {
				t.Fatalf("expected last.json pointing at stale session to be deleted, stat err = %v", statErr)
			}

			// A subsequent load reports missing session cleanly.
			if _, err := loadAppleWebSession(t.Context(), "", opts); !errors.Is(err, errAppleWebSessionMissing) {
				t.Fatalf("second load got %v, want errAppleWebSessionMissing", err)
			}
		})
	}

	t.Run("locally expired cookies evicted without network call", func(t *testing.T) {
		var hits atomic.Int32
		srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			hits.Add(1)
			w.WriteHeader(http.StatusOK)
		}))
		defer srv.Close()

		zero := time.Duration(0)
		opts := appleWebClientOptions{
			endpoints: appleWebEndpoints{
				authURL:            srv.URL + "/appleauth/auth",
				appStoreURL:        srv.URL,
				developerPortalURL: srv.URL,
			},
			transport:          srv.Client().Transport,
			minRequestInterval: &zero,
		}
		cacheDir := t.TempDir()
		t.Setenv(appleWebAuthSessionDirEnv, cacheDir)
		t.Setenv(appleWebIDEnv, "")
		key := appleWebAuthSessionKey("dev@example.com")
		sessionFile := filepath.Join(cacheDir, "session-"+key+".json")
		expiredRec := persistedAppleWebSession{
			Version:   appleWebAuthSessionCacheVersion,
			UpdatedAt: time.Now().UTC().Add(-24 * time.Hour),
			UserEmail: "dev@example.com",
			Cookies: map[string][]applePersistedCookie{
				srv.URL: {
					{
						Origin:  srv.URL,
						Name:    "myacinfo",
						Value:   "expired-cookie",
						Path:    "/",
						Expires: time.Now().UTC().Add(-1 * time.Hour),
					},
				},
			},
		}
		raw, err := json.Marshal(expiredRec)
		if err != nil {
			t.Fatal(err)
		}
		if err := writeAppleWebPrivateFileAtomic(sessionFile, raw); err != nil {
			t.Fatal(err)
		}
		lastRaw, _ := json.Marshal(persistedAppleWebLast{Version: 1, Key: key, Email: "dev@example.com"})
		if err := writeAppleWebPrivateFileAtomic(filepath.Join(cacheDir, "last.json"), lastRaw); err != nil {
			t.Fatal(err)
		}

		_, err = loadAppleWebSession(t.Context(), "", opts)
		assertAppleWebDiagnostic(t, err, appleWebDiagnosticSessionExpired, errAppleWebSessionExpired)
		if hits.Load() != 0 {
			t.Fatalf("expected 0 network calls for locally expired cookies, got %d", hits.Load())
		}
		if _, statErr := os.Stat(sessionFile); !errors.Is(statErr, os.ErrNotExist) {
			t.Fatalf("expected expired cookie cache file to be evicted, stat err = %v", statErr)
		}
	})

	t.Run("private API endpoints wrap 401 with diagnostic and API metadata", func(t *testing.T) {
		srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("X-Apple-Request-UUID", "req-endpoint-401")
			w.WriteHeader(http.StatusUnauthorized)
			_, _ = w.Write([]byte(`{"errors":[{"code":"UNAUTHENTICATED"}]}`))
		}))
		defer srv.Close()

		zero := time.Duration(0)
		client := newAppleWebClient(&appleWebAuthSession{
			Client: srv.Client(),
			Endpoints: appleWebEndpoints{
				authURL:            srv.URL + "/appleauth/auth",
				appStoreURL:        srv.URL,
				developerPortalURL: srv.URL,
			},
		}, &zero)

		cases := []struct {
			name string
			call func() error
		}{
			{"iris", func() error { _, err := client.doIrisRequest(t.Context(), http.MethodGet, "/apps", nil); return err }},
			{"integrations", func() error {
				_, err := client.doIntegrationsV1(t.Context(), http.MethodGet, "/apiKeys", nil)
				return err
			}},
			{"sandbox", func() error {
				_, err := client.doSandboxRequest(t.Context(), http.MethodGet, "/sandbox/v2/account/list", nil)
				return err
			}},
			{"portal", func() error { _, err := client.listDeveloperPortalTeams(t.Context()); return err }},
		}
		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				err := tc.call()
				assertAppleWebDiagnostic(t, err, appleWebDiagnosticSessionExpired, errAppleWebSessionExpired)
				apiErr, ok := errors.AsType[*appleWebAPIError](err)
				if !ok || apiErr.AppleRequestID != "req-endpoint-401" {
					t.Fatalf("expected wrapped *appleWebAPIError with request id, got (%+v, %v)", apiErr, ok)
				}
			})
		}
	})
}

func TestAppleWebSessionDrift_TwoFactorFlowChanges(t *testing.T) {
	t.Run("409 with unknown authType reports two_factor_drift", func(t *testing.T) {
		fake := newFakeAppleAuthServer(t)
		var srv *httptest.Server
		srv = httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.Method == http.MethodHead && r.URL.Path == "/logout" {
				w.Header().Set("Location", srv.URL+"/appleauth/signout?widgetKey="+fake.widgetKey)
				w.WriteHeader(http.StatusFound)
				return
			}
			if r.Method == http.MethodPost && r.URL.Path == "/appleauth/auth/signin/complete" {
				w.Header().Set("X-Apple-ID-Session-Id", "sid-1")
				w.Header().Set("scnt", "scnt-1")
				w.WriteHeader(http.StatusConflict)
				_, _ = w.Write([]byte(`{"authType":"passkey_only"}`))
				return
			}
			fake.handle(w, r)
		}))
		defer srv.Close()

		zero := time.Duration(0)
		opts := appleWebClientOptions{
			endpoints: appleWebEndpoints{
				authURL:            srv.URL + "/appleauth/auth",
				appStoreURL:        srv.URL,
				developerPortalURL: srv.URL,
			},
			transport:          srv.Client().Transport,
			minRequestInterval: &zero,
		}
		_, err := appleWebLogin(t.Context(), appleWebLoginCredentials{
			Username: fake.expectedUser,
			Password: fake.expectedPassword,
		}, opts)
		assertAppleWebDiagnostic(t, err, appleWebDiagnosticTwoFactorDrift, errAppleWebTwoFactorDrift)
		if !strings.Contains(err.Error(), "passkey_only") {
			t.Fatalf("expected unknown authType in error, got %v", err)
		}
	})

	t.Run("409 missing continuation headers reports header_drift", func(t *testing.T) {
		fake := newFakeAppleAuthServer(t)
		var srv *httptest.Server
		srv = httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.Method == http.MethodHead && r.URL.Path == "/logout" {
				w.Header().Set("Location", srv.URL+"/appleauth/signout?widgetKey="+fake.widgetKey)
				w.WriteHeader(http.StatusFound)
				return
			}
			if r.Method == http.MethodPost && r.URL.Path == "/appleauth/auth/signin/complete" {
				// Deliberately omit X-Apple-ID-Session-Id and scnt.
				w.WriteHeader(http.StatusConflict)
				_, _ = w.Write([]byte(`{"authType":"hsa2"}`))
				return
			}
			fake.handle(w, r)
		}))
		defer srv.Close()

		zero := time.Duration(0)
		opts := appleWebClientOptions{
			endpoints: appleWebEndpoints{
				authURL:            srv.URL + "/appleauth/auth",
				appStoreURL:        srv.URL,
				developerPortalURL: srv.URL,
			},
			transport:          srv.Client().Transport,
			minRequestInterval: &zero,
		}
		_, err := appleWebLogin(t.Context(), appleWebLoginCredentials{
			Username: fake.expectedUser,
			Password: fake.expectedPassword,
		}, opts)
		assertAppleWebDiagnostic(t, err, appleWebDiagnosticHeaderDrift, errAppleWebTwoFactorDrift)
	})

	t.Run("auth options drift: unknown authType, missing phones, bad phone ID", func(t *testing.T) {
		cases := []struct {
			name         string
			body         string
			mode         string
			wantSentinel error
		}{
			{
				name:         "unknown authType",
				body:         `{"authType":"webauthn_v2","noTrustedDevices":false}`,
				wantSentinel: errAppleWebTwoFactorDrift,
			},
			{
				name:         "no trusted devices and no phones",
				body:         `{"noTrustedDevices":true,"trustedPhoneNumbers":[]}`,
				wantSentinel: errAppleWebNoTrustedPhones,
			},
			{
				name:         "trusted phone missing id",
				body:         `{"noTrustedDevices":true,"trustedPhoneNumbers":[{"id":0,"numberWithDialCode":"+1 555-0100"}]}`,
				wantSentinel: errAppleWebTwoFactorDrift,
			},
		}
		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					w.Header().Set("Content-Type", "application/json")
					w.WriteHeader(http.StatusOK)
					_, _ = w.Write([]byte(tc.body))
				}))
				defer srv.Close()

				sess := &appleWebAuthSession{
					Client: srv.Client(),
					Endpoints: appleWebEndpoints{
						authURL:            srv.URL + "/appleauth/auth",
						appStoreURL:        srv.URL,
						developerPortalURL: srv.URL,
					},
					ServiceKey:              "key-1",
					AppleIDSessionID:        "sid-1",
					SCNT:                    "scnt-1",
					twoFactorModePreference: tc.mode,
				}
				_, err := appleWebPrepareTwoFactor(t.Context(), sess)
				assertAppleWebDiagnostic(t, err, appleWebDiagnosticTwoFactorDrift, tc.wantSentinel)
			})
		}
	})

	t.Run("SMS delivery and verify/trust endpoint drift", func(t *testing.T) {
		t.Run("PUT /verify/phone 410", func(t *testing.T) {
			srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				switch r.URL.Path {
				case "/appleauth/auth":
					_, _ = w.Write([]byte(`{"noTrustedDevices":true,"trustedPhoneNumbers":[{"id":1,"numberWithDialCode":"+1 555-0100","pushMode":"sms"}]}`))
				case "/appleauth/auth/verify/phone":
					w.WriteHeader(http.StatusGone)
				}
			}))
			defer srv.Close()
			sess := &appleWebAuthSession{
				Client:           srv.Client(),
				Endpoints:        appleWebEndpoints{authURL: srv.URL + "/appleauth/auth", appStoreURL: srv.URL, developerPortalURL: srv.URL},
				ServiceKey:       "key-1",
				AppleIDSessionID: "sid-1",
				SCNT:             "scnt-1",
			}
			_, err := appleWebPrepareTwoFactor(t.Context(), sess)
			assertAppleWebDiagnostic(t, err, appleWebDiagnosticTwoFactorDrift, errAppleWebTwoFactorDrift)
		})

		t.Run("POST /verify/trusteddevice/securitycode 404", func(t *testing.T) {
			srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(http.StatusNotFound)
			}))
			defer srv.Close()
			sess := &appleWebAuthSession{
				Client:           srv.Client(),
				Endpoints:        appleWebEndpoints{authURL: srv.URL + "/appleauth/auth", appStoreURL: srv.URL, developerPortalURL: srv.URL},
				ServiceKey:       "key-1",
				AppleIDSessionID: "sid-1",
				SCNT:             "scnt-1",
				twoFactorMethod:  "trusted_device",
			}
			err := appleWebSubmitTwoFactorCode(t.Context(), sess, "123456")
			assertAppleWebDiagnostic(t, err, appleWebDiagnosticTwoFactorDrift, errAppleWebTwoFactorDrift)
		})

		t.Run("GET /2sv/trust 404", func(t *testing.T) {
			srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path == "/appleauth/auth/verify/trusteddevice/securitycode" {
					w.WriteHeader(http.StatusNoContent)
					return
				}
				w.WriteHeader(http.StatusNotFound)
			}))
			defer srv.Close()
			sess := &appleWebAuthSession{
				Client:           srv.Client(),
				Endpoints:        appleWebEndpoints{authURL: srv.URL + "/appleauth/auth", appStoreURL: srv.URL, developerPortalURL: srv.URL},
				ServiceKey:       "key-1",
				AppleIDSessionID: "sid-1",
				SCNT:             "scnt-1",
				twoFactorMethod:  "trusted_device",
			}
			err := appleWebSubmitTwoFactorCode(t.Context(), sess, "123456")
			assertAppleWebDiagnostic(t, err, appleWebDiagnosticTwoFactorDrift, errAppleWebTwoFactorDrift)
		})
	})

	t.Run("successful 2FA clears transient continuation headers in memory", func(t *testing.T) {
		fake := newFakeAppleAuthServer(t)
		fake.require2FA = true
		sess, err := appleWebLogin(t.Context(), appleWebLoginCredentials{
			Username: fake.expectedUser,
			Password: fake.expectedPassword,
		}, fake.clientOptions())
		if _, ok := errors.AsType[*appleWebTwoFactorRequiredError](err); !ok {
			t.Fatalf("got %v, want *appleWebTwoFactorRequiredError", err)
		}
		if err := appleWebSubmitTwoFactorCode(t.Context(), sess, fake.expected2FACode); err != nil {
			t.Fatalf("submit 2FA failed: %v", err)
		}
		if sess.AppleIDSessionID != "" || sess.SCNT != "" || sess.twoFactorMethod != "" {
			t.Fatalf("expected transient 2FA state to be cleared, got sid=%q scnt=%q method=%q",
				sess.AppleIDSessionID, sess.SCNT, sess.twoFactorMethod)
		}
	})
}

func TestAppleWebSessionDrift_ServerResponseSchemaDrift(t *testing.T) {
	const htmlLoginWall = "<!DOCTYPE html><html><head><title>Sign in to Apple</title></head><body>Please sign in</body></html>"

	t.Run("HTML login wall instead of JSON", func(t *testing.T) {
		srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(htmlLoginWall))
		}))
		defer srv.Close()

		zero := time.Duration(0)
		ep := appleWebEndpoints{
			authURL:            srv.URL + "/appleauth/auth",
			appStoreURL:        srv.URL,
			developerPortalURL: srv.URL,
		}
		sess := &appleWebAuthSession{
			Client:           srv.Client(),
			Endpoints:        ep,
			ServiceKey:       "key-1",
			AppleIDSessionID: "sid-1",
			SCNT:             "scnt-1",
		}
		client := newAppleWebClient(sess, &zero)

		cases := []struct {
			name string
			call func() error
		}{
			{"olympus session", func() error { _, err := fetchAppleWebSessionInfo(t.Context(), srv.Client(), ep); return err }},
			{"auth config", func() error { _, err := discoverAppleAuthServiceKey(t.Context(), srv.Client(), ep); return err }},
			{"2FA options", func() error { _, err := appleWebPrepareTwoFactor(t.Context(), sess); return err }},
			{"iris list", func() error { _, err := client.listIrisResources(t.Context(), "/apps"); return err }},
			{"sandbox", func() error {
				_, err := client.doSandboxRequest(t.Context(), http.MethodGet, "/sandbox/v2/account/list", nil)
				return err
			}},
			{"developer portal teams", func() error { _, err := client.listDeveloperPortalTeams(t.Context()); return err }},
		}
		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				err := tc.call()
				assertAppleWebDiagnostic(t, err, appleWebDiagnosticSchemaDrift, errAppleWebSchemaDrift)
				if strings.Contains(err.Error(), "<!DOCTYPE") || strings.Contains(err.Error(), "<title>") {
					t.Fatalf("error must not leak raw HTML body: %v", err)
				}
			})
		}
	})

	t.Run("renamed or missing JSON keys", func(t *testing.T) {
		cases := []struct {
			name string
			body string
			call func(t *testing.T, srv *httptest.Server, ep appleWebEndpoints, client *appleWebClient) error
		}{
			{
				name: "olympus session missing provider and user",
				body: `{"account":{"mail":"dev@example.com"},"orgs":[]}`,
				call: func(t *testing.T, srv *httptest.Server, ep appleWebEndpoints, _ *appleWebClient) error {
					_, err := fetchAppleWebSessionInfo(t.Context(), srv.Client(), ep)
					return err
				},
			},
			{
				name: "iris list renamed data to items",
				body: `{"items":[{"id":"1"}]}`,
				call: func(t *testing.T, _ *httptest.Server, _ appleWebEndpoints, client *appleWebClient) error {
					_, err := client.listIrisResources(t.Context(), "/apps")
					return err
				},
			},
			{
				name: "iris list data changed to object",
				body: `{"data":{"id":"1"}}`,
				call: func(t *testing.T, _ *httptest.Server, _ appleWebEndpoints, client *appleWebClient) error {
					_, err := client.listIrisResources(t.Context(), "/apps")
					return err
				},
			},
			{
				name: "developer portal renamed teams to organizations",
				body: `{"organizations":[{"teamId":"TEAM1"}]}`,
				call: func(t *testing.T, _ *httptest.Server, _ appleWebEndpoints, client *appleWebClient) error {
					_, err := client.listDeveloperPortalTeams(t.Context())
					return err
				},
			},
			{
				name: "signin/init missing challenge c",
				body: `{"iteration":1000,"salt":"YWJj","protocol":"s2k","b":"YWJj"}`,
				call: func(t *testing.T, srv *httptest.Server, ep appleWebEndpoints, _ *appleWebClient) error {
					_, err := appleWebSRPInit(t.Context(), srv.Client(), ep, "dev@example.com", "YWJj", "key-1")
					return err
				},
			},
			{
				name: "signin/init unsupported SRP protocol",
				body: `{"iteration":1000,"salt":"YWJj","protocol":"srp_v3","b":"YWJj","c":"tok"}`,
				call: func(t *testing.T, srv *httptest.Server, ep appleWebEndpoints, _ *appleWebClient) error {
					return performAppleSRPLogin(t.Context(), srv.Client(), ep, "dev@example.com", "pw", "key-1")
				},
			},
		}
		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					w.Header().Set("Content-Type", "application/json")
					w.WriteHeader(http.StatusOK)
					_, _ = w.Write([]byte(tc.body))
				}))
				defer srv.Close()

				zero := time.Duration(0)
				ep := appleWebEndpoints{
					authURL:            srv.URL + "/appleauth/auth",
					appStoreURL:        srv.URL,
					developerPortalURL: srv.URL,
				}
				client := newAppleWebClient(&appleWebAuthSession{
					Client:    srv.Client(),
					Endpoints: ep,
				}, &zero)

				err := tc.call(t, srv, ep, client)
				assertAppleWebDiagnostic(t, err, appleWebDiagnosticSchemaDrift, errAppleWebSchemaDrift)
			})
		}
	})
}

func TestAppleWebSessionHygiene_PermissionsMinimizationAndLogout(t *testing.T) {
	parent := t.TempDir()
	cacheDir := filepath.Join(parent, "apple-web")
	// Pre-create with overly permissive mode to verify save tightens to 0700.
	if err := os.MkdirAll(cacheDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if runtime.GOOS != "windows" {
		if err := os.Chmod(cacheDir, 0o755); err != nil {
			t.Fatal(err)
		}
	}

	fake := newFakeAppleAuthServer(t)
	sessionFile := seedCachedAppleWebSession(t, cacheDir, fake.expectedUser, fake.clientOptions(), []*http.Cookie{
		{Name: "myacinfo", Value: fake.sessionCookieValue, Path: "/", Secure: true},
	})
	lastFile := filepath.Join(cacheDir, "last.json")
	lockFile := filepath.Join(cacheDir, "session.lock")

	if runtime.GOOS != "windows" {
		dirInfo, err := os.Stat(cacheDir)
		if err != nil {
			t.Fatal(err)
		}
		if dirInfo.Mode().Perm() != 0o700 {
			t.Fatalf("cache dir perm = %o, want 0700", dirInfo.Mode().Perm())
		}
		for _, f := range []string{sessionFile, lastFile, lockFile} {
			info, err := os.Stat(f)
			if err != nil {
				t.Fatalf("stat %s: %v", f, err)
			}
			if info.Mode().Perm() != 0o600 {
				t.Fatalf("%s perm = %o, want 0600", filepath.Base(f), info.Mode().Perm())
			}
		}
	}

	// Verify minimized persisted JSON contains no password or transient 2FA continuation fields.
	raw, err := os.ReadFile(sessionFile)
	if err != nil {
		t.Fatal(err)
	}
	for _, forbidden := range []string{
		fake.expectedPassword,
		"transient-service-key",
		"transient-session-id",
		"transient-scnt",
	} {
		if strings.Contains(string(raw), forbidden) {
			t.Fatalf("persisted session file must not contain %q", forbidden)
		}
	}

	// Stray temporary files are also cleaned up by clearAppleWebSession, even when private web endpoints are disabled.
	strayTmp := filepath.Join(cacheDir, ".tmp-session-stray")
	if err := os.WriteFile(strayTmp, []byte("stale"), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv(appleWebDisableEnv, "1")
	if err := publishAppleWebLogout(t.Context(), nil); err != nil {
		t.Fatalf("publishAppleWebLogout should succeed even when %s=1: %v", appleWebDisableEnv, err)
	}
	for _, f := range []string{sessionFile, lastFile, strayTmp} {
		if _, err := os.Stat(f); !errors.Is(err, os.ErrNotExist) {
			t.Fatalf("expected %s to be deleted after logout, stat err = %v", filepath.Base(f), err)
		}
	}

	// Symlink cache file is refused.
	if runtime.GOOS != "windows" {
		t.Setenv(appleWebDisableEnv, "")
		symDir := t.TempDir()
		target := filepath.Join(symDir, "target.json")
		if err := os.WriteFile(target, []byte("{}"), 0o600); err != nil {
			t.Fatal(err)
		}
		link := filepath.Join(symDir, "session-link.json")
		if err := os.Symlink(target, link); err != nil {
			t.Fatal(err)
		}
		if err := writeAppleWebPrivateFileAtomic(link, []byte("{}")); err == nil || !strings.Contains(err.Error(), "symlink") {
			t.Fatalf("expected symlink refusal, got %v", err)
		}
	}

	// Concurrent save/load/clear operations under -race.
	t.Setenv(appleWebDisableEnv, "")
	raceDir := t.TempDir()
	t.Setenv(appleWebAuthSessionDirEnv, raceDir)
	var wg sync.WaitGroup
	for range 4 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			jar, _ := newAppleWebCookieJar()
			u, _ := url.Parse(fake.server.URL)
			jar.SetCookies(u, []*http.Cookie{{Name: "myacinfo", Value: fake.sessionCookieValue, Path: "/", Secure: true}})
			s := &appleWebAuthSession{
				Client:    newAppleWebHTTPClient(jar, fake.clientOptions()),
				Endpoints: fake.clientOptions().endpoints,
				UserEmail: fake.expectedUser,
			}
			_ = saveAppleWebAuthSession(t.Context(), s)
			_, _ = loadAppleWebSession(t.Context(), fake.expectedUser, fake.clientOptions())
			_, _ = clearAppleWebSession(t.Context(), fake.expectedUser)
		}()
	}
	wg.Wait()
}

func TestAppleWebSessionAdapter_OptInIsolationAndPublicAPIPublishUnaffected(t *testing.T) {
	t.Run("NSGO_DISABLE_APPLE_WEB_SESSION blocks all opt-in private commands with zero HTTP calls", func(t *testing.T) {
		var privateHits atomic.Int32
		trap := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			privateHits.Add(1)
			w.WriteHeader(http.StatusInternalServerError)
		}))
		defer trap.Close()

		zero := time.Duration(0)
		opts := appleWebClientOptions{
			endpoints: appleWebEndpoints{
				authURL:            trap.URL + "/appleauth/auth",
				appStoreURL:        trap.URL,
				developerPortalURL: trap.URL,
			},
			transport:          trap.Client().Transport,
			minRequestInterval: &zero,
		}
		cacheDir := t.TempDir()
		seedCachedAppleWebSession(t, cacheDir, "dev@example.com", opts, []*http.Cookie{
			{Name: "myacinfo", Value: "cached-token", Path: "/", Secure: true},
		})

		// Also seed a legacy agreements cache file in user cache dir.
		agreementsCache := t.TempDir()
		prevCacheDir := appleWebSessionUserCacheDir
		appleWebSessionUserCacheDir = func() (string, error) { return agreementsCache, nil }
		t.Cleanup(func() { appleWebSessionUserCacheDir = prevCacheDir })
		agreementsPath := filepath.Join(agreementsCache, "nsgo", "apple-web-session.json")
		writeTestAppleWebSession(t, agreementsPath, trap.URL, "TEAM123", "PROV456")

		t.Setenv(appleWebDisableEnv, "1")
		t.Setenv(appleWebSessionEnv, "")

		// Every opt-in private web entry point fails fast with appleWebDiagnosticDisabled.
		_, err := appleWebLogin(t.Context(), appleWebLoginCredentials{Username: "dev@example.com", Password: "secret"}, opts)
		assertAppleWebDiagnostic(t, err, appleWebDiagnosticDisabled, errAppleWebSessionDisabled)

		_, err = loadAppleWebSession(t.Context(), "dev@example.com", opts)
		assertAppleWebDiagnostic(t, err, appleWebDiagnosticDisabled, errAppleWebSessionDisabled)

		err = publishAppleWebLogin(t.Context(), []string{"-apple-id", "dev@example.com"}, opts)
		assertAppleWebDiagnostic(t, err, appleWebDiagnosticDisabled, errAppleWebSessionDisabled)

		err = publishAppleWebStatus(t.Context(), nil, opts)
		assertAppleWebDiagnostic(t, err, appleWebDiagnosticDisabled, errAppleWebSessionDisabled)

		err = publishAppStorePrivacy(t.Context(), appPrivacyPublishOptions{
			declaration: &appPrivacyDeclaration{Path: "app_privacy.yaml"},
			appID:       "123",
			webOptions:  opts,
		})
		assertAppleWebDiagnostic(t, err, appleWebDiagnosticDisabled, errAppleWebSessionDisabled)

		_, err = publishAppStoreCreate(t.Context(), appStoreCreateOptions{
			name:       "Example",
			bundleID:   "dev.nsgo.example",
			sku:        "dev.nsgo.example",
			platform:   "ios",
			webOptions: opts,
		}, t.TempDir())
		assertAppleWebDiagnostic(t, err, appleWebDiagnosticDisabled, errAppleWebSessionDisabled)

		portalProj := &project{}
		portalProj.ID = "dev.nsgo.example"
		portalProj.Apple.AppGroup = "group.dev.nsgo.example"
		_, err = syncApplePortalIDs(t.Context(), portalProj, applePortalIDsOptions{webOptions: opts})
		assertAppleWebDiagnostic(t, err, appleWebDiagnosticDisabled, errAppleWebSessionDisabled)

		_, err = verifyConfiguredAppleAPIKeyRole(t.Context(), appleAPIKeyRoleCheckOptions{
			keyID:      "KEY123",
			steps:      []applePublishStep{applePublishStepUploads},
			webOptions: opts,
		})
		assertAppleWebDiagnostic(t, err, appleWebDiagnosticDisabled, errAppleWebSessionDisabled)

		_, _, err = resolveSandboxWebClient(t.Context(), "dev@example.com", "", sandboxCommandDeps{webOptions: opts})
		assertAppleWebDiagnostic(t, err, appleWebDiagnosticDisabled, errAppleWebSessionDisabled)

		_, err = loadRequiredAppleWebAgreementsClient("")
		assertAppleWebDiagnostic(t, err, appleWebDiagnosticDisabled, errAppleWebSessionDisabled)

		// Explicit -session on optional agreements preflight also fails fast when disabled.
		_, strict, err := loadOptionalAppleWebAgreementsClient(agreementsPath)
		if !strict {
			t.Fatal("expected explicit session preflight to be strict")
		}
		assertAppleWebDiagnostic(t, err, appleWebDiagnosticDisabled, errAppleWebSessionDisabled)

		// Non-explicit optional agreements preflight used by official publish paths skips cleanly!
		webClient, strict, err := loadOptionalAppleWebAgreementsClient("")
		if err != nil || webClient != nil || strict {
			t.Fatalf("loadOptionalAppleWebAgreementsClient(\"\") when disabled = (%v, %v, %v), want (nil, false, nil)", webClient, strict, err)
		}

		if privateHits.Load() != 0 {
			t.Fatalf("expected 0 HTTP requests to private Apple web server when disabled, got %d", privateHits.Load())
		}
	})

	t.Run("injected disabled adapter blocks private client without env mutation", func(t *testing.T) {
		t.Setenv(appleWebDisableEnv, "")
		_, _, err := openAppleWebClient(t.Context(), nil, appleWebClientRequest{
			Options: appleWebClientOptions{
				adapter: disabledAppleWebSessionAdapter{reason: "adapter disabled by caller"},
			},
		})
		assertAppleWebDiagnostic(t, err, appleWebDiagnosticDisabled, errAppleWebSessionDisabled)
	})

	t.Run("official public App Store Connect API publish succeeds when private web is disabled or failing", func(t *testing.T) {
		key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
		if err != nil {
			t.Fatal(err)
		}
		var publicHits atomic.Int32
		publicASC := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			publicHits.Add(1)
			checkAppStoreToken(t, r.Header.Get("Authorization"), key)
			switch r.URL.Path {
			case "/v1/apps":
				_, _ = w.Write([]byte(`{"data":[{"id":"1234","attributes":{"bundleId":"dev.nsgo.example"}}]}`))
			case "/v1/builds":
				_, _ = w.Write([]byte(`{"data":[]}`))
			default:
				http.NotFound(w, r)
			}
		}))
		defer publicASC.Close()

		var privateHits atomic.Int32
		brokenPrivate := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			privateHits.Add(1)
			w.Header().Set("Content-Type", "text/html")
			w.WriteHeader(http.StatusUnauthorized)
			_, _ = w.Write([]byte("<!DOCTYPE html><html><body>Expired</body></html>"))
		}))
		defer brokenPrivate.Close()

		agreementsCache := t.TempDir()
		prevCacheDir := appleWebSessionUserCacheDir
		appleWebSessionUserCacheDir = func() (string, error) { return agreementsCache, nil }
		t.Cleanup(func() { appleWebSessionUserCacheDir = prevCacheDir })
		writeTestAppleWebSession(t, filepath.Join(agreementsCache, "nsgo", "apple-web-session.json"), brokenPrivate.URL, "TEAM123", "PROV456")

		// Case 1: NSGO_DISABLE_APPLE_WEB_SESSION=1 -> zero private requests, official publish succeeds.
		t.Setenv(appleWebDisableEnv, "1")
		t.Setenv(appleWebSessionEnv, "")
		optWeb, strict, err := loadOptionalAppleWebAgreementsClient("")
		if err != nil || optWeb != nil || strict {
			t.Fatalf("optional web client when disabled = (%v, %v, %v), want (nil, false, nil)", optWeb, strict, err)
		}
		uploaded := false
		publicUploader := appleUploader{
			store: &appStoreClient{
				baseURL:    publicASC.URL,
				httpClient: publicASC.Client(),
				tokenFunc: func(context.Context) (string, error) {
					return signAppStoreJWT(key, "TESTKEY000", "test-issuer", time.Now())
				},
			},
			webAgreements:       optWeb,
			webAgreementsStrict: strict,
			uploadFunc: func(context.Context, string, appleUpload) error {
				uploaded = true
				return nil
			},
		}
		if err := publicUploader.publish(t.Context(), "Example.ipa", appleUpload{
			bundle: "dev.nsgo.example", version: "1.2.3", build: "42", platform: "IOS",
		}); err != nil {
			t.Fatalf("official public API publish failed when private web disabled: %v", err)
		}
		if !uploaded || publicHits.Load() == 0 || privateHits.Load() != 0 {
			t.Fatalf("unexpected counts: uploaded=%v publicHits=%d privateHits=%d", uploaded, publicHits.Load(), privateHits.Load())
		}

		// Case 2: Private web enabled but returning 401/HTML drift -> non-strict optional preflight warns and official publish still succeeds.
		t.Setenv(appleWebDisableEnv, "")
		uploaded = false
		publicUploader.webAgreements = &appleWebAgreementsClient{
			appStoreBaseURL:        brokenPrivate.URL,
			developerPortalBaseURL: brokenPrivate.URL,
			httpClient:             brokenPrivate.Client(),
		}
		publicUploader.webAgreementsStrict = false
		if err := publicUploader.publish(t.Context(), "Example.ipa", appleUpload{
			bundle: "dev.nsgo.example", version: "1.2.3", build: "42", platform: "IOS",
		}); err != nil {
			t.Fatalf("official public API publish should succeed even when non-strict private web fails: %v", err)
		}
		if !uploaded || privateHits.Load() == 0 {
			t.Fatalf("expected non-strict private preflight attempt and successful public upload; uploaded=%v privateHits=%d", uploaded, privateHits.Load())
		}
	})

	t.Run("classifyPublishError maps appleWebDiagnosticError kinds to exit codes", func(t *testing.T) {
		authCode, authOut := classifyPublishError(newAppleWebSessionExpiredError("/olympus/v1/session", http.StatusUnauthorized, "expired", nil))
		if authCode != publishExitAuth || authOut.Code != publishErrCodeAuth || authOut.Reason != string(appleWebDiagnosticSessionExpired) {
			t.Fatalf("expired classify = (%d, %+v)", authCode, authOut)
		}
		disCode, disOut := classifyPublishError(newAppleWebDisabledError("login", "disabled"))
		if disCode != publishExitAuth || disOut.Reason != string(appleWebDiagnosticDisabled) {
			t.Fatalf("disabled classify = (%d, %+v)", disCode, disOut)
		}
		driftCode, driftOut := classifyPublishError(newAppleWebSchemaDriftError("/iris/v1/apps", http.StatusOK, "html wall", nil))
		if driftCode != publishExitAPI || driftOut.Code != publishErrCodeAPI || driftOut.Reason != string(appleWebDiagnosticSchemaDrift) {
			t.Fatalf("schema drift classify = (%d, %+v)", driftCode, driftOut)
		}
	})
}
