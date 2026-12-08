package main

import (
	"bytes"
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/x509"
	"encoding/json"
	"encoding/pem"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/nsgo-dev/nsgo/cmd/nsgo/apk"
	androidruntime "github.com/nsgo-dev/nsgo/internal/platform/android/runtime"
	"golang.org/x/oauth2"
)

func TestPublishExitCodesClassification(t *testing.T) {
	cases := []struct {
		name       string
		err        error
		wantExit   int
		wantCode   string
		wantStore  string
		wantStatus int
		wantReason string
	}{
		{
			name:     "nil error is exit 0",
			err:      nil,
			wantExit: publishExitOK,
		},
		{
			name:     "unclassified error is exit 1",
			err:      errors.New("unexpected disk failure"),
			wantExit: publishExitGeneral,
			wantCode: publishErrCodeGeneral,
		},
		{
			name:     "usage error is exit 2",
			err:      usageError(errors.New("missing -track")),
			wantExit: publishExitUsage,
			wantCode: publishErrCodeUsage,
		},
		{
			name:      "auth error is exit 3",
			err:       authError(storeTargetPlay, errors.New("missing credentials")),
			wantExit:  publishExitAuth,
			wantCode:  publishErrCodeAuth,
			wantStore: storeTargetPlay,
		},
		{
			name:       "Google Play 401 is exit 3",
			err:        parseGooglePlayError(http.MethodPost, testPlayEdits, http.StatusUnauthorized, []byte(`{"error":{"status":"UNAUTHENTICATED","message":"invalid token"}}`)),
			wantExit:   publishExitAuth,
			wantCode:   publishErrCodeAuth,
			wantStore:  storeTargetPlay,
			wantStatus: http.StatusUnauthorized,
			wantReason: "UNAUTHENTICATED",
		},
		{
			name:       "Google Play 403 PERMISSION_DENIED is exit 3",
			err:        parseGooglePlayError(http.MethodGet, testPlayTrack, http.StatusForbidden, []byte(`{"error":{"status":"PERMISSION_DENIED","message":"no access"}}`)),
			wantExit:   publishExitAuth,
			wantCode:   publishErrCodeAuth,
			wantStore:  storeTargetPlay,
			wantStatus: http.StatusForbidden,
			wantReason: "PERMISSION_DENIED",
		},
		{
			name:       "Google Play 403 domain error is exit 4",
			err:        parseGooglePlayError(http.MethodPost, testPlayUpload, http.StatusForbidden, []byte(`{"error":{"errors":[{"reason":"versionCodeAlreadyUsed"}],"message":"version exists"}}`)),
			wantExit:   publishExitAPI,
			wantCode:   publishErrCodeAPI,
			wantStore:  storeTargetPlay,
			wantStatus: http.StatusForbidden,
			wantReason: "versionCodeAlreadyUsed",
		},
		{
			name:       "Google Play 503 with status is exit 4",
			err:        fmt.Errorf("commit Google Play edit: %w", parseGooglePlayError(http.MethodPost, testPlayEdit+":commit", http.StatusServiceUnavailable, []byte(`{"error":{"status":"UNAVAILABLE","message":"backend down"}}`))),
			wantExit:   publishExitAPI,
			wantCode:   publishErrCodeAPI,
			wantStore:  storeTargetPlay,
			wantStatus: http.StatusServiceUnavailable,
			wantReason: "UNAVAILABLE",
		},
		{
			name:       "Google Play 502 plain text falls back to HTTP status text",
			err:        parseGooglePlayError(http.MethodPost, testPlayEdits, http.StatusBadGateway, []byte("Bad Gateway")),
			wantExit:   publishExitAPI,
			wantCode:   publishErrCodeAPI,
			wantStore:  storeTargetPlay,
			wantStatus: http.StatusBadGateway,
			wantReason: "Bad Gateway",
		},
		{
			name:       "App Store Connect 401 is exit 3",
			err:        parseAppStoreError(http.MethodGet, "/v1/apps", http.StatusUnauthorized, []byte(`{"errors":[{"status":"401","code":"NOT_AUTHORIZED","title":"Auth failed"}]}`)),
			wantExit:   publishExitAuth,
			wantCode:   publishErrCodeAuth,
			wantStore:  storeTargetAppStore,
			wantStatus: http.StatusUnauthorized,
			wantReason: "NOT_AUTHORIZED",
		},
		{
			name:       "App Store Connect 403 is exit 3",
			err:        parseAppStoreError(http.MethodGet, "/v1/apps", http.StatusForbidden, []byte(`{"errors":[{"status":"403","code":"FORBIDDEN_ERROR","title":"Forbidden"}]}`)),
			wantExit:   publishExitAuth,
			wantCode:   publishErrCodeAuth,
			wantStore:  storeTargetAppStore,
			wantStatus: http.StatusForbidden,
			wantReason: "FORBIDDEN_ERROR",
		},
		{
			name:       "App Store Connect 500 is exit 4",
			err:        parseAppStoreError(http.MethodPost, "/v1/appStoreVersions", http.StatusInternalServerError, []byte(`{"errors":[{"status":"500","code":"UNEXPECTED_ERROR","title":"Server error"}]}`)),
			wantExit:   publishExitAPI,
			wantCode:   publishErrCodeAPI,
			wantStore:  storeTargetAppStore,
			wantStatus: http.StatusInternalServerError,
			wantReason: "UNEXPECTED_ERROR",
		},
		{
			name:       "OAuth2 token endpoint 400 invalid_grant is exit 3",
			err:        &oauthTokenError{StatusCode: http.StatusBadRequest, Code: "invalid_grant", Body: `{"error":"invalid_grant"}`},
			wantExit:   publishExitAuth,
			wantCode:   publishErrCodeAuth,
			wantStore:  storeTargetPlay,
			wantStatus: http.StatusBadRequest,
			wantReason: "invalid_grant",
		},
		{
			name:       "OAuth2 token endpoint 503 is exit 4",
			err:        &oauthTokenError{StatusCode: http.StatusServiceUnavailable, Body: "unavailable"},
			wantExit:   publishExitAPI,
			wantCode:   publishErrCodeAPI,
			wantStore:  storeTargetPlay,
			wantStatus: http.StatusServiceUnavailable,
			wantReason: "Service Unavailable",
		},
		{
			name:       "oauth2.RetrieveError 401 is exit 3",
			err:        &oauth2.RetrieveError{Response: &http.Response{StatusCode: http.StatusUnauthorized}, ErrorCode: "unauthorized_client"},
			wantExit:   publishExitAuth,
			wantCode:   publishErrCodeAuth,
			wantStore:  storeTargetPlay,
			wantStatus: http.StatusUnauthorized,
			wantReason: "unauthorized_client",
		},
		{
			name:       "oauth2.RetrieveError 502 is exit 4",
			err:        &oauth2.RetrieveError{Response: &http.Response{StatusCode: http.StatusBadGateway}},
			wantExit:   publishExitAPI,
			wantCode:   publishErrCodeAPI,
			wantStore:  storeTargetPlay,
			wantStatus: http.StatusBadGateway,
			wantReason: "Bad Gateway",
		},
		{
			name:     "url.Error dial failure is exit 5",
			err:      &url.Error{Op: "Post", URL: "https://example.invalid", Err: &net.DNSError{Err: "no such host", Name: "example.invalid"}},
			wantExit: publishExitNetwork,
			wantCode: publishErrCodeNetwork,
		},
		{
			name:     "deadline exceeded is exit 5",
			err:      fmt.Errorf("request failed: %w", context.DeadlineExceeded),
			wantExit: publishExitNetwork,
			wantCode: publishErrCodeNetwork,
		},
		{
			name:      "wrapped networkError preserves store and exit 5",
			err:       networkError(storeTargetAppStore, io.ErrUnexpectedEOF),
			wantExit:  publishExitNetwork,
			wantCode:  publishErrCodeNetwork,
			wantStore: storeTargetAppStore,
		},
		{
			name:     "validation error is exit 6",
			err:      validationError(errors.New("title too long"), "en-US/listing.yaml: title is 35 characters (max 30)"),
			wantExit: publishExitValidation,
			wantCode: publishErrCodeValidation,
		},
		{
			name:       "threshold breach error is exit 7",
			err:        thresholdError("crash_rate", errors.New("crash rate 0.035 exceeds threshold 0.02")),
			wantExit:   publishExitThreshold,
			wantCode:   publishErrCodeThreshold,
			wantReason: "crash_rate",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			code, out := classifyPublishError(tc.err)
			if code != tc.wantExit {
				t.Fatalf("exit code = %d, want %d (out=%+v)", code, tc.wantExit, out)
			}
			if tc.err == nil {
				if out != nil {
					t.Fatalf("nil error produced non-nil output %+v", out)
				}
				return
			}
			if out == nil {
				t.Fatal("expected non-nil error output")
			}
			if out.ExitCode != tc.wantExit {
				t.Errorf("out.ExitCode = %d, want %d", out.ExitCode, tc.wantExit)
			}
			if out.Code != tc.wantCode {
				t.Errorf("out.Code = %q, want %q", out.Code, tc.wantCode)
			}
			if out.Store != tc.wantStore {
				t.Errorf("out.Store = %q, want %q", out.Store, tc.wantStore)
			}
			if out.HTTPStatus != tc.wantStatus {
				t.Errorf("out.HTTPStatus = %d, want %d", out.HTTPStatus, tc.wantStatus)
			}
			if out.Reason != tc.wantReason {
				t.Errorf("out.Reason = %q, want %q", out.Reason, tc.wantReason)
			}
		})
	}
}

