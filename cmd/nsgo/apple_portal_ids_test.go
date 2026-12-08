package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"
)

type fakeDeveloperPortalBundle struct {
	ID           string
	Identifier   string
	Name         string
	Platform     string
	Wildcard     bool
	Capabilities []developerPortalResource
}

type fakeDeveloperPortalServer struct {
	t      *testing.T
	server *httptest.Server

	mu                    sync.Mutex
	teams                 []appleDeveloperPortalTeam
	appGroups             []applePortalAppGroup
	cloudContainers       []applePortalICloudContainer
	serviceIDs            []applePortalServiceID
	bundles               map[string]*fakeDeveloperPortalBundle
	csrf                  string
	csrfTS                string
	nextID                int
	writeRequests         []string
	failUnauthorized      bool
	redirectOffOrigin     bool
	cloudContainersNext   string
	cloudContainersTotal  *int
	omitCapabilitiesRel   bool
	truncateCapabilities  bool
	omitServiceIDOnCreate bool
}

func newFakeDeveloperPortalServer(t *testing.T) *fakeDeveloperPortalServer {
	t.Helper()
	f := &fakeDeveloperPortalServer{
		t:       t,
		teams:   []appleDeveloperPortalTeam{{TeamID: "TEAM123456", Name: "Example Inc", Status: "active"}},
		bundles: make(map[string]*fakeDeveloperPortalBundle),
		csrf:    "portal-csrf-1",
		csrfTS:  "1700000000",
	}
	f.server = httptest.NewTLSServer(http.HandlerFunc(f.handle))
	t.Cleanup(f.server.Close)
	return f
}

func (f *fakeDeveloperPortalServer) addBundle(id, identifier, platform string, caps ...developerPortalResource) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.bundles[id] = &fakeDeveloperPortalBundle{
		ID:           id,
		Identifier:   identifier,
		Name:         identifier,
		Platform:     platform,
		Capabilities: caps,
	}
}

func (f *fakeDeveloperPortalServer) clientOptions() appleWebClientOptions {
	zero := time.Duration(0)
	return appleWebClientOptions{
		endpoints: appleWebEndpoints{
			authURL:            f.server.URL + "/appleauth/auth",
			appStoreURL:        f.server.URL,
			developerPortalURL: f.server.URL,
		},
		transport:          f.server.Client().Transport,
		minRequestInterval: &zero,
	}
}

func (f *fakeDeveloperPortalServer) seedCachedSession(t *testing.T, cacheDir, email string) {
	t.Helper()
	t.Setenv(appleWebAuthSessionDirEnv, cacheDir)
	t.Setenv(appleWebIDEnv, "")
	t.Setenv(appleWebProviderEnv, "")
	t.Setenv(appleDeveloperTeamEnv, "")

	jar, err := newAppleWebCookieJar()
	if err != nil {
		t.Fatal(err)
	}
	u, _ := url.Parse(f.server.URL)
	jar.SetCookies(u, []*http.Cookie{
		{Name: "myacinfo", Value: "fake-session-cookie", Path: "/"},
	})
	sess := &appleWebAuthSession{
		Client:           newAppleWebHTTPClient(jar, f.clientOptions()),
		Endpoints:        f.clientOptions().endpoints,
		ProviderID:       101,
		PublicProviderID: "TEAM123456",
		ProviderName:     "Example Inc",
		UserEmail:        email,
	}
	if err := saveAppleWebAuthSession(t.Context(), sess); err != nil {
		t.Fatal(err)
	}
}

func (f *fakeDeveloperPortalServer) writes() []string {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]string(nil), f.writeRequests...)
}

func (f *fakeDeveloperPortalServer) resetWrites() {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.writeRequests = nil
}

