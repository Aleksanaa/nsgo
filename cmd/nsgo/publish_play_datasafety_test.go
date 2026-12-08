package main

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/nsgo-dev/nsgo/cmd/nsgo/apk"
	androidruntime "github.com/nsgo-dev/nsgo/internal/platform/android/runtime"
	"golang.org/x/oauth2"
)

const testPlayDataSafetyPath = "/androidpublisher/v3/applications/" + testPlayApp + "/dataSafety"

const sampleValidPlayDataSafetyCSV = `Question ID (machine readable),Response ID (machine readable),Response value,Answer requirement,Human-friendly question label,Human-friendly response label
PSL_DATA_COLLECTION_COLLECTS_PERSONAL_DATA,,TRUE,REQUIRED,"Does your app collect or share any of the required user data types?",
PSL_DATA_COLLECTION_ENCRYPTED_IN_TRANSIT,,TRUE,MAYBE_REQUIRED,"Is all of the user data collected by your app encrypted in transit?",
PSL_DATA_COLLECTION_USER_REQUEST_DELETE,,TRUE,MAYBE_REQUIRED,"Do you provide a way for users to request that their data is deleted?",
PSL_ACCOUNT_DELETION_URL,,https://example.com/delete-account,MAYBE_REQUIRED,"Delete account URL",
PSL_DATA_TYPES_PERSONAL,PSL_NAME,TRUE,OPTIONAL,"Personal info: Name",
PSL_DATA_USAGE_RESPONSES:PSL_NAME:PSL_DATA_USAGE_COLLECTION_AND_SHARING,PSL_DATA_USAGE_ONLY_COLLECTED,TRUE,SINGLE_CHOICE,"Is this data collected, shared, or both?",Collected
PSL_DATA_USAGE_RESPONSES:PSL_NAME:PSL_DATA_USAGE_COLLECTION_AND_SHARING,PSL_DATA_USAGE_ONLY_SHARED,FALSE,SINGLE_CHOICE,"Is this data collected, shared, or both?",Shared
PSL_DATA_USAGE_RESPONSES:PSL_NAME:PSL_DATA_USAGE_COLLECTION_PURPOSE,PSL_APP_FUNCTIONALITY,TRUE,MULTIPLE_CHOICE,"Why is this user data collected?",App functionality
`

func writeTestAAB(t *testing.T, path, pkg string, versionCode int) []byte {
	t.Helper()
	key, err := apk.NewKey()
	if err != nil {
		t.Fatal(err)
	}
	var bundle bytes.Buffer
	m := apk.Manifest{Package: pkg, Label: "Example App", VersionName: "1.2.3", VersionCode: versionCode}
	if err := apk.WriteBundle(&bundle, androidruntime.Manifest, m, nil, key); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, bundle.Bytes(), 0o600); err != nil {
		t.Fatal(err)
	}
	return bundle.Bytes()
}

func TestParsePlayDataSafetyCSVValid(t *testing.T) {
	base, err := parsePlayDataSafetyCSV("store/data_safety.csv", []byte(sampleValidPlayDataSafetyCSV))
	if err != nil {
		t.Fatalf("parsePlayDataSafetyCSV(6-col): %v", err)
	}
	if base.Rows != 8 {
		t.Fatalf("Rows = %d, want 8", base.Rows)
	}

	// UTF-8 BOM + CRLF normalizes to the exact same content and SHA-256 digest.
	bomCRLF := "\uFEFF" + strings.ReplaceAll(sampleValidPlayDataSafetyCSV, "\n", "\r\n")
	norm, err := parsePlayDataSafetyCSV("store/data_safety.csv", []byte(bomCRLF))
	if err != nil {
		t.Fatalf("parsePlayDataSafetyCSV(BOM+CRLF): %v", err)
	}
	if norm.SHA256 != base.SHA256 || norm.Content != base.Content {
		t.Fatalf("BOM+CRLF digest/content mismatch: got %s, want %s", norm.SHA256, base.SHA256)
	}

	// 5-column export using "Response (machine readable)" header variant.
	fiveCol := "Question ID (machine readable),Response (machine readable),Response value,Answer requirement,Human-friendly question label\n" +
		"PSL_DATA_COLLECTION_COLLECTS_PERSONAL_DATA,,FALSE,REQUIRED,\"Does your app collect data?\"\n"
	ds5, err := parsePlayDataSafetyCSV("play.csv", []byte(fiveCol))
	if err != nil || ds5.Rows != 1 {
		t.Fatalf("5-column CSV: ds=%+v err=%v", ds5, err)
	}

	// Minimal 3-column CSV.
	threeCol := "Question ID (machine readable),Response ID (machine readable),Response value\n" +
		"PSL_DATA_COLLECTION_COLLECTS_PERSONAL_DATA,,false\n"
	ds3, err := parsePlayDataSafetyCSV("minimal.csv", []byte(threeCol))
	if err != nil || ds3.Rows != 1 {
		t.Fatalf("3-column CSV: ds=%+v err=%v", ds3, err)
	}
}