func makeTestPlayBundle(t *testing.T, pkg string, versionCode int) (string, []byte) {
	t.Helper()
	key, err := apk.NewKey()
	if err != nil {
		t.Fatal(err)
	}
	var buf bytes.Buffer
	m := apk.Manifest{Package: pkg, Label: "Example App", VersionName: "1.2.3", VersionCode: versionCode}
	if err := apk.WriteBundle(&buf, androidruntime.Manifest, m, nil, key); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "example.aab")
	if err := os.WriteFile(path, buf.Bytes(), 0o600); err != nil {
		t.Fatal(err)
	}
	return path, buf.Bytes()
}

func TestPublishPlayJSONOutput(t *testing.T) {
	bundlePath, bundleBytes := makeTestPlayBundle(t, testPlayApp, 19)

	t.Run("internal bundle upload returns package version code track and committed edit", func(t *testing.T) {
		c := mockPlay(t, []playExchange{
			{http.MethodPost, testPlayEdits, `{}`, `{"id":"edit-101"}`, 0},
			{http.MethodGet, testPlayEdits + "/edit-101/tracks/internal", "", `{"track":"internal","releases":[{"versionCodes":["18"]}]}`, 0},
			{http.MethodPost, "/upload" + testPlayEdits + "/edit-101/bundles?uploadType=media", string(bundleBytes), `{"versionCode":19}`, 0},
			{http.MethodPut, testPlayEdits + "/edit-101/tracks/internal", `{"track":"internal","releases":[{"versionCodes":["19"],"status":"completed"}]}`, `{"track":"internal"}`, 0},
			{http.MethodPost, testPlayEdits + "/edit-101:commit", "", `{"id":"edit-101"}`, 0},
		})
		out, err := publishPlayResult(t.Context(), playPublishOptions{track: "internal", client: c}, bundlePath)
		var stdout bytes.Buffer
		code, err := finishStorePublish(&stdout, true, "publish android", out, err)
		if code != publishExitOK || err != nil {
			t.Fatalf("code=%d err=%v stdout=%s", code, err, stdout.String())
		}
		var got publishOutput
		if err := json.Unmarshal(stdout.Bytes(), &got); err != nil {
			t.Fatalf("invalid JSON %s: %v", stdout.String(), err)
		}
		if got.SchemaVersion != publishJSONSchemaVersion || !got.OK || got.Command != "publish android" || got.Action != "upload" {
			t.Fatalf("unexpected envelope: %+v", got)
		}
		if got.GooglePlay == nil {
			t.Fatalf("missing google_play payload: %s", stdout.String())
		}
		gp := got.GooglePlay
		if gp.Package != testPlayApp || gp.VersionCode != 19 || gp.Track != "internal" || gp.EditID != "edit-101" || !gp.Committed || gp.Status != "completed" {
			t.Fatalf("unexpected google_play payload: %+v", gp)
		}
		if got.Warnings == nil || len(got.Warnings) != 0 {
			t.Fatalf("expected empty non-nil warnings slice, got %#v", got.Warnings)
		}
	})

	t.Run("rollout increase returns updated fraction and committed edit", func(t *testing.T) {
		dir := t.TempDir()
		writeFiles(t, dir, map[string]string{
			"nsgo.yaml": "name: Example App\nid: " + testPlayApp + "\nversion: 1.2.3\n",
		})
		const before = `{"track":"production","releases":[{"versionCodes":["18"],"status":"completed"},{"versionCodes":["19"],"status":"inProgress","name":"1.2.3","userFraction":0.1}]}`
		const after = `{"track":"production","releases":[{"versionCodes":["18"],"status":"completed"},{"versionCodes":["19"],"status":"inProgress","name":"1.2.3","userFraction":0.25}]}`
		c := mockPlay(t, []playExchange{
			{http.MethodPost, testPlayEdits, `{}`, `{"id":"edit-202"}`, 0},
			{http.MethodGet, testPlayEdits + "/edit-202/tracks/production", "", before, 0},
			{http.MethodPut, testPlayEdits + "/edit-202/tracks/production", after, `{}`, 0},
			{http.MethodPost, testPlayEdits + "/edit-202:commit", "", `{"id":"edit-202"}`, 0},
		})
		frac := 0.25
		out, err := publishPlayResult(t.Context(), playPublishOptions{track: "production", action: "increase", fraction: &frac, client: c}, dir)
		var stdout bytes.Buffer
		code, err := finishStorePublish(&stdout, true, "publish android", out, err)
		if code != publishExitOK || err != nil {
			t.Fatalf("code=%d err=%v", code, err)
		}
		var got publishOutput
		if err := json.Unmarshal(stdout.Bytes(), &got); err != nil {
			t.Fatal(err)
		}
		if got.Action != "rollout_increase" || got.GooglePlay == nil || got.GooglePlay.EditID != "edit-202" || !got.GooglePlay.Committed ||
			got.GooglePlay.RolloutFraction == nil || *got.GooglePlay.RolloutFraction != 0.25 || len(got.GooglePlay.VersionCodes) != 1 || got.GooglePlay.VersionCodes[0] != "19" {
			t.Fatalf("unexpected rollout JSON: %s", stdout.String())
		}
	})

	t.Run("Google Play 5xx exits 4 with API error in JSON", func(t *testing.T) {
		c := mockPlay(t, []playExchange{
			{http.MethodPost, testPlayEdits, `{}`, `{"error":{"status":"UNAVAILABLE","message":"backend temporarily unavailable"}}`, http.StatusServiceUnavailable},
		})
		out, err := publishPlayResult(t.Context(), playPublishOptions{track: "internal", client: c}, bundlePath)
		var stdout bytes.Buffer
		code, _ := finishStorePublish(&stdout, true, "publish android", out, err)
		if code != publishExitAPI {
			t.Fatalf("exit code = %d, want %d", code, publishExitAPI)
		}
		var got publishOutput
		if err := json.Unmarshal(stdout.Bytes(), &got); err != nil {
			t.Fatalf("invalid JSON %s: %v", stdout.String(), err)
		}
		if got.OK || got.Error == nil || got.Error.ExitCode != publishExitAPI || got.Error.Code != publishErrCodeAPI ||
			got.Error.Store != storeTargetPlay || got.Error.HTTPStatus != http.StatusServiceUnavailable || got.Error.Reason != "UNAVAILABLE" {
			t.Fatalf("unexpected API error JSON: %s", stdout.String())
		}
	})

	t.Run("unreachable Play endpoint exits 5 with network error in JSON", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))
		closedURL := srv.URL
		client := srv.Client()
		srv.Close()

		c := &googlePlayClient{
			baseURL:    closedURL,
			httpClient: client,
			tokenFunc:  func(context.Context) (string, error) { return "tok", nil },
		}
		out, err := publishPlayResult(t.Context(), playPublishOptions{track: "internal", client: c}, bundlePath)
		var stdout bytes.Buffer
		code, _ := finishStorePublish(&stdout, true, "publish android", out, err)
		if code != publishExitNetwork {
			t.Fatalf("exit code = %d, want %d (err=%v)", code, publishExitNetwork, err)
		}
		var got publishOutput
		if err := json.Unmarshal(stdout.Bytes(), &got); err != nil {
			t.Fatal(err)
		}
		if got.OK || got.Error == nil || got.Error.Code != publishErrCodeNetwork || got.Error.Store != storeTargetPlay {
			t.Fatalf("unexpected network error JSON: %s", stdout.String())
		}
	})
}

