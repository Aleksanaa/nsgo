package main

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

type fakeAppStoreServer struct {
	t      *testing.T
	key    *ecdsa.PrivateKey
	server *httptest.Server
	client *appStoreClient

	mu                 sync.Mutex
	appID              string
	bundleID           string
	versionID          string
	versionString      string
	platform           string
	appVersionState    string
	appStoreState      string
	versionExists      bool
	phased             *appStorePhasedRelease
	phasedNotFound404  bool
	releasePostStatus  int
	releasePostNextSt  string
	readbackCount      int
	writes             []string
	createdPhasedState string
	updatedPhasedState string
	deletedPhasedID    string
	releasedVersionID  string
}

func newFakeAppStoreServer(t *testing.T) *fakeAppStoreServer {
	t.Helper()
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	f := &fakeAppStoreServer{
		t:             t,
		key:           key,
		appID:         "app-1",
		bundleID:      "dev.example.orbit",
		versionID:     "ver-1",
		versionString: "1.4.0",
		platform:      "IOS",
		versionExists: true,
	}
	f.server = httptest.NewServer(http.HandlerFunc(f.handle))
	t.Cleanup(f.server.Close)
	f.client = &appStoreClient{
		baseURL:    f.server.URL,
		httpClient: f.server.Client(),
		tokenFunc: func(context.Context) (string, error) {
			return signAppStoreJWT(key, "KEY1234567", "issuer-uuid", time.Now())
		},
	}
	return f
}

func (f *fakeAppStoreServer) writeCount() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return len(f.writes)
}