func (f *fakeDeveloperPortalServer) handle(w http.ResponseWriter, r *http.Request) {
	f.mu.Lock()
	defer f.mu.Unlock()

	w.Header().Set("Content-Type", "application/json")
	if r.URL.Path == "/olympus/v1/session" {
		_ = json.NewEncoder(w).Encode(map[string]any{
			"provider": map[string]any{
				"providerId":       101,
				"publicProviderId": "TEAM123456",
				"name":             "Example Inc",
			},
			"availableProviders": []map[string]any{
				{"providerId": 101, "publicProviderId": "TEAM123456", "name": "Example Inc"},
				{"providerId": 202, "publicProviderId": "TEAM999999", "name": "Other Org"},
			},
			"user": map[string]any{"emailAddress": "dev@example.com"},
		})
		return
	}

	if f.redirectOffOrigin {
		http.Redirect(w, r, "https://idmsa.apple.com/auth", http.StatusFound)
		return
	}
	if f.failUnauthorized {
		w.WriteHeader(http.StatusUnauthorized)
		_ = json.NewEncoder(w).Encode(map[string]any{"errors": []map[string]any{{"code": "UNAUTHENTICATED"}}})
		return
	}

	if f.csrf != "" {
		w.Header().Set("csrf", f.csrf)
	}
	if f.csrfTS != "" {
		w.Header().Set("csrf_ts", f.csrfTS)
	}

	switch {
	case r.Method == http.MethodPost && r.URL.Path == appleWebDeveloperPortalTeamsPath:
		_ = json.NewEncoder(w).Encode(map[string]any{"teams": f.teams})

	case r.Method == http.MethodPost && r.URL.Path == appleDeveloperPortalLegacyPath+appleDeveloperAppGroupsListPath:
		_ = r.ParseForm()
		pageNum, _ := strconv.Atoi(r.Form.Get("pageNumber"))
		if pageNum <= 0 {
			pageNum = 1
		}
		list := make([]developerAppGroupPayload, 0, len(f.appGroups))
		for _, g := range f.appGroups {
			list = append(list, developerAppGroupPayload{
				ApplicationGroup: g.ID,
				Identifier:       g.Identifier,
				Name:             g.Name,
				Prefix:           g.Prefix,
				Status:           "current",
			})
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"resultCode":           0,
			"pageNumber":           pageNum,
			"pageSize":             appleDeveloperAppGroupsPageSize,
			"totalRecords":         len(list),
			"applicationGroupList": list,
		})

	case r.Method == http.MethodPost && r.URL.Path == appleDeveloperPortalLegacyPath+appleDeveloperAppGroupsCreatePath:
		if r.Header.Get("csrf") != f.csrf || r.Header.Get("csrf_ts") != f.csrfTS {
			w.WriteHeader(http.StatusForbidden)
			return
		}
		_ = r.ParseForm()
		ident := r.Form.Get("identifier")
		name := r.Form.Get("name")
		f.writeRequests = append(f.writeRequests, "CREATE_APP_GROUP:"+ident)
		f.nextID++
		created := applePortalAppGroup{
			ID:         fmt.Sprintf("GRP%04d", f.nextID),
			Identifier: ident,
			Name:       name,
			Prefix:     r.Form.Get("teamId"),
			Status:     "current",
		}
		f.appGroups = append(f.appGroups, created)
		_ = json.NewEncoder(w).Encode(map[string]any{
			"resultCode": 0,
			"applicationGroup": developerAppGroupPayload{
				ApplicationGroup: created.ID,
				Identifier:       created.Identifier,
				Name:             created.Name,
				Prefix:           created.Prefix,
				Status:           created.Status,
			},
		})

	case r.Method == http.MethodPost && r.URL.Path == appleDeveloperPortalServicesPath+"/cloudContainers" && r.Header.Get("X-HTTP-Method-Override") == http.MethodGet:
		hiddenFilter := r.URL.Query().Get("filter[AND][hidden]") == "true"
		items := make([]map[string]any, 0)
		for _, c := range f.cloudContainers {
			if c.Hidden != hiddenFilter {
				continue
			}
			items = append(items, map[string]any{
				"id":   c.ID,
				"type": "cloudContainers",
				"attributes": map[string]any{
					"identifier": c.Identifier,
					"name":       c.Name,
					"prefix":     c.Prefix,
					"hidden":     c.Hidden,
				},
			})
		}
		total := len(items)
		if f.cloudContainersTotal != nil && !hiddenFilter {
			total = *f.cloudContainersTotal
		}
		resp := map[string]any{
			"data": items,
			"meta": map[string]any{"paging": map[string]any{"total": total}},
		}
		if f.cloudContainersNext != "" && !hiddenFilter {
			resp["links"] = map[string]any{"next": f.cloudContainersNext}
		}
		_ = json.NewEncoder(w).Encode(resp)

	case r.Method == http.MethodPost && r.URL.Path == appleDeveloperPortalServicesPath+"/cloudContainers":
		if r.Header.Get("csrf") != f.csrf || r.Header.Get("csrf_ts") != f.csrfTS {
			w.WriteHeader(http.StatusForbidden)
			return
		}
		var req struct {
			Data struct {
				Type       string            `json:"type"`
				Attributes map[string]string `json:"attributes"`
			} `json:"data"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		ident := req.Data.Attributes["identifier"]
		name := req.Data.Attributes["name"]
		f.writeRequests = append(f.writeRequests, "CREATE_ICLOUD:"+ident)
		f.nextID++
		created := applePortalICloudContainer{
			ID:         fmt.Sprintf("CLD%04d", f.nextID),
			Identifier: ident,
			Name:       name,
			Prefix:     req.Data.Attributes["teamId"],
			Hidden:     false,
		}
		f.cloudContainers = append(f.cloudContainers, created)
		_ = json.NewEncoder(w).Encode(map[string]any{
			"data": map[string]any{
				"id":   created.ID,
				"type": "cloudContainers",
				"attributes": map[string]any{
					"identifier": created.Identifier,
					"name":       created.Name,
					"prefix":     created.Prefix,
					"hidden":     created.Hidden,
				},
			},
		})

	case r.Method == http.MethodPost && r.URL.Path == appleDeveloperPortalServicesPath+"/bundleIds" && r.Header.Get("X-HTTP-Method-Override") == http.MethodGet:
		var proxy developerPortalProxyReadRequest
		_ = json.NewDecoder(r.Body).Decode(&proxy)
		q, _ := url.ParseQuery(proxy.URLEncodedQueryParams)
		platformFilter := q.Get("filter[platform]")
		items := make([]map[string]any, 0)
		if platformFilter == appleDeveloperServiceIDsListPlatform {
			for _, s := range f.serviceIDs {
				items = append(items, map[string]any{
					"id":   s.ID,
					"type": "bundleIds",
					"attributes": map[string]any{
						"identifier": s.Identifier,
						"name":       s.Name,
						"platform":   "SERVICES",
					},
				})
			}
		} else {
			for _, b := range f.bundles {
				items = append(items, map[string]any{
					"id":   b.ID,
					"type": "bundleIds",
					"attributes": map[string]any{
						"identifier": b.Identifier,
						"name":       b.Name,
						"platform":   b.Platform,
						"wildcard":   b.Wildcard,
					},
				})
			}
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"data": items})

	case r.Method == http.MethodPost && r.URL.Path == appleDeveloperPortalServicesPath+"/bundleIds":
		if r.Header.Get("csrf") != f.csrf || r.Header.Get("csrf_ts") != f.csrfTS {
			w.WriteHeader(http.StatusForbidden)
			return
		}
		var req struct {
			Data struct {
				Type       string            `json:"type"`
				Attributes map[string]string `json:"attributes"`
			} `json:"data"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		ident := req.Data.Attributes["identifier"]
		name := req.Data.Attributes["name"]
		f.writeRequests = append(f.writeRequests, "CREATE_SERVICE_ID:"+ident)
		f.nextID++
		created := applePortalServiceID{
			ID:         fmt.Sprintf("SRV%04d", f.nextID),
			Identifier: ident,
			Name:       name,
			Platform:   "SERVICES",
		}
		f.serviceIDs = append(f.serviceIDs, created)
		if f.omitServiceIDOnCreate {
			w.WriteHeader(http.StatusCreated)
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"data": map[string]any{
				"id":   created.ID,
				"type": "bundleIds",
				"attributes": map[string]any{
					"identifier": created.Identifier,
					"name":       created.Name,
					"platform":   created.Platform,
				},
			},
		})

	case r.Method == http.MethodPost && strings.HasPrefix(r.URL.Path, appleDeveloperPortalServicesPath+"/bundleIds/") && r.Header.Get("X-HTTP-Method-Override") == http.MethodGet:
		id := strings.TrimPrefix(r.URL.Path, appleDeveloperPortalServicesPath+"/bundleIds/")
		for _, s := range f.serviceIDs {
			if s.ID == id {
				_ = json.NewEncoder(w).Encode(map[string]any{
					"data": map[string]any{
						"id":   s.ID,
						"type": "bundleIds",
						"attributes": map[string]any{
							"identifier": s.Identifier,
							"name":       s.Name,
							"platform":   "SERVICES",
						},
						"relationships": map[string]any{
							"bundleIdCapabilities": map[string]any{"data": []any{}},
						},
					},
					"included": []any{},
				})
				return
			}
		}
		b, ok := f.bundles[id]
		if !ok {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		refs := make([]map[string]any, 0, len(b.Capabilities))
		for _, capRes := range b.Capabilities {
			refs = append(refs, map[string]any{"type": "bundleIdCapabilities", "id": capRes.ID})
		}
		rels := map[string]any{}
		if !f.omitCapabilitiesRel {
			capRel := map[string]any{
				"data": refs,
				"meta": map[string]any{"paging": map[string]any{"total": len(refs), "limit": appleDeveloperBundleIDCapabilitiesIncludeLimit}},
			}
			if f.truncateCapabilities {
				capRel["links"] = map[string]any{"next": f.server.URL + "/next-page"}
			}
			rels["bundleIdCapabilities"] = capRel
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"data": map[string]any{
				"id":   b.ID,
				"type": "bundleIds",
				"attributes": map[string]any{
					"identifier":        b.Identifier,
					"name":              b.Name,
					"platform":          b.Platform,
					"wildcard":          b.Wildcard,
					"~permissions.edit": true,
				},
				"relationships": rels,
			},
			"included": b.Capabilities,
		})

	case r.Method == http.MethodPatch && strings.HasPrefix(r.URL.Path, appleDeveloperPortalServicesPath+"/bundleIds/"):
		if r.Header.Get("csrf") != f.csrf || r.Header.Get("csrf_ts") != f.csrfTS {
			w.WriteHeader(http.StatusForbidden)
			return
		}
		id := strings.TrimPrefix(r.URL.Path, appleDeveloperPortalServicesPath+"/bundleIds/")
		b, ok := f.bundles[id]
		if !ok {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		var req developerBundleIDPatchRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		var attrs map[string]any
		if err := json.Unmarshal(req.Data.Attributes, &attrs); err != nil || attrs["teamId"] == "" {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		if _, leaked := attrs["~permissions.edit"]; leaked {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		var capRel developerPortalResourceRelationship
		if err := json.Unmarshal(req.Data.Relationships["bundleIdCapabilities"], &capRel); err != nil {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		f.writeRequests = append(f.writeRequests, "PATCH_BUNDLE:"+b.Identifier)
		updated := make([]developerPortalResource, 0, len(capRel.Data))
		for _, capRes := range capRel.Data {
			if capRes.ID == "" {
				f.nextID++
				capRes.ID = fmt.Sprintf("CAP%04d", f.nextID)
			}
			updated = append(updated, capRes)
		}
		b.Capabilities = updated
		w.WriteHeader(http.StatusOK)
		_ = json.NewEncoder(w).Encode(map[string]any{"data": map[string]any{"id": b.ID, "type": "bundleIds"}})

	default:
		w.WriteHeader(http.StatusNotFound)
	}
}

func makeCapabilityFixture(id, capID string, enabled bool, extraRels map[string]string) developerPortalResource {
	rels := map[string]json.RawMessage{
		"capability": json.RawMessage(fmt.Sprintf(`{"data":{"type":"capabilities","id":%q}}`, capID)),
	}
	for k, v := range extraRels {
		rels[k] = json.RawMessage(v)
	}
	return developerPortalResource{
		ID:            id,
		Type:          "bundleIdCapabilities",
		Attributes:    json.RawMessage(fmt.Sprintf(`{"enabled":%t,"settings":[]}`, enabled)),
		Relationships: rels,
	}
}

func writeTestPortalProject(t *testing.T, yamlBody string) *project {
	t.Helper()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "nsgo.yaml"), []byte(yamlBody), 0o644); err != nil {
		t.Fatal(err)
	}
	p, err := load(dir)
	if err != nil {
		t.Fatalf("load project: %v", err)
	}
	return p
}

func TestApplePortalIDsCreateAssignAndIdempotent(t *testing.T) {
	p := writeTestPortalProject(t, `
name: Orbit Notes
id: dev.example.orbit
widgets:
  - kind: status
cloud:
  kv_store: true
  containers:
    - iCloud.dev.example.orbit
apple:
  sign_in_with_apple: true
  services_id: dev.example.orbit.web
`)

	fake := newFakeDeveloperPortalServer(t)
	// App bundle already has PUSH_NOTIFICATIONS which MUST be preserved on PATCH.
	fake.addBundle("BAPP1", "dev.example.orbit", "IOS",
		makeCapabilityFixture("CAP_PUSH", "PUSH_NOTIFICATIONS", true, nil),
	)
	fake.addBundle("BWID1", "dev.example.orbit.widgets", "IOS")
	fake.seedCachedSession(t, t.TempDir(), "dev@example.com")

	// Dry run previews creates and assignments without sending any mutating request.
	dryRes, err := syncApplePortalIDs(t.Context(), p, applePortalIDsOptions{
		dryRun:     true,
		webOptions: fake.clientOptions(),
	})
	if err != nil {
		t.Fatalf("dry-run failed: %v", err)
	}
	if len(fake.writes()) != 0 {
		t.Fatalf("dry-run sent writes: %v", fake.writes())
	}
	if dryRes.Plan.CreateAppGroup == nil || dryRes.Plan.CreateAppGroup.Identifier != "group.dev.example.orbit" {
		t.Fatalf("dry-run plan missing App Group create: %+v", dryRes.Plan.CreateAppGroup)
	}
	if len(dryRes.Plan.CreateICloudContainers) != 1 || dryRes.Plan.CreateICloudContainers[0].Identifier != "iCloud.dev.example.orbit" {
		t.Fatalf("dry-run plan missing iCloud create: %+v", dryRes.Plan.CreateICloudContainers)
	}
	if dryRes.Plan.CreateServicesID == nil || dryRes.Plan.CreateServicesID.Identifier != "dev.example.orbit.web" {
		t.Fatalf("dry-run plan missing Services ID create: %+v", dryRes.Plan.CreateServicesID)
	}
	if len(dryRes.Plan.BundleAssignments) != 2 {
		t.Fatalf("dry-run bundle assignments = %d, want 2: %+v", len(dryRes.Plan.BundleAssignments), dryRes.Plan.BundleAssignments)
	}

	// First real run creates App Group, iCloud container, Services ID and assigns to both bundle IDs.
	res, err := syncApplePortalIDs(t.Context(), p, applePortalIDsOptions{
		webOptions: fake.clientOptions(),
	})
	if err != nil {
		t.Fatalf("first sync failed: %v", err)
	}
	if !res.Changed() {
		t.Fatal("expected first sync to report changes")
	}
	if res.CreatedAppGroup == nil || res.CreatedAppGroup.Identifier != "group.dev.example.orbit" {
		t.Fatalf("created app group = %+v", res.CreatedAppGroup)
	}
	if len(res.CreatedContainers) != 1 || res.CreatedContainers[0].Identifier != "iCloud.dev.example.orbit" {
		t.Fatalf("created iCloud containers = %+v", res.CreatedContainers)
	}
	if res.CreatedServicesID == nil || res.CreatedServicesID.Identifier != "dev.example.orbit.web" {
		t.Fatalf("created Services ID = %+v", res.CreatedServicesID)
	}
	if got := res.AffectedBundleIDs(); !slices.Equal(got, []string{"dev.example.orbit", "dev.example.orbit.widgets"}) {
		t.Fatalf("affected bundle IDs = %v, want [dev.example.orbit dev.example.orbit.widgets]", got)
	}

	wantWrites := []string{
		"CREATE_APP_GROUP:group.dev.example.orbit",
		"CREATE_ICLOUD:iCloud.dev.example.orbit",
		"CREATE_SERVICE_ID:dev.example.orbit.web",
		"PATCH_BUNDLE:dev.example.orbit",
		"PATCH_BUNDLE:dev.example.orbit.widgets",
	}
	if got := fake.writes(); !slices.Equal(got, wantWrites) {
		t.Fatalf("writes = %v, want %v", got, wantWrites)
	}

	// Verify existing PUSH_NOTIFICATIONS capability was preserved alongside APP_GROUPS and ICLOUD.
	fake.mu.Lock()
	appCaps := fake.bundles["BAPP1"].Capabilities
	fake.mu.Unlock()
	var capIDs []string
	for _, c := range appCaps {
		id, err := developerBundleIDCapabilityID(c)
		if err != nil {
			t.Fatal(err)
		}
		capIDs = append(capIDs, id)
	}
	for _, wantCap := range []string{"PUSH_NOTIFICATIONS", "APP_GROUPS", "ICLOUD"} {
		if !slices.Contains(capIDs, wantCap) {
			t.Fatalf("app bundle missing capability %s; have %v", wantCap, capIDs)
		}
	}

	// Verify a provisioning profile granting the created group and iCloud container satisfies NSGo store signing checks.
	granted := map[string]any{
		"com.apple.security.application-groups":            []any{res.CreatedAppGroup.Identifier},
		"com.apple.developer.ubiquity-kvstore-identifier":  "TEAM123456.dev.example.orbit",
		"com.apple.developer.icloud-container-identifiers": []any{res.CreatedContainers[0].Identifier},
	}
	if err := p.checkIOSAppGroup(granted, "test.mobileprovision"); err != nil {
		t.Fatalf("checkIOSAppGroup failed for generated profile: %v", err)
	}
	ents := map[string]any{}
	if err := p.claimCloudEntitlements(ents, granted, "TEAM123456"); err != nil {
		t.Fatalf("claimCloudEntitlements failed for generated profile: %v", err)
	}

	// Second run is completely idempotent and sends zero write requests.
	fake.resetWrites()
	second, err := syncApplePortalIDs(t.Context(), p, applePortalIDsOptions{
		webOptions: fake.clientOptions(),
	})
	if err != nil {
		t.Fatalf("second sync failed: %v", err)
	}
	if second.Changed() {
		t.Fatalf("expected second sync to be a no-op, got %+v", second)
	}
	if len(fake.writes()) != 0 {
		t.Fatalf("second sync sent unexpected writes: %v", fake.writes())
	}
}

func TestApplePortalIDsMissingSessionAndAPIKeyUnaffected(t *testing.T) {
	p := writeTestPortalProject(t, `
name: Orbit Notes
id: dev.example.orbit
widgets:
  - kind: status
`)
	t.Setenv(appleWebAuthSessionDirEnv, t.TempDir())
	t.Setenv(appleWebIDEnv, "")

	_, err := syncApplePortalIDs(t.Context(), p, applePortalIDsOptions{})
	if err == nil || !strings.Contains(err.Error(), "nsgo publish apple login") {
		t.Fatalf("got %v, want error explaining how to run nsgo publish apple login", err)
	}

	// Verify API-key store listing upload still runs cleanly without any Apple web session.
	appDir := writeValidTwoLanguageListings(t, t.TempDir())
	var ascCalls int
	var ascSrv *httptest.Server
	ascSrv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ascCalls++
		switch {
		case r.Method == http.MethodPut && r.URL.Path == "/upload":
			_, _ = io.Copy(io.Discard, r.Body)
			w.WriteHeader(http.StatusOK)
		case r.Method == http.MethodGet && r.URL.Path == "/v1/apps":
			_ = json.NewEncoder(w).Encode(map[string]any{"data": []map[string]any{{"type": "apps", "id": "app-1"}}})
		case r.Method == http.MethodGet && r.URL.Path == "/v1/apps/app-1/appInfos":
			_ = json.NewEncoder(w).Encode(map[string]any{"data": []map[string]any{{"type": "appInfos", "id": "info-1", "attributes": map[string]any{"appStoreState": "PREPARE_FOR_SUBMISSION"}}}})
		case r.Method == http.MethodPatch && r.URL.Path == "/v1/appInfos/info-1":
			w.WriteHeader(http.StatusOK)
		case r.Method == http.MethodGet && r.URL.Path == "/v1/appInfos/info-1/appInfoLocalizations":
			_ = json.NewEncoder(w).Encode(map[string]any{"data": []any{}})
		case r.Method == http.MethodPost && r.URL.Path == "/v1/appInfoLocalizations":
			_ = json.NewEncoder(w).Encode(map[string]any{"data": map[string]any{"type": "appInfoLocalizations", "id": "iloc-1"}})
		case r.Method == http.MethodGet && r.URL.Path == "/v1/apps/app-1/appStoreVersions":
			_ = json.NewEncoder(w).Encode(map[string]any{"data": []map[string]any{{"type": "appStoreVersions", "id": "ver-1"}}})
		case r.Method == http.MethodPatch && r.URL.Path == "/v1/appStoreVersions/ver-1":
			w.WriteHeader(http.StatusOK)
		case r.Method == http.MethodGet && r.URL.Path == "/v1/appStoreVersions/ver-1/appStoreVersionLocalizations":
			_ = json.NewEncoder(w).Encode(map[string]any{"data": []any{}})
		case r.Method == http.MethodPost && r.URL.Path == "/v1/appStoreVersionLocalizations":
			_ = json.NewEncoder(w).Encode(map[string]any{"data": map[string]any{"type": "appStoreVersionLocalizations", "id": "vloc-1"}})
		case r.Method == http.MethodGet && strings.HasSuffix(r.URL.Path, "/appScreenshotSets"):
			_ = json.NewEncoder(w).Encode(map[string]any{"data": []any{}})
		case r.Method == http.MethodPost && r.URL.Path == "/v1/appScreenshotSets":
			_ = json.NewEncoder(w).Encode(map[string]any{"data": map[string]any{"type": "appScreenshotSets", "id": "sset-1"}})
		case r.Method == http.MethodGet && strings.HasSuffix(r.URL.Path, "/appScreenshots"):
			_ = json.NewEncoder(w).Encode(map[string]any{"data": []any{}})
		case r.Method == http.MethodPost && r.URL.Path == "/v1/appScreenshots":
			var req struct {
				Data struct {
					Attributes struct {
						FileSize int `json:"fileSize"`
					} `json:"attributes"`
				} `json:"data"`
			}
			_ = json.NewDecoder(r.Body).Decode(&req)
			_ = json.NewEncoder(w).Encode(map[string]any{"data": map[string]any{"id": "ss-1", "attributes": map[string]any{
				"uploadOperations": []map[string]any{{"method": "PUT", "url": ascSrv.URL + "/upload", "offset": 0, "length": req.Data.Attributes.FileSize}},
			}}})
		case r.Method == http.MethodPatch && r.URL.Path == "/v1/appScreenshots/ss-1":
			w.WriteHeader(http.StatusOK)
		case r.Method == http.MethodGet && strings.HasSuffix(r.URL.Path, "/appPreviewSets"):
			_ = json.NewEncoder(w).Encode(map[string]any{"data": []any{}})
		case r.Method == http.MethodPost && r.URL.Path == "/v1/appPreviewSets":
			_ = json.NewEncoder(w).Encode(map[string]any{"data": map[string]any{"type": "appPreviewSets", "id": "pset-1"}})
		case r.Method == http.MethodGet && strings.HasSuffix(r.URL.Path, "/appPreviews"):
			_ = json.NewEncoder(w).Encode(map[string]any{"data": []any{}})
		case r.Method == http.MethodPost && r.URL.Path == "/v1/appPreviews":
			var req struct {
				Data struct {
					Attributes struct {
						FileSize int `json:"fileSize"`
					} `json:"attributes"`
				} `json:"data"`
			}
			_ = json.NewDecoder(r.Body).Decode(&req)
			_ = json.NewEncoder(w).Encode(map[string]any{"data": map[string]any{"id": "pv-1", "attributes": map[string]any{
				"uploadOperations": []map[string]any{{"method": "PUT", "url": ascSrv.URL + "/upload", "offset": 0, "length": req.Data.Attributes.FileSize}},
			}}})
		case r.Method == http.MethodPatch && r.URL.Path == "/v1/appPreviews/pv-1":
			w.WriteHeader(http.StatusOK)
		case r.Method == http.MethodPatch && (strings.HasSuffix(r.URL.Path, "/relationships/appScreenshots") || strings.HasSuffix(r.URL.Path, "/relationships/appPreviews")):
			w.WriteHeader(http.StatusNoContent)
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer ascSrv.Close()

	if err := publishWithContext(t.Context(), publishOptions{
		store:          "appstore",
		appStoreClient: &appStoreClient{baseURL: ascSrv.URL, httpClient: ascSrv.Client()},
	}, appDir); err != nil {
		t.Fatalf("API-key upload failed without web session: %v", err)
	}
	if ascCalls == 0 {
		t.Fatal("expected API-key upload to execute")
	}
}

func TestApplePortalIDsExtensionsAndManifestPlanning(t *testing.T) {
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "resources", "levels"), 0o755); err != nil {
		t.Fatal(err)
	}
	yamlBody := `
name: Full Suite
id: dev.example.suite
widgets:
  - kind: daily
apple:
  app_group: group.dev.example.custom
  share_types: [public.url]
  services_id: dev.example.suite.signin
app_clip:
  name: Suite Clip
  id: dev.example.suite.Clip
mobile:
  asset_packs:
    - name: levels
      dir: resources/levels
      delivery: install-time
cloud:
  containers:
    - iCloud.dev.example.suite.main
    - iCloud.dev.example.suite.shared
`
	if err := os.WriteFile(filepath.Join(dir, "nsgo.yaml"), []byte(yamlBody), 0o644); err != nil {
		t.Fatal(err)
	}
	p, err := load(dir)
	if err != nil {
		t.Fatalf("load project: %v", err)
	}
	desired, err := planApplePortalDesired(p)
	if err != nil {
		t.Fatalf("planApplePortalDesired: %v", err)
	}
	if desired.AppGroup != "group.dev.example.custom" {
		t.Fatalf("AppGroup = %q, want group.dev.example.custom", desired.AppGroup)
	}
	wantGroupBundles := []string{
		"dev.example.suite",
		"dev.example.suite.widgets",
		"dev.example.suite.share",
		"dev.example.suite.Clip",
		"dev.example.suite.assetdownloader",
	}
	if !slices.Equal(desired.AppGroupBundles, wantGroupBundles) {
		t.Fatalf("AppGroupBundles = %v, want %v", desired.AppGroupBundles, wantGroupBundles)
	}
	if len(desired.ICloudContainers) != 2 {
		t.Fatalf("ICloudContainers = %+v, want 2", desired.ICloudContainers)
	}
	if desired.ServicesID != "dev.example.suite.signin" {
		t.Fatalf("ServicesID = %q", desired.ServicesID)
	}

	// Plain app with no App Group / iCloud / Services ID requires no session and succeeds immediately.
	plain := writeTestPortalProject(t, "name: Plain\nid: dev.example.plain\n")
	t.Setenv(appleWebAuthSessionDirEnv, t.TempDir())
	res, err := syncApplePortalIDs(t.Context(), plain, applePortalIDsOptions{})
	if err != nil {
		t.Fatalf("plain project failed: %v", err)
	}
	if !res.NothingDeclaredInYAML || res.Changed() {
		t.Fatalf("unexpected plain project result: %+v", res)
	}
}

