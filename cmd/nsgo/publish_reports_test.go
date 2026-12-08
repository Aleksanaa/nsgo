package main

import (
	"archive/zip"
	"bytes"
	"compress/gzip"
	"context"
	"crypto/md5"
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/base64"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"encoding/pem"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"unicode/utf16"
)

func gzipBytes(t *testing.T, data []byte) []byte {
	t.Helper()
	var buf bytes.Buffer
	gz := gzip.NewWriter(&buf)
	if _, err := gz.Write(data); err != nil {
		t.Fatal(err)
	}
	if err := gz.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func utf16LEWithBOM(s string) []byte {
	u := utf16.Encode([]rune(s))
	out := make([]byte, 2+len(u)*2)
	out[0], out[1] = 0xff, 0xfe
	for i, c := range u {
		binary.LittleEndian.PutUint16(out[2+i*2:], c)
	}
	return out
}

func zipFiles(t *testing.T, files map[string][]byte) []byte {
	t.Helper()
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	for name, content := range files {
		w, err := zw.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := w.Write(content); err != nil {
			t.Fatal(err)
		}
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func newTestASCClient(srv *httptest.Server) *appStoreClient {
	return &appStoreClient{
		baseURL:    srv.URL,
		httpClient: srv.Client(),
		tokenFunc:  func(context.Context) (string, error) { return "test-asc-jwt", nil },
	}
}

func newTestGCSClient(srv *httptest.Server) *googlePlayClient {
	return &googlePlayClient{
		baseURL:    srv.URL,
		httpClient: srv.Client(),
		tokenFunc:  func(context.Context) (string, error) { return "test-gcs-token", nil },
		credential: googlePlayCredentialInfo{
			Type:    "service_account",
			Account: "reports@example.iam.gserviceaccount.com",
			Source:  googlePlayServiceAccountEnvVar,
		},
	}
}

func TestPublishReportsAppStoreSalesDailyAndJSON(t *testing.T) {
	const wantTSV = "Provider\tSKU\tUnits\nAPPLE\tdev.nsgo.app\t42\n"
	gzBody := gzipBytes(t, []byte(wantTSV))

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/salesReports" {
			t.Fatalf("unexpected path %s", r.URL.Path)
		}
		if got := r.Header.Get("Authorization"); got != "Bearer test-asc-jwt" {
			t.Errorf("Authorization = %q, want Bearer test-asc-jwt", got)
		}
		if got := r.Header.Get("Accept"); got != "application/a-gzip" {
			t.Errorf("Accept = %q, want application/a-gzip", got)
		}
		q := r.URL.Query()
		want := map[string]string{
			"filter[vendorNumber]":  "88001234",
			"filter[reportType]":    "SALES",
			"filter[reportSubType]": "SUMMARY",
			"filter[frequency]":     "DAILY",
			"filter[reportDate]":    "2026-03-01",
			"filter[version]":       "1_0",
		}
		for k, v := range want {
			if got := q.Get(k); got != v {
				t.Errorf("query %s = %q, want %q", k, got, v)
			}
		}
		w.Header().Set("Content-Type", "application/a-gzip")
		_, _ = w.Write(gzBody)
	}))
	defer srv.Close()

	outDir := t.TempDir()
	var stdout bytes.Buffer
	err := runPublishReports(t.Context(), publishReportsOptions{
		store:          "appstore",
		report:         "sales",
		vendor:         "88001234",
		date:           "2026-03-01",
		output:         outDir,
		jsonOutput:     true,
		appStoreClient: newTestASCClient(srv),
		stdout:         &stdout,
	}, "")
	if err != nil {
		t.Fatal(err)
	}

	var res reportOutputResult
	if err := json.Unmarshal(stdout.Bytes(), &res); err != nil {
		t.Fatalf("invalid JSON %q: %v", stdout.String(), err)
	}
	if res.Store != "appstore" || res.Report != "sales" || res.Date != "2026-03-01" {
		t.Fatalf("unexpected JSON header: %+v", res)
	}
	if len(res.Files) != 1 {
		t.Fatalf("got %d files, want 1", len(res.Files))
	}
	wantPath := filepath.Join(outDir, "sales_report_2026-03-01_SALES.tsv")
	if res.Files[0].Path != wantPath {
		t.Errorf("path = %q, want %q", res.Files[0].Path, wantPath)
	}
	gotBytes, err := os.ReadFile(wantPath)
	if err != nil {
		t.Fatal(err)
	}
	if string(gotBytes) != wantTSV {
		t.Errorf("file content = %q, want %q", string(gotBytes), wantTSV)
	}
}

