package main

import (
	"bytes"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/x509"
	"encoding/json"
	"encoding/pem"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func TestPublishAppleFailsBeforeUploadOnMissingAgreement(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("the test stubs xcrun with a shell script")
	}
	dir := t.TempDir()
	xcrun := filepath.Join(dir, "xcrun")
	if err := os.WriteFile(xcrun, []byte("#!/bin/sh\nprintf '%s\\n' \"$@\" > \"$NSGO_TEST_ALTOOL_ARGS\"\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))

	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	secret, err := x509.MarshalPKCS8PrivateKey(key)
	if err != nil {
		t.Fatal(err)
	}
	keyFile := filepath.Join(dir, "key.p8")
	if err := os.WriteFile(keyFile, pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: secret}), 0o600); err != nil {
		t.Fatal(err)
	}

	cases := []struct {
		name           string
		status         int
		body           string
		wantAgreement  bool
		wantSubstrings []string
	}{
		{
			name:   "generic required agreements missing or expired",
			status: http.StatusForbidden,
			body: `{"errors":[{"status":"403","code":"FORBIDDEN.REQUIRED_AGREEMENTS_MISSING_OR_EXPIRED",` +
				`"title":"A required agreement is missing or has expired.",` +
				`"detail":"This request requires an in-effect agreement that has not been signed or has expired."}]}`,
			wantAgreement: true,
			wantSubstrings: []string{
				"Apple Developer Program License Agreement",
				"Paid Applications Agreement",
				"Account Holder",
				"App Store Connect",
			},
		},
		{
			name:   "program license agreement specific",
			status: http.StatusForbidden,
			body: `{"errors":[{"status":"403","code":"FORBIDDEN.REQUIRED_AGREEMENTS_MISSING_OR_EXPIRED",` +
				`"title":"Apple Developer Program License Agreement Updated",` +
				`"detail":"The Apple Developer Program License Agreement has been updated and needs to be reviewed."}]}`,
			wantAgreement: true,
			wantSubstrings: []string{
				"Apple Developer Program License Agreement",
				"Account Holder",
				"developer.apple.com/account",
			},
		},
		{
			name:   "paid applications contract not valid",
			status: http.StatusForbidden,
			body: `{"errors":[{"status":"403","code":"FORBIDDEN_ERROR.CONTRACT_NOT_VALID",` +
				`"title":"Paid Applications Agreement is missing or expired",` +
				`"detail":"You must have an active Paid Applications Agreement (Schedules 2 and 3)."}]}`,
			wantAgreement: true,
			wantSubstrings: []string{
				"Paid Applications Agreement",
				"tax and banking",
				"Account Holder",
				"Business > Agreements",
			},
		},
		{
			name:   "unrelated forbidden API key error",
			status: http.StatusForbidden,
			body: `{"errors":[{"status":"403","code":"FORBIDDEN_ERROR",` +
				`"title":"Forbidden",` +
				`"detail":"The API key does not have permission to perform this request."}]}`,
			wantAgreement:  false,
			wantSubstrings: []string{"refused the API key"},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			invocation := filepath.Join(t.TempDir(), "altool-args")
			t.Setenv("NSGO_TEST_ALTOOL_ARGS", invocation)
			for _, name := range append(appStoreKeyEnv[:], notaryKeyEnv[:]...) {
				t.Setenv(name, "")
			}
			t.Setenv(appStoreKeyEnv[0], keyFile)
			t.Setenv(appStoreKeyEnv[1], "TESTKEY000")
			t.Setenv(appStoreKeyEnv[2], "test-issuer")

			u, err := newAppleUploader()
			if err != nil {
				t.Fatal(err)
			}
			defer u.close()

			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				checkAppStoreToken(t, r.Header.Get("Authorization"), key)
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(tc.status)
				_, _ = w.Write([]byte(tc.body))
			}))
			defer srv.Close()
			u.store.baseURL, u.store.httpClient = srv.URL, srv.Client()

			err = u.publish(t.Context(), "Example.ipa", appleUpload{
				bundle:   "dev.nsgo.example",
				version:  "1.2.3",
				build:    "42",
				platform: "IOS",
			})
			if err == nil {
				t.Fatal("publish succeeded, want error")
			}
			if _, got := errors.AsType[*appStoreAgreementError](err); got != tc.wantAgreement {
				t.Fatalf("errors.AsType[*appStoreAgreementError] = %v, want %v (err = %v)", got, tc.wantAgreement, err)
			}
			for _, sub := range tc.wantSubstrings {
				if !strings.Contains(err.Error(), sub) {
					t.Errorf("error %q does not contain %q", err.Error(), sub)
				}
			}
			if _, statErr := os.Stat(invocation); !os.IsNotExist(statErr) {
				t.Errorf("xcrun ran after missing-agreement error (stat=%v)", statErr)
			}
		})
	}
}