func TestPublishAppleJSONOutput(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("stubs xcrun with a shell script")
	}
	dir := t.TempDir()
	xcrun := filepath.Join(dir, "xcrun")
	if err := os.WriteFile(xcrun, []byte("#!/bin/sh\nexit 0\n"), 0o755); err != nil {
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
	pemText := string(pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: secret}))
	t.Setenv(appStoreKeyEnv[0], pemText)
	t.Setenv(appStoreKeyEnv[1], "TESTKEY000")
	t.Setenv(appStoreKeyEnv[2], "test-issuer")

	t.Run("iOS upload returns build ID and processing state in JSON", func(t *testing.T) {
		var buildCalls atomic.Int32
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			switch r.URL.Path {
			case "/v1/apps":
				fmt.Fprint(w, `{"data":[{"id":"1234","attributes":{"bundleId":"dev.nsgo.example"}}]}`)
			case "/v1/builds":
				if buildCalls.Add(1) == 1 {
					// Preflight: build does not exist yet.
					fmt.Fprint(w, `{"data":[]}`)
				} else {
					// Post-upload lookup: return build ID and processing state.
					fmt.Fprint(w, `{"data":[{"id":"build-asc-987","attributes":{"version":"42","processingState":"VALID"}}]}`)
				}
			default:
				http.NotFound(w, r)
			}
		}))
		defer srv.Close()

		u, err := newAppleUploader()
		if err != nil {
			t.Fatal(err)
		}
		defer u.close()
		u.store.baseURL, u.store.httpClient = srv.URL, srv.Client()

		res, warnings, err := u.publishResult(t.Context(), "Example.ipa", appleUpload{
			bundle:   "dev.nsgo.example",
			version:  "1.2.3",
			build:    "42",
			platform: "IOS",
		})
		var stdout bytes.Buffer
		out := &publishOutput{
			SchemaVersion: publishJSONSchemaVersion,
			OK:            true,
			Command:       "publish ios",
			Action:        "upload",
			AppStore:      &res,
			Warnings:      warnings,
		}
		code, err := finishStorePublish(&stdout, true, "publish ios", out, err)
		if code != publishExitOK || err != nil {
			t.Fatalf("code=%d err=%v", code, err)
		}
		var got publishOutput
		if err := json.Unmarshal(stdout.Bytes(), &got); err != nil {
			t.Fatalf("invalid JSON %s: %v", stdout.String(), err)
		}
		if !got.OK || got.SchemaVersion != 1 || got.Command != "publish ios" || got.Action != "upload" || got.AppStore == nil {
			t.Fatalf("unexpected envelope: %s", stdout.String())
		}
		as := got.AppStore
		if as.AppID != "1234" || as.BundleID != "dev.nsgo.example" || as.Platform != "IOS" || as.Version != "1.2.3" ||
			as.BuildNumber != "42" || as.BuildID != "build-asc-987" || as.ProcessingState != "VALID" {
			t.Fatalf("unexpected app_store result: %+v", as)
		}
	})

	t.Run("App Store Connect 503 exits 4 with API error in JSON", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusServiceUnavailable)
			fmt.Fprint(w, `{"errors":[{"status":"503","code":"SERVICE_UNAVAILABLE","title":"Service Unavailable","detail":"try again later"}]}`)
		}))
		defer srv.Close()

		u, err := newAppleUploader()
		if err != nil {
			t.Fatal(err)
		}
		defer u.close()
		u.store.baseURL, u.store.httpClient = srv.URL, srv.Client()

		_, _, err = u.publishResult(t.Context(), "Example.ipa", appleUpload{
			bundle:   "dev.nsgo.example",
			version:  "1.2.3",
			build:    "42",
			platform: "IOS",
		})
		var stdout bytes.Buffer
		code, _ := finishStorePublish(&stdout, true, "publish ios", nil, err)
		if code != publishExitAPI {
			t.Fatalf("exit code = %d, want %d (err=%v)", code, publishExitAPI, err)
		}
		var got publishOutput
		if err := json.Unmarshal(stdout.Bytes(), &got); err != nil {
			t.Fatal(err)
		}
		if got.OK || got.Error == nil || got.Error.Store != storeTargetAppStore ||
			got.Error.HTTPStatus != http.StatusServiceUnavailable || got.Error.Reason != "SERVICE_UNAVAILABLE" {
			t.Fatalf("unexpected error JSON: %s", stdout.String())
		}
	})

	t.Run("App Store Connect 401 exits 3", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusUnauthorized)
			fmt.Fprint(w, `{"errors":[{"status":"401","code":"NOT_AUTHORIZED","title":"Authentication credentials are missing or invalid."}]}`)
		}))
		defer srv.Close()

		u, err := newAppleUploader()
		if err != nil {
			t.Fatal(err)
		}
		defer u.close()
		u.store.baseURL, u.store.httpClient = srv.URL, srv.Client()

		_, _, err = u.publishResult(t.Context(), "Example.ipa", appleUpload{
			bundle:   "dev.nsgo.example",
			version:  "1.2.3",
			build:    "42",
			platform: "IOS",
		})
		var stdout bytes.Buffer
		code, _ := finishStorePublish(&stdout, true, "publish ios", nil, err)
		if code != publishExitAuth {
			t.Fatalf("exit code = %d, want %d", code, publishExitAuth)
		}
		var got publishOutput
		if err := json.Unmarshal(stdout.Bytes(), &got); err != nil {
			t.Fatal(err)
		}
		if got.Error == nil || got.Error.Code != publishErrCodeAuth || got.Error.HTTPStatus != http.StatusUnauthorized || got.Error.Reason != "NOT_AUTHORIZED" {
			t.Fatalf("unexpected auth error JSON: %s", stdout.String())
		}
	})

	t.Run("duplicate build exits 6", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			switch r.URL.Path {
			case "/v1/apps":
				fmt.Fprint(w, `{"data":[{"id":"1234","attributes":{"bundleId":"dev.nsgo.example"}}]}`)
			case "/v1/builds":
				fmt.Fprint(w, `{"data":[{"id":"existing-build"}]}`)
			}
		}))
		defer srv.Close()

		u, err := newAppleUploader()
		if err != nil {
			t.Fatal(err)
		}
		defer u.close()
		u.store.baseURL, u.store.httpClient = srv.URL, srv.Client()

		_, _, err = u.publishResult(t.Context(), "Example.ipa", appleUpload{
			bundle:   "dev.nsgo.example",
			version:  "1.2.3",
			build:    "42",
			platform: "IOS",
		})
		code, errOut := classifyPublishError(err)
		if code != publishExitValidation || errOut.Code != publishErrCodeValidation {
			t.Fatalf("code=%d errOut=%+v, want exit 6 validation", code, errOut)
		}
	})
}