func TestApplePortalIDsHiddenICloudAndFailClosedGuards(t *testing.T) {
	t.Run("detects existing hidden iCloud container without recreating", func(t *testing.T) {
		p := writeTestPortalProject(t, `
name: CloudApp
id: dev.example.cloud
cloud:
  containers:
    - iCloud.dev.example.cloud
`)
		fake := newFakeDeveloperPortalServer(t)
		fake.cloudContainers = append(fake.cloudContainers, applePortalICloudContainer{
			ID:         "CLDHIDDEN1",
			Identifier: "iCloud.dev.example.cloud",
			Name:       "CloudApp iCloud",
			Hidden:     true,
		})
		fake.addBundle("BAPP1", "dev.example.cloud", "IOS")
		fake.seedCachedSession(t, t.TempDir(), "dev@example.com")

		res, err := syncApplePortalIDs(t.Context(), p, applePortalIDsOptions{webOptions: fake.clientOptions()})
		if err != nil {
			t.Fatalf("sync failed: %v", err)
		}
		if len(res.CreatedContainers) != 0 {
			t.Fatalf("should not recreate hidden iCloud container, created %+v", res.CreatedContainers)
		}
		if got := fake.writes(); !slices.Equal(got, []string{"PATCH_BUNDLE:dev.example.cloud"}) {
			t.Fatalf("writes = %v, want only PATCH_BUNDLE", got)
		}
	})

	t.Run("fails closed when iCloud container collection is paginated", func(t *testing.T) {
		p := writeTestPortalProject(t, `
name: CloudApp
id: dev.example.cloud
cloud:
  containers:
    - iCloud.dev.example.cloud
`)
		fake := newFakeDeveloperPortalServer(t)
		fake.cloudContainersNext = fake.server.URL + "/next"
		fake.addBundle("BAPP1", "dev.example.cloud", "IOS")
		fake.seedCachedSession(t, t.TempDir(), "dev@example.com")

		_, err := syncApplePortalIDs(t.Context(), p, applePortalIDsOptions{webOptions: fake.clientOptions()})
		if err == nil || !strings.Contains(err.Error(), "has another page") {
			t.Fatalf("got %v, want paginated preflight error", err)
		}
		if len(fake.writes()) != 0 {
			t.Fatalf("expected 0 writes on incomplete iCloud preflight, got %v", fake.writes())
		}
	})

	t.Run("fails closed when Bundle ID capability graph is truncated", func(t *testing.T) {
		p := writeTestPortalProject(t, `
name: WidgetApp
id: dev.example.widget
widgets:
  - kind: status
`)
		fake := newFakeDeveloperPortalServer(t)
		fake.truncateCapabilities = true
		fake.addBundle("BAPP1", "dev.example.widget", "IOS")
		fake.addBundle("BWID1", "dev.example.widget.widgets", "IOS")
		fake.seedCachedSession(t, t.TempDir(), "dev@example.com")

		_, err := syncApplePortalIDs(t.Context(), p, applePortalIDsOptions{webOptions: fake.clientOptions()})
		if err == nil || !strings.Contains(err.Error(), "paginated and therefore incomplete") {
			t.Fatalf("got %v, want truncated capability graph error", err)
		}
		if len(fake.writes()) != 0 {
			t.Fatalf("expected 0 writes on truncated capability graph, got %v", fake.writes())
		}
	})

	t.Run("fails before writing when target Bundle ID is missing", func(t *testing.T) {
		p := writeTestPortalProject(t, `
name: WidgetApp
id: dev.example.widget
widgets:
  - kind: status
`)
		fake := newFakeDeveloperPortalServer(t)
		fake.addBundle("BAPP1", "dev.example.widget", "IOS")
		// Intentionally omit dev.example.widget.widgets
		fake.seedCachedSession(t, t.TempDir(), "dev@example.com")

		_, err := syncApplePortalIDs(t.Context(), p, applePortalIDsOptions{webOptions: fake.clientOptions()})
		if err == nil || !strings.Contains(err.Error(), "dev.example.widget.widgets") {
			t.Fatalf("got %v, want missing Bundle ID error", err)
		}
		if len(fake.writes()) != 0 {
			t.Fatalf("expected 0 writes when Bundle ID is missing, got %v", fake.writes())
		}
	})

	t.Run("expired session redirect and 401 instruct login", func(t *testing.T) {
		p := writeTestPortalProject(t, `
name: WidgetApp
id: dev.example.widget
widgets:
  - kind: status
`)
		for _, mode := range []string{"401", "redirect"} {
			t.Run(mode, func(t *testing.T) {
				fake := newFakeDeveloperPortalServer(t)
				if mode == "401" {
					fake.failUnauthorized = true
				} else {
					fake.redirectOffOrigin = true
				}
				fake.seedCachedSession(t, t.TempDir(), "dev@example.com")
				_, err := syncApplePortalIDs(t.Context(), p, applePortalIDsOptions{webOptions: fake.clientOptions()})
				if err == nil || !strings.Contains(err.Error(), "nsgo publish apple login") {
					t.Fatalf("mode %s: got %v, want login hint", mode, err)
				}
			})
		}
	})

	t.Run("Services ID create converges by listing when create body is empty", func(t *testing.T) {
		p := writeTestPortalProject(t, `
name: WebAuth
id: dev.example.webauth
apple:
  services_id: dev.example.webauth.web
`)
		fake := newFakeDeveloperPortalServer(t)
		fake.omitServiceIDOnCreate = true
		fake.seedCachedSession(t, t.TempDir(), "dev@example.com")

		res, err := syncApplePortalIDs(t.Context(), p, applePortalIDsOptions{webOptions: fake.clientOptions()})
		if err != nil {
			t.Fatalf("sync failed: %v", err)
		}
		if res.CreatedServicesID == nil || res.CreatedServicesID.Identifier != "dev.example.webauth.web" {
			t.Fatalf("created Services ID = %+v", res.CreatedServicesID)
		}
	})

	t.Run("selects explicit Developer Portal team and refuses provider switch under dry-run", func(t *testing.T) {
		p := writeTestPortalProject(t, `
name: TeamApp
id: dev.example.teamapp
apple:
  services_id: dev.example.teamapp.web
`)
		fake := newFakeDeveloperPortalServer(t)
		fake.teams = []appleDeveloperPortalTeam{
			{TeamID: "TEAMAAA111", Name: "Alpha Org", Status: "active"},
			{TeamID: "TEAMBBB222", Name: "Beta Org", Status: "active"},
		}
		fake.seedCachedSession(t, t.TempDir(), "dev@example.com")

		// Refuses provider switch during -dry-run.
		_, err := syncApplePortalIDs(t.Context(), p, applePortalIDsOptions{
			dryRun:        true,
			appleProvider: "202",
			webOptions:    fake.clientOptions(),
		})
		if err == nil || !strings.Contains(err.Error(), "-dry-run") {
			t.Fatalf("got %v, want dry-run provider switch refusal", err)
		}

		// Explicit -developer-team selects Beta Org cleanly.
		res, err := syncApplePortalIDs(t.Context(), p, applePortalIDsOptions{
			dryRun:        true,
			developerTeam: "TEAMBBB222",
			webOptions:    fake.clientOptions(),
		})
		if err != nil {
			t.Fatalf("dry-run with explicit developer-team failed: %v", err)
		}
		if res.TeamID != "TEAMBBB222" {
			t.Fatalf("TeamID = %q, want TEAMBBB222", res.TeamID)
		}
	})
}