func TestPublishListingsFailsBeforeUploadOnMissingAgreement(t *testing.T) {
	appDir := writeValidTwoLanguageListings(t, t.TempDir())
	var writes atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			writes.Add(1)
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusForbidden)
		fmt.Fprint(w, `{"errors":[{"status":"403","code":"FORBIDDEN.REQUIRED_AGREEMENTS_MISSING_OR_EXPIRED","title":"A required agreement is missing or has expired.","detail":"This request requires an in-effect agreement that has not been signed or has expired."}]}`)
	}))
	defer srv.Close()

	err := publishStoreListings(t.Context(), storePublishOptions{
		stores: []string{storeTargetAppStore},
		appStoreClient: &appStoreClient{
			baseURL:    srv.URL,
			httpClient: srv.Client(),
		},
	}, appDir)
	if err == nil {
		t.Fatal("publishStoreListings succeeded, want missing-agreement error")
	}
	if _, ok := errors.AsType[*appStoreAgreementError](err); !ok {
		t.Fatalf("want *appStoreAgreementError, got %T: %v", err, err)
	}
	if !strings.Contains(err.Error(), "Account Holder") {
		t.Errorf("error %q should mention Account Holder", err.Error())
	}
	if writes.Load() != 0 {
		t.Errorf("expected 0 write requests, got %d", writes.Load())
	}
}

func writeTestAppleWebSession(t *testing.T, path, origin, teamID, providerID string) {
	t.Helper()
	sess := appleWebSession{
		Version:          1,
		UserEmail:        "holder@example.com",
		DeveloperTeamID:  teamID,
		PublicProviderID: providerID,
		Cookies: map[string][]appleWebCookie{
			origin: {
				{Name: "myacinfo", Value: "test-session-token", Path: "/"},
			},
		},
	}
	data, err := json.Marshal(sess)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, data, 0o600); err != nil {
		t.Fatal(err)
	}
}

func TestLoadCachedAppleWebSession(t *testing.T) {
	cacheDir := t.TempDir()
	prev := appleWebSessionUserCacheDir
	appleWebSessionUserCacheDir = func() (string, error) { return cacheDir, nil }
	t.Cleanup(func() { appleWebSessionUserCacheDir = prev })
	t.Setenv(appleWebSessionEnv, "")

	// Absent default cache returns nil without error.
	sess, path, explicit, err := loadCachedAppleWebSession("")
	if err != nil || sess != nil || path != "" || explicit {
		t.Fatalf("absent cache = (%v, %q, %v, %v), want (nil, \"\", false, nil)", sess, path, explicit, err)
	}

	// Present default cache loads cleanly.
	defPath := filepath.Join(cacheDir, "nsgo", "apple-web-session.json")
	writeTestAppleWebSession(t, defPath, "https://appstoreconnect.apple.com", "TEAM123", "PROV456")
	sess, path, explicit, err = loadCachedAppleWebSession("")
	if err != nil || sess == nil || path != defPath || explicit {
		t.Fatalf("default cache = (%v, %q, %v, %v)", sess, path, explicit, err)
	}
	if sess.DeveloperTeamID != "TEAM123" || sess.PublicProviderID != "PROV456" {
		t.Fatalf("loaded session metadata = %+v", sess)
	}

	// Explicit env var missing fails.
	t.Setenv(appleWebSessionEnv, filepath.Join(t.TempDir(), "missing.json"))
	if _, _, _, err := loadCachedAppleWebSession(""); err == nil {
		t.Fatal("missing NSGO_APPLE_WEB_SESSION succeeded, want error")
	}
}

type fakeAppleWebConfig struct {
	contractMessagesJSON string
	teamsJSON            string
	historyJSON          string
	notificationsJSON    string
	businessJSON         string
	acceptResultCode     int
	acceptUserString     string
	acceptMakesAccepted  bool
	downloadBody         []byte
	downloadContentType  string
	downloadRedirectTo   string

	acceptCalls atomic.Int32
	accepted    atomic.Bool
}

