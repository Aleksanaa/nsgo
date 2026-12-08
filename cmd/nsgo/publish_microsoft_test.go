package main

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"
)

const (
	testMSAppID        = "9NBLGGH4R315"
	testMSIdentity     = "12345Example.OrbitNotes"
	testMSPublisher    = "CN=11111111-2222-3333-4444-555555555555"
	testMSFlightID     = "cd2e368a-0da5-4026-9f34-0e7934bc6f23"
	testMSTenantID     = "aaaaaaaa-bbbb-cccc-dddd-eeeeeeeeeeee"
	testMSClientID     = "client-id-123"
	testMSClientSecret = "super-secret-value-xyz"
)

// fakeMicrosoftStoreServer simulates Microsoft Entra ID OAuth2, Partner Center
// Submission API v1.0 (apps, flights, submissions, status polling), and Azure Blob SAS upload.
type fakeMicrosoftStoreServer struct {
	t   *testing.T
	srv *httptest.Server

	mu sync.Mutex

	// State
	appID               string
	publishedAppSub     map[string]any
	pendingAppSub       map[string]any
	flights             []microsoftFlight
	publishedFlightSubs map[string]map[string]any
	pendingFlightSubs   map[string]map[string]any
	submissions         map[string]map[string]any
	statusSequence      map[string][]microsoftSubmissionStatus
	statusCalls         map[string]int
	nextSubNum          int

	// Failure injection
	failPutStatus    int
	failBlobStatus   int
	failCommitStatus int

	// Recorded telemetry
	tokenRequests  int
	mutations      []string
	deletedSubs    []string
	uploadedZips   map[string]map[string][]byte // submissionID -> zipEntry -> bytes
	lastPutSub     map[string]any
	blobAuthHeader string
	blobTypeHeader string
}

func newFakeMicrosoftStoreServer(t *testing.T) *fakeMicrosoftStoreServer {
	t.Helper()
	f := &fakeMicrosoftStoreServer{
		t:                   t,
		appID:               testMSAppID,
		publishedFlightSubs: map[string]map[string]any{},
		pendingFlightSubs:   map[string]map[string]any{},
		submissions:         map[string]map[string]any{},
		statusSequence:      map[string][]microsoftSubmissionStatus{},
		statusCalls:         map[string]int{},
		uploadedZips:        map[string]map[string][]byte{},
		nextSubNum:          100,
	}
	f.srv = httptest.NewServer(http.HandlerFunc(f.handle))
	t.Cleanup(f.srv.Close)
	return f
}

func (f *fakeMicrosoftStoreServer) client() *microsoftStoreClient {
	c := newMicrosoftStoreClientWithCredentials(
		testMSTenantID,
		testMSClientID,
		testMSClientSecret,
		f.srv.URL,
		f.srv.URL,
		f.srv.Client(),
	)
	c.pollInterval = time.Millisecond
	c.pollTimeout = 5 * time.Second
	return c
}

func (f *fakeMicrosoftStoreServer) resetTelemetry() {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.mutations = nil
	f.deletedSubs = nil
}

func (f *fakeMicrosoftStoreServer) mutationCount() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return len(f.mutations)
}

func cloneJSONMap(m map[string]any) map[string]any {
	if m == nil {
		return nil
	}
	raw, _ := json.Marshal(m)
	var out map[string]any
	_ = json.Unmarshal(raw, &out)
	return out
}