func TestParsePlayDataSafetyCSVInvalidNamesFileAndRow(t *testing.T) {
	const file = "store/data_safety.csv"
	header := "Question ID (machine readable),Response ID (machine readable),Response value,Answer requirement,Human-friendly question label\n"

	for _, tc := range []struct {
		name    string
		raw     []byte
		wantRow string
		wantSub string
	}{
		{
			name:    "empty",
			raw:     []byte("   \n"),
			wantRow: "row 1",
			wantSub: "empty",
		},
		{
			name:    "invalid utf8",
			raw:     []byte{0xff, 0xfe, 0x00, 0x01},
			wantRow: "row 1",
			wantSub: "UTF-8",
		},
		{
			name:    "too few columns",
			raw:     []byte("Question ID (machine readable),Response value\nPSL_A,TRUE\n"),
			wantRow: "row 1",
			wantSub: "at least 3 columns",
		},
		{
			name:    "missing question header",
			raw:     []byte("Foo,Response ID (machine readable),Response value\nPSL_A,,TRUE\n"),
			wantRow: "row 1",
			wantSub: "Question ID",
		},
		{
			name:    "missing response id header",
			raw:     []byte("Question ID (machine readable),Bar,Response value\nPSL_A,,TRUE\n"),
			wantRow: "row 1",
			wantSub: "Response ID",
		},
		{
			name:    "missing response value header",
			raw:     []byte("Question ID (machine readable),Response ID (machine readable),Baz\nPSL_A,,TRUE\n"),
			wantRow: "row 1",
			wantSub: "Response value",
		},
		{
			name:    "duplicate header",
			raw:     []byte("Question ID,Question ID,Response ID,Response value\nPSL_A,PSL_A,,TRUE\n"),
			wantRow: "row 1",
			wantSub: "duplicate Question ID",
		},
		{
			name:    "header only",
			raw:     []byte(header),
			wantRow: "row 1",
			wantSub: "no answer rows",
		},
		{
			name:    "wrong column count on row 3",
			raw:     []byte(header + "PSL_DATA_COLLECTION_COLLECTS_PERSONAL_DATA,,FALSE,REQUIRED,Label\nPSL_DATA_COLLECTION_ENCRYPTED_IN_TRANSIT,,TRUE\n"),
			wantRow: "row 3",
			wantSub: "wrong number of fields",
		},
		{
			name:    "unclosed quote on row 3",
			raw:     []byte(header + "PSL_DATA_COLLECTION_COLLECTS_PERSONAL_DATA,,FALSE,REQUIRED,Label\nPSL_DATA_COLLECTION_ENCRYPTED_IN_TRANSIT,,TRUE,OPTIONAL,\"unclosed\n"),
			wantRow: "row 3",
			wantSub: "quote",
		},
		{
			name:    "empty question id on row 2",
			raw:     []byte(header + ",,TRUE,REQUIRED,Label\n"),
			wantRow: "row 2",
			wantSub: "Question ID is required",
		},
		{
			name:    "non-PSL question id on row 3",
			raw:     []byte(header + "PSL_DATA_COLLECTION_COLLECTS_PERSONAL_DATA,,FALSE,REQUIRED,Label\nCUSTOM_QUESTION,,TRUE,OPTIONAL,Label\n"),
			wantRow: "row 3",
			wantSub: "PSL_*",
		},
		{
			name:    "invalid response id on row 2",
			raw:     []byte(header + "PSL_DATA_TYPES_PERSONAL,BAD RESPONSE ID,TRUE,OPTIONAL,Label\n"),
			wantRow: "row 2",
			wantSub: "invalid Response ID",
		},
		{
			name: "duplicate question and response on row 4",
			raw: []byte(header +
				"PSL_DATA_COLLECTION_COLLECTS_PERSONAL_DATA,,TRUE,REQUIRED,Label\n" +
				"PSL_DATA_TYPES_PERSONAL,PSL_NAME,TRUE,OPTIONAL,Name\n" +
				"PSL_DATA_TYPES_PERSONAL,PSL_NAME,FALSE,OPTIONAL,Name\n"),
			wantRow: "row 4",
			wantSub: "duplicate entry",
		},
		{
			name:    "unknown answer requirement on row 2",
			raw:     []byte(header + "PSL_DATA_COLLECTION_COLLECTS_PERSONAL_DATA,,TRUE,MANDATORY,Label\n"),
			wantRow: "row 2",
			wantSub: "unknown Answer requirement",
		},
		{
			name:    "missing required value on row 2",
			raw:     []byte(header + "PSL_DATA_COLLECTION_COLLECTS_PERSONAL_DATA,,,REQUIRED,Label\n"),
			wantRow: "row 2",
			wantSub: "REQUIRED",
		},
		{
			name:    "invalid boolean on single choice row 2",
			raw:     []byte(header + "PSL_USAGE,PSL_ONLY_COLLECTED,yes,SINGLE_CHOICE,Label\n"),
			wantRow: "row 2",
			wantSub: "TRUE or FALSE",
		},
		{
			name: "multiple true values on single choice row 3",
			raw: []byte(header +
				"PSL_USAGE,PSL_ONLY_COLLECTED,TRUE,SINGLE_CHOICE,Label\n" +
				"PSL_USAGE,PSL_ONLY_SHARED,TRUE,SINGLE_CHOICE,Label\n"),
			wantRow: "row 3",
			wantSub: "SINGLE_CHOICE",
		},
		{
			name:    "invalid boolean on multiple choice row 2",
			raw:     []byte(header + "PSL_PURPOSE,PSL_APP_FUNCTIONALITY,1,MULTIPLE_CHOICE,Label\n"),
			wantRow: "row 2",
			wantSub: "TRUE or FALSE",
		},
		{
			name:    "invalid boolean on root collection question row 2",
			raw:     []byte(header + "PSL_DATA_COLLECTION_COLLECTS_PERSONAL_DATA,,maybe,OPTIONAL,Label\n"),
			wantRow: "row 2",
			wantSub: "TRUE or FALSE",
		},
		{
			name:    "invalid deletion url on row 3",
			raw:     []byte(header + "PSL_DATA_COLLECTION_COLLECTS_PERSONAL_DATA,,TRUE,REQUIRED,Label\nPSL_ACCOUNT_DELETION_URL,,not-a-url,MAYBE_REQUIRED,URL\n"),
			wantRow: "row 3",
			wantSub: "http or https",
		},
		{
			name: "row number accounts for multiline quoted label",
			raw: []byte(header +
				"PSL_DATA_COLLECTION_COLLECTS_PERSONAL_DATA,,TRUE,REQUIRED,\"Line one\nLine two\"\n" +
				"BAD_ID,,TRUE,OPTIONAL,Label\n"),
			wantRow: "row 4",
			wantSub: "PSL_*",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, err := parsePlayDataSafetyCSV(file, tc.raw)
			if err == nil {
				t.Fatalf("expected error, got nil")
			}
			msg := err.Error()
			if !strings.Contains(msg, file) || !strings.Contains(msg, tc.wantRow) || !strings.Contains(msg, tc.wantSub) {
				t.Fatalf("error = %q; want file %q, %q, and %q", msg, file, tc.wantRow, tc.wantSub)
			}
		})
	}
}