func newFakeAppleWebServer(t *testing.T, cfg *fakeAppleWebConfig, tlsServer bool) *httptest.Server {
	t.Helper()
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case appleOlympusContractMessagesPath:
			if r.Method != http.MethodGet {
				t.Errorf("contractMessages method = %s", r.Method)
			}
			w.Header().Set("Content-Type", "application/json")
			if cfg.contractMessagesJSON == "" {
				fmt.Fprint(w, `[]`)
			} else {
				fmt.Fprint(w, cfg.contractMessagesJSON)
			}
		case appleDeveloperPortalTeamsPath:
			if r.Method != http.MethodPost {
				t.Errorf("listTeams method = %s", r.Method)
			}
			w.Header().Set("Content-Type", "application/json")
			w.Header().Set("csrf", "csrf-tok")
			w.Header().Set("csrf_ts", "1787000000000")
			if cfg.teamsJSON == "" {
				fmt.Fprint(w, `{"teams":[{"teamId":"TEAM123456","name":"Example Team","status":"active"}]}`)
			} else {
				fmt.Fprint(w, cfg.teamsJSON)
			}
		case appleDeveloperPortalHistoryPath:
			if r.Method != http.MethodPost {
				t.Errorf("getAgreementHistory method = %s", r.Method)
			}
			if got := r.Header.Get("csrf"); got != "csrf-tok" {
				t.Errorf("getAgreementHistory csrf = %q, want csrf-tok", got)
			}
			w.Header().Set("Content-Type", "application/json")
			if cfg.accepted.Load() {
				fmt.Fprint(w, `{"resultCode":0,"agreements":[{"agreementDownloadUrl":"/services-account/agreement/XG8DNV4HYY/content/pdf","dateEffective":1787060333000,"dateAccepted":1787158607000,"dateAgreeBy":1790899199000,"status":"active","version":"5031","isAgreementPLA":true,"agreementId":"XG8DNV4HYY","title":"Apple Developer Program License Agreement"}]}`)
				return
			}
			fmt.Fprint(w, cfg.historyJSON)
		case appleDeveloperPortalNotifsPath:
			w.Header().Set("Content-Type", "application/json")
			if cfg.notificationsJSON == "" {
				fmt.Fprint(w, `{"resultCode":0,"notifications":{}}`)
			} else {
				fmt.Fprint(w, cfg.notificationsJSON)
			}
		case appleDeveloperPortalAcceptPath:
			cfg.acceptCalls.Add(1)
			w.Header().Set("Content-Type", "application/json")
			if cfg.acceptResultCode != 0 {
				fmt.Fprintf(w, `{"resultCode":%d,"userString":%q}`, cfg.acceptResultCode, cfg.acceptUserString)
				return
			}
			if cfg.acceptMakesAccepted {
				cfg.accepted.Store(true)
			}
			fmt.Fprint(w, `{"resultCode":0,"agreements":[{"agreementId":"XG8DNV4HYY","title":"Apple Developer Program License Agreement","status":"active","version":"5031","dateEffective":1787060333000,"dateAccepted":1787158607000,"isAgreementPLA":true}]}`)
		case "/services-account/agreement/XG8DNV4HYY/content/pdf":
			if cfg.downloadRedirectTo != "" {
				http.Redirect(w, r, cfg.downloadRedirectTo, http.StatusFound)
				return
			}
			if cfg.downloadContentType != "" {
				w.Header().Set("Content-Type", cfg.downloadContentType)
			} else {
				w.Header().Set("Content-Type", "application/pdf")
			}
			_, _ = w.Write(cfg.downloadBody)
		default:
			if strings.HasPrefix(r.URL.Path, appleBusinessAgreementsPathPrefix) && strings.HasSuffix(r.URL.Path, "/agreements") {
				if r.Header.Get("X-CSRF-ITC") != "agreements-ui" {
					t.Errorf("business agreements X-CSRF-ITC = %q", r.Header.Get("X-CSRF-ITC"))
				}
				w.Header().Set("Content-Type", "application/json")
				fmt.Fprint(w, cfg.businessJSON)
				return
			}
			http.NotFound(w, r)
		}
	})
	if tlsServer {
		return httptest.NewTLSServer(handler)
	}
	return httptest.NewServer(handler)
}