func (f *fakeMicrosoftStoreServer) handle(w http.ResponseWriter, r *http.Request) {
	// 1. OAuth2 token endpoint
	if r.Method == http.MethodPost && r.URL.Path == "/"+testMSTenantID+"/oauth2/token" {
		if err := r.ParseForm(); err != nil {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		if r.Form.Get("grant_type") != "client_credentials" ||
			r.Form.Get("client_id") != testMSClientID ||
			r.Form.Get("client_secret") != testMSClientSecret ||
			r.Form.Get("resource") != microsoftStoreResource {
			w.WriteHeader(http.StatusUnauthorized)
			_, _ = io.WriteString(w, `{"error":"invalid_client","error_description":"bad credentials"}`)
			return
		}
		f.mu.Lock()
		f.tokenRequests++
		f.mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{"token_type":"Bearer","expires_in":"3599","access_token":"fake-ms-token"}`)
		return
	}

	// 2. Azure Blob SAS upload endpoint (no Authorization header allowed!)
	if strings.HasPrefix(r.URL.Path, "/blob/") {
		f.mu.Lock()
		f.mutations = append(f.mutations, r.Method+" "+r.URL.Path)
		f.blobAuthHeader = r.Header.Get("Authorization")
		f.blobTypeHeader = r.Header.Get("x-ms-blob-type")
		failStatus := f.failBlobStatus
		f.mu.Unlock()

		if r.Method != http.MethodPut {
			w.WriteHeader(http.StatusMethodNotAllowed)
			return
		}
		if r.Header.Get("Authorization") != "" {
			w.WriteHeader(http.StatusBadRequest)
			_, _ = io.WriteString(w, "unexpected Authorization header on SAS URL")
			return
		}
		if r.Header.Get("x-ms-blob-type") != "BlockBlob" {
			w.WriteHeader(http.StatusBadRequest)
			_, _ = io.WriteString(w, "missing x-ms-blob-type: BlockBlob")
			return
		}
		if failStatus != 0 {
			w.WriteHeader(failStatus)
			_, _ = io.WriteString(w, "blob storage unavailable")
			return
		}
		body, err := io.ReadAll(r.Body)
		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		if r.ContentLength != int64(len(body)) {
			w.WriteHeader(http.StatusBadRequest)
			_, _ = io.WriteString(w, "content-length mismatch")
			return
		}
		zr, err := zip.NewReader(bytes.NewReader(body), int64(len(body)))
		if err != nil {
			w.WriteHeader(http.StatusBadRequest)
			_, _ = io.WriteString(w, "invalid zip: "+err.Error())
			return
		}
		entries := map[string][]byte{}
		for _, zf := range zr.File {
			rc, err := zf.Open()
			if err != nil {
				w.WriteHeader(http.StatusInternalServerError)
				return
			}
			data, _ := io.ReadAll(rc)
			rc.Close()
			entries[zf.Name] = data
		}
		subID := strings.TrimPrefix(r.URL.Path, "/blob/")
		f.mu.Lock()
		f.uploadedZips[subID] = entries
		f.mu.Unlock()
		w.WriteHeader(http.StatusCreated)
		return
	}

	// 3. Partner Center API endpoints (require Bearer token)
	if r.Header.Get("Authorization") != "Bearer fake-ms-token" {
		w.WriteHeader(http.StatusUnauthorized)
		_, _ = io.WriteString(w, `{"code":"Unauthorized","message":"missing or invalid token"}`)
		return
	}

	f.mu.Lock()
	defer f.mu.Unlock()
	if r.Method != http.MethodGet {
		f.mutations = append(f.mutations, r.Method+" "+r.URL.Path)
	}

	appPrefix := "/v1.0/my/applications/" + f.appID
	if !strings.HasPrefix(r.URL.Path, appPrefix) {
		w.WriteHeader(http.StatusNotFound)
		_, _ = io.WriteString(w, `{"code":"EntityNotFound","message":"application not found"}`)
		return
	}
	rest := strings.TrimPrefix(r.URL.Path, appPrefix)

	switch {
	case r.Method == http.MethodGet && rest == "":
		resp := microsoftApplication{
			ID:          f.appID,
			PrimaryName: "Orbit Notes",
		}
		if f.publishedAppSub != nil {
			id := stringField(f.publishedAppSub, "id")
			resp.LastPublishedApplicationSub = &microsoftResourceLink{ID: id}
		}
		if f.pendingAppSub != nil {
			id := stringField(f.pendingAppSub, "id")
			resp.PendingApplicationSubmission = &microsoftResourceLink{ID: id}
		}
		writeJSON(w, resp)

	case r.Method == http.MethodGet && rest == "/listflights":
		// Support 2-page pagination when > 1 flight exists.
		page := r.URL.Query().Get("page")
		if len(f.flights) > 1 && page == "" {
			writeJSON(w, map[string]any{
				"value":     f.flights[:1],
				"@nextLink": f.srv.URL + appPrefix + "/listflights?page=2",
			})
			return
		}
		if len(f.flights) > 1 && page == "2" {
			writeJSON(w, map[string]any{"value": f.flights[1:]})
			return
		}
		writeJSON(w, map[string]any{"value": f.flights})

	case rest == "/submissions" && r.Method == http.MethodPost:
		if f.pendingAppSub != nil {
			w.WriteHeader(http.StatusConflict)
			_, _ = io.WriteString(w, `{"code":"InvalidOperation","message":"a pending submission already exists"}`)
			return
		}
		sub := f.createSubmissionLocked("", f.publishedAppSub)
		f.pendingAppSub = sub
		writeJSON(w, sub)

	case strings.HasPrefix(rest, "/submissions/"):
		f.handleSubmissionPathLocked(w, r, "", strings.TrimPrefix(rest, "/submissions/"))

	case strings.HasPrefix(rest, "/flights/"):
		tail := strings.TrimPrefix(rest, "/flights/")
		flightID, subTail, ok := strings.Cut(tail, "/submissions")
		if !ok {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		if subTail == "" && r.Method == http.MethodPost {
			if f.pendingFlightSubs[flightID] != nil {
				w.WriteHeader(http.StatusConflict)
				_, _ = io.WriteString(w, `{"code":"InvalidOperation","message":"a pending flight submission already exists"}`)
				return
			}
			sub := f.createSubmissionLocked(flightID, f.publishedFlightSubs[flightID])
			f.pendingFlightSubs[flightID] = sub
			f.updateFlightLinksLocked(flightID)
			writeJSON(w, sub)
			return
		}
		if after, ok := strings.CutPrefix(subTail, "/"); ok {
			f.handleSubmissionPathLocked(w, r, flightID, after)
			return
		}
		w.WriteHeader(http.StatusNotFound)

	default:
		w.WriteHeader(http.StatusNotFound)
		_, _ = io.WriteString(w, `{"code":"NotFound","message":"unknown route"}`)
	}
}

func (f *fakeMicrosoftStoreServer) createSubmissionLocked(flightID string, base map[string]any) map[string]any {
	f.nextSubNum++
	id := fmt.Sprintf("sub-%d", f.nextSubNum)
	sub := cloneJSONMap(base)
	if sub == nil {
		sub = map[string]any{}
	}
	sub["id"] = id
	if flightID != "" {
		sub["flightId"] = flightID
	}
	sub["status"] = "PendingCommit"
	sub["fileUploadUrl"] = f.srv.URL + "/blob/" + id + "?sv=2025&sig=secret-sas-signature"
	f.submissions[id] = sub
	return cloneJSONMap(sub)
}

func (f *fakeMicrosoftStoreServer) updateFlightLinksLocked(flightID string) {
	for i := range f.flights {
		if f.flights[i].FlightID != flightID {
			continue
		}
		if pub := f.publishedFlightSubs[flightID]; pub != nil {
			f.flights[i].LastPublishedFlightSub = &microsoftResourceLink{ID: stringField(pub, "id")}
		} else {
			f.flights[i].LastPublishedFlightSub = nil
		}
		if pend := f.pendingFlightSubs[flightID]; pend != nil {
			f.flights[i].PendingFlightSubmission = &microsoftResourceLink{ID: stringField(pend, "id")}
		} else {
			f.flights[i].PendingFlightSubmission = nil
		}
	}
}

func (f *fakeMicrosoftStoreServer) handleSubmissionPathLocked(w http.ResponseWriter, r *http.Request, flightID, tail string) {
	subID, action, _ := strings.Cut(tail, "/")
	sub := f.submissions[subID]
	if sub == nil {
		w.WriteHeader(http.StatusNotFound)
		_, _ = io.WriteString(w, `{"code":"EntityNotFound","message":"submission not found"}`)
		return
	}
	switch {
	case action == "" && r.Method == http.MethodGet:
		writeJSON(w, sub)

	case action == "" && r.Method == http.MethodPut:
		if f.failPutStatus != 0 {
			w.WriteHeader(f.failPutStatus)
			_, _ = io.WriteString(w, `{"code":"InvalidParameterValue","message":"invalid submission payload"}`)
			return
		}
		var updated map[string]any
		if err := json.NewDecoder(r.Body).Decode(&updated); err != nil {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		updated["id"] = subID
		f.submissions[subID] = updated
		f.lastPutSub = cloneJSONMap(updated)
		if flightID == "" {
			if f.pendingAppSub != nil && stringField(f.pendingAppSub, "id") == subID {
				f.pendingAppSub = updated
			}
		} else {
			if pend := f.pendingFlightSubs[flightID]; pend != nil && stringField(pend, "id") == subID {
				f.pendingFlightSubs[flightID] = updated
			}
		}
		writeJSON(w, updated)

	case action == "" && r.Method == http.MethodDelete:
		delete(f.submissions, subID)
		f.deletedSubs = append(f.deletedSubs, subID)
		if flightID == "" {
			if f.pendingAppSub != nil && stringField(f.pendingAppSub, "id") == subID {
				f.pendingAppSub = nil
			}
		} else {
			if pend := f.pendingFlightSubs[flightID]; pend != nil && stringField(pend, "id") == subID {
				delete(f.pendingFlightSubs, flightID)
				f.updateFlightLinksLocked(flightID)
			}
		}
		w.WriteHeader(http.StatusNoContent)

	case action == "commit" && r.Method == http.MethodPost:
		if f.failCommitStatus != 0 {
			w.WriteHeader(f.failCommitStatus)
			_, _ = io.WriteString(w, `{"code":"InvalidState","message":"cannot commit submission"}`)
			return
		}
		sub["status"] = "CommitStarted"
		// Simulate Partner Center ingesting PendingUpload packages and removing PendingDelete ones.
		pkgKey := "applicationPackages"
		if flightID != "" {
			pkgKey = "flightPackages"
		}
		f.finalizePackagesLocked(sub, pkgKey, subID)
		w.WriteHeader(http.StatusAccepted)
		writeJSON(w, map[string]any{"status": "CommitStarted"})

	case action == "status" && r.Method == http.MethodGet:
		seq := f.statusSequence[subID]
		if len(seq) == 0 {
			seq = f.statusSequence["*"]
		}
		if len(seq) == 0 {
			seq = []microsoftSubmissionStatus{
				{Status: "CommitStarted"},
				{Status: "PreProcessing"},
				{Status: "Certification"},
			}
		}
		idx := f.statusCalls[subID]
		f.statusCalls[subID] = idx + 1
		if idx >= len(seq) {
			idx = len(seq) - 1
		}
		st := seq[idx]
		sub["status"] = st.Status
		if st.Status == "Published" {
			if flightID == "" {
				f.publishedAppSub = sub
				f.pendingAppSub = nil
			} else {
				f.publishedFlightSubs[flightID] = sub
				delete(f.pendingFlightSubs, flightID)
				f.updateFlightLinksLocked(flightID)
			}
		}
		writeJSON(w, st)

	default:
		w.WriteHeader(http.StatusNotFound)
	}
}

func (f *fakeMicrosoftStoreServer) finalizePackagesLocked(sub map[string]any, pkgKey, subID string) {
	raw, _ := sub[pkgKey].([]any)
	var kept []any
	for _, item := range raw {
		m, ok := item.(map[string]any)
		if !ok {
			continue
		}
		if strings.EqualFold(stringField(m, "fileStatus"), "PendingDelete") {
			continue
		}
		if strings.EqualFold(stringField(m, "fileStatus"), "PendingUpload") {
			m["fileStatus"] = "Uploaded"
			if zipBytes := f.uploadedZips[subID][stringField(m, "fileName")]; len(zipBytes) > 0 {
				if ver, arch := readMSIXVersionArchFromBytes(zipBytes); ver != "" {
					m["version"] = ver
					if arch != "" {
						m["architecture"] = arch
					}
				}
			}
		}
		kept = append(kept, m)
	}
	if kept != nil {
		sub[pkgKey] = kept
	}
}

func readMSIXVersionArchFromBytes(data []byte) (string, string) {
	zr, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return "", ""
	}
	for _, f := range zr.File {
		name := strings.ToLower(strings.ReplaceAll(f.Name, `\`, "/"))
		if name == "appxmanifest.xml" || name == "appxmetadata/appxbundlemanifest.xml" {
			rc, err := f.Open()
			if err != nil {
				return "", ""
			}
			raw, _ := io.ReadAll(rc)
			rc.Close()
			tmp := string(raw)
			ver := extractXMLAttr(tmp, "Version")
			arch := extractXMLAttr(tmp, "ProcessorArchitecture")
			return ver, arch
		}
	}
	return "", ""
}

func extractXMLAttr(xmlText, attr string) string {
	_, rest, ok := strings.Cut(xmlText, attr+`="`)
	if !ok {
		return ""
	}
	val, _, ok := strings.Cut(rest, `"`)
	if !ok {
		return ""
	}
	return val
}

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(v)
}

func writeTestMSIXProject(t *testing.T, version string, arches []string, withListings bool) string {
	t.Helper()
	dir := t.TempDir()
	files := map[string]string{
		"nsgo.yaml": fmt.Sprintf(`name: Orbit Notes
id: dev.example.orbit
version: %s
windows:
  store:
    app_id: %s
    identity: %s
    publisher: %s
    publisher_name: Example Studio
`, version, testMSAppID, testMSIdentity, testMSPublisher),
	}
	if withListings {
		files["store/listing.yaml"] = "version: 1\ndefault_locale: en-US\n"
		files["store/en-US/listing.yaml"] = `version: 1
title: Orbit Notes
short_description: Fast local-first notes.
keywords: [notes, markdown]
support_url: https://example.com/support
microsoft_store:
  features:
    - Offline-first storage
    - Native Windows UI
  screenshots:
    DesktopScreenshot:
      - screenshots/desktop-1.png
`
		files["store/en-US/description.md"] = "Orbit Notes keeps your ideas fast and local.\n"
		files["store/en-US/release_notes.md"] = "Windows Store release " + version + ".\n"
		files["store/zh-Hans/listing.yaml"] = `version: 1
title: 轨道笔记
short_description: 快速本地优先笔记。
`
		files["store/zh-Hans/description.md"] = "轨道笔记让灵感随时记录。\n"
	}
	writeFiles(t, dir, files)
	if withListings {
		imgPath := filepath.Join(dir, "store", "en-US", "screenshots", "desktop-1.png")
		if err := os.MkdirAll(filepath.Dir(imgPath), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(imgPath, []byte("\x89PNG\r\n\x1a\nfake-desktop-screenshot"), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	p, err := load(dir)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(p.releaseDir(), 0o755); err != nil {
		t.Fatal(err)
	}
	for _, goarch := range arches {
		stage := t.TempDir()
		if err := os.WriteFile(filepath.Join(stage, p.Name+".exe"), []byte("MZ-fake-"+goarch), 0o644); err != nil {
			t.Fatal(err)
		}
		msixPath, err := buildMSIX(t.Context(), p, stage, goarch)
		if err != nil {
			t.Fatal(err)
		}
		raw, err := os.ReadFile(msixPath)
		if err != nil {
			t.Fatal(err)
		}
		dst := filepath.Join(p.releaseDir(), filepath.Base(msixPath))
		if err := os.WriteFile(dst, raw, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

func writeTestMSIXBundle(t *testing.T, version string) string {
	t.Helper()
	bundlePath := filepath.Join(t.TempDir(), fmt.Sprintf("orbit-notes-%s-windows.msixbundle", version))
	f, err := os.Create(bundlePath)
	if err != nil {
		t.Fatal(err)
	}
	zw := zip.NewWriter(f)
	w, err := zw.Create("AppxMetadata/AppxBundleManifest.xml")
	if err != nil {
		t.Fatal(err)
	}
	manifest := fmt.Sprintf(`<?xml version="1.0" encoding="utf-8"?>
<Bundle xmlns="http://schemas.microsoft.com/appx/2013/bundle">
  <Identity Name="%s" Publisher="%s" Version="%s.0"/>
  <Packages>
    <Package Type="application" Version="%s.0" Architecture="x64" FileName="orbit_x64.msix"/>
    <Package Type="application" Version="%s.0" Architecture="arm64" FileName="orbit_arm64.msix"/>
  </Packages>
</Bundle>`, testMSIdentity, testMSPublisher, version, version, version)
	if _, err := io.WriteString(w, manifest); err != nil {
		t.Fatal(err)
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}
	return bundlePath
}

func TestMicrosoftPublishAppSubmissionWithListingsAndIdempotency(t *testing.T) {
	srv := newFakeMicrosoftStoreServer(t)
	srv.publishedAppSub = map[string]any{
		"id":                  "sub-1",
		"status":              "Published",
		"applicationCategory": "Productivity",
		"pricing":             map[string]any{"priceId": "Free"},
		"applicationPackages": []any{
			map[string]any{
				"id":                    "pkg-old",
				"fileName":              "orbit-notes-1.0.0-windows-x64.msix",
				"fileStatus":            "Uploaded",
				"version":               "1.0.0.0",
				"architecture":          "x64",
				"minimumDirectXVersion": "DirectX11",
				"minimumSystemRam":      "2GB",
			},
		},
		"listings": map[string]any{
			"en-us": map[string]any{
				"baseListing": map[string]any{
					"title":            "Orbit Notes",
					"description":      "Old description.",
					"shortDescription": "Old short.",
					"images": []any{
						map[string]any{
							"id":         "img-old",
							"fileName":   "old-shot.png",
							"imageType":  "DesktopScreenshot",
							"fileStatus": "Uploaded",
						},
					},
				},
				"platformOverrides": map[string]any{"xbox": map[string]any{"description": "Keep Xbox override"}},
			},
			"fr-fr": map[string]any{
				"baseListing": map[string]any{"description": "Preserve French listing"},
			},
		},
	}
	srv.submissions["sub-1"] = cloneJSONMap(srv.publishedAppSub)
	srv.statusSequence["*"] = []microsoftSubmissionStatus{
		{Status: "CommitStarted"},
		{Status: "PreProcessing"},
		{Status: "Published"},
	}

	dir := writeTestMSIXProject(t, "1.1.0", []string{"amd64"}, true)
	err := publishWithContext(t.Context(), publishOptions{
		store:           "microsoft",
		microsoftClient: srv.client(),
	}, dir)
	if err != nil {
		t.Fatalf("first publish failed: %v", err)
	}

	if srv.tokenRequests != 1 {
		t.Errorf("tokenRequests = %d, want 1", srv.tokenRequests)
	}
	if srv.blobAuthHeader != "" {
		t.Errorf("SAS upload sent Authorization header %q", srv.blobAuthHeader)
	}
	if srv.blobTypeHeader != "BlockBlob" {
		t.Errorf("x-ms-blob-type = %q, want BlockBlob", srv.blobTypeHeader)
	}

	// Verify unmanaged fields and preserved hardware minimums in the PUT submission.
	if srv.lastPutSub["applicationCategory"] != "Productivity" {
		t.Errorf("lost unmanaged applicationCategory: %v", srv.lastPutSub["applicationCategory"])
	}
	listingsMap := mapField(srv.lastPutSub, "listings")
	if mapField(mapField(listingsMap, "fr-fr"), "baseListing")["description"] != "Preserve French listing" {
		t.Errorf("lost unmanaged fr-fr listing")
	}
	enEntry := mapField(listingsMap, "en-us")
	if mapField(mapField(enEntry, "platformOverrides"), "xbox")["description"] != "Keep Xbox override" {
		t.Errorf("lost unmanaged platformOverrides")
	}
	enBase := mapField(enEntry, "baseListing")
	if enBase["description"] != "Orbit Notes keeps your ideas fast and local." {
		t.Errorf("en-us description = %q", enBase["description"])
	}
	if enBase["releaseNotes"] != "Windows Store release 1.1.0." {
		t.Errorf("en-us releaseNotes = %q", enBase["releaseNotes"])
	}
	if mapField(mapField(listingsMap, "zh-cn"), "baseListing")["title"] != "轨道笔记" {
		t.Errorf("zh-cn listing missing or wrong: %v", listingsMap["zh-cn"])
	}

	// Verify packages replaced with PendingDelete + PendingUpload preserving minDX/minRAM.
	pkgs, _ := srv.lastPutSub["applicationPackages"].([]any)
	if len(pkgs) != 2 {
		t.Fatalf("applicationPackages len = %d, want 2", len(pkgs))
	}
	oldPkg := pkgs[0].(map[string]any)
	newPkg := pkgs[1].(map[string]any)
	if oldPkg["fileStatus"] != "PendingDelete" || newPkg["fileStatus"] != "PendingUpload" {
		t.Errorf("package statuses = %v, %v", oldPkg["fileStatus"], newPkg["fileStatus"])
	}
	if newPkg["minimumDirectXVersion"] != "DirectX11" || newPkg["minimumSystemRam"] != "2GB" {
		t.Errorf("did not preserve hardware mins: %v", newPkg)
	}

	// Verify upload ZIP contains both the MSIX and the screenshot image.
	zipEntries := srv.uploadedZips["sub-101"]
	if len(zipEntries["orbit-notes-1.1.0-windows-x64.msix"]) == 0 {
		t.Errorf("upload ZIP missing MSIX; got keys %v", sortedMapKeys(zipEntries))
	}
	if string(zipEntries["listings/en-us/DesktopScreenshot/desktop-1.png"]) != "\x89PNG\r\n\x1a\nfake-desktop-screenshot" {
		t.Errorf("upload ZIP missing desktop screenshot; got keys %v", sortedMapKeys(zipEntries))
	}

	// Second run with the exact same package & listings must change nothing.
	srv.resetTelemetry()
	err = publishWithContext(t.Context(), publishOptions{
		store:           "microsoft",
		microsoftClient: srv.client(),
	}, dir)
	if err != nil {
		t.Fatalf("second publish failed: %v", err)
	}
	if got := srv.mutationCount(); got != 0 {
		t.Fatalf("second run sent %d mutating requests (%v), want 0", got, srv.mutations)
	}
}

func TestMicrosoftPublishFlightWithRolloutAndCertificationIdempotency(t *testing.T) {
	srv := newFakeMicrosoftStoreServer(t)
	srv.flights = []microsoftFlight{
		{FlightID: "other-flight", FriendlyName: "alpha"},
		{
			FlightID:               testMSFlightID,
			FriendlyName:           "Beta",
			LastPublishedFlightSub: &microsoftResourceLink{ID: "sub-10"},
		},
	}
	srv.publishedFlightSubs[testMSFlightID] = map[string]any{
		"id":       "sub-10",
		"flightId": testMSFlightID,
		"status":   "Published",
		"flightPackages": []any{
			map[string]any{
				"id":         "fpkg-1",
				"fileName":   "orbit-notes-1.0.0-windows-x64.msix",
				"fileStatus": "Uploaded",
				"version":    "1.0.0.0",
			},
		},
		"packageDeliveryOptions": map[string]any{
			"packageRollout": map[string]any{
				"isPackageRollout":         false,
				"packageRolloutPercentage": 0.0,
				"packageRolloutStatus":     "PackageRolloutNotStarted",
			},
			"isMandatoryUpdate": false,
		},
	}
	srv.submissions["sub-10"] = cloneJSONMap(srv.publishedFlightSubs[testMSFlightID])
	srv.statusSequence["*"] = []microsoftSubmissionStatus{
		{Status: "CommitStarted"},
		{Status: "PreProcessing"},
		{Status: "Certification"},
	}

	dir := writeTestMSIXProject(t, "1.2.0", []string{"amd64"}, true)
	rollout := 0.25
	err := publishWithContext(t.Context(), publishOptions{
		store:           "microsoft",
		flight:          "beta", // case-insensitive match on page 2 of listflights
		rollout:         &rollout,
		microsoftClient: srv.client(),
	}, dir)
	if err != nil {
		t.Fatalf("flight publish failed: %v", err)
	}

	// Verify flightPackages and rollout percentage (0.25 -> 25).
	fpkgs, _ := srv.lastPutSub["flightPackages"].([]any)
	if len(fpkgs) != 2 {
		t.Fatalf("flightPackages len = %d, want 2", len(fpkgs))
	}
	pr := mapField(mapField(srv.lastPutSub, "packageDeliveryOptions"), "packageRollout")
	if enabled, _ := pr["isPackageRollout"].(bool); !enabled {
		t.Errorf("isPackageRollout = false, want true")
	}
	if pct := floatField(pr, "packageRolloutPercentage"); pct != 25 {
		t.Errorf("packageRolloutPercentage = %v, want 25", pct)
	}
	if _, hasListings := srv.lastPutSub["listings"]; hasListings {
		t.Errorf("flight submission must not write listings")
	}

	// Second run while the flight submission is in Certification must be a no-op.
	srv.resetTelemetry()
	err = publishWithContext(t.Context(), publishOptions{
		store:           "microsoft",
		flight:          "beta",
		rollout:         &rollout,
		microsoftClient: srv.client(),
	}, dir)
	if err != nil {
		t.Fatalf("second flight publish failed: %v", err)
	}
	if got := srv.mutationCount(); got != 0 {
		t.Fatalf("second run sent %d mutating requests (%v), want 0", got, srv.mutations)
	}

	// Submitting a different version while Certification is still in progress must fail cleanly.
	dirNew := writeTestMSIXProject(t, "1.3.0", []string{"amd64"}, false)
	err = publishWithContext(t.Context(), publishOptions{
		store:           "microsoft",
		flight:          "beta",
		microsoftClient: srv.client(),
	}, dirNew)
	if err == nil || !strings.Contains(err.Error(), "already in Certification") {
		t.Fatalf("expected active submission error, got %v", err)
	}
}

func TestMicrosoftPublishDryRunPrintsDiffWithoutMutating(t *testing.T) {
	srv := newFakeMicrosoftStoreServer(t)
	srv.publishedAppSub = map[string]any{
		"id":     "sub-5",
		"status": "Published",
		"applicationPackages": []any{
			map[string]any{
				"fileName":     "orbit-notes-1.0.0-windows-x64.msix",
				"fileStatus":   "Uploaded",
				"version":      "1.0.0.0",
				"architecture": "x64",
			},
		},
		"listings": map[string]any{
			"en-us": map[string]any{
				"baseListing": map[string]any{
					"title":       "Orbit Notes",
					"description": "Old description.",
				},
			},
		},
	}
	srv.submissions["sub-5"] = cloneJSONMap(srv.publishedAppSub)

	dir := writeTestMSIXProject(t, "1.1.0", []string{"amd64"}, true)
	rollout := 0.1
	var out bytes.Buffer
	err := publishWithContext(t.Context(), publishOptions{
		store:           "microsoft",
		dryRun:          true,
		rollout:         &rollout,
		output:          &out,
		microsoftClient: srv.client(),
	}, dir)
	if err != nil {
		t.Fatalf("dry-run failed: %v", err)
	}
	if got := srv.mutationCount(); got != 0 {
		t.Fatalf("dry-run sent %d mutating requests (%v), want 0", got, srv.mutations)
	}
	text := out.String()
	for _, want := range []string{
		"- package orbit-notes-1.0.0-windows-x64.msix (1.0.0.0, x64)",
		"+ package orbit-notes-1.1.0-windows-x64.msix (1.1.0.0, x64)",
		"~ rollout: 100% -> 10%",
		"~ listing en-us:",
		"+ listing zh-cn:",
		"dry run: no submission created or committed",
	} {
		if !strings.Contains(text, want) {
			t.Errorf("dry-run output missing %q:\n%s", want, text)
		}
	}
}

func TestMicrosoftPublishMSIXBundleAndMultiArch(t *testing.T) {
	t.Run("standalone msixbundle with NSGO_MICROSOFT_APP_ID", func(t *testing.T) {
		srv := newFakeMicrosoftStoreServer(t)
		bundlePath := writeTestMSIXBundle(t, "2.0.0")
		t.Setenv(microsoftAppIDEnvVar, testMSAppID)

		err := publishWithContext(t.Context(), publishOptions{
			store:           "microsoft",
			microsoftClient: srv.client(),
		}, bundlePath)
		if err != nil {
			t.Fatalf("msixbundle publish failed: %v", err)
		}
		if len(srv.uploadedZips["sub-101"]["orbit-notes-2.0.0-windows.msixbundle"]) == 0 {
			t.Fatalf("upload ZIP missing msixbundle")
		}
	})

	t.Run("multi-arch x64 and arm64 msix packages", func(t *testing.T) {
		srv := newFakeMicrosoftStoreServer(t)
		dir := writeTestMSIXProject(t, "2.1.0", []string{"amd64", "arm64"}, false)

		err := publishWithContext(t.Context(), publishOptions{
			store:           "microsoft",
			microsoftClient: srv.client(),
		}, dir)
		if err != nil {
			t.Fatalf("multi-arch publish failed: %v", err)
		}
		entries := srv.uploadedZips["sub-101"]
		if len(entries["orbit-notes-2.1.0-windows-x64.msix"]) == 0 || len(entries["orbit-notes-2.1.0-windows-arm64.msix"]) == 0 {
			t.Fatalf("upload ZIP missing one of x64/arm64 MSIX files: %v", sortedMapKeys(entries))
		}
	})
}

func TestMicrosoftPublishDeletesStaleDraftAndCleansUpFailures(t *testing.T) {
	t.Run("deletes stale PendingCommit draft before cloning", func(t *testing.T) {
		srv := newFakeMicrosoftStoreServer(t)
		srv.pendingAppSub = map[string]any{
			"id":     "sub-stale",
			"status": "PendingCommit",
		}
		srv.submissions["sub-stale"] = cloneJSONMap(srv.pendingAppSub)

		dir := writeTestMSIXProject(t, "1.0.0", []string{"amd64"}, false)
		err := publishWithContext(t.Context(), publishOptions{
			store:           "microsoft",
			microsoftClient: srv.client(),
		}, dir)
		if err != nil {
			t.Fatalf("publish with stale draft failed: %v", err)
		}
		if !slices.Contains(srv.deletedSubs, "sub-stale") {
			t.Errorf("deletedSubs = %v, want sub-stale deleted", srv.deletedSubs)
		}
	})

	t.Run("deletes created submission if blob upload fails and redacts SAS query", func(t *testing.T) {
		srv := newFakeMicrosoftStoreServer(t)
		srv.failBlobStatus = http.StatusForbidden

		dir := writeTestMSIXProject(t, "1.0.0", []string{"amd64"}, false)
		err := publishWithContext(t.Context(), publishOptions{
			store:           "microsoft",
			microsoftClient: srv.client(),
		}, dir)
		if err == nil {
			t.Fatal("expected blob upload error")
		}
		if strings.Contains(err.Error(), "secret-sas-signature") {
			t.Errorf("error leaked SAS signature: %v", err)
		}
		if !slices.Contains(srv.deletedSubs, "sub-101") {
			t.Errorf("deletedSubs = %v, want failed submission sub-101 cleaned up", srv.deletedSubs)
		}
	})

	t.Run("certification failure surfaces errors and report URL without deleting committed submission", func(t *testing.T) {
		srv := newFakeMicrosoftStoreServer(t)
		var failed microsoftSubmissionStatus
		failed.Status = "CertificationFailed"
		failed.StatusDetails.Errors = append(failed.StatusDetails.Errors, struct {
			Code    string `json:"code"`
			Details string `json:"details"`
		}{Code: "PackageValidation", Details: "Manifest publisher mismatch"})
		failed.StatusDetails.CertificationReports = append(failed.StatusDetails.CertificationReports, struct {
			Date      string `json:"date"`
			ReportURL string `json:"reportUrl"`
		}{ReportURL: "https://partner.microsoft.com/reports/123"})
		srv.statusSequence["*"] = []microsoftSubmissionStatus{
			{Status: "PreProcessing"},
			failed,
		}

		dir := writeTestMSIXProject(t, "1.0.0", []string{"amd64"}, false)
		err := publishWithContext(t.Context(), publishOptions{
			store:           "microsoft",
			microsoftClient: srv.client(),
		}, dir)
		if err == nil || !strings.Contains(err.Error(), "Manifest publisher mismatch") || !strings.Contains(err.Error(), "https://partner.microsoft.com/reports/123") {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(srv.deletedSubs) != 0 {
			t.Errorf("committed submission should not be deleted on polling failure, deleted: %v", srv.deletedSubs)
		}
	})
}

func TestMicrosoftPublishValidationAndSecurity(t *testing.T) {
	t.Run("missing credentials name env vars", func(t *testing.T) {
		t.Setenv(microsoftTenantIDEnvVar, "")
		t.Setenv(microsoftClientIDEnvVar, "")
		t.Setenv(microsoftClientSecretEnvVar, "")
		_, err := newMicrosoftStoreClientFromEnv(nil)
		if err == nil {
			t.Fatal("expected missing credentials error")
		}
		for _, env := range []string{microsoftTenantIDEnvVar, microsoftClientIDEnvVar, microsoftClientSecretEnvVar} {
			if !strings.Contains(err.Error(), env) {
				t.Errorf("error %q missing %s", err, env)
			}
		}
	})

	t.Run("token exchange error redacts client secret", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusUnauthorized)
			_, _ = io.WriteString(w, "invalid secret: "+testMSClientSecret)
		}))
		defer srv.Close()
		_, _, err := fetchMicrosoftAccessToken(t.Context(), srv.Client(), srv.URL, testMSTenantID, testMSClientID, testMSClientSecret)
		if err == nil {
			t.Fatal("expected token error")
		}
		if strings.Contains(err.Error(), testMSClientSecret) {
			t.Errorf("error leaked client secret: %v", err)
		}
	})

	t.Run("identity mismatch rejected before any API request", func(t *testing.T) {
		srv := newFakeMicrosoftStoreServer(t)
		dir := writeTestMSIXProject(t, "1.0.0", []string{"amd64"}, false)
		// Rewrite nsgo.yaml with a different windows.store.identity than what was baked into the MSIX.
		nsgoYAML := filepath.Join(dir, "nsgo.yaml")
		raw, err := os.ReadFile(nsgoYAML)
		if err != nil {
			t.Fatal(err)
		}
		updated := strings.Replace(string(raw), testMSIdentity, "99999Other.Identity", 1)
		if err := os.WriteFile(nsgoYAML, []byte(updated), 0o644); err != nil {
			t.Fatal(err)
		}
		err = publishWithContext(t.Context(), publishOptions{
			store:           "microsoft",
			microsoftClient: srv.client(),
		}, dir)
		if err == nil || !strings.Contains(err.Error(), "differs from windows.store.identity") {
			t.Fatalf("got %v, want identity mismatch error", err)
		}
		if srv.tokenRequests != 0 {
			t.Errorf("expected zero auth requests before local validation, got %d", srv.tokenRequests)
		}
	})

	t.Run("unknown flight lists available flights", func(t *testing.T) {
		srv := newFakeMicrosoftStoreServer(t)
		srv.flights = []microsoftFlight{
			{FlightID: "f1", FriendlyName: "beta"},
			{FlightID: "f2", FriendlyName: "canary"},
		}
		dir := writeTestMSIXProject(t, "1.0.0", []string{"amd64"}, false)
		err := publishWithContext(t.Context(), publishOptions{
			store:           "microsoft",
			flight:          "missing",
			microsoftClient: srv.client(),
		}, dir)
		if err == nil || !strings.Contains(err.Error(), "available: beta, canary") {
			t.Fatalf("got %v, want available flights error", err)
		}
	})

	t.Run("invalid Microsoft Store listings fail before any API request", func(t *testing.T) {
		srv := newFakeMicrosoftStoreServer(t)
		dir := writeTestMSIXProject(t, "1.0.0", []string{"amd64"}, false)
		writeFiles(t, dir, map[string]string{
			"store/listing.yaml": "version: 1\n",
			"store/en-US/listing.yaml": `version: 1
keywords: [k1, k2, k3, k4, k5, k6, k7, k8]
microsoft_store:
  screenshots:
    UnsupportedType:
      - shots/one.png
`,
		})
		err := publishWithContext(t.Context(), publishOptions{
			store:           "microsoft",
			microsoftClient: srv.client(),
		}, dir)
		if err == nil || !strings.Contains(err.Error(), "max 7") || !strings.Contains(err.Error(), "UnsupportedType") || !strings.Contains(err.Error(), "description is required") {
			t.Fatalf("got %v, want Microsoft Store listing validation errors", err)
		}
		if srv.tokenRequests != 0 {
			t.Errorf("expected zero auth requests before listing validation, got %d", srv.tokenRequests)
		}
	})
}

func TestMicrosoftPublishCLIFlags(t *testing.T) {
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		args []string
		want string
	}{
		{[]string{"-store", "appstore", "-flight", "beta"}, "-flight requires -store microsoft"},
		{[]string{"-target", "android", "-track", "internal", "-flight", "beta"}, "-target android takes -track"},
		{[]string{"-store", "microsoft", "-rollout", "1.0"}, "strictly between 0 and 1"},
		{[]string{"-store", "microsoft", "-rollout", "0"}, "strictly between 0 and 1"},
		{[]string{"-store", "microsoft", "-track", "production"}, "do not apply to -store microsoft"},
		{[]string{"-store", "microsoft", "-changes-not-sent-for-review"}, "require Google Play"},
		{[]string{"-store", "microsoft", "missing.msix"}, "open MSIX package"},
	} {
		cmd := exec.CommandContext(t.Context(), exe, append([]string{"-test.run=^TestCLIProcess$", "--", "publish"}, tc.args...)...)
		cmd.Dir = t.TempDir()
		cmd.Env = append(os.Environ(), "NSGO_CLI_PROCESS=1")
		out, err := cmd.CombinedOutput()
		if err == nil || !strings.Contains(string(out), tc.want) {
			t.Errorf("publish %v exited with %v and %s, want %q", tc.args, err, out, tc.want)
		}
	}
}