func TestPlayPublishBundleUploadsDataSafetyAndIsIdempotent(t *testing.T) {
	isolatePlayADCEnv(t)
	const saEmail = "datasafety@example.iam.gserviceaccount.com"
	const accessToken = "sa-datasafety-token"

	var mu sync.Mutex
	var uploadedLabels []string
	var currentHighest int64 = 18
	var tokenCalls atomic.Int32

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost && r.URL.Path == "/oauth2/token" {
			tokenCalls.Add(1)
			if err := r.ParseForm(); err != nil {
				t.Errorf("parse token form: %v", err)
			}
			w.Header().Set("Content-Type", "application/json")
			_, _ = io.WriteString(w, `{"access_token":"`+accessToken+`","expires_in":3600}`)
			return
		}
		if got := r.Header.Get("Authorization"); got != "Bearer "+accessToken {
			t.Errorf("%s %s Authorization = %q, want Bearer %s", r.Method, r.URL.Path, got, accessToken)
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		mu.Lock()
		defer mu.Unlock()
		switch {
		case r.Method == http.MethodPost && r.URL.Path == testPlayEdits:
			_, _ = io.WriteString(w, `{"id":"edit1"}`)
		case r.Method == http.MethodGet && r.URL.Path == testPlayTrack:
			_ = json.NewEncoder(w).Encode(map[string]any{
				"track":    "internal",
				"releases": []map[string]any{{"versionCodes": []string{strings.TrimSpace(jsonInt64(currentHighest))}, "status": "completed"}},
			})
		case r.Method == http.MethodPost && r.URL.RequestURI() == testPlayUpload:
			currentHighest++
			_ = json.NewEncoder(w).Encode(map[string]any{"versionCode": currentHighest})
		case r.Method == http.MethodPut && r.URL.Path == testPlayTrack:
			_, _ = io.WriteString(w, `{"track":"internal"}`)
		case r.Method == http.MethodPost && r.URL.Path == testPlayEdit+":commit":
			_, _ = io.WriteString(w, `{"id":"edit1"}`)
		case r.Method == http.MethodPost && r.URL.Path == testPlayDataSafetyPath:
			var body struct {
				SafetyLabels string `json:"safetyLabels"`
			}
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				t.Errorf("decode dataSafety body: %v", err)
			}
			uploadedLabels = append(uploadedLabels, body.SafetyLabels)
			w.WriteHeader(http.StatusOK)
		default:
			t.Errorf("unexpected request %s %s", r.Method, r.URL.RequestURI())
			w.WriteHeader(http.StatusBadRequest)
		}
	}))
	defer srv.Close()

	saJSON, _ := testPlayServiceAccountJSON(t, saEmail, srv.URL+"/oauth2/token")
	client, err := newGooglePlayClientFromServiceAccount(string(saJSON), srv.URL, srv.Client())
	if err != nil {
		t.Fatal(err)
	}

	dir := t.TempDir()
	writeFiles(t, dir, map[string]string{
		"nsgo.yaml":             "name: Example App\nid: " + testPlayApp + "\nversion: 1.2.3\n",
		"store/data_safety.csv": sampleValidPlayDataSafetyCSV,
	})
	p, err := load(dir)
	if err != nil {
		t.Fatal(err)
	}
	bundlePath := filepath.Join(p.releaseDir(), p.releaseName("android_universal", ".aab"))

	// 1. First publish uploads both the bundle and Data safety CSV.
	writeTestAAB(t, bundlePath, testPlayApp, 19)
	out := captureStderr(t, func() {
		if err := publishPlay(t.Context(), playPublishOptions{track: "internal", client: client}, dir); err != nil {
			t.Fatalf("first publishPlay: %v", err)
		}
	})
	if !strings.Contains(out, "updated Google Play Data safety declaration") {
		t.Fatalf("first publish output = %q, want Data safety update confirmation", out)
	}
	if len(uploadedLabels) != 1 || uploadedLabels[0] != sampleValidPlayDataSafetyCSV {
		t.Fatalf("first upload received %d dataSafety calls; want 1 matching CSV", len(uploadedLabels))
	}

	// 2. Second publish with unchanged CSV skips the /dataSafety request (no-op).
	writeTestAAB(t, bundlePath, testPlayApp, 20)
	out = captureStderr(t, func() {
		if err := publishPlay(t.Context(), playPublishOptions{track: "internal", client: client}, dir); err != nil {
			t.Fatalf("second publishPlay: %v", err)
		}
	})
	if !strings.Contains(out, "is unchanged") {
		t.Fatalf("second publish output = %q, want unchanged note", out)
	}
	if len(uploadedLabels) != 1 {
		t.Fatalf("unchanged CSV triggered a second /dataSafety request (%d total)", len(uploadedLabels))
	}

	// 3. Third publish after editing CSV posts the updated safetyLabels.
	updatedCSV := strings.Replace(sampleValidPlayDataSafetyCSV, "https://example.com/delete-account", "https://example.com/privacy/delete", 1)
	if err := os.WriteFile(filepath.Join(dir, "store", "data_safety.csv"), []byte(updatedCSV), 0o644); err != nil {
		t.Fatal(err)
	}
	writeTestAAB(t, bundlePath, testPlayApp, 21)
	if err := publishPlay(t.Context(), playPublishOptions{track: "internal", client: client}, dir); err != nil {
		t.Fatalf("third publishPlay: %v", err)
	}
	if len(uploadedLabels) != 2 || uploadedLabels[1] != updatedCSV {
		t.Fatalf("updated CSV upload count = %d, want 2 with updated content", len(uploadedLabels))
	}
	if tokenCalls.Load() != 1 {
		t.Fatalf("OAuth token calls = %d, want 1 (cached across bundle and dataSafety)", tokenCalls.Load())
	}
}