func TestAppleWebAgreementsStatusAndBusinessAgreements(t *testing.T) {
	pendingHistory := `{"resultCode":0,"agreements":[{"agreementDownloadUrl":"/services-account/agreement/XG8DNV4HYY/content/pdf","dateEffective":1787060333000,"dateAccepted":0,"dateAgreeBy":1790899199000,"status":"active","version":"5031","isAgreementPLA":true,"agreementId":"XG8DNV4HYY","title":"Apple Developer Program License Agreement"}]}`
	acceptedHistory := `{"resultCode":0,"agreements":[{"agreementDownloadUrl":"/services-account/agreement/XG8DNV4HYY/content/pdf","dateEffective":1787060333000,"dateAccepted":1787158607000,"dateAgreeBy":1790899199000,"status":"active","version":"5031","isAgreementPLA":true,"agreementId":"XG8DNV4HYY","title":"Apple Developer Program License Agreement"}]}`
	banner := `[{"id":"contract_message","group":"Alert","subject":"Apple Developer Program License Agreement Updated","message":"The Apple Developer Program License Agreement has been updated and needs to be reviewed."}]`

	t.Run("pending PLA read-only never accepts", func(t *testing.T) {
		cfg := &fakeAppleWebConfig{
			contractMessagesJSON: banner,
			historyJSON:          pendingHistory,
		}
		srv := newFakeAppleWebServer(t, cfg, false)
		defer srv.Close()

		client := &appleWebAgreementsClient{
			appStoreBaseURL:        srv.URL,
			developerPortalBaseURL: srv.URL,
			httpClient:             srv.Client(),
		}
		status, err := client.GetAgreementsStatus(t.Context())
		if err != nil {
			t.Fatal(err)
		}
		if cfg.acceptCalls.Load() != 0 {
			t.Fatalf("read-only status called acceptAgreements %d times", cfg.acceptCalls.Load())
		}
		if !status.Pending {
			t.Fatal("status.Pending = false, want true")
		}
		if status.TeamID != "TEAM123456" {
			t.Fatalf("TeamID = %q, want TEAM123456", status.TeamID)
		}
		if len(status.PendingAgreementIDs) != 1 || status.PendingAgreementIDs[0] != "XG8DNV4HYY" {
			t.Fatalf("PendingAgreementIDs = %v, want [XG8DNV4HYY]", status.PendingAgreementIDs)
		}
		if len(status.Agreements) != 1 || !status.Agreements[0].IsProgramLicenseAgreement || !status.Agreements[0].Pending {
			t.Fatalf("Agreements = %+v", status.Agreements)
		}
		wantEffective := time.UnixMilli(1787060333000).UTC().Format(time.RFC3339)
		if status.Agreements[0].DateEffective != wantEffective || status.Agreements[0].DateAccepted != "" {
			t.Fatalf("dates = effective:%q accepted:%q", status.Agreements[0].DateEffective, status.Agreements[0].DateAccepted)
		}
	})

	t.Run("outstanding notification absent from history", func(t *testing.T) {
		cfg := &fakeAppleWebConfig{
			historyJSON:       acceptedHistory,
			notificationsJSON: `{"resultCode":0,"notifications":{"agreementsOutstanding":[{"agreementId":"NEWPLA5678","title":"Apple Developer Program License Agreement"}]}}`,
		}
		srv := newFakeAppleWebServer(t, cfg, false)
		defer srv.Close()

		client := &appleWebAgreementsClient{
			appStoreBaseURL:        srv.URL,
			developerPortalBaseURL: srv.URL,
			httpClient:             srv.Client(),
		}
		status, err := client.GetAgreementsStatus(t.Context())
		if err != nil {
			t.Fatal(err)
		}
		if !status.Pending || len(status.PendingAgreementIDs) != 1 || status.PendingAgreementIDs[0] != "NEWPLA5678" {
			t.Fatalf("status = %+v, want pending NEWPLA5678", status)
		}
	})

	t.Run("banner without pending history emits warning", func(t *testing.T) {
		cfg := &fakeAppleWebConfig{
			contractMessagesJSON: banner,
			historyJSON:          acceptedHistory,
		}
		srv := newFakeAppleWebServer(t, cfg, false)
		defer srv.Close()

		client := &appleWebAgreementsClient{
			appStoreBaseURL:        srv.URL,
			developerPortalBaseURL: srv.URL,
			httpClient:             srv.Client(),
		}
		status, err := client.GetAgreementsStatus(t.Context())
		if err != nil {
			t.Fatal(err)
		}
		if !status.Pending || len(status.Warnings) == 0 {
			t.Fatalf("status = %+v, want Pending=true and warning", status)
		}
	})

	t.Run("Paid Applications Agreement status via Business endpoint", func(t *testing.T) {
		for _, tc := range []struct {
			name       string
			business   string
			wantActive bool
			wantWarn   bool
		}{
			{
				name:       "active",
				business:   `{"data":{"agreements":[{"contractId":"C1","contractDisplayName":"Paid Apps","configId":"CFG1","isInEffect":true,"status":"ACTIVE"}]}}`,
				wantActive: true,
			},
			{
				name:       "inactive pending tax and banking",
				business:   `{"data":{"agreements":[{"contractId":"C1","contractDisplayName":"Paid Apps","configId":"CFG1","isInEffect":false,"status":"PENDING"}]}}`,
				wantActive: false,
			},
			{
				name:       "update pending",
				business:   `{"data":{"agreements":[{"contractId":"C1","contractDisplayName":"Paid Applications","configId":"CFG1","isInEffect":true,"status":"ACTIVE","availableNewContractConfigId":"CFG2"}]}}`,
				wantActive: false,
				wantWarn:   true,
			},
		} {
			t.Run(tc.name, func(t *testing.T) {
				cfg := &fakeAppleWebConfig{
					historyJSON:  acceptedHistory,
					businessJSON: tc.business,
				}
				srv := newFakeAppleWebServer(t, cfg, false)
				defer srv.Close()

				client := &appleWebAgreementsClient{
					appStoreBaseURL:        srv.URL,
					developerPortalBaseURL: srv.URL,
					httpClient:             srv.Client(),
					publicProviderID:       "PROV-123",
				}
				status, err := client.GetAgreementsStatus(t.Context())
				if err != nil {
					t.Fatal(err)
				}
				if !status.PaidApplicationsChecked {
					t.Fatal("PaidApplicationsChecked = false, want true")
				}
				if status.PaidApplicationsActive != tc.wantActive {
					t.Fatalf("PaidApplicationsActive = %v, want %v", status.PaidApplicationsActive, tc.wantActive)
				}
				if tc.wantWarn && len(status.Warnings) == 0 {
					t.Fatal("expected warning for pending Paid Applications update")
				}
			})
		}
	})
}