func TestPublishReportsAppStoreSalesVariantsAndStdout(t *testing.T) {
	var seenQueries []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		seenQueries = append(seenQueries, r.URL.RawQuery)
		_, _ = w.Write(gzipBytes(t, []byte("ok\n")))
	}))
	defer srv.Close()

	// Weekly report with Monday start date converts to Sunday end date, written to stdout.
	var stdout bytes.Buffer
	err := runPublishReports(t.Context(), publishReportsOptions{
		store:          "appstore",
		report:         "sales",
		vendor:         "12345",
		frequency:      "WEEKLY",
		date:           "2026-03-02", // Monday -> Sunday 2026-03-08
		output:         "-",
		appStoreClient: newTestASCClient(srv),
		stdout:         &stdout,
	}, "")
	if err != nil {
		t.Fatal(err)
	}
	if stdout.String() != "ok\n" {
		t.Fatalf("stdout = %q, want %q", stdout.String(), "ok\n")
	}
	if !strings.Contains(seenQueries[0], "filter%5BreportDate%5D=2026-03-08") {
		t.Errorf("weekly query = %q, want Sunday 2026-03-08", seenQueries[0])
	}

	// SUBSCRIPTION defaults to version 1_4, SUBSCRIBER defaults to DETAILED + 1_3.
	stdout.Reset()
	err = runPublishReports(t.Context(), publishReportsOptions{
		store:          "appstore",
		report:         "sales",
		vendor:         "12345",
		reportType:     "SUBSCRIPTION",
		output:         "-",
		appStoreClient: newTestASCClient(srv),
		stdout:         &stdout,
	}, "")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(seenQueries[1], "filter%5Bversion%5D=1_4") {
		t.Errorf("subscription query = %q, want version 1_4", seenQueries[1])
	}

	stdout.Reset()
	err = runPublishReports(t.Context(), publishReportsOptions{
		store:          "appstore",
		report:         "sales",
		vendor:         "12345",
		reportType:     "SUBSCRIBER",
		output:         "-",
		appStoreClient: newTestASCClient(srv),
		stdout:         &stdout,
	}, "")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(seenQueries[2], "filter%5BreportSubType%5D=DETAILED") || !strings.Contains(seenQueries[2], "filter%5Bversion%5D=1_3") {
		t.Errorf("subscriber query = %q, want DETAILED and 1_3", seenQueries[2])
	}
}

func TestPublishReportsAppStoreFinance(t *testing.T) {
	const wantTSV = "Start Date\tEnd Date\tProceeds\n02/01/2026\t02/28/2026\t123.45\n"
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/financeReports" {
			t.Fatalf("unexpected path %s", r.URL.Path)
		}
		q := r.URL.Query()
		if q.Get("filter[vendorNumber]") != "88001234" ||
			q.Get("filter[reportType]") != "FINANCIAL" ||
			q.Get("filter[regionCode]") != "ZZ" ||
			q.Get("filter[reportDate]") != "2026-02" {
			t.Fatalf("unexpected finance query: %v", q)
		}
		_, _ = w.Write(gzipBytes(t, []byte(wantTSV)))
	}))
	defer srv.Close()

	outFile := filepath.Join(t.TempDir(), "feb-finance.tsv")
	err := runPublishReports(t.Context(), publishReportsOptions{
		store:          "appstore",
		report:         "finance",
		vendor:         "88001234",
		date:           "2026-02",
		output:         outFile,
		appStoreClient: newTestASCClient(srv),
	}, "")
	if err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(outFile)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != wantTSV {
		t.Errorf("finance file = %q, want %q", string(got), wantTSV)
	}

	// FINANCE_DETAIL rejects non-Z1 region before touching network.
	err = runPublishReports(t.Context(), publishReportsOptions{
		store:          "appstore",
		report:         "finance",
		vendor:         "88001234",
		reportType:     "FINANCE_DETAIL",
		region:         "US",
		date:           "2026-02",
		appStoreClient: newTestASCClient(srv),
	}, "")
	if err == nil || !strings.Contains(err.Error(), "FINANCE_DETAIL requires -region Z1") {
		t.Fatalf("err = %v, want Z1 validation error", err)
	}
}