func TestPublishListingsJSONOutput(t *testing.T) {
	t.Run("dry-run emits planned changes for both stores without credentials", func(t *testing.T) {
		appDir := writeValidTwoLanguageListings(t, t.TempDir())
		var stdout bytes.Buffer
		code, err := runStorePublish(t.Context(), []string{"-store", "all", "-dry-run", "-json", appDir}, &stdout)
		if code != publishExitOK || err != nil {
			t.Fatalf("code=%d err=%v stdout=%s", code, err, stdout.String())
		}
		var got publishOutput
		if err := json.Unmarshal(stdout.Bytes(), &got); err != nil {
			t.Fatalf("invalid JSON %s: %v", stdout.String(), err)
		}
		if got.SchemaVersion != 1 || !got.OK || got.Command != "publish listings" || got.Action != "validate" || !got.DryRun {
			t.Fatalf("unexpected envelope: %+v", got)
		}
		if got.Listings == nil || got.Listings.AppStore == nil || got.Listings.GooglePlay == nil {
			t.Fatalf("missing store sections: %s", stdout.String())
		}
		if len(got.Listings.AppStore.Planned) != 2 || len(got.Listings.GooglePlay.Planned) != 2 {
			t.Fatalf("expected 2 planned locales per store: %s", stdout.String())
		}
		if got.Listings.GooglePlay.Committed {
			t.Fatalf("dry-run must report committed=false")
		}
		if got.Listings.AppStore.Planned[0].Screenshots != 1 || got.Listings.AppStore.Planned[0].Previews != 1 {
			t.Fatalf("unexpected App Store planned counts: %+v", got.Listings.AppStore.Planned[0])
		}
		if !got.Listings.GooglePlay.Planned[0].HasFeatureGraphic || !got.Listings.GooglePlay.Planned[0].HasIcon {
			t.Fatalf("expected feature graphic and icon in Play plan: %+v", got.Listings.GooglePlay.Planned[0])
		}
	})

	t.Run("over-long listing field exits 6 before any request", func(t *testing.T) {
		appDir := writeValidTwoLanguageListings(t, t.TempDir())
		enPath := filepath.Join(appDir, "store", "en-US", "listing.yaml")
		raw, err := os.ReadFile(enPath)
		if err != nil {
			t.Fatal(err)
		}
		updated := strings.Replace(string(raw), "title: Orbit Notes", "title: "+strings.Repeat("A", 35), 1)
		if err := os.WriteFile(enPath, []byte(updated), 0o644); err != nil {
			t.Fatal(err)
		}

		// Ensure no HTTP request is sent even if a mock client is attached.
		var requests atomic.Int32
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			requests.Add(1)
			w.WriteHeader(http.StatusInternalServerError)
		}))
		defer srv.Close()

		out, err := publishWithContextResult(t.Context(), publishOptions{
			store:            "play",
			googlePlayClient: &googlePlayClient{baseURL: srv.URL, httpClient: srv.Client()},
		}, appDir)
		var stdout bytes.Buffer
		code, _ := finishStorePublish(&stdout, true, "publish listings", out, err)
		if code != publishExitValidation {
			t.Fatalf("exit code = %d, want %d (err=%v)", code, publishExitValidation, err)
		}
		if requests.Load() != 0 {
			t.Fatalf("validation failure still sent %d HTTP requests", requests.Load())
		}
		var got publishOutput
		if err := json.Unmarshal(stdout.Bytes(), &got); err != nil {
			t.Fatal(err)
		}
		if got.OK || got.Error == nil || got.Error.Code != publishErrCodeValidation || len(got.Error.Details) == 0 {
			t.Fatalf("unexpected validation JSON: %s", stdout.String())
		}
	})

	t.Run("upload returns App Store version ID and Google Play edit ID", func(t *testing.T) {
		appDir := writeValidTwoLanguageListings(t, t.TempDir())
		// Remove media references so the mock server stays focused on identifiers.
		for _, loc := range []string{"en-US", "zh-Hans"} {
			p := filepath.Join(appDir, "store", loc, "listing.yaml")
			raw, err := os.ReadFile(p)
			if err != nil {
				t.Fatal(err)
			}
			// Keep only the text fields before app_store/google_play media sections.
			cut, _, _ := strings.Cut(string(raw), "app_store:")
			if err := os.WriteFile(p, []byte(cut), 0o644); err != nil {
				t.Fatal(err)
			}
		}

		ascSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			switch {
			case r.Method == http.MethodGet && r.URL.Path == "/v1/apps":
				fmt.Fprint(w, `{"data":[{"id":"app-55","type":"apps"}]}`)
			case r.Method == http.MethodGet && r.URL.Path == "/v1/apps/app-55/appInfos":
				fmt.Fprint(w, `{"data":[{"id":"info-77","type":"appInfos","attributes":{"appStoreState":"PREPARE_FOR_SUBMISSION"}}]}`)
			case r.Method == http.MethodPatch && r.URL.Path == "/v1/appInfos/info-77":
				fmt.Fprint(w, `{"data":{"id":"info-77","type":"appInfos"}}`)
			case r.Method == http.MethodGet && r.URL.Path == "/v1/appInfos/info-77/appInfoLocalizations":
				fmt.Fprint(w, `{"data":[]}`)
			case r.Method == http.MethodPost && r.URL.Path == "/v1/appInfoLocalizations":
				fmt.Fprint(w, `{"data":{"id":"infoloc-new","type":"appInfoLocalizations"}}`)
			case r.Method == http.MethodGet && r.URL.Path == "/v1/apps/app-55/appStoreVersions":
				fmt.Fprint(w, `{"data":[{"id":"ver-88","type":"appStoreVersions"}]}`)
			case r.Method == http.MethodPatch && r.URL.Path == "/v1/appStoreVersions/ver-88":
				fmt.Fprint(w, `{"data":{"id":"ver-88","type":"appStoreVersions"}}`)
			case r.Method == http.MethodGet && r.URL.Path == "/v1/appStoreVersions/ver-88/appStoreVersionLocalizations":
				fmt.Fprint(w, `{"data":[]}`)
			case r.Method == http.MethodPost && r.URL.Path == "/v1/appStoreVersionLocalizations":
				fmt.Fprint(w, `{"data":{"id":"verloc-new","type":"appStoreVersionLocalizations"}}`)
			default:
				t.Errorf("unexpected ASC request %s %s", r.Method, r.URL.Path)
				http.NotFound(w, r)
			}
		}))
		defer ascSrv.Close()

		playSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			switch {
			case r.Method == http.MethodPost && r.URL.Path == "/androidpublisher/v3/applications/dev.example.orbit/edits":
				fmt.Fprint(w, `{"id":"edit-99"}`)
			case r.Method == http.MethodGet && r.URL.Path == "/androidpublisher/v3/applications/dev.example.orbit/edits/edit-99/tracks/production":
				fmt.Fprint(w, `{"track":"production","releases":[{"versionCodes":["104"],"status":"completed"}]}`)
			default:
				fmt.Fprint(w, `{}`)
			}
		}))
		defer playSrv.Close()

		out, err := publishWithContextResult(t.Context(), publishOptions{
			store:            "all",
			appStoreClient:   &appStoreClient{baseURL: ascSrv.URL, httpClient: ascSrv.Client()},
			googlePlayClient: &googlePlayClient{baseURL: playSrv.URL, httpClient: playSrv.Client()},
		}, appDir)
		var stdout bytes.Buffer
		code, err := finishStorePublish(&stdout, true, "publish listings", out, err)
		if code != publishExitOK || err != nil {
			t.Fatalf("code=%d err=%v stdout=%s", code, err, stdout.String())
		}
		var got publishOutput
		if err := json.Unmarshal(stdout.Bytes(), &got); err != nil {
			t.Fatal(err)
		}
		if got.Listings == nil || got.Listings.AppStore == nil || got.Listings.GooglePlay == nil {
			t.Fatalf("missing listings result: %s", stdout.String())
		}
		if got.Listings.AppStore.AppID != "app-55" || got.Listings.AppStore.AppInfoID != "info-77" || got.Listings.AppStore.VersionID != "ver-88" {
			t.Fatalf("unexpected App Store IDs: %+v", got.Listings.AppStore)
		}
		if got.Listings.GooglePlay.EditID != "edit-99" || !got.Listings.GooglePlay.Committed || got.Listings.GooglePlay.Track != "production" {
			t.Fatalf("unexpected Google Play IDs: %+v", got.Listings.GooglePlay)
		}
	})
}