func TestPublishAppleWebSessionPreflight(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("the test stubs xcrun with a shell script")
	}
	dir := t.TempDir()
	xcrun := filepath.Join(dir, "xcrun")
	if err := os.WriteFile(xcrun, []byte("#!/bin/sh\nprintf '%s\\n' \"$@\" > \"$NSGO_TEST_ALTOOL_ARGS\"\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))

	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	secret, err := x509.MarshalPKCS8PrivateKey(key)
	if err != nil {
		t.Fatal(err)
	}
	keyFile := filepath.Join(dir, "key.p8")
	if err := os.WriteFile(keyFile, pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: secret}), 0o600); err != nil {
		t.Fatal(err)
	}
	for _, name := range append(appStoreKeyEnv[:], notaryKeyEnv[:]...) {
		t.Setenv(name, "")
	}
	t.Setenv(appStoreKeyEnv[0], keyFile)
	t.Setenv(appStoreKeyEnv[1], "TESTKEY000")
	t.Setenv(appStoreKeyEnv[2], "test-issuer")

	t.Run("pending agreement blocks upload before API or xcrun without accepting", func(t *testing.T) {
		invocation := filepath.Join(t.TempDir(), "altool-args")
		t.Setenv("NSGO_TEST_ALTOOL_ARGS", invocation)

		var apiCalls atomic.Int32
		apiSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			apiCalls.Add(1)
			http.NotFound(w, r)
		}))
		defer apiSrv.Close()

		webCfg := &fakeAppleWebConfig{
			contractMessagesJSON: `[{"id":"m1","group":"Alert","subject":"Apple Developer Program License Agreement Updated","message":"Review the updated agreement."}]`,
			historyJSON:          `{"resultCode":0,"agreements":[{"agreementId":"XG8DNV4HYY","title":"Apple Developer Program License Agreement","status":"active","version":"5031","dateEffective":1787060333000,"dateAccepted":0,"dateAgreeBy":1790899199000,"isAgreementPLA":true}]}`,
		}
		webSrv := newFakeAppleWebServer(t, webCfg, false)
		defer webSrv.Close()

		u, err := newAppleUploader()
		if err != nil {
			t.Fatal(err)
		}
		defer u.close()
		u.store.baseURL, u.store.httpClient = apiSrv.URL, apiSrv.Client()
		u.webAgreements = &appleWebAgreementsClient{
			appStoreBaseURL:        webSrv.URL,
			developerPortalBaseURL: webSrv.URL,
			httpClient:             webSrv.Client(),
		}
		u.webAgreementsStrict = true

		err = u.publish(t.Context(), "Example.ipa", appleUpload{bundle: "dev.nsgo.example", version: "1.2.3", build: "42", platform: "IOS"})
		if err == nil {
			t.Fatal("publish succeeded despite pending agreement")
		}
		for _, want := range []string{"Apple Developer Program License Agreement", "XG8DNV4HYY", "Account Holder"} {
			if !strings.Contains(err.Error(), want) {
				t.Errorf("error %q missing %q", err.Error(), want)
			}
		}
		if webCfg.acceptCalls.Load() != 0 {
			t.Errorf("preflight must not call acceptAgreements (called %d times)", webCfg.acceptCalls.Load())
		}
		if apiCalls.Load() != 0 {
			t.Errorf("expected 0 API calls when web preflight fails, got %d", apiCalls.Load())
		}
		if _, statErr := os.Stat(invocation); !os.IsNotExist(statErr) {
			t.Errorf("xcrun ran after web preflight failure")
		}
	})

	t.Run("inactive Paid Applications Agreement warns on paidApp without blocking", func(t *testing.T) {
		invocation := filepath.Join(t.TempDir(), "altool-args")
		t.Setenv("NSGO_TEST_ALTOOL_ARGS", invocation)

		apiSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			switch r.URL.Path {
			case "/v1/apps":
				fmt.Fprint(w, `{"data":[{"id":"1234","attributes":{"bundleId":"dev.nsgo.example"}}]}`)
			case "/v1/builds":
				fmt.Fprint(w, `{"data":[]}`)
			default:
				http.NotFound(w, r)
			}
		}))
		defer apiSrv.Close()

		webCfg := &fakeAppleWebConfig{
			historyJSON:  `{"resultCode":0,"agreements":[{"agreementId":"XG8DNV4HYY","title":"Apple Developer Program License Agreement","status":"active","version":"5031","dateEffective":1787060333000,"dateAccepted":1787158607000,"isAgreementPLA":true}]}`,
			businessJSON: `{"data":{"agreements":[{"contractId":"C1","contractDisplayName":"Paid Apps","configId":"CFG1","isInEffect":false,"status":"PENDING"}]}}`,
		}
		webSrv := newFakeAppleWebServer(t, webCfg, false)
		defer webSrv.Close()

		u, err := newAppleUploader()
		if err != nil {
			t.Fatal(err)
		}
		defer u.close()
		u.store.baseURL, u.store.httpClient = apiSrv.URL, apiSrv.Client()
		u.webAgreements = &appleWebAgreementsClient{
			appStoreBaseURL:        webSrv.URL,
			developerPortalBaseURL: webSrv.URL,
			httpClient:             webSrv.Client(),
			publicProviderID:       "PROV-123",
		}
		u.webAgreementsStrict = true
		u.paidApp = true

		err = u.publish(t.Context(), "Example.ipa", appleUpload{bundle: "dev.nsgo.example", version: "1.2.3", build: "42", platform: "IOS"})
		if err != nil {
			t.Fatalf("publish failed: %v", err)
		}
		if _, statErr := os.Stat(invocation); statErr != nil {
			t.Fatalf("expected xcrun to run, stat = %v", statErr)
		}
	})
}