func jsonInt64(n int64) string {
	b, _ := json.Marshal(n)
	return string(b)
}

func TestPlayPublishDataSafetyInvalidCSVFailsBeforeAnyRequest(t *testing.T) {
	var requests atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests.Add(1)
		t.Errorf("unexpected HTTP request %s %s for invalid CSV", r.Method, r.URL.RequestURI())
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer srv.Close()
	client := &googlePlayClient{
		baseURL:       srv.URL,
		uploadBaseURL: srv.URL,
		httpClient:    srv.Client(),
		tokenFunc: func(context.Context) (string, error) {
			t.Error("tokenFunc must not be called when CSV validation fails")
			return "unused", nil
		},
	}

	dir := writeValidTwoLanguageListings(t, t.TempDir())
	badCSV := "Question ID (machine readable),Response ID (machine readable),Response value,Answer requirement\n" +
		"PSL_DATA_COLLECTION_COLLECTS_PERSONAL_DATA,,TRUE,REQUIRED\n" +
		"NOT_A_PSL_KEY,,TRUE,OPTIONAL\n"
	csvPath := filepath.Join(dir, "store", "data_safety.csv")
	if err := os.WriteFile(csvPath, []byte(badCSV), 0o644); err != nil {
		t.Fatal(err)
	}
	p, err := load(dir)
	if err != nil {
		t.Fatal(err)
	}
	bundlePath := filepath.Join(p.releaseDir(), p.releaseName("android_universal", ".aab"))
	writeTestAAB(t, bundlePath, "dev.example.orbit", 20)

	// 1. Bundle upload fails before opening an edit or authenticating.
	err = publishPlay(t.Context(), playPublishOptions{track: "internal", client: client}, dir)
	if err == nil || !strings.Contains(err.Error(), "data_safety.csv") || !strings.Contains(err.Error(), "row 3") {
		t.Fatalf("publishPlay invalid CSV error = %v, want file and row 3", err)
	}

	// 2. Store listings upload fails before any request.
	err = publishWithContext(t.Context(), publishOptions{store: "play", googlePlayClient: client}, dir)
	if err == nil || !strings.Contains(err.Error(), "data_safety.csv") || !strings.Contains(err.Error(), "row 3") {
		t.Fatalf("publishWithContext(-store play) invalid CSV error = %v, want file and row 3", err)
	}

	// 3. Standalone -data-safety upload fails before any request.
	err = publishWithContext(t.Context(), publishOptions{dataSafety: csvPath, googlePlayClient: client}, dir)
	if err == nil || !strings.Contains(err.Error(), "data_safety.csv") || !strings.Contains(err.Error(), "row 3") {
		t.Fatalf("publishWithContext(-data-safety) invalid CSV error = %v, want file and row 3", err)
	}

	if got := requests.Load(); got != 0 {
		t.Fatalf("server received %d requests, want 0", got)
	}
}