func (f *fakeAppStoreServer) handle(w http.ResponseWriter, r *http.Request) {
	f.mu.Lock()
	defer f.mu.Unlock()
	checkAppStoreToken(f.t, r.Header.Get("Authorization"), f.key)
	w.Header().Set("Content-Type", "application/json")

	if r.Method != http.MethodGet {
		f.writes = append(f.writes, r.Method+" "+r.URL.Path)
	}

	versionAttrs := map[string]any{
		"platform":      f.platform,
		"versionString": f.versionString,
	}
	if f.appVersionState != "" {
		versionAttrs["appVersionState"] = f.appVersionState
	}
	if f.appStoreState != "" {
		versionAttrs["appStoreState"] = f.appStoreState
	}

	switch {
	case r.Method == http.MethodGet && r.URL.Path == "/v1/apps":
		if r.URL.Query().Get("filter[bundleId]") != f.bundleID {
			_ = json.NewEncoder(w).Encode(map[string]any{"data": []any{}})
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"data": []map[string]any{{"id": f.appID, "type": "apps", "attributes": map[string]any{"bundleId": f.bundleID}}},
		})

	case r.Method == http.MethodGet && r.URL.Path == "/v1/apps/"+f.appID+"/appStoreVersions":
		if !f.versionExists || r.URL.Query().Get("filter[platform]") != f.platform || r.URL.Query().Get("filter[versionString]") != f.versionString {
			_ = json.NewEncoder(w).Encode(map[string]any{"data": []any{}})
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"data": []map[string]any{{"id": f.versionID, "type": "appStoreVersions", "attributes": versionAttrs}},
		})

	case r.Method == http.MethodPost && r.URL.Path == "/v1/appStoreVersions":
		f.versionExists = true
		if f.appVersionState == "" {
			f.appVersionState = "PREPARE_FOR_SUBMISSION"
		}
		w.WriteHeader(http.StatusCreated)
		_ = json.NewEncoder(w).Encode(map[string]any{
			"data": map[string]any{"id": f.versionID, "type": "appStoreVersions", "attributes": versionAttrs},
		})

	case r.Method == http.MethodPatch && r.URL.Path == "/v1/appStoreVersions/"+f.versionID:
		_ = json.NewEncoder(w).Encode(map[string]any{
			"data": map[string]any{"id": f.versionID, "type": "appStoreVersions", "attributes": versionAttrs},
		})

	case r.Method == http.MethodGet && r.URL.Path == "/v1/appStoreVersions/"+f.versionID:
		f.readbackCount++
		_ = json.NewEncoder(w).Encode(map[string]any{
			"data": map[string]any{"id": f.versionID, "type": "appStoreVersions", "attributes": versionAttrs},
		})

	case r.Method == http.MethodGet && r.URL.Path == "/v1/appStoreVersions/"+f.versionID+"/appStoreVersionPhasedRelease":
		if f.phased == nil {
			if f.phasedNotFound404 {
				w.WriteHeader(http.StatusNotFound)
				_ = json.NewEncoder(w).Encode(map[string]any{"errors": []map[string]any{{"code": "NOT_FOUND", "title": "Not Found"}}})
				return
			}
			_ = json.NewEncoder(w).Encode(map[string]any{"data": nil})
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"data": fakePhasedResource(f.phased)})

	case r.Method == http.MethodPost && r.URL.Path == "/v1/appStoreVersionPhasedReleases":
		var body struct {
			Data struct {
				Type       string `json:"type"`
				Attributes struct {
					PhasedReleaseState string `json:"phasedReleaseState"`
				} `json:"attributes"`
				Relationships struct {
					AppStoreVersion struct {
						Data struct {
							Type string `json:"type"`
							ID   string `json:"id"`
						} `json:"data"`
					} `json:"appStoreVersion"`
				} `json:"relationships"`
			} `json:"data"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			f.t.Errorf("decode create phased release: %v", err)
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		if body.Data.Type != "appStoreVersionPhasedReleases" ||
			body.Data.Relationships.AppStoreVersion.Data.Type != "appStoreVersions" ||
			body.Data.Relationships.AppStoreVersion.Data.ID != f.versionID {
			f.t.Errorf("unexpected create phased release payload: %+v", body)
		}
		f.createdPhasedState = body.Data.Attributes.PhasedReleaseState
		f.phased = &appStorePhasedRelease{
			ID:    "phased-1",
			State: phasedReleaseInactive,
		}
		w.WriteHeader(http.StatusCreated)
		_ = json.NewEncoder(w).Encode(map[string]any{"data": fakePhasedResource(f.phased)})

	case r.Method == http.MethodPatch && strings.HasPrefix(r.URL.Path, "/v1/appStoreVersionPhasedReleases/"):
		id := strings.TrimPrefix(r.URL.Path, "/v1/appStoreVersionPhasedReleases/")
		var body struct {
			Data struct {
				Type       string `json:"type"`
				ID         string `json:"id"`
				Attributes struct {
					PhasedReleaseState string `json:"phasedReleaseState"`
				} `json:"attributes"`
			} `json:"data"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			f.t.Errorf("decode update phased release: %v", err)
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		if body.Data.Type != "appStoreVersionPhasedReleases" || body.Data.ID != id {
			f.t.Errorf("unexpected update phased release payload: %+v", body)
		}
		f.updatedPhasedState = body.Data.Attributes.PhasedReleaseState
		if f.phased == nil {
			f.phased = &appStorePhasedRelease{ID: id}
		}
		f.phased.State = appStorePhasedReleaseState(body.Data.Attributes.PhasedReleaseState)
		_ = json.NewEncoder(w).Encode(map[string]any{"data": fakePhasedResource(f.phased)})

	case r.Method == http.MethodDelete && strings.HasPrefix(r.URL.Path, "/v1/appStoreVersionPhasedReleases/"):
		f.deletedPhasedID = strings.TrimPrefix(r.URL.Path, "/v1/appStoreVersionPhasedReleases/")
		f.phased = nil
		w.WriteHeader(http.StatusNoContent)

	case r.Method == http.MethodPost && r.URL.Path == "/v1/appStoreVersionReleaseRequests":
		var body struct {
			Data struct {
				Type          string `json:"type"`
				Relationships struct {
					AppStoreVersion struct {
						Data struct {
							Type string `json:"type"`
							ID   string `json:"id"`
						} `json:"data"`
					} `json:"appStoreVersion"`
				} `json:"relationships"`
			} `json:"data"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			f.t.Errorf("decode release request: %v", err)
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		if body.Data.Type != "appStoreVersionReleaseRequests" ||
			body.Data.Relationships.AppStoreVersion.Data.Type != "appStoreVersions" ||
			body.Data.Relationships.AppStoreVersion.Data.ID != f.versionID {
			f.t.Errorf("unexpected release request payload: %+v", body)
		}
		f.releasedVersionID = body.Data.Relationships.AppStoreVersion.Data.ID
		if f.releasePostNextSt != "" {
			f.appVersionState = f.releasePostNextSt
		}
		if f.releasePostStatus != 0 && f.releasePostStatus != http.StatusCreated {
			w.WriteHeader(f.releasePostStatus)
			_ = json.NewEncoder(w).Encode(map[string]any{
				"errors": []map[string]any{{"code": "SERVER_ERROR", "title": "Temporary failure"}},
			})
			return
		}
		w.WriteHeader(http.StatusCreated)
		_ = json.NewEncoder(w).Encode(map[string]any{
			"data": map[string]any{"id": "rel-req-1", "type": "appStoreVersionReleaseRequests"},
		})

	// Minimal listings endpoints for testing phased_release with uploadAppStoreListings.
	case r.Method == http.MethodGet && r.URL.Path == "/v1/apps/"+f.appID+"/appInfos":
		_ = json.NewEncoder(w).Encode(map[string]any{
			"data": []map[string]any{{"id": "info-1", "type": "appInfos", "attributes": map[string]any{"appStoreState": "PREPARE_FOR_SUBMISSION"}}},
		})
	case r.Method == http.MethodPatch && r.URL.Path == "/v1/appInfos/info-1":
		_ = json.NewEncoder(w).Encode(map[string]any{"data": map[string]any{"id": "info-1", "type": "appInfos"}})
	case r.Method == http.MethodGet && r.URL.Path == "/v1/appInfos/info-1/appInfoLocalizations":
		_ = json.NewEncoder(w).Encode(map[string]any{"data": []any{}})
	case r.Method == http.MethodPost && r.URL.Path == "/v1/appInfoLocalizations":
		_ = json.NewEncoder(w).Encode(map[string]any{"data": map[string]any{"id": "infoloc-1", "type": "appInfoLocalizations"}})
	case r.Method == http.MethodGet && r.URL.Path == "/v1/appStoreVersions/"+f.versionID+"/appStoreVersionLocalizations":
		_ = json.NewEncoder(w).Encode(map[string]any{"data": []any{}})
	case r.Method == http.MethodPost && r.URL.Path == "/v1/appStoreVersionLocalizations":
		_ = json.NewEncoder(w).Encode(map[string]any{"data": map[string]any{"id": "verloc-1", "type": "appStoreVersionLocalizations"}})
	case r.Method == http.MethodGet && strings.HasSuffix(r.URL.Path, "/appScreenshotSets"):
		_ = json.NewEncoder(w).Encode(map[string]any{"data": []any{}})
	case r.Method == http.MethodGet && strings.HasSuffix(r.URL.Path, "/appPreviewSets"):
		_ = json.NewEncoder(w).Encode(map[string]any{"data": []any{}})

	default:
		f.t.Errorf("unexpected App Store Connect request: %s %s", r.Method, r.URL.String())
		w.WriteHeader(http.StatusNotFound)
	}
}

func fakePhasedResource(pr *appStorePhasedRelease) map[string]any {
	return map[string]any{
		"type": "appStoreVersionPhasedReleases",
		"id":   pr.ID,
		"attributes": map[string]any{
			"phasedReleaseState": string(pr.State),
			"startDate":          pr.StartDate,
			"totalPauseDuration": pr.TotalPauseDuration,
			"currentDayNumber":   pr.CurrentDayNumber,
		},
	}
}

func TestAppStoreReleaseManualVersion(t *testing.T) {
	target := appStoreTarget{BundleID: "dev.example.orbit", Platform: "IOS", Version: "1.4.0"}

	t.Run("releases pending developer release", func(t *testing.T) {
		srv := newFakeAppStoreServer(t)
		srv.appVersionState = "PENDING_DEVELOPER_RELEASE"

		st, err := releaseAppStoreVersion(t.Context(), srv.client, target)
		if err != nil {
			t.Fatalf("releaseAppStoreVersion: %v", err)
		}
		if srv.releasedVersionID != "ver-1" {
			t.Errorf("releasedVersionID = %q, want ver-1", srv.releasedVersionID)
		}
		if st.ReleaseRequestID != "rel-req-1" || st.Reconciled {
			t.Errorf("status = %+v, want ReleaseRequestID=rel-req-1 Reconciled=false", st)
		}
	})

	for _, accepted := range []string{"PROCESSING_FOR_DISTRIBUTION", "READY_FOR_DISTRIBUTION", "PROCESSING_FOR_APP_STORE", "READY_FOR_SALE"} {
		t.Run("reconciles 500 when readback is "+accepted, func(t *testing.T) {
			srv := newFakeAppStoreServer(t)
			srv.appVersionState = "PENDING_DEVELOPER_RELEASE"
			srv.releasePostStatus = http.StatusInternalServerError
			srv.releasePostNextSt = accepted

			st, err := releaseAppStoreVersion(t.Context(), srv.client, target)
			if err != nil {
				t.Fatalf("releaseAppStoreVersion reconcile: %v", err)
			}
			if !st.Reconciled || st.VersionState != accepted {
				t.Errorf("status = %+v, want Reconciled=true VersionState=%s", st, accepted)
			}
			if srv.readbackCount != 1 {
				t.Errorf("readbackCount = %d, want 1", srv.readbackCount)
			}
		})
	}

	t.Run("fails when 500 readback stays pending", func(t *testing.T) {
		srv := newFakeAppStoreServer(t)
		srv.appVersionState = "PENDING_DEVELOPER_RELEASE"
		srv.releasePostStatus = http.StatusInternalServerError

		_, err := releaseAppStoreVersion(t.Context(), srv.client, target)
		if err == nil || !strings.Contains(err.Error(), "HTTP 500") {
			t.Fatalf("err = %v, want HTTP 500", err)
		}
		if srv.readbackCount != 1 {
			t.Errorf("readbackCount = %d, want 1", srv.readbackCount)
		}
	})

	t.Run("does not reconcile 409 client error", func(t *testing.T) {
		srv := newFakeAppStoreServer(t)
		srv.appVersionState = "PENDING_DEVELOPER_RELEASE"
		srv.releasePostStatus = http.StatusConflict

		_, err := releaseAppStoreVersion(t.Context(), srv.client, target)
		if err == nil || !strings.Contains(err.Error(), "HTTP 409") {
			t.Fatalf("err = %v, want HTTP 409", err)
		}
		if srv.readbackCount != 0 {
			t.Errorf("readbackCount = %d, want 0", srv.readbackCount)
		}
	})
}

func TestAppStoreReleaseRefusesWrongState(t *testing.T) {
	target := appStoreTarget{BundleID: "dev.example.orbit", Platform: "IOS", Version: "1.4.0"}
	states := []struct {
		appVersion string
		appStore   string
		wantInErr  string
	}{
		{appVersion: "PREPARE_FOR_SUBMISSION", wantInErr: "PREPARE_FOR_SUBMISSION"},
		{appVersion: "WAITING_FOR_REVIEW", wantInErr: "WAITING_FOR_REVIEW"},
		{appVersion: "IN_REVIEW", wantInErr: "IN_REVIEW"},
		{appVersion: "PENDING_APPLE_RELEASE", wantInErr: "PENDING_APPLE_RELEASE"},
		{appVersion: "READY_FOR_DISTRIBUTION", wantInErr: "READY_FOR_DISTRIBUTION"},
		{appStore: "READY_FOR_SALE", wantInErr: "READY_FOR_SALE"},
		{appVersion: "REJECTED", wantInErr: "REJECTED"},
		{appVersion: "DEVELOPER_REMOVED_FROM_SALE", wantInErr: "DEVELOPER_REMOVED_FROM_SALE"},
		{wantInErr: "unknown"},
	}
	for _, tc := range states {
		t.Run(tc.wantInErr, func(t *testing.T) {
			srv := newFakeAppStoreServer(t)
			srv.appVersionState = tc.appVersion
			srv.appStoreState = tc.appStore

			_, err := releaseAppStoreVersion(t.Context(), srv.client, target)
			if err == nil {
				t.Fatalf("expected error in state %s", tc.wantInErr)
			}
			if !strings.Contains(err.Error(), tc.wantInErr) {
				t.Errorf("err = %q, want it to name %q", err.Error(), tc.wantInErr)
			}
			if got := srv.writeCount(); got != 0 {
				t.Errorf("writeCount = %d, want 0", got)
			}
		})
	}
}

func TestAppStorePhasedReleaseLifecycle(t *testing.T) {
	target := appStoreTarget{BundleID: "dev.example.orbit", Platform: "IOS", Version: "1.4.0"}

	t.Run("enable and disable before release", func(t *testing.T) {
		srv := newFakeAppStoreServer(t)
		srv.appVersionState = "PREPARE_FOR_SUBMISSION"

		st, err := runAppStorePhasedRelease(t.Context(), srv.client, target, phasedActionEnable)
		if err != nil {
			t.Fatalf("enable: %v", err)
		}
		if srv.createdPhasedState != "INACTIVE" {
			t.Errorf("created phasedReleaseState = %q, want INACTIVE", srv.createdPhasedState)
		}
		if st.PhasedRelease == nil || st.PhasedRelease.State != phasedReleaseInactive {
			t.Errorf("status = %+v", st)
		}

		st, err = runAppStorePhasedRelease(t.Context(), srv.client, target, phasedActionDisable)
		if err != nil {
			t.Fatalf("disable: %v", err)
		}
		if srv.deletedPhasedID != "phased-1" {
			t.Errorf("deletedPhasedID = %q, want phased-1", srv.deletedPhasedID)
		}
		if st.PhasedRelease != nil {
			t.Errorf("expected nil phased release after disable, got %+v", st.PhasedRelease)
		}
	})

	t.Run("status, pause, resume and complete on live version", func(t *testing.T) {
		srv := newFakeAppStoreServer(t)
		srv.appVersionState = "READY_FOR_DISTRIBUTION"
		srv.phased = &appStorePhasedRelease{
			ID:               "phased-42",
			State:            phasedReleaseActive,
			CurrentDayNumber: 3,
		}

		st, err := runAppStorePhasedRelease(t.Context(), srv.client, target, phasedActionStatus)
		if err != nil {
			t.Fatalf("status: %v", err)
		}
		if srv.writeCount() != 0 {
			t.Fatalf("status performed %d writes", srv.writeCount())
		}
		if st.VersionState != "READY_FOR_DISTRIBUTION" || st.PhasedPercent != 5 || !st.HasPhasedPercent {
			t.Fatalf("unexpected status: %+v", st)
		}
		if got := formatPhasedReleaseSummary(st.PhasedRelease); got != "phased release ACTIVE (day 3/7, 5%)" {
			t.Errorf("summary = %q", got)
		}

		st, err = runAppStorePhasedRelease(t.Context(), srv.client, target, phasedActionPause)
		if err != nil {
			t.Fatalf("pause: %v", err)
		}
		if srv.updatedPhasedState != "PAUSED" || st.PhasedRelease.State != phasedReleasePaused || st.PhasedPercent != 5 {
			t.Fatalf("after pause: updated=%q status=%+v", srv.updatedPhasedState, st)
		}

		st, err = runAppStorePhasedRelease(t.Context(), srv.client, target, phasedActionResume)
		if err != nil {
			t.Fatalf("resume: %v", err)
		}
		if srv.updatedPhasedState != "ACTIVE" || st.PhasedRelease.State != phasedReleaseActive {
			t.Fatalf("after resume: updated=%q status=%+v", srv.updatedPhasedState, st)
		}

		st, err = runAppStorePhasedRelease(t.Context(), srv.client, target, phasedActionComplete)
		if err != nil {
			t.Fatalf("complete from ACTIVE: %v", err)
		}
		if srv.updatedPhasedState != "COMPLETE" || st.PhasedRelease.State != phasedReleaseComplete || st.PhasedPercent != 100 {
			t.Fatalf("after complete: updated=%q status=%+v", srv.updatedPhasedState, st)
		}
	})

	t.Run("complete from PAUSED on legacy READY_FOR_SALE", func(t *testing.T) {
		srv := newFakeAppStoreServer(t)
		srv.appStoreState = "READY_FOR_SALE"
		srv.phased = &appStorePhasedRelease{
			ID:               "phased-42",
			State:            phasedReleasePaused,
			CurrentDayNumber: 2,
		}

		st, err := runAppStorePhasedRelease(t.Context(), srv.client, target, phasedActionComplete)
		if err != nil {
			t.Fatalf("complete from PAUSED: %v", err)
		}
		if srv.updatedPhasedState != "COMPLETE" || st.PhasedPercent != 100 || st.VersionState != "READY_FOR_SALE" {
			t.Fatalf("after complete: updated=%q status=%+v", srv.updatedPhasedState, st)
		}
	})

	for _, use404 := range []bool{false, true} {
		name := "status when disabled (null data)"
		if use404 {
			name = "status when disabled (404)"
		}
		t.Run(name, func(t *testing.T) {
			srv := newFakeAppStoreServer(t)
			srv.appVersionState = "READY_FOR_DISTRIBUTION"
			srv.phasedNotFound404 = use404

			st, err := runAppStorePhasedRelease(t.Context(), srv.client, target, phasedActionStatus)
			if err != nil {
				t.Fatalf("status: %v", err)
			}
			if st.PhasedRelease != nil || formatPhasedReleaseSummary(st.PhasedRelease) != "phased release disabled" {
				t.Errorf("unexpected status: %+v", st)
			}
			if srv.writeCount() != 0 {
				t.Errorf("writeCount = %d, want 0", srv.writeCount())
			}
		})
	}
}

func TestAppStorePhasedReleaseRefusesWrongState(t *testing.T) {
	target := appStoreTarget{BundleID: "dev.example.orbit", Platform: "IOS", Version: "1.4.0"}
	cases := []struct {
		name         string
		action       appStorePhasedReleaseAction
		versionState string
		phased       *appStorePhasedRelease
		wantInErr    string
	}{
		{
			name:         "pause when already paused",
			action:       phasedActionPause,
			versionState: "READY_FOR_DISTRIBUTION",
			phased:       &appStorePhasedRelease{ID: "p1", State: phasedReleasePaused, CurrentDayNumber: 2},
			wantInErr:    "PAUSED",
		},
		{
			name:         "pause when complete",
			action:       phasedActionPause,
			versionState: "READY_FOR_DISTRIBUTION",
			phased:       &appStorePhasedRelease{ID: "p1", State: phasedReleaseComplete, CurrentDayNumber: 7},
			wantInErr:    "COMPLETE",
		},
		{
			name:         "pause when inactive",
			action:       phasedActionPause,
			versionState: "READY_FOR_DISTRIBUTION",
			phased:       &appStorePhasedRelease{ID: "p1", State: phasedReleaseInactive},
			wantInErr:    "INACTIVE",
		},
		{
			name:         "pause when not enabled",
			action:       phasedActionPause,
			versionState: "READY_FOR_DISTRIBUTION",
			wantInErr:    "READY_FOR_DISTRIBUTION",
		},
		{
			name:         "pause when version pending developer release",
			action:       phasedActionPause,
			versionState: "PENDING_DEVELOPER_RELEASE",
			phased:       &appStorePhasedRelease{ID: "p1", State: phasedReleaseActive},
			wantInErr:    "PENDING_DEVELOPER_RELEASE",
		},
		{
			name:         "resume when already active",
			action:       phasedActionResume,
			versionState: "READY_FOR_DISTRIBUTION",
			phased:       &appStorePhasedRelease{ID: "p1", State: phasedReleaseActive, CurrentDayNumber: 4},
			wantInErr:    "ACTIVE",
		},
		{
			name:         "resume when complete",
			action:       phasedActionResume,
			versionState: "READY_FOR_DISTRIBUTION",
			phased:       &appStorePhasedRelease{ID: "p1", State: phasedReleaseComplete, CurrentDayNumber: 7},
			wantInErr:    "COMPLETE",
		},
		{
			name:         "resume when version in review",
			action:       phasedActionResume,
			versionState: "IN_REVIEW",
			phased:       &appStorePhasedRelease{ID: "p1", State: phasedReleasePaused},
			wantInErr:    "IN_REVIEW",
		},
		{
			name:         "complete when already complete",
			action:       phasedActionComplete,
			versionState: "READY_FOR_DISTRIBUTION",
			phased:       &appStorePhasedRelease{ID: "p1", State: phasedReleaseComplete, CurrentDayNumber: 7},
			wantInErr:    "COMPLETE",
		},
		{
			name:         "complete when inactive",
			action:       phasedActionComplete,
			versionState: "READY_FOR_DISTRIBUTION",
			phased:       &appStorePhasedRelease{ID: "p1", State: phasedReleaseInactive},
			wantInErr:    "INACTIVE",
		},
		{
			name:         "complete when version prepare for submission",
			action:       phasedActionComplete,
			versionState: "PREPARE_FOR_SUBMISSION",
			phased:       &appStorePhasedRelease{ID: "p1", State: phasedReleaseActive},
			wantInErr:    "PREPARE_FOR_SUBMISSION",
		},
		{
			name:         "enable when version already live",
			action:       phasedActionEnable,
			versionState: "READY_FOR_DISTRIBUTION",
			wantInErr:    "READY_FOR_DISTRIBUTION",
		},
		{
			name:         "enable when version removed from sale",
			action:       phasedActionEnable,
			versionState: "REMOVED_FROM_SALE",
			wantInErr:    "REMOVED_FROM_SALE",
		},
		{
			name:         "enable when phased release already exists",
			action:       phasedActionEnable,
			versionState: "PREPARE_FOR_SUBMISSION",
			phased:       &appStorePhasedRelease{ID: "p1", State: phasedReleaseInactive},
			wantInErr:    "INACTIVE",
		},
		{
			name:         "disable when version live",
			action:       phasedActionDisable,
			versionState: "READY_FOR_DISTRIBUTION",
			phased:       &appStorePhasedRelease{ID: "p1", State: phasedReleaseActive, CurrentDayNumber: 1},
			wantInErr:    "READY_FOR_DISTRIBUTION",
		},
		{
			name:         "disable when phased release not enabled",
			action:       phasedActionDisable,
			versionState: "PREPARE_FOR_SUBMISSION",
			wantInErr:    "PREPARE_FOR_SUBMISSION",
		},
		{
			name:         "disable when phased release complete",
			action:       phasedActionDisable,
			versionState: "PREPARE_FOR_SUBMISSION",
			phased:       &appStorePhasedRelease{ID: "p1", State: phasedReleaseComplete},
			wantInErr:    "COMPLETE",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			srv := newFakeAppStoreServer(t)
			srv.appVersionState = tc.versionState
			srv.phased = tc.phased

			_, err := runAppStorePhasedRelease(t.Context(), srv.client, target, tc.action)
			if err == nil {
				t.Fatalf("expected error for %s", tc.name)
			}
			if !strings.Contains(err.Error(), tc.wantInErr) {
				t.Errorf("err = %q, want it to name %q", err.Error(), tc.wantInErr)
			}
			if got := srv.writeCount(); got != 0 {
				t.Errorf("writeCount = %d, want 0 (writes: %v)", got, srv.writes)
			}
		})
	}
}

func TestAppStoreListingsPhasedRelease(t *testing.T) {
	writeMinimalAppStoreListings := func(t *testing.T, root, extraAppStoreYAML string) {
		t.Helper()
		writeFiles(t, root, map[string]string{
			"nsgo.yaml":          "name: Orbit Notes\nid: dev.example.orbit\nversion: 1.4.0\n",
			"store/listing.yaml": "version: 1\napp_store:\n  platform: ios\n" + extraAppStoreYAML,
			"store/en-US/listing.yaml": `version: 1
title: Orbit Notes
description: Fast local-first notes.
support_url: https://example.com/support
`,
		})
	}

	t.Run("enables phased release from listing.yaml and is idempotent", func(t *testing.T) {
		dir := t.TempDir()
		writeMinimalAppStoreListings(t, dir, "  phased_release: true\n")
		srv := newFakeAppStoreServer(t)
		srv.appVersionState = "PREPARE_FOR_SUBMISSION"

		if err := publishWithContext(t.Context(), publishOptions{
			store:          "appstore",
			appStoreClient: srv.client,
		}, dir); err != nil {
			t.Fatalf("first publish: %v", err)
		}
		if srv.createdPhasedState != "INACTIVE" {
			t.Fatalf("createdPhasedState = %q, want INACTIVE", srv.createdPhasedState)
		}

		// Second run sees existing INACTIVE phased release and does not POST again.
		srv.createdPhasedState = ""
		if err := publishWithContext(t.Context(), publishOptions{
			store:          "appstore",
			appStoreClient: srv.client,
		}, dir); err != nil {
			t.Fatalf("second publish: %v", err)
		}
		if srv.createdPhasedState != "" {
			t.Errorf("unexpected second POST for phased release: %q", srv.createdPhasedState)
		}
	})

	t.Run("flag enables phased release on newly created version", func(t *testing.T) {
		dir := t.TempDir()
		writeMinimalAppStoreListings(t, dir, "")
		srv := newFakeAppStoreServer(t)
		srv.versionExists = false

		enable := true
		if err := publishWithContext(t.Context(), publishOptions{
			store:          "appstore",
			phasedRelease:  &enable,
			appStoreClient: srv.client,
		}, dir); err != nil {
			t.Fatalf("publish with -phased-release: %v", err)
		}
		if srv.createdPhasedState != "INACTIVE" {
			t.Errorf("createdPhasedState = %q, want INACTIVE", srv.createdPhasedState)
		}
	})

	t.Run("flag false deletes existing pre-release phased release", func(t *testing.T) {
		dir := t.TempDir()
		writeMinimalAppStoreListings(t, dir, "  phased_release: true\n")
		srv := newFakeAppStoreServer(t)
		srv.appVersionState = "PREPARE_FOR_SUBMISSION"
		srv.phased = &appStorePhasedRelease{ID: "phased-9", State: phasedReleaseInactive}

		disable := false
		if err := publishWithContext(t.Context(), publishOptions{
			store:          "appstore",
			phasedRelease:  &disable,
			appStoreClient: srv.client,
		}, dir); err != nil {
			t.Fatalf("publish with -phased-release=false: %v", err)
		}
		if srv.deletedPhasedID != "phased-9" {
			t.Errorf("deletedPhasedID = %q, want phased-9", srv.deletedPhasedID)
		}
	})

	t.Run("refuses phased_release on live version before any write", func(t *testing.T) {
		dir := t.TempDir()
		writeMinimalAppStoreListings(t, dir, "  phased_release: true\n")
		srv := newFakeAppStoreServer(t)
		srv.appVersionState = "READY_FOR_DISTRIBUTION"

		err := publishWithContext(t.Context(), publishOptions{
			store:          "appstore",
			appStoreClient: srv.client,
		}, dir)
		if err == nil || !strings.Contains(err.Error(), "READY_FOR_DISTRIBUTION") {
			t.Fatalf("err = %v, want error naming READY_FOR_DISTRIBUTION", err)
		}
		if got := srv.writeCount(); got != 0 {
			t.Errorf("writeCount = %d, want 0 (writes: %v)", got, srv.writes)
		}
	})

	t.Run("rejects -phased-release without appstore", func(t *testing.T) {
		dir := t.TempDir()
		writeMinimalAppStoreListings(t, dir, "")
		enable := true
		err := publishWithContext(t.Context(), publishOptions{
			store:         "play",
			phasedRelease: &enable,
		}, dir)
		if err == nil || !strings.Contains(err.Error(), "App Store Connect") {
			t.Fatalf("err = %v, want App Store Connect error", err)
		}
	})

	t.Run("dry-run validates listing.yaml with phased_release", func(t *testing.T) {
		dir := t.TempDir()
		writeMinimalAppStoreListings(t, dir, "  phased_release: true\n")
		if err := publishWithContext(t.Context(), publishOptions{
			store:  "appstore",
			dryRun: true,
		}, dir); err != nil {
			t.Fatalf("dry-run failed: %v", err)
		}
	})
}

func TestAppStorePhasedReleasePercentAndFormat(t *testing.T) {
	wantByDay := map[int]int{1: 1, 2: 2, 3: 5, 4: 10, 5: 20, 6: 50, 7: 100}
	for day, want := range wantByDay {
		got, ok := phasedReleasePercent(phasedReleaseActive, day)
		if !ok || got != want {
			t.Errorf("ACTIVE day %d = (%d, %v), want (%d, true)", day, got, ok, want)
		}
		got, ok = phasedReleasePercent(phasedReleasePaused, day)
		if !ok || got != want {
			t.Errorf("PAUSED day %d = (%d, %v), want (%d, true)", day, got, ok, want)
		}
	}
	if got, ok := phasedReleasePercent(phasedReleaseComplete, 3); !ok || got != 100 {
		t.Errorf("COMPLETE day 3 = (%d, %v), want (100, true)", got, ok)
	}
	if got, ok := phasedReleasePercent(phasedReleaseInactive, 0); !ok || got != 0 {
		t.Errorf("INACTIVE day 0 = (%d, %v), want (0, true)", got, ok)
	}
	if got := formatPhasedReleaseSummary(&appStorePhasedRelease{State: phasedReleaseComplete, CurrentDayNumber: 3}); got != "phased release COMPLETE (day 3/7, 100%)" {
		t.Errorf("complete summary = %q", got)
	}
	if got := formatPhasedReleaseSummary(&appStorePhasedRelease{State: phasedReleaseInactive}); got != "phased release INACTIVE (0%)" {
		t.Errorf("inactive summary = %q", got)
	}
}

func TestResolveAppStoreTargetAndCLI(t *testing.T) {
	t.Run("from nsgo.yaml without store directory", func(t *testing.T) {
		dir := t.TempDir()
		writeFiles(t, dir, map[string]string{
			"nsgo.yaml": "name: Orbit Notes\nid: dev.example.orbit\nversion: 1.4.0\n",
		})
		got, err := resolveAppStoreTarget(appStoreReleaseOptions{}, dir)
		if err != nil {
			t.Fatalf("resolveAppStoreTarget: %v", err)
		}
		want := appStoreTarget{BundleID: "dev.example.orbit", Platform: "IOS", Version: "1.4.0"}
		if got != want {
			t.Errorf("target = %+v, want %+v", got, want)
		}
	})

	t.Run("listing.yaml overrides nsgo.yaml and flags override listing.yaml", func(t *testing.T) {
		dir := t.TempDir()
		writeFiles(t, dir, map[string]string{
			"nsgo.yaml": "name: Orbit Notes\nid: dev.example.orbit\nversion: 1.4.0\n",
			"store/listing.yaml": `version: 1
app_store:
  app_id: "999"
  platform: macos
  version: 2.0.0
`,
		})
		got, err := resolveAppStoreTarget(appStoreReleaseOptions{}, dir)
		if err != nil {
			t.Fatalf("resolveAppStoreTarget: %v", err)
		}
		want := appStoreTarget{AppID: "999", BundleID: "dev.example.orbit", Platform: "MAC_OS", Version: "2.0.0"}
		if got != want {
			t.Errorf("target = %+v, want %+v", got, want)
		}

		got, err = resolveAppStoreTarget(appStoreReleaseOptions{platform: "tvos", version: "2.1.0", appID: "777"}, dir)
		if err != nil {
			t.Fatalf("resolveAppStoreTarget with flags: %v", err)
		}
		if got.AppID != "777" || got.Platform != "TV_OS" || got.Version != "2.1.0" {
			t.Errorf("target with flags = %+v", got)
		}
	})

	t.Run("flags work without nsgo.yaml", func(t *testing.T) {
		empty := t.TempDir()
		srv := newFakeAppStoreServer(t)
		srv.appVersionState = "PENDING_DEVELOPER_RELEASE"

		if err := publishAppStoreReleaseCmd(t.Context(), []string{
			"-bundle-id", "dev.example.orbit",
			"-platform", "ios",
			"-version", "1.4.0",
			empty,
		}, srv.client); err != nil {
			t.Fatalf("publishAppStoreReleaseCmd: %v", err)
		}
		if srv.releasedVersionID != "ver-1" {
			t.Errorf("releasedVersionID = %q, want ver-1", srv.releasedVersionID)
		}
	})

	t.Run("phased-release CLI dispatches pause and status", func(t *testing.T) {
		dir := t.TempDir()
		writeFiles(t, dir, map[string]string{
			"nsgo.yaml": "name: Orbit Notes\nid: dev.example.orbit\nversion: 1.4.0\n",
		})
		srv := newFakeAppStoreServer(t)
		srv.appVersionState = "READY_FOR_DISTRIBUTION"
		srv.phased = &appStorePhasedRelease{ID: "phased-1", State: phasedReleaseActive, CurrentDayNumber: 4}

		if err := publishAppStorePhasedReleaseCmd(t.Context(), []string{"status", dir}, srv.client); err != nil {
			t.Fatalf("status cmd: %v", err)
		}
		if err := publishAppStorePhasedReleaseCmd(t.Context(), []string{"pause", dir}, srv.client); err != nil {
			t.Fatalf("pause cmd: %v", err)
		}
		if srv.updatedPhasedState != "PAUSED" {
			t.Errorf("updatedPhasedState = %q, want PAUSED", srv.updatedPhasedState)
		}
	})

	t.Run("invalid arguments fail before credentials", func(t *testing.T) {
		empty := t.TempDir()
		for _, tc := range []struct {
			args []string
			want string
		}{
			{args: nil, want: "choose release or phased-release"},
			{args: []string{"bogus"}, want: "unknown subcommand"},
			{args: []string{"phased-release"}, want: "choose status, enable, pause, resume, complete or disable"},
			{args: []string{"phased-release", "bogus"}, want: "unknown action"},
			{args: []string{"release", "-platform", "android", "-bundle-id", "a.b", "-version", "1.0", empty}, want: "unsupported App Store platform"},
			{args: []string{"release", "-version", "1.0", empty}, want: "bundle ID or app ID is required"},
			{args: []string{"release", "-bundle-id", "a.b", empty}, want: "version is required"},
			{args: []string{"release", "-listings", filepath.Join(empty, "missing"), empty}, want: "store listings"},
		} {
			err := publishAppStore(t.Context(), tc.args)
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Errorf("publishAppStore(%v) = %v, want %q", tc.args, err, tc.want)
			}
		}
	})
}