func TestPublishAgreementsStatusCommand(t *testing.T) {
	appDir := t.TempDir()
	writeFiles(t, appDir, map[string]string{
		"nsgo.yaml": "name: PaidApp\nid: dev.example.paid\nversion: 1.0.0\napple:\n  purchases: true\n",
	})

	webCfg := &fakeAppleWebConfig{
		contractMessagesJSON: `[{"id":"m1","group":"Alert","subject":"Program License Agreement Updated","message":"Review now."}]`,
		historyJSON:          `{"resultCode":0,"agreements":[{"agreementId":"XG8DNV4HYY","title":"Apple Developer Program License Agreement","status":"active","version":"5031","dateEffective":1787060333000,"dateAccepted":0,"dateAgreeBy":1790899199000,"isAgreementPLA":true}]}`,
		businessJSON:         `{"data":{"agreements":[{"contractId":"C1","contractDisplayName":"Paid Apps","configId":"CFG1","isInEffect":false,"status":"PENDING"}]}}`,
	}
	srv := newFakeAppleWebServer(t, webCfg, false)
	defer srv.Close()

	client := &appleWebAgreementsClient{
		appStoreBaseURL:        srv.URL,
		developerPortalBaseURL: srv.URL,
		httpClient:             srv.Client(),
		publicProviderID:       "PROV-123",
	}

	var buf bytes.Buffer
	if err := publishAgreementsStatus(t.Context(), []string{appDir}, &buf, client); err != nil {
		t.Fatal(err)
	}
	if webCfg.acceptCalls.Load() != 0 {
		t.Fatalf("status command called acceptAgreements %d times", webCfg.acceptCalls.Load())
	}
	out := buf.String()
	for _, want := range []string{
		"TEAM123456",
		"pending",
		"PENDING",
		"XG8DNV4HYY",
		"Apple Developer Program License Agreement",
		"Paid Applications Agreement: not active",
		"in-app purchases",
		"Account Holder",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("status output missing %q:\n%s", want, out)
		}
	}
}

func TestPublishAgreementsDownload(t *testing.T) {
	history := `{"resultCode":0,"agreements":[{"agreementDownloadUrl":"/services-account/agreement/XG8DNV4HYY/content/pdf","dateEffective":1787060333000,"dateAccepted":0,"status":"active","version":"5031","isAgreementPLA":true,"agreementId":"XG8DNV4HYY","title":"Apple Developer Program License Agreement"}]}`

	t.Run("downloads PDF atomically over HTTPS and enforces overwrite", func(t *testing.T) {
		cfg := &fakeAppleWebConfig{
			historyJSON:  history,
			downloadBody: []byte("%PDF-1.7 test agreement content"),
		}
		srv := newFakeAppleWebServer(t, cfg, true)
		defer srv.Close()

		client := &appleWebAgreementsClient{
			appStoreBaseURL:        srv.URL,
			developerPortalBaseURL: srv.URL,
			httpClient:             srv.Client(),
		}

		outFile := filepath.Join(t.TempDir(), "pla.pdf")
		var buf bytes.Buffer
		if err := publishAgreementsDownload(t.Context(), []string{"-id", "XG8DNV4HYY", "-out", outFile}, &buf, client); err != nil {
			t.Fatal(err)
		}
		got, err := os.ReadFile(outFile)
		if err != nil {
			t.Fatal(err)
		}
		if string(got) != "%PDF-1.7 test agreement content" {
			t.Fatalf("saved content = %q", got)
		}
		if runtime.GOOS != "windows" {
			info, err := os.Stat(outFile)
			if err != nil {
				t.Fatal(err)
			}
			if perm := info.Mode().Perm(); perm != 0o600 {
				t.Errorf("file mode = %04o, want 0600", perm)
			}
		}
		if strings.Contains(buf.String(), "/services-account/agreement/") {
			t.Errorf("download output leaked download URL: %s", buf.String())
		}

		// Second call without -overwrite must fail.
		if err := publishAgreementsDownload(t.Context(), []string{"-id", "XG8DNV4HYY", "-out", outFile}, &buf, client); err == nil || !strings.Contains(err.Error(), "-overwrite") {
			t.Fatalf("second download without -overwrite = %v, want -overwrite hint", err)
		}
		// With -overwrite succeeds.
		if err := publishAgreementsDownload(t.Context(), []string{"-id", "XG8DNV4HYY", "-out", outFile, "-overwrite"}, &buf, client); err != nil {
			t.Fatalf("download with -overwrite failed: %v", err)
		}
	})

	t.Run("rejects plain HTTP download URL and cross-origin redirect without leaking token", func(t *testing.T) {
		plainHistory := `{"resultCode":0,"agreements":[{"agreementDownloadUrl":"http://developer.apple.com/services-account/agreement/XG8DNV4HYY/content/pdf?sig=SECRET123","dateEffective":1787060333000,"dateAccepted":0,"status":"active","version":"5031","isAgreementPLA":true,"agreementId":"XG8DNV4HYY","title":"PLA"}]}`
		cfg := &fakeAppleWebConfig{historyJSON: plainHistory}
		srv := newFakeAppleWebServer(t, cfg, true)
		defer srv.Close()

		client := &appleWebAgreementsClient{
			appStoreBaseURL:        srv.URL,
			developerPortalBaseURL: srv.URL,
			httpClient:             srv.Client(),
		}
		_, err := client.DownloadAgreement(t.Context(), "XG8DNV4HYY")
		if err == nil || !strings.Contains(err.Error(), "https") {
			t.Fatalf("plain HTTP download err = %v, want https error", err)
		}
		if strings.Contains(err.Error(), "SECRET123") {
			t.Errorf("error leaked signed URL token: %v", err)
		}

		// Cross-origin redirect rejected.
		redirCfg := &fakeAppleWebConfig{
			historyJSON:        history,
			downloadRedirectTo: "https://evil.example/agreement.pdf?sig=SECRET456",
		}
		redirSrv := newFakeAppleWebServer(t, redirCfg, true)
		defer redirSrv.Close()

		redirClient := &appleWebAgreementsClient{
			appStoreBaseURL:        redirSrv.URL,
			developerPortalBaseURL: redirSrv.URL,
			httpClient:             redirSrv.Client(),
		}
		_, err = redirClient.DownloadAgreement(t.Context(), "XG8DNV4HYY")
		if err == nil || !strings.Contains(err.Error(), "Developer Portal origin") {
			t.Fatalf("cross-origin redirect err = %v, want origin error", err)
		}
		if strings.Contains(err.Error(), "SECRET456") {
			t.Errorf("redirect error leaked signed URL token: %v", err)
		}

		// HTML login page rejected.
		htmlCfg := &fakeAppleWebConfig{
			historyJSON:         history,
			downloadContentType: "text/html; charset=utf-8",
			downloadBody:        []byte("<html>sign in</html>"),
		}
		htmlSrv := newFakeAppleWebServer(t, htmlCfg, true)
		defer htmlSrv.Close()
		htmlClient := &appleWebAgreementsClient{
			appStoreBaseURL:        htmlSrv.URL,
			developerPortalBaseURL: htmlSrv.URL,
			httpClient:             htmlSrv.Client(),
		}
		_, err = htmlClient.DownloadAgreement(t.Context(), "XG8DNV4HYY")
		if err == nil || !strings.Contains(err.Error(), "HTML page") {
			t.Fatalf("HTML download err = %v, want HTML error", err)
		}
	})
}