func TestPublishReportsAppStoreAnalyticsCreateThenDownload(t *testing.T) {
	const segCSV = "Date,App Name,Sessions\n2026-03-01,Demo,99\n"
	segGZ := gzipBytes(t, []byte(segCSV))
	segSum := md5.Sum(segGZ)
	segChecksum := hex.EncodeToString(segSum[:])

	var presignedAuthSeen string
	cdnSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		presignedAuthSeen = r.Header.Get("Authorization")
		_, _ = w.Write(segGZ)
	}))
	defer cdnSrv.Close()

	var requestExists bool
	var instancesReady bool
	var postCount int

	apiSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer test-asc-jwt" {
			t.Errorf("missing ASC auth on %s", r.URL.Path)
		}
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/v1/apps":
			if r.URL.Query().Get("filter[bundleId]") != "dev.nsgo.demo" {
				t.Fatalf("unexpected bundle filter: %v", r.URL.Query())
			}
			fmt.Fprint(w, `{"data":[{"type":"apps","id":"64001","attributes":{"bundleId":"dev.nsgo.demo"}}]}`)
		case r.Method == http.MethodGet && r.URL.Path == "/v1/apps/64001/analyticsReportRequests":
			if !requestExists {
				// Return an inactive request to confirm stopped requests are ignored.
				fmt.Fprint(w, `{"data":[{"type":"analyticsReportRequests","id":"req-old","attributes":{"accessType":"ONGOING","stoppedDueToInactivity":true}}]}`)
				return
			}
			fmt.Fprint(w, `{"data":[{"type":"analyticsReportRequests","id":"req-1","attributes":{"accessType":"ONGOING","stoppedDueToInactivity":false}}]}`)
		case r.Method == http.MethodPost && r.URL.Path == "/v1/analyticsReportRequests":
			postCount++
			requestExists = true
			w.WriteHeader(http.StatusCreated)
			fmt.Fprint(w, `{"data":{"type":"analyticsReportRequests","id":"req-1","attributes":{"accessType":"ONGOING"}}}`)
		case r.Method == http.MethodGet && r.URL.Path == "/v1/analyticsReportRequests/req-1/reports":
			if !instancesReady {
				fmt.Fprint(w, `{"data":[]}`)
				return
			}
			fmt.Fprint(w, `{"data":[{"type":"analyticsReports","id":"rep-1","attributes":{"name":"App Usage","category":"APP_USAGE"}}]}`)
		case r.Method == http.MethodGet && r.URL.Path == "/v1/analyticsReports/rep-1/instances":
			fmt.Fprint(w, `{"data":[{"type":"analyticsReportInstances","id":"inst-1","attributes":{"processingDate":"2026-02-28","granularity":"DAILY"}},{"type":"analyticsReportInstances","id":"inst-2","attributes":{"processingDate":"2026-03-01","granularity":"DAILY"}}]}`)
		case r.Method == http.MethodGet && r.URL.Path == "/v1/analyticsReportInstances/inst-2/segments":
			fmt.Fprintf(w, `{"data":[{"type":"analyticsReportSegments","id":"seg-1","attributes":{"url":%q,"sizeInBytes":%d,"checksum":%q}}]}`, cdnSrv.URL+"/seg-1.gz", len(segGZ), segChecksum)
		default:
			t.Fatalf("unexpected request: %s %s", r.Method, r.URL.String())
		}
	}))
	defer apiSrv.Close()

	// First run: creates the analytics report request and reports pending.
	var stdout bytes.Buffer
	err := runPublishReports(t.Context(), publishReportsOptions{
		store:          "appstore",
		report:         "analytics",
		app:            "dev.nsgo.demo",
		jsonOutput:     true,
		appStoreClient: newTestASCClient(apiSrv),
		stdout:         &stdout,
	}, "")
	if err != nil {
		t.Fatal(err)
	}
	var first reportOutputResult
	if err := json.Unmarshal(stdout.Bytes(), &first); err != nil {
		t.Fatal(err)
	}
	if !first.RequestCreated || !first.Pending || first.RequestID != "req-1" {
		t.Fatalf("first run result = %+v, want created+pending req-1", first)
	}
	if postCount != 1 {
		t.Fatalf("postCount = %d, want 1", postCount)
	}

	// Second run: reuses existing request (no second POST), downloads latest instance segment.
	instancesReady = true
	stdout.Reset()
	outDir := t.TempDir()
	err = runPublishReports(t.Context(), publishReportsOptions{
		store:          "appstore",
		report:         "analytics",
		app:            "64001",
		output:         outDir,
		jsonOutput:     true,
		appStoreClient: newTestASCClient(apiSrv),
		stdout:         &stdout,
	}, "")
	if err != nil {
		t.Fatal(err)
	}
	if postCount != 1 {
		t.Fatalf("postCount = %d after reuse, want 1", postCount)
	}
	if presignedAuthSeen != "" {
		t.Errorf("presigned segment request leaked Authorization header %q", presignedAuthSeen)
	}
	var second reportOutputResult
	if err := json.Unmarshal(stdout.Bytes(), &second); err != nil {
		t.Fatal(err)
	}
	if second.RequestCreated || second.Pending || len(second.Files) != 1 {
		t.Fatalf("second run result = %+v, want reused request with 1 file", second)
	}
	got, err := os.ReadFile(second.Files[0].Path)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != segCSV {
		t.Errorf("analytics CSV = %q, want %q", string(got), segCSV)
	}
}