func TestPublishCLIProcessExitCodesAndStreams(t *testing.T) {
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	validAppDir := writeValidTwoLanguageListings(t, t.TempDir())
	overlongAppDir := writeValidTwoLanguageListings(t, t.TempDir())
	enPath := filepath.Join(overlongAppDir, "store", "en-US", "listing.yaml")
	raw, err := os.ReadFile(enPath)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(enPath, []byte(strings.Replace(string(raw), "title: Orbit Notes", "title: "+strings.Repeat("X", 40), 1)), 0o644); err != nil {
		t.Fatal(err)
	}
	bundlePath, _ := makeTestPlayBundle(t, testPlayApp, 19)

	runCLI := func(args []string, extraEnv []string) (int, string, string) {
		t.Helper()
		cmd := exec.Command(exe, append([]string{"-test.run=^TestCLIProcess$", "--"}, args...)...)
		cmd.Dir = t.TempDir()
		home := t.TempDir()
		env := append(os.Environ(),
			"NSGO_CLI_PROCESS=1",
			"NSGO_DELEGATED=1",
			"HOME="+home,
			"APPDATA="+home,
			"NSGO_PLAY_SERVICE_ACCOUNT=",
			"GOOGLE_APPLICATION_CREDENTIALS=",
			"NSGO_APP_STORE_KEY=",
			"NSGO_APP_STORE_KEY_ID=",
			"NSGO_APP_STORE_ISSUER=",
			"NSGO_NOTARY_KEY=",
			"NSGO_NOTARY_KEY_ID=",
			"NSGO_NOTARY_ISSUER=",
		)
		cmd.Env = append(env, extraEnv...)
		var stdout, stderr bytes.Buffer
		cmd.Stdout = &stdout
		cmd.Stderr = &stderr
		err := cmd.Run()
		code := 0
		if err != nil {
			exitErr, ok := errors.AsType[*exec.ExitError](err)
			if !ok {
				t.Fatalf("run %v: %v", args, err)
			}
			code = exitErr.ExitCode()
		}
		return code, stdout.String(), stderr.String()
	}

	t.Run("dry-run without -json leaves stdout empty and preserves human stderr", func(t *testing.T) {
		code, stdout, stderr := runCLI([]string{"publish", "-store", "all", "-dry-run", validAppDir}, nil)
		if code != publishExitOK {
			t.Fatalf("exit code = %d, stderr=%s", code, stderr)
		}
		if stdout != "" {
			t.Fatalf("stdout without -json must be empty, got %q", stdout)
		}
		if !strings.Contains(stderr, "validated 2 store listing locale(s)") {
			t.Fatalf("unexpected human stderr: %q", stderr)
		}
	})

	t.Run("dry-run with -json writes one JSON object to stdout and progress to stderr", func(t *testing.T) {
		code, stdout, stderr := runCLI([]string{"publish", "-store", "all", "-dry-run", "-json", validAppDir}, nil)
		if code != publishExitOK {
			t.Fatalf("exit code = %d, stderr=%s", code, stderr)
		}
		var got publishOutput
		if err := json.Unmarshal([]byte(stdout), &got); err != nil {
			t.Fatalf("stdout is not valid JSON: %v\n%s", err, stdout)
		}
		if !got.OK || !got.DryRun || got.SchemaVersion != 1 {
			t.Fatalf("unexpected JSON: %+v", got)
		}
		if !strings.Contains(stderr, "validated 2 store listing locale(s)") {
			t.Fatalf("expected progress on stderr, got %q", stderr)
		}
	})

	t.Run("missing -track exits 2 with JSON error", func(t *testing.T) {
		code, stdout, _ := runCLI([]string{"publish", "-target", "android", "-json"}, nil)
		if code != publishExitUsage {
			t.Fatalf("exit code = %d, want %d", code, publishExitUsage)
		}
		var got publishOutput
		if err := json.Unmarshal([]byte(stdout), &got); err != nil {
			t.Fatalf("stdout is not valid JSON: %v\n%s", err, stdout)
		}
		if got.OK || got.Error == nil || got.Error.ExitCode != publishExitUsage || got.Error.Code != publishErrCodeUsage {
			t.Fatalf("unexpected JSON: %s", stdout)
		}
	})

	t.Run("unknown flag before -json still exits 2 with JSON error", func(t *testing.T) {
		code, stdout, _ := runCLI([]string{"publish", "-not-a-flag", "-json"}, nil)
		if code != publishExitUsage {
			t.Fatalf("exit code = %d, want %d", code, publishExitUsage)
		}
		var got publishOutput
		if err := json.Unmarshal([]byte(stdout), &got); err != nil {
			t.Fatalf("stdout is not valid JSON: %v\n%s", err, stdout)
		}
		if got.OK || got.Error == nil || got.Error.ExitCode != publishExitUsage {
			t.Fatalf("unexpected JSON: %s", stdout)
		}
	})

	t.Run("bad App Store key exits 3 with JSON error and no secret leak", func(t *testing.T) {
		const secret = "-----BEGIN PRIVATE KEY-----\nsuper-secret-material\n-----END PRIVATE KEY-----"
		code, stdout, _ := runCLI([]string{"publish", "-store", "appstore", "-json", validAppDir}, []string{
			"NSGO_APP_STORE_KEY=" + secret,
			"NSGO_APP_STORE_KEY_ID=KEY123",
			"NSGO_APP_STORE_ISSUER=ISSUER123",
		})
		if code != publishExitAuth {
			t.Fatalf("exit code = %d, want %d (stdout=%s)", code, publishExitAuth, stdout)
		}
		if strings.Contains(stdout, "super-secret-material") {
			t.Fatalf("JSON leaked key material: %s", stdout)
		}
		var got publishOutput
		if err := json.Unmarshal([]byte(stdout), &got); err != nil {
			t.Fatalf("stdout is not valid JSON: %v\n%s", err, stdout)
		}
		if got.OK || got.Error == nil || got.Error.ExitCode != publishExitAuth || got.Error.Code != publishErrCodeAuth || got.Error.Store != storeTargetAppStore {
			t.Fatalf("unexpected auth error JSON: %s", stdout)
		}
	})

	t.Run("bad Google Play key exits 3 with JSON error", func(t *testing.T) {
		code, stdout, _ := runCLI([]string{"publish", "-target", "android", "-track", "internal", "-json", bundlePath}, []string{
			"NSGO_PLAY_SERVICE_ACCOUNT={\"client_email\":\"bad@example.com\",\"private_key\":\"not-a-pem\"}",
		})
		if code != publishExitAuth {
			t.Fatalf("exit code = %d, want %d (stdout=%s)", code, publishExitAuth, stdout)
		}
		var got publishOutput
		if err := json.Unmarshal([]byte(stdout), &got); err != nil {
			t.Fatalf("stdout is not valid JSON: %v\n%s", err, stdout)
		}
		if got.OK || got.Error == nil || got.Error.ExitCode != publishExitAuth || got.Error.Code != publishErrCodeAuth || got.Error.Store != storeTargetPlay {
			t.Fatalf("unexpected auth error JSON: %s", stdout)
		}
	})

	t.Run("over-long listing field exits 6 with JSON error before credentials", func(t *testing.T) {
		code, stdout, _ := runCLI([]string{"publish", "-store", "play", "-json", overlongAppDir}, nil)
		if code != publishExitValidation {
			t.Fatalf("exit code = %d, want %d (stdout=%s)", code, publishExitValidation, stdout)
		}
		var got publishOutput
		if err := json.Unmarshal([]byte(stdout), &got); err != nil {
			t.Fatalf("stdout is not valid JSON: %v\n%s", err, stdout)
		}
		if got.OK || got.Error == nil || got.Error.ExitCode != publishExitValidation || got.Error.Code != publishErrCodeValidation || len(got.Error.Details) == 0 {
			t.Fatalf("unexpected validation error JSON: %s", stdout)
		}
	})
}

func TestPublishJSONRedactsSecrets(t *testing.T) {
	var buf bytes.Buffer
	err := writePublishJSON(&buf, publishOutput{
		OK:       false,
		Command:  "publish listings",
		Warnings: []string{"saw -----BEGIN PRIVATE KEY-----\nsecret-abc\n-----END PRIVATE KEY-----"},
		Error: &publishErrorOutput{
			ExitCode: publishExitAuth,
			Code:     publishErrCodeAuth,
			Message:  "bad key: -----BEGIN EC PRIVATE KEY-----\nsecret-xyz\n-----END EC PRIVATE KEY-----",
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(buf.String(), "secret-abc") || strings.Contains(buf.String(), "secret-xyz") {
		t.Fatalf("secret leaked into JSON: %s", buf.String())
	}
	if !strings.Contains(buf.String(), "[redacted key]") {
		t.Fatalf("expected redaction marker in JSON: %s", buf.String())
	}
}