func TestPublishAgreementsAccept(t *testing.T) {
	pendingHistory := `{"resultCode":0,"agreements":[{"agreementId":"XG8DNV4HYY","title":"Apple Developer Program License Agreement","status":"active","version":"5031","dateEffective":1787060333000,"dateAccepted":0,"isAgreementPLA":true}]}`

	t.Run("refuses without -confirm and sends zero HTTP requests", func(t *testing.T) {
		cfg := &fakeAppleWebConfig{historyJSON: pendingHistory, acceptMakesAccepted: true}
		srv := newFakeAppleWebServer(t, cfg, false)
		defer srv.Close()

		client := &appleWebAgreementsClient{
			appStoreBaseURL:        srv.URL,
			developerPortalBaseURL: srv.URL,
			httpClient:             srv.Client(),
		}
		var buf bytes.Buffer
		err := publishAgreementsAccept(t.Context(), []string{"-id", "XG8DNV4HYY"}, &buf, client)
		if err == nil || !strings.Contains(err.Error(), "-confirm") {
			t.Fatalf("accept without -confirm = %v, want -confirm error", err)
		}
		if cfg.acceptCalls.Load() != 0 {
			t.Fatalf("expected 0 accept calls without -confirm, got %d", cfg.acceptCalls.Load())
		}
	})

	t.Run("accepts with -confirm and verifies history", func(t *testing.T) {
		cfg := &fakeAppleWebConfig{historyJSON: pendingHistory, acceptMakesAccepted: true}
		srv := newFakeAppleWebServer(t, cfg, false)
		defer srv.Close()

		client := &appleWebAgreementsClient{
			appStoreBaseURL:        srv.URL,
			developerPortalBaseURL: srv.URL,
			httpClient:             srv.Client(),
		}
		var buf bytes.Buffer
		if err := publishAgreementsAccept(t.Context(), []string{"-id", "XG8DNV4HYY", "-confirm"}, &buf, client); err != nil {
			t.Fatal(err)
		}
		if cfg.acceptCalls.Load() != 1 {
			t.Fatalf("accept calls = %d, want 1", cfg.acceptCalls.Load())
		}
		if !strings.Contains(buf.String(), "accepted and verified") || !strings.Contains(buf.String(), "XG8DNV4HYY") {
			t.Errorf("unexpected accept output: %s", buf.String())
		}
	})

	t.Run("fails verification when agreement remains pending", func(t *testing.T) {
		cfg := &fakeAppleWebConfig{historyJSON: pendingHistory, acceptMakesAccepted: false}
		srv := newFakeAppleWebServer(t, cfg, false)
		defer srv.Close()

		client := &appleWebAgreementsClient{
			appStoreBaseURL:        srv.URL,
			developerPortalBaseURL: srv.URL,
			httpClient:             srv.Client(),
		}
		var buf bytes.Buffer
		err := publishAgreementsAccept(t.Context(), []string{"-id", "XG8DNV4HYY", "-confirm"}, &buf, client)
		if err == nil || !strings.Contains(err.Error(), "still pending") {
			t.Fatalf("unverified accept = %v, want still pending error", err)
		}
	})

	t.Run("reports Developer Portal non-Account-Holder resultCode", func(t *testing.T) {
		cfg := &fakeAppleWebConfig{
			historyJSON:      pendingHistory,
			acceptResultCode: 1200,
			acceptUserString: "Only the Account Holder can accept agreements.",
		}
		srv := newFakeAppleWebServer(t, cfg, false)
		defer srv.Close()

		client := &appleWebAgreementsClient{
			appStoreBaseURL:        srv.URL,
			developerPortalBaseURL: srv.URL,
			httpClient:             srv.Client(),
		}
		var buf bytes.Buffer
		err := publishAgreementsAccept(t.Context(), []string{"-id", "XG8DNV4HYY", "-confirm"}, &buf, client)
		portalErr, ok := errors.AsType[*developerPortalAgreementsResultError](err)
		if !ok || portalErr.ResultCode != 1200 {
			t.Fatalf("accept err = %v, want resultCode 1200", err)
		}
	})
}