func TestPublishReportsAppStoreAnalyticsConflictAndChecksumMismatch(t *testing.T) {
	// 1) 409 Conflict on POST re-lists and reuses existing request.
	listCalls := 0
	conflictSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/v1/apps/99/analyticsReportRequests":
			listCalls++
			if listCalls == 1 {
				fmt.Fprint(w, `{"data":[]}`)
				return
			}
			fmt.Fprint(w, `{"data":[{"type":"analyticsReportRequests","id":"req-race","attributes":{"accessType":"ONGOING"}}]}`)
		case r.Method == http.MethodPost && r.URL.Path == "/v1/analyticsReportRequests":
			w.WriteHeader(http.StatusConflict)
			fmt.Fprint(w, `{"errors":[{"status":"409","code":"ENTITY_ERROR.RELATIONSHIP.INVALID","detail":"already exists"}]}`)
		case r.Method == http.MethodGet && r.URL.Path == "/v1/analyticsReportRequests/req-race/reports":
			fmt.Fprint(w, `{"data":[]}`)
		default:
			t.Fatalf("unexpected %s %s", r.Method, r.URL.Path)
		}
	}))
	defer conflictSrv.Close()

	var stdout bytes.Buffer
	err := runPublishReports(t.Context(), publishReportsOptions{
		store:          "appstore",
		report:         "analytics",
		app:            "99",
		jsonOutput:     true,
		appStoreClient: newTestASCClient(conflictSrv),
		stdout:         &stdout,
	}, "")
	if err != nil {
		t.Fatal(err)
	}
	var res reportOutputResult
	if err := json.Unmarshal(stdout.Bytes(), &res); err != nil {
		t.Fatal(err)
	}
	if res.RequestID != "req-race" || res.RequestCreated {
		t.Fatalf("conflict recovery got %+v, want reused req-race", res)
	}

	// 2) MD5 checksum mismatch fails cleanly.
	badCDN := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write(gzipBytes(t, []byte("corrupted")))
	}))
	defer badCDN.Close()

	badAPI := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/v1/apps/99/analyticsReportRequests":
			fmt.Fprint(w, `{"data":[{"type":"analyticsReportRequests","id":"req-1","attributes":{"accessType":"ONGOING"}}]}`)
		case "/v1/analyticsReportRequests/req-1/reports":
			fmt.Fprint(w, `{"data":[{"type":"analyticsReports","id":"rep-1","attributes":{"name":"Crash Logs"}}]}`)
		case "/v1/analyticsReports/rep-1/instances":
			fmt.Fprint(w, `{"data":[{"type":"analyticsReportInstances","id":"inst-1","attributes":{"processingDate":"2026-03-01"}}]}`)
		case "/v1/analyticsReportInstances/inst-1/segments":
			fmt.Fprintf(w, `{"data":[{"type":"analyticsReportSegments","id":"seg-1","attributes":{"url":%q,"checksum":"00000000000000000000000000000000"}}]}`, badCDN.URL+"/bad.gz")
		}
	}))
	defer badAPI.Close()

	err = runPublishReports(t.Context(), publishReportsOptions{
		store:          "appstore",
		report:         "analytics",
		app:            "99",
		output:         t.TempDir(),
		appStoreClient: newTestASCClient(badAPI),
	}, "")
	if err == nil || !strings.Contains(err.Error(), "MD5 checksum mismatch") {
		t.Fatalf("err = %v, want MD5 checksum mismatch", err)
	}
}