func TestPlayStoreListingsUploadWithDataSafety(t *testing.T) {
	t.Run("listing.yaml google_play.data_safety in subdirectory", func(t *testing.T) {
		dir := writeValidTwoLanguageListings(t, t.TempDir())
		manifestPath := filepath.Join(dir, "store", "listing.yaml")
		raw, err := os.ReadFile(manifestPath)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(manifestPath, append(raw, []byte("  data_safety: play/data_safety.csv\n")...), 0o644); err != nil {
			t.Fatal(err)
		}
		if err := os.MkdirAll(filepath.Join(dir, "store", "play"), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, "store", "play", "data_safety.csv"), []byte(sampleValidPlayDataSafetyCSV), 0o644); err != nil {
			t.Fatal(err)
		}

		// Dry-run validates both store listings and Data safety CSV with no network.
		out := captureStderr(t, func() {
			if err := publishWithContext(t.Context(), publishOptions{store: "play", dryRun: true}, dir); err != nil {
				t.Fatalf("dry-run failed: %v", err)
			}
		})
		if !strings.Contains(out, "validated Google Play Data safety declaration") {
			t.Fatalf("dry-run output = %q", out)
		}

		// Upload sends listings edit AND posts /dataSafety.
		var dataSafetyPosted atomic.Int32
		var gotLabels string
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			const editPrefix = "/androidpublisher/v3/applications/dev.example.orbit/edits"
			switch {
			case r.Method == http.MethodPost && r.URL.Path == editPrefix:
				_, _ = io.WriteString(w, `{"id":"edit-1"}`)
			case r.Method == http.MethodGet && r.URL.Path == editPrefix+"/edit-1/tracks/production":
				_, _ = io.WriteString(w, `{"track":"production","releases":[{"status":"completed","versionCodes":["140"]}]}`)
			case r.Method == http.MethodPatch && r.URL.Path == editPrefix+"/edit-1/details":
				_, _ = io.WriteString(w, `{}`)
			case r.Method == http.MethodGet && strings.HasPrefix(r.URL.Path, editPrefix+"/edit-1/listings/"):
				_, _ = io.WriteString(w, `{"images":[]}`)
			case r.Method == http.MethodPut && strings.HasPrefix(r.URL.Path, editPrefix+"/edit-1/listings/"):
				_, _ = io.WriteString(w, `{}`)
			case r.Method == http.MethodDelete && strings.HasPrefix(r.URL.Path, editPrefix+"/edit-1/listings/"):
				_, _ = io.WriteString(w, `{}`)
			case r.Method == http.MethodPost && strings.HasPrefix(r.URL.Path, "/upload"+editPrefix+"/edit-1/listings/"):
				_, _ = io.WriteString(w, `{"image":{"id":"img"}}`)
			case r.Method == http.MethodPut && r.URL.Path == editPrefix+"/edit-1/tracks/production":
				_, _ = io.WriteString(w, `{"track":"production"}`)
			case r.Method == http.MethodPost && r.URL.Path == editPrefix+"/edit-1:validate":
				_, _ = io.WriteString(w, `{"id":"edit-1"}`)
			case r.Method == http.MethodPost && r.URL.Path == editPrefix+"/edit-1:commit":
				_, _ = io.WriteString(w, `{"id":"edit-1"}`)
			case r.Method == http.MethodPost && r.URL.Path == "/androidpublisher/v3/applications/dev.example.orbit/dataSafety":
				var body struct {
					SafetyLabels string `json:"safetyLabels"`
				}
				if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
					t.Errorf("decode dataSafety: %v", err)
				}
				gotLabels = body.SafetyLabels
				dataSafetyPosted.Add(1)
				w.WriteHeader(http.StatusOK)
			default:
				t.Errorf("unexpected request %s %s", r.Method, r.URL.RequestURI())
				w.WriteHeader(http.StatusNotFound)
			}
		}))
		defer srv.Close()

		client := &googlePlayClient{
			baseURL:       srv.URL,
			uploadBaseURL: srv.URL,
			httpClient:    srv.Client(),
			tokenFunc:     func(context.Context) (string, error) { return "tok", nil },
		}
		if err := publishWithContext(t.Context(), publishOptions{store: "play", googlePlayClient: client}, dir); err != nil {
			t.Fatalf("publish -store play: %v", err)
		}
		if dataSafetyPosted.Load() != 1 || gotLabels != sampleValidPlayDataSafetyCSV {
			t.Fatalf("dataSafetyPosted = %d, labels matched = %v", dataSafetyPosted.Load(), gotLabels == sampleValidPlayDataSafetyCSV)
		}

		// Second listings publish skips unchanged Data safety upload.
		if err := publishWithContext(t.Context(), publishOptions{store: "play", googlePlayClient: client}, dir); err != nil {
			t.Fatalf("second publish -store play: %v", err)
		}
		if dataSafetyPosted.Load() != 1 {
			t.Fatalf("dataSafetyPosted = %d after unchanged second run, want 1", dataSafetyPosted.Load())
		}
	})

	t.Run("listing.yaml path traversal refused", func(t *testing.T) {
		dir := writeValidTwoLanguageListings(t, t.TempDir())
		manifestPath := filepath.Join(dir, "store", "listing.yaml")
		raw, err := os.ReadFile(manifestPath)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(manifestPath, append(raw, []byte("  data_safety: ../outside.csv\n")...), 0o644); err != nil {
			t.Fatal(err)
		}
		err = publishWithContext(t.Context(), publishOptions{store: "play", dryRun: true}, dir)
		if err == nil || !strings.Contains(err.Error(), "escapes the listings directory") {
			t.Fatalf("traversal error = %v", err)
		}
	})

	t.Run("appstore only rejects -data-safety", func(t *testing.T) {
		dir := writeValidTwoLanguageListings(t, t.TempDir())
		err := publishWithContext(t.Context(), publishOptions{store: "appstore", dataSafety: "store/data_safety.csv", dryRun: true}, dir)
		if err == nil || !strings.Contains(err.Error(), "-data-safety requires Google Play") {
			t.Fatalf("appstore -data-safety error = %v", err)
		}
	})
}