func TestApplePortalIdentifierValidators(t *testing.T) {
	if err := validateDeveloperAppGroupIdentifier("group.dev.example.app"); err != nil {
		t.Fatalf("valid app group rejected: %v", err)
	}
	for _, bad := range []string{"", "dev.example.app", "group.", "group..a", "group.bad id"} {
		if err := validateDeveloperAppGroupIdentifier(bad); err == nil {
			t.Fatalf("expected error for app group %q", bad)
		}
	}

	if err := validateDeveloperICloudContainerIdentifier("iCloud.dev.example.app"); err != nil {
		t.Fatalf("valid iCloud container rejected: %v", err)
	}
	for _, bad := range []string{"", "icloud.dev.example.app", "iCloud.", "iCloud..a", "dev.example.app"} {
		if err := validateDeveloperICloudContainerIdentifier(bad); err == nil {
			t.Fatalf("expected error for iCloud container %q", bad)
		}
	}

	if err := validateDeveloperServiceIDIdentifier("dev.example.app.web"); err != nil {
		t.Fatalf("valid Services ID rejected: %v", err)
	}
	for _, bad := range []string{"", "singlelabel", "dev.example.*", "dev..example", "dev.example.bad id"} {
		if err := validateDeveloperServiceIDIdentifier(bad); err == nil {
			t.Fatalf("expected error for Services ID %q", bad)
		}
	}
}