func TestPublishReportsGooglePlayEarningsMonthly(t *testing.T) {
	const wantCSV = "Description,Transaction Date,Amount (Merchant Currency)\nOrder 1,2026-02-15,9.99\n"
	zipPayload := zipFiles(t, map[string][]byte{
		"PlayApps_202602.csv": utf16LEWithBOM(wantCSV),
	})

	var sawEscapedDownloadPath string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer test-gcs-token" {
			t.Errorf("missing bearer auth: %q", r.Header.Get("Authorization"))
		}
		if r.URL.Path == "/storage/v1/b/pubsite_prod_rev_98765/o" {
			if r.URL.Query().Get("prefix") != "earnings/" {
				t.Fatalf("prefix = %q, want earnings/", r.URL.Query().Get("prefix"))
			}
			if r.URL.Query().Get("pageToken") == "" {
				// Page 1 contains an unrelated month whose merchant ID embeds "202602".
				fmt.Fprint(w, `{"items":[{"name":"earnings/earnings_202601_520260299.zip","size":"100"}],"nextPageToken":"p2"}`)
				return
			}
			fmt.Fprint(w, `{"items":[{"name":"earnings/earnings_202602_520260299.zip","size":"200"}]}`)
			return
		}
		if r.URL.Query().Get("alt") == "media" {
			sawEscapedDownloadPath = r.URL.EscapedPath()
			_, _ = w.Write(zipPayload)
			return
		}
		t.Fatalf("unexpected GCS request: %s %s", r.Method, r.URL.String())
	}))
	defer srv.Close()

	outDir := t.TempDir()
	var stdout bytes.Buffer
	err := runPublishReports(t.Context(), publishReportsOptions{
		store:             "play",
		report:            "earnings",
		bucket:            "gs://pubsite_prod_rev_98765/earnings/",
		date:              "2026-02",
		output:            outDir,
		jsonOutput:        true,
		playStorageClient: newTestGCSClient(srv),
		stdout:            &stdout,
	}, "")
	if err != nil {
		t.Fatal(err)
	}

	const wantEscaped = "/storage/v1/b/pubsite_prod_rev_98765/o/earnings%2Fearnings_202602_520260299.zip"
	if sawEscapedDownloadPath != wantEscaped {
		t.Errorf("escaped download path = %q, want %q", sawEscapedDownloadPath, wantEscaped)
	}

	var res reportOutputResult
	if err := json.Unmarshal(stdout.Bytes(), &res); err != nil {
		t.Fatal(err)
	}
	if res.Store != "play" || res.Report != "earnings" || res.Bucket != "pubsite_prod_rev_98765" || len(res.Files) != 1 {
		t.Fatalf("unexpected Play result: %+v", res)
	}
	got, err := os.ReadFile(res.Files[0].Path)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != wantCSV {
		t.Errorf("decoded Play earnings CSV = %q, want %q", string(got), wantCSV)
	}
}

func TestPublishReportsGooglePlayMultiCSVZipAndRawZip(t *testing.T) {
	zipPayload := zipFiles(t, map[string][]byte{
		"part1.csv": []byte("a,b\n1,2\n"),
		"part2.csv": []byte("a,b\n3,4\n"),
	})
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/storage/v1/b/pubsite_prod_rev_111/o" {
			fmt.Fprint(w, `{"items":[{"name":"sales/salesreport_202602.zip","size":"300"}]}`)
			return
		}
		_, _ = w.Write(zipPayload)
	}))
	defer srv.Close()

	// Directory output unpacks both CSVs.
	outDir := t.TempDir()
	var stdout bytes.Buffer
	err := runPublishReports(t.Context(), publishReportsOptions{
		store:             "play",
		report:            "sales",
		developerID:       "111",
		date:              "2026-02",
		output:            outDir,
		jsonOutput:        true,
		playStorageClient: newTestGCSClient(srv),
		stdout:            &stdout,
	}, "")
	if err != nil {
		t.Fatal(err)
	}
	var res reportOutputResult
	if err := json.Unmarshal(stdout.Bytes(), &res); err != nil {
		t.Fatal(err)
	}
	if len(res.Files) != 2 {
		t.Fatalf("got %d files, want 2", len(res.Files))
	}

	// Explicit .zip output saves raw archive without unpacking.
	rawZip := filepath.Join(t.TempDir(), "sales.zip")
	err = runPublishReports(t.Context(), publishReportsOptions{
		store:             "play",
		report:            "sales",
		developerID:       "111",
		date:              "2026-02",
		output:            rawZip,
		playStorageClient: newTestGCSClient(srv),
	}, "")
	if err != nil {
		t.Fatal(err)
	}
	saved, err := os.ReadFile(rawZip)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(saved, zipPayload) {
		t.Error("raw .zip output did not preserve archive bytes")
	}

	// Stdout rejects multi-file archive cleanly.
	err = runPublishReports(t.Context(), publishReportsOptions{
		store:             "play",
		report:            "sales",
		developerID:       "111",
		date:              "2026-02",
		output:            "-",
		playStorageClient: newTestGCSClient(srv),
	}, "")
	if err == nil || !strings.Contains(err.Error(), "produced 2 files") {
		t.Fatalf("err = %v, want multi-file stdout refusal", err)
	}
}