func TestPlayPublishStandaloneDataSafety(t *testing.T) {
	dir := t.TempDir()
	writeFiles(t, dir, map[string]string{
		"nsgo.yaml":            "name: Example App\nid: " + testPlayApp + "\nversion: 1.0.0\n",
		"play/data_safety.csv": sampleValidPlayDataSafetyCSV,
	})

	// Dry-run validates without credentials or network.
	out := captureStderr(t, func() {
		if err := publishWithContext(t.Context(), publishOptions{dataSafety: "play/data_safety.csv", dryRun: true}, dir); err != nil {
			t.Fatalf("standalone dry-run: %v", err)
		}
	})
	if !strings.Contains(out, "validated Google Play Data safety declaration for "+testPlayApp) {
		t.Fatalf("dry-run output = %q", out)
	}

	// Real upload against fake server, then unchanged no-op.
	var calls atomic.Int32
	var received string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != testPlayDataSafetyPath {
			t.Errorf("unexpected request %s %s", r.Method, r.URL.RequestURI())
			w.WriteHeader(http.StatusNotFound)
			return
		}
		var body struct {
			SafetyLabels string `json:"safetyLabels"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("decode body: %v", err)
		}
		received = body.SafetyLabels
		calls.Add(1)
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	client := &googlePlayClient{
		baseURL:    srv.URL,
		httpClient: srv.Client(),
		tokenFunc:  func(context.Context) (string, error) { return "tok", nil },
	}
	if err := publishWithContext(t.Context(), publishOptions{dataSafety: "play/data_safety.csv", googlePlayClient: client}, dir); err != nil {
		t.Fatalf("standalone upload: %v", err)
	}
	if calls.Load() != 1 || received != sampleValidPlayDataSafetyCSV {
		t.Fatalf("calls=%d received matched=%v", calls.Load(), received == sampleValidPlayDataSafetyCSV)
	}

	// Second call with unchanged CSV is a no-op.
	out = captureStderr(t, func() {
		if err := publishWithContext(t.Context(), publishOptions{dataSafety: "play/data_safety.csv", googlePlayClient: client}, dir); err != nil {
			t.Fatalf("second standalone upload: %v", err)
		}
	})
	if calls.Load() != 1 || !strings.Contains(out, "already up to date") {
		t.Fatalf("second call: calls=%d out=%q", calls.Load(), out)
	}

	// API 403 reports refused identity clearly.
	deniedSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusForbidden)
		_, _ = io.WriteString(w, `{"error":{"status":"PERMISSION_DENIED","message":"no permission"}}`)
	}))
	defer deniedSrv.Close()
	deniedClient := newGooglePlayClientFromTokenSource(
		oauth2.StaticTokenSource(&oauth2.Token{AccessToken: "secret-tok"}),
		googlePlayCredentialInfo{Type: "service_account", Account: "bot@example.iam.gserviceaccount.com", Source: googlePlayServiceAccountEnvVar},
		deniedSrv.URL,
		deniedSrv.Client(),
	)
	if err := deniedClient.uploadDataSafety(t.Context(), testPlayApp, sampleValidPlayDataSafetyCSV); err == nil ||
		!strings.Contains(err.Error(), "HTTP 403") ||
		!strings.Contains(err.Error(), "bot@example.iam.gserviceaccount.com") ||
		strings.Contains(err.Error(), "secret-tok") {
		t.Fatalf("403 error = %v", err)
	}

	// Standalone AAB upload with explicit -data-safety flag.
	aabPath := filepath.Join(t.TempDir(), "app.aab")
	bundleBytes := writeTestAAB(t, aabPath, testPlayApp, 22)
	csvPath := filepath.Join(t.TempDir(), "custom.csv")
	if err := os.WriteFile(csvPath, []byte(sampleValidPlayDataSafetyCSV), 0o644); err != nil {
		t.Fatal(err)
	}
	wantPayload, err := json.Marshal(struct {
		SafetyLabels string `json:"safetyLabels"`
	}{SafetyLabels: sampleValidPlayDataSafetyCSV})
	if err != nil {
		t.Fatal(err)
	}
	aabClient := mockPlay(t, []playExchange{
		{http.MethodPost, testPlayEdits, `{}`, `{"id":"edit1"}`, 0},
		{http.MethodGet, testPlayTrack, "", `{"track":"internal","releases":[{"versionCodes":["21"]}]}`, 0},
		{http.MethodPost, testPlayUpload, string(bundleBytes), `{"versionCode":22}`, 0},
		{http.MethodPut, testPlayTrack, `{"track":"internal","releases":[{"versionCodes":["22"],"status":"completed"}]}`, `{"track":"internal"}`, 0},
		{http.MethodPost, testPlayEdit + ":commit", "", `{"id":"edit1"}`, 0},
		{http.MethodPost, testPlayDataSafetyPath, string(wantPayload), "", http.StatusOK},
	})
	if err := publishPlay(t.Context(), playPublishOptions{track: "internal", dataSafety: csvPath, client: aabClient}, aabPath); err != nil {
		t.Fatalf("standalone AAB with -data-safety: %v", err)
	}

	// Directory without nsgo.yaml uses store/listing.yaml's google_play.package_name.
	listingOnly := t.TempDir()
	writeFiles(t, listingOnly, map[string]string{
		"store/listing.yaml":    "version: 1\ngoogle_play:\n  package_name: " + testPlayApp + "\n",
		"store/data_safety.csv": sampleValidPlayDataSafetyCSV,
	})
	if err := publishWithContext(t.Context(), publishOptions{dataSafety: "store/data_safety.csv", dryRun: true}, listingOnly); err != nil {
		t.Fatalf("listing-only dry-run: %v", err)
	}

	// Directory with neither nsgo.yaml nor store/listing.yaml fails with a clear package name error.
	bareDir := t.TempDir()
	writeFiles(t, bareDir, map[string]string{
		"data_safety.csv": sampleValidPlayDataSafetyCSV,
	})
	if err := publishWithContext(t.Context(), publishOptions{dataSafety: "data_safety.csv", dryRun: true}, bareDir); err == nil ||
		!strings.Contains(err.Error(), "package name is required") {
		t.Fatalf("bare dir error = %v, want package name required", err)
	}
}

func TestResolvePlayDataSafetyPathPrecedence(t *testing.T) {
	dir := t.TempDir()
	writeFiles(t, dir, map[string]string{
		"nsgo.yaml":               "name: App\nid: " + testPlayApp + "\nstore:\n  data_safety: from_nsgo.csv\n",
		"from_flag.csv":           sampleValidPlayDataSafetyCSV,
		"from_nsgo.csv":           sampleValidPlayDataSafetyCSV,
		"store/from_manifest.csv": sampleValidPlayDataSafetyCSV,
		"store/data_safety.csv":   sampleValidPlayDataSafetyCSV,
	})
	p, err := load(dir)
	if err != nil {
		t.Fatal(err)
	}
	listingsDir := filepath.Join(dir, "store")
	manifestCSV := filepath.Join(listingsDir, "from_manifest.csv")

	// 1. CLI flag wins over manifest, nsgo.yaml, and default.
	got, explicit, err := resolvePlayDataSafetyPath("from_flag.csv", manifestCSV, listingsDir, dir, p)
	if err != nil || !explicit || got != filepath.Join(dir, "from_flag.csv") {
		t.Fatalf("flag precedence = (%q, %v, %v)", got, explicit, err)
	}
	// 2. listing.yaml wins over nsgo.yaml and default.
	got, explicit, err = resolvePlayDataSafetyPath("", manifestCSV, listingsDir, dir, p)
	if err != nil || !explicit || got != manifestCSV {
		t.Fatalf("manifest precedence = (%q, %v, %v)", got, explicit, err)
	}
	// 3. nsgo.yaml store.data_safety wins over default.
	got, explicit, err = resolvePlayDataSafetyPath("", "", listingsDir, dir, p)
	if err != nil || !explicit || got != filepath.Join(dir, "from_nsgo.csv") {
		t.Fatalf("nsgo.yaml precedence = (%q, %v, %v)", got, explicit, err)
	}
	// 4. Default store/data_safety.csv is picked up when nothing explicit is set.
	p.Store.DataSafety = ""
	got, explicit, err = resolvePlayDataSafetyPath("", "", listingsDir, dir, p)
	if err != nil || explicit || got != filepath.Join(listingsDir, "data_safety.csv") {
		t.Fatalf("default precedence = (%q, %v, %v)", got, explicit, err)
	}
}

func TestPlayDataSafetyComplianceReminder(t *testing.T) {
	for _, tc := range []struct {
		name     string
		nsgoYAML string
		csvRel   string
	}{
		{
			name: "default store/data_safety.csv",
			nsgoYAML: `name: Example App
id: ` + testPlayApp + `
version: 1.0.0
updates:
  channel: store
compliance:
  google_play:
    data_safety: false
`,
			csvRel: "store/data_safety.csv",
		},
		{
			name: "nsgo.yaml store.data_safety",
			nsgoYAML: `name: Example App
id: ` + testPlayApp + `
version: 1.0.0
updates:
  channel: store
store:
  data_safety: compliance/play_data_safety.csv
compliance:
  google_play:
    data_safety: false
`,
			csvRel: "compliance/play_data_safety.csv",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			writeFiles(t, dir, map[string]string{"nsgo.yaml": tc.nsgoYAML})
			p, err := load(dir)
			if err != nil {
				t.Fatal(err)
			}

			// 1. No CSV on disk -> reminder fires.
			out := captureStderr(t, func() {
				if err := p.checkStoreCompliance([]string{"android_arm64"}); err != nil {
					t.Fatal(err)
				}
			})
			if !strings.Contains(out, "compliance.google_play.data_safety") {
				t.Fatalf("without CSV: got %q, want compliance.google_play.data_safety reminder", out)
			}

			// 2. CSV present on disk, not yet uploaded -> reminder still fires.
			csvPath := filepath.Join(dir, filepath.FromSlash(tc.csvRel))
			if err := os.MkdirAll(filepath.Dir(csvPath), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(csvPath, []byte(sampleValidPlayDataSafetyCSV), 0o644); err != nil {
				t.Fatal(err)
			}
			out = captureStderr(t, func() {
				if err := p.checkStoreCompliance([]string{"android_arm64"}); err != nil {
					t.Fatal(err)
				}
			})
			if !strings.Contains(out, "compliance.google_play.data_safety") {
				t.Fatalf("before upload: got %q, want compliance.google_play.data_safety reminder", out)
			}

			// 3. Upload CSV -> reminder no longer fires.
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Method == http.MethodPost && r.URL.Path == testPlayDataSafetyPath {
					w.WriteHeader(http.StatusOK)
					return
				}
				w.WriteHeader(http.StatusNotFound)
			}))
			defer srv.Close()
			client := &googlePlayClient{
				baseURL:    srv.URL,
				httpClient: srv.Client(),
				tokenFunc:  func(context.Context) (string, error) { return "tok", nil },
			}
			if err := publishWithContext(t.Context(), publishOptions{dataSafety: tc.csvRel, googlePlayClient: client}, dir); err != nil {
				t.Fatalf("upload Data safety: %v", err)
			}
			out = captureStderr(t, func() {
				if err := p.checkStoreCompliance([]string{"android_arm64"}); err != nil {
					t.Fatal(err)
				}
			})
			if strings.Contains(out, "compliance.google_play.data_safety") {
				t.Fatalf("after upload: got unexpected reminder %q", out)
			}

			// 4. Modify CSV locally -> reminder fires again until re-uploaded.
			modified := strings.Replace(sampleValidPlayDataSafetyCSV, "https://example.com/delete-account", "https://example.com/v2/delete", 1)
			if err := os.WriteFile(csvPath, []byte(modified), 0o644); err != nil {
				t.Fatal(err)
			}
			out = captureStderr(t, func() {
				if err := p.checkStoreCompliance([]string{"android_arm64"}); err != nil {
					t.Fatal(err)
				}
			})
			if !strings.Contains(out, "compliance.google_play.data_safety") {
				t.Fatalf("after local edit: got %q, want reminder to fire again", out)
			}
		})
	}
}

func TestPlayDataSafetyCLIFlags(t *testing.T) {
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	writeFiles(t, dir, map[string]string{
		"nsgo.yaml":             "name: Example App\nid: " + testPlayApp + "\nversion: 1.0.0\n",
		"store/data_safety.csv": sampleValidPlayDataSafetyCSV,
	})

	// Standalone dry-run succeeds via CLI.
	cmd := exec.CommandContext(t.Context(), exe, "-test.run=^TestCLIProcess$", "--", "publish", "-data-safety", "store/data_safety.csv", "-dry-run", dir)
	cmd.Env = append(os.Environ(), "NSGO_CLI_PROCESS=1", googlePlayServiceAccountEnvVar+"=")
	out, err := cmd.CombinedOutput()
	if err != nil || !strings.Contains(string(out), "validated Google Play Data safety declaration") {
		t.Fatalf("CLI -data-safety -dry-run failed: err=%v out=%s", err, out)
	}

	// Refused combinations.
	for _, tc := range []struct {
		args []string
		want string
	}{
		{[]string{"-target", "android", "-track", "production", "-rollout-action", "halt", "-data-safety", "store/data_safety.csv", dir}, "apply only to bundle uploads"},
		{[]string{"-store", "appstore", "-data-safety", "store/data_safety.csv", dir}, "-data-safety requires Google Play"},
	} {
		cmd := exec.CommandContext(t.Context(), exe, append([]string{"-test.run=^TestCLIProcess$", "--", "publish"}, tc.args...)...)
		cmd.Env = append(os.Environ(), "NSGO_CLI_PROCESS=1", googlePlayServiceAccountEnvVar+"=")
		out, err := cmd.CombinedOutput()
		if err == nil || !strings.Contains(string(out), tc.want) {
			t.Errorf("publish %v: err=%v out=%s; want %q", tc.args, err, out, tc.want)
		}
	}
}