func TestPublishApplePortalIDsCLICommand(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "nsgo.yaml"), []byte(`
name: Orbit Notes
id: dev.example.orbit
widgets:
  - kind: status
cloud:
  containers:
    - iCloud.dev.example.orbit
`), 0o644); err != nil {
		t.Fatal(err)
	}
	fake := newFakeDeveloperPortalServer(t)
	fake.addBundle("BAPP_IOS", "dev.example.orbit", "IOS")
	fake.addBundle("BAPP_MAC", "dev.example.orbit", "MAC_OS")
	fake.addBundle("BWID_IOS", "dev.example.orbit.widgets", "IOS")
	fake.addBundle("BWID_MAC", "dev.example.orbit.widgets", "MAC_OS")
	fake.seedCachedSession(t, t.TempDir(), "dev@example.com")

	if err := publishApplePortalIDs(t.Context(), []string{"-dry-run", dir}, fake.clientOptions()); err != nil {
		t.Fatalf("publishApplePortalIDs -dry-run failed: %v", err)
	}
	if len(fake.writes()) != 0 {
		t.Fatalf("dry-run sent writes: %v", fake.writes())
	}

	if err := publishApplePortalIDs(t.Context(), []string{dir}, fake.clientOptions()); err != nil {
		t.Fatalf("publishApplePortalIDs failed: %v", err)
	}
	// Both IOS and MAC_OS bundle IDs for app and widgets should be updated.
	if got := fake.writes(); len(got) != 6 {
		t.Fatalf("writes = %v (len %d), want 2 creates + 4 bundle patches", got, len(got))
	}

	fake.resetWrites()
	if err := publishApplePortalIDs(t.Context(), []string{dir}, fake.clientOptions()); err != nil {
		t.Fatalf("second publishApplePortalIDs failed: %v", err)
	}
	if len(fake.writes()) != 0 {
		t.Fatalf("second run sent writes: %v", fake.writes())
	}
}