func TestPublishReportsGooglePlayStatsAndList(t *testing.T) {
	const installsCSV = "Date,Package Name,Daily Device Installs\n2026-02-01,dev.nsgo.demo,15\n"
	gzUTF16 := gzipBytes(t, utf16LEWithBOM(installsCSV))

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/storage/v1/b/pubsite_prod_rev_42/o" {
			prefix := r.URL.Query().Get("prefix")
			switch prefix {
			case "stats/installs/installs_dev.nsgo.demo_202602":
				fmt.Fprint(w, `{"items":[
					{"name":"stats/installs/installs_dev.nsgo.demo_202602_overview.csv","size":"120","updated":"2026-03-02T00:00:00Z"},
					{"name":"stats/installs/installs_dev.nsgo.demo_202602_country.csv","size":"240","updated":"2026-03-02T00:00:00Z"}
				]}`)
			default:
				t.Fatalf("unexpected prefix %q", prefix)
			}
			return
		}
		if r.URL.Query().Get("alt") == "media" {
			_, _ = w.Write(gzUTF16)
			return
		}
		t.Fatalf("unexpected request %s", r.URL.String())
	}))
	defer srv.Close()

	// Download installs stats report to stdout (gzip + UTF-16LE -> UTF-8).
	var stdout bytes.Buffer
	err := runPublishReports(t.Context(), publishReportsOptions{
		store:             "play",
		report:            "installs",
		bucket:            "pubsite_prod_rev_42",
		pkg:               "dev.nsgo.demo",
		date:              "2026-02",
		output:            "-",
		playStorageClient: newTestGCSClient(srv),
		stdout:            &stdout,
	}, "")
	if err != nil {
		t.Fatal(err)
	}
	if stdout.String() != installsCSV {
		t.Errorf("installs CSV = %q, want %q", stdout.String(), installsCSV)
	}

	// Missing dimension lists available dimensions.
	err = runPublishReports(t.Context(), publishReportsOptions{
		store:             "play",
		report:            "installs",
		bucket:            "pubsite_prod_rev_42",
		pkg:               "dev.nsgo.demo",
		date:              "2026-02",
		dimension:         "carrier",
		playStorageClient: newTestGCSClient(srv),
	}, "")
	if err == nil || !strings.Contains(err.Error(), "available dimensions: country, overview") {
		t.Fatalf("err = %v, want available dimensions hint", err)
	}

	// -list returns JSON listing without downloading objects.
	stdout.Reset()
	err = runPublishReports(t.Context(), publishReportsOptions{
		store:             "play",
		report:            "installs",
		bucket:            "pubsite_prod_rev_42",
		pkg:               "dev.nsgo.demo",
		date:              "2026-02",
		list:              true,
		jsonOutput:        true,
		playStorageClient: newTestGCSClient(srv),
		stdout:            &stdout,
	}, "")
	if err != nil {
		t.Fatal(err)
	}
	var listed reportOutputResult
	if err := json.Unmarshal(stdout.Bytes(), &listed); err != nil {
		t.Fatal(err)
	}
	if len(listed.Available) != 2 {
		t.Fatalf("got %d available objects, want 2", len(listed.Available))
	}
}