func TestPublishListingsWebSessionPreflight(t *testing.T) {
	appDir := writeValidTwoLanguageListings(t, t.TempDir())
	var apiCalls atomic.Int32
	apiSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		apiCalls.Add(1)
		http.NotFound(w, r)
	}))
	defer apiSrv.Close()

	webCfg := &fakeAppleWebConfig{
		contractMessagesJSON: `[{"id":"m1","group":"Alert","subject":"Apple Developer Program License Agreement Updated","message":"Accept the latest agreement."}]`,
		historyJSON:          `{"resultCode":0,"agreements":[{"agreementId":"XG8DNV4HYY","title":"Apple Developer Program License Agreement","status":"active","version":"5031","dateEffective":1787060333000,"dateAccepted":0,"isAgreementPLA":true}]}`,
	}
	webSrv := newFakeAppleWebServer(t, webCfg, false)
	defer webSrv.Close()

	err := publishStoreListings(t.Context(), storePublishOptions{
		stores: []string{storeTargetAppStore},
		appStoreClient: &appStoreClient{
			baseURL:    apiSrv.URL,
			httpClient: apiSrv.Client(),
		},
		webAgreements: &appleWebAgreementsClient{
			appStoreBaseURL:        webSrv.URL,
			developerPortalBaseURL: webSrv.URL,
			httpClient:             webSrv.Client(),
		},
		webAgreementsStrict: true,
	}, appDir)
	if err == nil {
		t.Fatal("publishStoreListings succeeded despite pending agreement")
	}
	if !strings.Contains(err.Error(), "XG8DNV4HYY") || !strings.Contains(err.Error(), "Account Holder") {
		t.Errorf("unexpected error: %v", err)
	}
	if apiCalls.Load() != 0 {
		t.Errorf("expected 0 API calls when web preflight blocks upload, got %d", apiCalls.Load())
	}
	if webCfg.acceptCalls.Load() != 0 {
		t.Errorf("preflight must not call acceptAgreements, got %d", webCfg.acceptCalls.Load())
	}
}

func TestResolveDeveloperPortalTeam(t *testing.T) {
	teams := []developerPortalTeam{
		{TeamID: "AAA111", Name: "Alpha Inc"},
		{TeamID: "BBB222", Name: "Beta LLC"},
	}
	got, err := resolveDeveloperPortalTeam(teams, "BBB222", "", "", "")
	if err != nil || got.TeamID != "BBB222" {
		t.Fatalf("selector by ID = (%+v, %v)", got, err)
	}
	got, err = resolveDeveloperPortalTeam(teams, "alpha inc", "", "", "")
	if err != nil || got.TeamID != "AAA111" {
		t.Fatalf("selector by name = (%+v, %v)", got, err)
	}
	if _, err := resolveDeveloperPortalTeam(teams, "", "", "", ""); err == nil || !strings.Contains(err.Error(), "-team") {
		t.Fatalf("ambiguous teams err = %v, want -team hint", err)
	}
	if _, err := resolveDeveloperPortalTeam(teams, "NOPE", "", "", ""); err == nil || !strings.Contains(err.Error(), "unknown Developer Portal team") {
		t.Fatalf("unknown team err = %v", err)
	}
}

func TestPublishAgreementsUnknownSubcommand(t *testing.T) {
	err := publishAgreements(t.Context(), []string{"nonexistent-subcommand"})
	if err == nil || !strings.Contains(err.Error(), "unknown subcommand") {
		t.Fatalf("publishAgreements unknown subcommand = %v, want unknown subcommand error", err)
	}
}