func TestPublishReportsPlayServiceAccountUsesReadOnlyStorageScope(t *testing.T) {
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	pkcs8, err := x509.MarshalPKCS8PrivateKey(key)
	if err != nil {
		t.Fatal(err)
	}
	pemKey := string(pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: pkcs8}))

	var sawScope string
	tokenSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Fatal(err)
		}
		assertion := r.Form.Get("assertion")
		parts := strings.Split(assertion, ".")
		if len(parts) != 3 {
			t.Fatalf("invalid JWT: %q", assertion)
		}
		claimsRaw, err := base64.RawURLEncoding.DecodeString(parts[1])
		if err != nil {
			t.Fatal(err)
		}
		var claims struct {
			Scope string `json:"scope"`
		}
		if err := json.Unmarshal(claimsRaw, &claims); err != nil {
			t.Fatal(err)
		}
		sawScope = claims.Scope
		fmt.Fprint(w, `{"access_token":"scoped-tok","expires_in":3600}`)
	}))
	defer tokenSrv.Close()

	saJSON, err := json.Marshal(googleServiceAccount{
		ClientEmail: "reports@example.iam.gserviceaccount.com",
		PrivateKey:  pemKey,
		TokenURI:    tokenSrv.URL,
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv(googlePlayServiceAccountEnvVar, string(saJSON))

	client, err := googlePlayClientFromEnvWithScope(t.Context(), tokenSrv.URL, googlePlayReportsScope, tokenSrv.Client())
	if err != nil {
		t.Fatal(err)
	}
	tok, err := client.tokenFunc(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	if tok != "scoped-tok" {
		t.Fatalf("token = %q, want scoped-tok", tok)
	}
	if sawScope != googlePlayReportsScope {
		t.Errorf("OAuth scope = %q, want %q", sawScope, googlePlayReportsScope)
	}
}

func TestPublishReportsMissingAccessGuidance(t *testing.T) {
	t.Setenv(appStoreVendorEnvVar, "")
	t.Setenv(ascVendorEnvVar, "")
	t.Setenv(playReportsBucketEnvVar, "")
	t.Setenv(playDeveloperIDEnvVar, "")

	t.Run("missing App Store vendor number", func(t *testing.T) {
		err := runPublishReports(t.Context(), publishReportsOptions{
			store:  "appstore",
			report: "sales",
		}, "")
		if err == nil || !strings.Contains(err.Error(), "NSGO_APP_STORE_VENDOR_NUMBER") || !strings.Contains(err.Error(), "Payments and Financial Reports") {
			t.Fatalf("err = %v, want vendor number guidance", err)
		}
	})

	t.Run("App Store 403 sales permission guidance", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusForbidden)
			fmt.Fprint(w, `{"errors":[{"status":"403","code":"FORBIDDEN_ERROR","detail":"insufficient role"}]}`)
		}))
		defer srv.Close()

		err := runPublishReports(t.Context(), publishReportsOptions{
			store:          "appstore",
			report:         "sales",
			vendor:         "12345",
			date:           "2026-03-01",
			appStoreClient: newTestASCClient(srv),
		}, "")
		if err == nil || !strings.Contains(err.Error(), "Sales, Finance, Admin or Account Holder") || !strings.Contains(err.Error(), "Users and Access") {
			t.Fatalf("err = %v, want App Store role guidance", err)
		}
	})

	t.Run("missing Google Play bucket", func(t *testing.T) {
		err := runPublishReports(t.Context(), publishReportsOptions{
			store:  "play",
			report: "earnings",
			date:   "2026-02",
		}, "")
		if err == nil || !strings.Contains(err.Error(), "NSGO_PLAY_REPORTS_BUCKET") || !strings.Contains(err.Error(), "Play Console -> Download reports") {
			t.Fatalf("err = %v, want Play bucket guidance", err)
		}
	})

	t.Run("Google Play 403 bucket permission guidance", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusForbidden)
			fmt.Fprint(w, `{"error":{"code":403,"message":"Access denied."}}`)
		}))
		defer srv.Close()

		err := runPublishReports(t.Context(), publishReportsOptions{
			store:             "play",
			report:            "earnings",
			bucket:            "pubsite_prod_rev_12345",
			date:              "2026-02",
			playStorageClient: newTestGCSClient(srv),
		}, "")
		if err == nil || !strings.Contains(err.Error(), "View app information and download bulk reports (read-only)") || !strings.Contains(err.Error(), "Users and permissions -> Account permissions") {
			t.Fatalf("err = %v, want Play permission guidance", err)
		}
	})

	t.Run("Google Play 404 missing bucket guidance", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusNotFound)
			fmt.Fprint(w, `{"error":{"code":404,"message":"Not Found"}}`)
		}))
		defer srv.Close()

		err := runPublishReports(t.Context(), publishReportsOptions{
			store:             "play",
			report:            "earnings",
			bucket:            "pubsite_prod_rev_99999",
			date:              "2026-02",
			playStorageClient: newTestGCSClient(srv),
		}, "")
		if err == nil || !strings.Contains(err.Error(), "was not found") || !strings.Contains(err.Error(), "Play Console -> Download reports") {
			t.Fatalf("err = %v, want Play bucket not found guidance", err)
		}
	})
}

func TestPublishReportsFlagValidation(t *testing.T) {
	for _, tc := range []struct {
		name string
		opts publishReportsOptions
		want string
	}{
		{"missing store", publishReportsOptions{report: "sales"}, "-store is required"},
		{"bad store", publishReportsOptions{store: "steam", report: "sales"}, "unknown -store"},
		{"missing report", publishReportsOptions{store: "appstore"}, "-report is required"},
		{"stdout with json", publishReportsOptions{store: "appstore", report: "sales", output: "-", jsonOutput: true}, "cannot be combined with -json"},
		{"output with list", publishReportsOptions{store: "play", report: "earnings", output: "out", list: true}, "cannot be used with -list"},
		{"play flag on appstore", publishReportsOptions{store: "appstore", report: "sales", bucket: "b"}, "apply only to -store play"},
		{"appstore flag on play", publishReportsOptions{store: "play", report: "earnings", vendor: "1"}, "apply only to -store appstore"},
		{"bad weekly weekday", publishReportsOptions{store: "appstore", report: "sales", vendor: "1", frequency: "WEEKLY", date: "2026-03-04"}, "Sunday end date"},
		{"bad play month", publishReportsOptions{store: "play", report: "earnings", bucket: "pubsite_prod_rev_1", date: "2026-13"}, "expected YYYY-MM"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			err := runPublishReports(t.Context(), tc.opts, "")
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("err = %v, want substring %q", err, tc.want)
			}
		})
	}
}

func TestPublishReportsAppStoreAnalyticsListAndPlayReviewsAndProjectContext(t *testing.T) {
	// 1) App Store analytics -list returns report instances without downloading segments.
	ascSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/v1/apps/777/analyticsReportRequests":
			fmt.Fprint(w, `{"data":[{"type":"analyticsReportRequests","id":"req-7","attributes":{"accessType":"ONGOING"}}]}`)
		case "/v1/analyticsReportRequests/req-7/reports":
			fmt.Fprint(w, `{"data":[{"type":"analyticsReports","id":"rep-7","attributes":{"name":"App Downloads Standard","category":"APP_STORE_ENGAGEMENT"}}]}`)
		case "/v1/analyticsReports/rep-7/instances":
			fmt.Fprint(w, `{"data":[{"type":"analyticsReportInstances","id":"inst-7","attributes":{"processingDate":"2026-03-01","granularity":"DAILY"}}]}`)
		default:
			t.Fatalf("unexpected request during -list: %s", r.URL.Path)
		}
	}))
	defer ascSrv.Close()

	var stdout bytes.Buffer
	err := runPublishReports(t.Context(), publishReportsOptions{
		store:          "appstore",
		report:         "analytics",
		app:            "777",
		list:           true,
		appStoreClient: newTestASCClient(ascSrv),
		stdout:         &stdout,
	}, "")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(stdout.String(), "App Downloads Standard") || !strings.Contains(stdout.String(), "2026-03-01") {
		t.Errorf("analytics list output = %q", stdout.String())
	}

	// 2) Google Play reviews report resolves package from nsgo.yaml and decodes UTF-16BE + UTF-8 BOM.
	projectDir := t.TempDir()
	if err := os.WriteFile(filepath.Join(projectDir, "nsgo.yaml"), []byte("name: Demo\nid: dev.nsgo.reviews\nversion: 1.0.0\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	const reviewCSV = "Package Name,Star Rating\ndev.nsgo.reviews,5\n"
	utf16BE := func(s string) []byte {
		u := utf16.Encode([]rune(s))
		out := make([]byte, 2+len(u)*2)
		out[0], out[1] = 0xfe, 0xff
		for i, c := range u {
			binary.BigEndian.PutUint16(out[2+i*2:], c)
		}
		return out
	}
	playSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/storage/v1/b/pubsite_prod_rev_7/o" {
			if got := r.URL.Query().Get("prefix"); got != "reviews/reviews_dev.nsgo.reviews_202602" {
				t.Fatalf("prefix = %q", got)
			}
			fmt.Fprint(w, `{"items":[{"name":"reviews/reviews_dev.nsgo.reviews_202602.csv","size":"80"}]}`)
			return
		}
		_, _ = w.Write(utf16BE(reviewCSV))
	}))
	defer playSrv.Close()

	stdout.Reset()
	err = runPublishReports(t.Context(), publishReportsOptions{
		store:             "play",
		report:            "reviews",
		bucket:            "pubsite_prod_rev_7",
		date:              "2026-02",
		output:            "-",
		playStorageClient: newTestGCSClient(playSrv),
		stdout:            &stdout,
	}, projectDir)
	if err != nil {
		t.Fatal(err)
	}
	if stdout.String() != reviewCSV {
		t.Errorf("reviews CSV = %q, want %q", stdout.String(), reviewCSV)
	}

	// Verify UTF-8 BOM stripping directly as well.
	bomCSV := append([]byte{0xef, 0xbb, 0xbf}, []byte("col\n1\n")...)
	if got := string(decodeBOMText(bomCSV)); got != "col\n1\n" {
		t.Errorf("UTF-8 BOM decode = %q, want %q", got, "col\n1\n")
	}
}
