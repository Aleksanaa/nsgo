package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"
)

const wantFrozenAppCreateBody = `{"data":{"type":"apps","attributes":{"sku":"SKU123","primaryLocale":"en-US","bundleId":"com.example.app"},"relationships":{"appStoreVersions":{"data":[{"type":"appStoreVersions","id":"${new-appStoreVersion}"}]},"appInfos":{"data":[{"type":"appInfos","id":"${new-appInfo}"}]}}},"included":[{"type":"appStoreVersions","id":"${new-appStoreVersion}","attributes":{"versionString":"1.0","platform":"IOS"},"relationships":{"appStoreVersionLocalizations":{"data":[{"type":"appStoreVersionLocalizations","id":"${new-appStoreVersionLocalization}"}]}}},{"type":"appStoreVersionLocalizations","id":"${new-appStoreVersionLocalization}","attributes":{"locale":"en-US"}},{"type":"appInfos","id":"${new-appInfo}","relationships":{"appInfoLocalizations":{"data":[{"type":"appInfoLocalizations","id":"${new-appInfoLocalization}"}]}}},{"type":"appInfoLocalizations","id":"${new-appInfoLocalization}","attributes":{"locale":"en-US","name":"My App"}}]}`

type fakeAppleCreateServer struct {
	t *testing.T

	mu                 sync.Mutex
	server             *httptest.Server
	sessionCookie      string
	providerID         int64
	availableProviders []appleWebProviderInfo
	nextAppSeq         int

	apps          map[string]appleWebAppRecord // id -> record
	takenNames    map[string]bool              // names taken by another account
	requireCoName bool
	raceApp       *appleWebAppRecord // hidden from initial GET /apps, visible after POST 409

	lastCreateBody     string
	lastCreatePlatform string
	lastCreateVersion  string
	lastPermissionOp   string
	mutatingCalls      []string
}

func newFakeAppleCreateServer(t *testing.T) *fakeAppleCreateServer {
	t.Helper()
	f := &fakeAppleCreateServer{
		t:             t,
		sessionCookie: "myacinfo-create-valid",
		providerID:    101,
		availableProviders: []appleWebProviderInfo{
			{ProviderID: 101, PublicProviderID: "TEAM101AAA", Name: "Example Team"},
			{ProviderID: 202, PublicProviderID: "TEAM202BBB", Name: "Other Team"},
		},
		apps:       make(map[string]appleWebAppRecord),
		takenNames: make(map[string]bool),
	}
	f.server = httptest.NewTLSServer(http.HandlerFunc(f.handle))
	t.Cleanup(f.server.Close)
	return f
}

func (f *fakeAppleCreateServer) clientOptions() appleWebClientOptions {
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

func (f *fakeAppleCreateServer) seedCachedSession(t *testing.T, cacheDir, email string) {
	t.Helper()
	t.Setenv(appleWebAuthSessionDirEnv, cacheDir)
	t.Setenv(appleWebIDEnv, "")
	t.Setenv(appleWebProviderEnv, "")
	jar, err := newAppleWebCookieJar()
	if err != nil {
		t.Fatal(err)
	}
	jar.hydrate(map[string][]applePersistedCookie{
		f.server.URL + "/": {
			{
				Origin: f.server.URL,
				Name:   "myacinfo",
				Value:  f.sessionCookie,
				Path:   "/",
				Secure: true,
			},
		},
	})
	sess := &appleWebAuthSession{
		Client:           newAppleWebHTTPClient(jar, f.clientOptions()),
		Endpoints:        f.clientOptions().endpoints,
		UserEmail:        email,
		ProviderID:       101,
		PublicProviderID: "TEAM101AAA",
		ProviderName:     "Example Team",
	}
	if err := saveAppleWebAuthSession(t.Context(), sess); err != nil {
		t.Fatalf("saveAppleWebAuthSession: %v", err)
	}
}

func (f *fakeAppleCreateServer) writeCount() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return len(f.mutatingCalls)
}

func (f *fakeAppleCreateServer) resetWriteCounts() {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.mutatingCalls = nil
}

func (f *fakeAppleCreateServer) handle(w http.ResponseWriter, r *http.Request) {
	f.mu.Lock()
	defer f.mu.Unlock()

	if c, err := r.Cookie("myacinfo"); err != nil || c.Value != f.sessionCookie {
		w.WriteHeader(http.StatusUnauthorized)
		_, _ = w.Write([]byte(`{"errors":[{"code":"UNAUTHORIZED"}]}`))
		return
	}

	switch {
	case r.Method == http.MethodGet && r.URL.Path == "/olympus/v1/session":
		current := f.availableProviders[0]
		for _, p := range f.availableProviders {
			if p.ProviderID == f.providerID {
				current = p
				break
			}
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"provider":           current,
			"availableProviders": f.availableProviders,
			"user":               map[string]string{"emailAddress": "dev@example.com"},
		})

	case r.Method == http.MethodPost && r.URL.Path == "/olympus/v1/session":
		f.mutatingCalls = append(f.mutatingCalls, "POST /olympus/v1/session")
		var body struct {
			Provider struct {
				ProviderID int64 `json:"providerId"`
			} `json:"provider"`
		}
		_ = json.NewDecoder(r.Body).Decode(&body)
		f.providerID = body.Provider.ProviderID
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{}`))

	case r.Method == http.MethodGet && r.URL.Path == "/iris/v1/apps":
		filterBundle := strings.TrimSpace(r.URL.Query().Get("filter[bundleId]"))
		filterSKU := strings.TrimSpace(r.URL.Query().Get("filter[sku]"))
		data := make([]map[string]any, 0)
		for _, app := range f.apps {
			if filterBundle != "" && !strings.EqualFold(app.BundleID, filterBundle) {
				continue
			}
			if filterSKU != "" && app.SKU != filterSKU {
				continue
			}
			data = append(data, map[string]any{
				"type": "apps",
				"id":   app.ID,
				"attributes": map[string]any{
					"name":          app.Name,
					"bundleId":      app.BundleID,
					"sku":           app.SKU,
					"primaryLocale": app.PrimaryLocale,
				},
			})
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"data": data})

	case r.Method == http.MethodPost && r.URL.Path == "/iris/v1/apps":
		f.mutatingCalls = append(f.mutatingCalls, "POST /iris/v1/apps")
		raw, _ := io.ReadAll(r.Body)
		f.lastCreateBody = string(raw)

		var payload struct {
			Data struct {
				Attributes struct {
					SKU           string `json:"sku"`
					PrimaryLocale string `json:"primaryLocale"`
					BundleID      string `json:"bundleId"`
					CompanyName   string `json:"companyName"`
				} `json:"attributes"`
			} `json:"data"`
			Included []struct {
				Type       string         `json:"type"`
				Attributes map[string]any `json:"attributes"`
			} `json:"included"`
		}
		if err := json.Unmarshal(raw, &payload); err != nil {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		var appName, platform, version string
		for _, inc := range payload.Included {
			switch inc.Type {
			case "appInfoLocalizations":
				appName, _ = inc.Attributes["name"].(string)
			case "appStoreVersions":
				platform, _ = inc.Attributes["platform"].(string)
				version, _ = inc.Attributes["versionString"].(string)
			}
		}
		f.lastCreatePlatform = platform
		f.lastCreateVersion = version

		if f.requireCoName && strings.TrimSpace(payload.Data.Attributes.CompanyName) == "" {
			w.WriteHeader(http.StatusUnprocessableEntity)
			_, _ = w.Write([]byte(`{"errors":[{"code":"ENTITY_ERROR.ATTRIBUTE.REQUIRED","attributeName":"companyName","title":"An attribute value is required.","detail":"You must provide a value for the attribute 'companyName'."}]}`))
			return
		}

		if f.raceApp != nil {
			raced := *f.raceApp
			f.apps[raced.ID] = raced
			f.raceApp = nil
			w.WriteHeader(http.StatusConflict)
			_, _ = w.Write([]byte(`{"errors":[{"code":"ENTITY_ERROR.ATTRIBUTE.INVALID.DUPLICATE"},{"code":"ENTITY_ERROR.ATTRIBUTE.INVALID.DUPLICATE.SAME_ACCOUNT"}]}`))
			return
		}

		for _, existing := range f.apps {
			if strings.EqualFold(existing.BundleID, payload.Data.Attributes.BundleID) || existing.SKU == payload.Data.Attributes.SKU {
				w.WriteHeader(http.StatusConflict)
				_, _ = w.Write([]byte(`{"errors":[{"code":"ENTITY_ERROR.ATTRIBUTE.INVALID.DUPLICATE.SAME_ACCOUNT","title":"Duplicate","detail":"Already exists"}]}`))
				return
			}
		}

		if f.takenNames[appName] {
			w.WriteHeader(http.StatusConflict)
			_, _ = w.Write([]byte(`{"errors":[{"code":"ENTITY_ERROR.ATTRIBUTE.INVALID.DUPLICATE.DIFFERENT_ACCOUNT","title":"App Name Taken","detail":"The app name you entered is already being used for another app in your account or by another developer."}]}`))
			return
		}

		f.nextAppSeq++
		id := fmt.Sprintf("675900%04d", f.nextAppSeq)
		rec := appleWebAppRecord{
			ID:            id,
			Name:          appName,
			BundleID:      payload.Data.Attributes.BundleID,
			SKU:           payload.Data.Attributes.SKU,
			PrimaryLocale: payload.Data.Attributes.PrimaryLocale,
		}
		f.apps[id] = rec
		w.WriteHeader(http.StatusCreated)
		_ = json.NewEncoder(w).Encode(map[string]any{
			"data": map[string]any{
				"type": "apps",
				"id":   rec.ID,
				"attributes": map[string]any{
					"name":          rec.Name,
					"bundleId":      rec.BundleID,
					"sku":           rec.SKU,
					"primaryLocale": rec.PrimaryLocale,
				},
			},
		})

	case r.Method == http.MethodPost && r.URL.Path == "/iris/v1/userAppPermissions":
		f.mutatingCalls = append(f.mutatingCalls, "POST /iris/v1/userAppPermissions")
		var payload struct {
			Data struct {
				Type       string `json:"type"`
				Attributes struct {
					AppAdamID         string `json:"appAdamId"`
					OperationType     string `json:"operationType"`
					UserOperationType string `json:"userOperationType"`
				} `json:"attributes"`
			} `json:"data"`
		}
		if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		if payload.Data.Type != "userAppPermissions" || payload.Data.Attributes.UserOperationType != "ALL_SILOABLE_USERS" {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		f.lastPermissionOp = payload.Data.Attributes.OperationType
		w.WriteHeader(http.StatusCreated)
		_, _ = w.Write([]byte(`{"data":{}}`))

	default:
		w.WriteHeader(http.StatusNotFound)
	}
}

func TestBuildAppCreateRequestMatchesCapturedContract(t *testing.T) {
	req := buildAppCreateRequest(appleWebAppCreateAttrs{
		Name:          "My App",
		BundleID:      "com.example.app",
		SKU:           "SKU123",
		PrimaryLocale: "en-US",
		Platform:      "IOS",
		VersionString: "1.0",
	})
	raw, err := json.Marshal(req)
	if err != nil {
		t.Fatal(err)
	}
	if string(raw) != wantFrozenAppCreateBody {
		t.Fatalf("body mismatch:\ngot:  %s\nwant: %s", string(raw), wantFrozenAppCreateBody)
	}
}

func TestSetUserAppPermissionContract(t *testing.T) {
	for _, tc := range []struct {
		access string
		wantOp string
	}{
		{"full", "GRANT"},
		{"limited", "REVOKE"},
	} {
		t.Run(tc.access, func(t *testing.T) {
			srv := newFakeAppleCreateServer(t)
			cacheDir := t.TempDir()
			srv.seedCachedSession(t, cacheDir, "dev@example.com")

			sess, err := loadAppleWebSession(t.Context(), "dev@example.com", srv.clientOptions())
			if err != nil {
				t.Fatal(err)
			}
			client := newAppleWebClient(sess, srv.clientOptions().minRequestInterval)
			if err := client.setUserAppPermission(t.Context(), "123456", tc.access); err != nil {
				t.Fatalf("setUserAppPermission(%s): %v", tc.access, err)
			}
			if srv.lastPermissionOp != tc.wantOp {
				t.Fatalf("operationType = %q, want %q", srv.lastPermissionOp, tc.wantOp)
			}
		})
	}
}

func TestResolveAppStoreCreateConfigFromProjectAndListings(t *testing.T) {
	t.Run("nsgo.yaml defaults and multi-platform universal", func(t *testing.T) {
		dir := t.TempDir()
		writeFiles(t, dir, map[string]string{
			"nsgo.yaml": strings.Join([]string{
				"name: Hello App",
				"id: dev.example.hello",
				"version: 1.2.0",
				"i18n:",
				"  source: zh",
				"build:",
				"  targets: [macos_arm64, ios, android_arm64, web]",
			}, "\n") + "\n",
		})
		cfg, err := resolveAppStoreCreateConfig(appStoreCreateOptions{autoRename: true}, dir)
		if err != nil {
			t.Fatal(err)
		}
		if cfg.Attrs.Name != "Hello App" {
			t.Errorf("Name = %q, want Hello App", cfg.Attrs.Name)
		}
		if cfg.Attrs.BundleID != "dev.example.hello" {
			t.Errorf("BundleID = %q, want dev.example.hello", cfg.Attrs.BundleID)
		}
		if cfg.Attrs.SKU != "dev.example.hello" {
			t.Errorf("SKU = %q, want dev.example.hello", cfg.Attrs.SKU)
		}
		if cfg.Attrs.PrimaryLocale != "zh-Hans" {
			t.Errorf("PrimaryLocale = %q, want zh-Hans", cfg.Attrs.PrimaryLocale)
		}
		if cfg.Attrs.Platform != "UNIVERSAL" {
			t.Errorf("Platform = %q, want UNIVERSAL", cfg.Attrs.Platform)
		}
		if cfg.Attrs.VersionString != "1.2.0" {
			t.Errorf("VersionString = %q, want 1.2.0", cfg.Attrs.VersionString)
		}
	})

	t.Run("listings override nsgo.yaml and flags override listings", func(t *testing.T) {
		dir := t.TempDir()
		writeFiles(t, dir, map[string]string{
			"nsgo.yaml": "name: Raw Name\nid: dev.example.raw\nversion: 0.1.0\n",
			"store/listing.yaml": strings.Join([]string{
				"version: 1",
				"default_locale: en-GB",
				"app_store:",
				"  bundle_id: dev.example.store",
				"  sku: STORE-SKU-01",
				"  platforms: [macos]",
				"  version: 2.0.0",
				"  company_name: Example Co",
				"  user_access: limited",
				"  users: [user-1, user-2, user-1]",
			}, "\n") + "\n",
			"store/en-GB/listing.yaml": strings.Join([]string{
				"version: 1",
				"title: Store Display Name",
				"app_store:",
				"  title: App Store Title",
			}, "\n") + "\n",
		})
		cfg, err := resolveAppStoreCreateConfig(appStoreCreateOptions{autoRename: true}, dir)
		if err != nil {
			t.Fatal(err)
		}
		if cfg.Attrs.Name != "App Store Title" {
			t.Errorf("Name = %q, want App Store Title", cfg.Attrs.Name)
		}
		if cfg.Attrs.BundleID != "dev.example.store" {
			t.Errorf("BundleID = %q, want dev.example.store", cfg.Attrs.BundleID)
		}
		if cfg.Attrs.SKU != "STORE-SKU-01" {
			t.Errorf("SKU = %q, want STORE-SKU-01", cfg.Attrs.SKU)
		}
		if cfg.Attrs.PrimaryLocale != "en-GB" {
			t.Errorf("PrimaryLocale = %q, want en-GB", cfg.Attrs.PrimaryLocale)
		}
		if cfg.Attrs.Platform != "MAC_OS" {
			t.Errorf("Platform = %q, want MAC_OS", cfg.Attrs.Platform)
		}
		if cfg.Attrs.VersionString != "2.0.0" {
			t.Errorf("VersionString = %q, want 2.0.0", cfg.Attrs.VersionString)
		}
		if cfg.Attrs.CompanyName != "Example Co" {
			t.Errorf("CompanyName = %q, want Example Co", cfg.Attrs.CompanyName)
		}
		if cfg.Access != "limited" || !slices.Equal(cfg.Users, []string{"user-1", "user-2"}) {
			t.Errorf("Access/Users = %q / %v, want limited / [user-1 user-2]", cfg.Access, cfg.Users)
		}

		// Explicit CLI flags win over listing.yaml (including overriding access to full).
		cfgFlag, err := resolveAppStoreCreateConfig(appStoreCreateOptions{
			name:          "CLI Name",
			bundleID:      "dev.example.cli",
			sku:           "CLI-SKU",
			primaryLocale: "ja",
			platform:      "ios,macos",
			version:       "3.0",
			companyName:   "CLI Corp",
			access:        "full",
			autoRename:    false,
		}, dir)
		if err != nil {
			t.Fatalf("resolveAppStoreCreateConfig with CLI overrides: %v", err)
		}
		if cfgFlag.Attrs.Name != "CLI Name" || cfgFlag.Attrs.BundleID != "dev.example.cli" ||
			cfgFlag.Attrs.SKU != "CLI-SKU" || cfgFlag.Attrs.PrimaryLocale != "ja" ||
			cfgFlag.Attrs.Platform != "UNIVERSAL" || cfgFlag.Attrs.VersionString != "3.0" ||
			cfgFlag.Attrs.CompanyName != "CLI Corp" || cfgFlag.Access != "full" || len(cfgFlag.Users) != 0 {
			t.Fatalf("unexpected CLI override config: %+v", cfgFlag)
		}
	})

	t.Run("nsgo.yaml without build.targets defaults to IOS and explicit targets infer MAC_OS or TV_OS", func(t *testing.T) {
		for _, tc := range []struct {
			name    string
			targets string
			want    string
		}{
			{"omitted targets", "", "IOS"},
			{"macos only", "build:\n  targets: [macos_arm64, web]\n", "MAC_OS"},
			{"tvos only", "build:\n  targets: [tvos]\n", "TV_OS"},
			{"ios and macos", "build:\n  targets: [ios, macos_arm64]\n", "UNIVERSAL"},
		} {
			t.Run(tc.name, func(t *testing.T) {
				dir := t.TempDir()
				writeFiles(t, dir, map[string]string{
					"nsgo.yaml": "name: Target App\nid: dev.example.target\nversion: 1.0\n" + tc.targets,
				})
				cfg, err := resolveAppStoreCreateConfig(appStoreCreateOptions{autoRename: true}, dir)
				if err != nil {
					t.Fatal(err)
				}
				if cfg.Attrs.Platform != tc.want {
					t.Errorf("Platform = %q, want %q", cfg.Attrs.Platform, tc.want)
				}
			})
		}
	})

	t.Run("validation rejects invalid inputs before session lookup", func(t *testing.T) {
		emptyDir := t.TempDir()
		t.Setenv(appleWebAuthSessionDirEnv, t.TempDir())
		for _, tc := range []struct {
			name string
			opts appStoreCreateOptions
			want string
		}{
			{"missing name", appStoreCreateOptions{bundleID: "dev.example.a"}, "app name is required"},
			{"missing bundle id", appStoreCreateOptions{name: "Hello"}, "bundle ID is required"},
			{"name too long", appStoreCreateOptions{name: strings.Repeat("a", 31), bundleID: "dev.example.a"}, "max 30"},
			{"bad locale", appStoreCreateOptions{name: "Hello", bundleID: "dev.example.a", primaryLocale: "xx-YY"}, "unsupported App Store primary locale"},
			{"bad platform", appStoreCreateOptions{name: "Hello", bundleID: "dev.example.a", platform: "visionos"}, "unsupported for App Store Connect app creation"},
			{"bad access", appStoreCreateOptions{name: "Hello", bundleID: "dev.example.a", access: "admin"}, "-access must be full or limited"},
			{"user without access", appStoreCreateOptions{name: "Hello", bundleID: "dev.example.a", users: []string{"u1"}}, "-user requires -access limited"},
			{"user with full access", appStoreCreateOptions{name: "Hello", bundleID: "dev.example.a", access: "full", users: []string{"u1"}}, "-user requires -access limited"},
			{"empty user", appStoreCreateOptions{name: "Hello", bundleID: "dev.example.a", access: "limited", users: []string{"  "}}, "-user must not be empty"},
		} {
			t.Run(tc.name, func(t *testing.T) {
				_, err := publishAppStoreCreate(t.Context(), tc.opts, emptyDir)
				if err == nil || !strings.Contains(err.Error(), tc.want) {
					t.Fatalf("err = %v, want substring %q", err, tc.want)
				}
			})
		}
	})
}

func TestPublishAppStoreCreateAndIdempotentRepeat(t *testing.T) {
	srv := newFakeAppleCreateServer(t)
	cacheDir := t.TempDir()
	srv.seedCachedSession(t, cacheDir, "dev@example.com")

	appDir := t.TempDir()
	writeFiles(t, appDir, map[string]string{
		"nsgo.yaml": "name: My App\nid: com.example.app\nversion: 1.0\nbuild:\n  targets: [ios]\n",
		"store/listing.yaml": strings.Join([]string{
			"version: 1",
			"default_locale: en-US",
			"app_store:",
			"  sku: SKU123",
		}, "\n") + "\n",
	})

	// First run creates the app record.
	res1, err := publishAppStoreCreate(t.Context(), appStoreCreateOptions{
		autoRename: true,
		webOptions: srv.clientOptions(),
	}, appDir)
	if err != nil {
		t.Fatalf("first create: %v", err)
	}
	if res1.AlreadyExists {
		t.Fatal("first run reported AlreadyExists=true, want false")
	}
	if res1.App.ID == "" || res1.App.BundleID != "com.example.app" || res1.App.Name != "My App" || res1.App.SKU != "SKU123" {
		t.Fatalf("unexpected created app: %+v", res1.App)
	}
	if srv.lastCreateBody != wantFrozenAppCreateBody {
		t.Fatalf("POST /iris/v1/apps body mismatch:\ngot:  %s\nwant: %s", srv.lastCreateBody, wantFrozenAppCreateBody)
	}
	if srv.writeCount() != 1 {
		t.Fatalf("writeCount after create = %d, want 1", srv.writeCount())
	}

	// Second run finds the existing record by bundle ID and sends zero writes.
	srv.resetWriteCounts()
	res2, err := publishAppStoreCreate(t.Context(), appStoreCreateOptions{
		autoRename: true,
		webOptions: srv.clientOptions(),
	}, appDir)
	if err != nil {
		t.Fatalf("second create: %v", err)
	}
	if !res2.AlreadyExists {
		t.Fatal("second run reported AlreadyExists=false, want true")
	}
	if res2.App.ID != res1.App.ID {
		t.Fatalf("second run app ID = %q, want %q", res2.App.ID, res1.App.ID)
	}
	if srv.writeCount() != 0 {
		t.Fatalf("second run sent %d mutating calls (%v), want 0", srv.writeCount(), srv.mutatingCalls)
	}
}

func TestPublishAppStoreCreateDryRun(t *testing.T) {
	srv := newFakeAppleCreateServer(t)
	cacheDir := t.TempDir()
	srv.seedCachedSession(t, cacheDir, "dev@example.com")

	appDir := t.TempDir()
	writeFiles(t, appDir, map[string]string{
		"nsgo.yaml": "name: Dry App\nid: com.example.dry\nversion: 1.0\n",
	})

	// Dry run does not mutate anything.
	res, err := publishAppStoreCreate(t.Context(), appStoreCreateOptions{
		dryRun:     true,
		autoRename: true,
		webOptions: srv.clientOptions(),
	}, appDir)
	if err != nil {
		t.Fatalf("dry-run create: %v", err)
	}
	if !res.DryRun || res.AlreadyExists {
		t.Fatalf("unexpected dry-run result: %+v", res)
	}
	if srv.writeCount() != 0 {
		t.Fatalf("dry-run sent %d mutating calls, want 0", srv.writeCount())
	}

	// Dry run refuses switching provider on cached session.
	_, err = publishAppStoreCreate(t.Context(), appStoreCreateOptions{
		dryRun:        true,
		appleProvider: "202",
		autoRename:    true,
		webOptions:    srv.clientOptions(),
	}, appDir)
	if err == nil || !strings.Contains(err.Error(), "-dry-run") {
		t.Fatalf("got %v, want error refusing provider switch under -dry-run", err)
	}
	if srv.writeCount() != 0 {
		t.Fatalf("refused dry-run sent %d mutating calls, want 0", srv.writeCount())
	}
}

func TestPublishAppStoreCreateRequiresWebSessionAndLeavesAPIKeyUnaffected(t *testing.T) {
	t.Setenv(appleWebAuthSessionDirEnv, t.TempDir())
	t.Setenv(appleWebIDEnv, "")

	appDir := t.TempDir()
	writeFiles(t, appDir, map[string]string{
		"nsgo.yaml": "name: Session App\nid: com.example.session\nversion: 1.0\n",
		"store/listing.yaml": strings.Join([]string{
			"version: 1",
			"default_locale: en-US",
			"app_store:",
			"  bundle_id: com.example.session",
			"  platform: ios",
			"  version: 1.0",
		}, "\n") + "\n",
		"store/en-US/listing.yaml": strings.Join([]string{
			"version: 1",
			"title: Session App",
			"description: Great app.",
			"support_url: https://example.com/support",
		}, "\n") + "\n",
	})

	// Without a cached session, create fails with sign-in instructions.
	_, err := publishAppStoreCreate(t.Context(), appStoreCreateOptions{autoRename: true}, appDir)
	if err == nil || !strings.Contains(err.Error(), "nsgo publish apple login") {
		t.Fatalf("got %v, want error explaining how to run nsgo publish apple login", err)
	}

	// API-key store listing upload remains completely unaffected without a web session.
	ascSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/v1/apps":
			_, _ = w.Write([]byte(`{"data":[{"type":"apps","id":"app-42","attributes":{"bundleId":"com.example.session"}}]}`))
		case r.Method == http.MethodGet && r.URL.Path == "/v1/apps/app-42/appInfos":
			_, _ = w.Write([]byte(`{"data":[{"type":"appInfos","id":"info-1","attributes":{"appStoreState":"PREPARE_FOR_SUBMISSION"}}]}`))
		case r.Method == http.MethodGet && r.URL.Path == "/v1/appInfos/info-1/appInfoLocalizations":
			_, _ = w.Write([]byte(`{"data":[{"type":"appInfoLocalizations","id":"iloc-1","attributes":{"locale":"en-US"}}]}`))
		case r.Method == http.MethodPatch && r.URL.Path == "/v1/appInfoLocalizations/iloc-1":
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"data":{"type":"appInfoLocalizations","id":"iloc-1"}}`))
		case r.Method == http.MethodGet && r.URL.Path == "/v1/apps/app-42/appStoreVersions":
			_, _ = w.Write([]byte(`{"data":[{"type":"appStoreVersions","id":"ver-1","attributes":{"platform":"IOS","versionString":"1.0","appStoreState":"PREPARE_FOR_SUBMISSION"}}]}`))
		case r.Method == http.MethodGet && r.URL.Path == "/v1/appStoreVersions/ver-1/appStoreVersionLocalizations":
			_, _ = w.Write([]byte(`{"data":[{"type":"appStoreVersionLocalizations","id":"vloc-1","attributes":{"locale":"en-US"}}]}`))
		case r.Method == http.MethodPatch && r.URL.Path == "/v1/appStoreVersionLocalizations/vloc-1":
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"data":{"type":"appStoreVersionLocalizations","id":"vloc-1"}}`))
		default:
			t.Errorf("unexpected ASC request: %s %s", r.Method, r.URL.Path)
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer ascSrv.Close()

	err = publishWithContext(t.Context(), publishOptions{
		store: "appstore",
		appStoreClient: &appStoreClient{
			baseURL:    ascSrv.URL,
			httpClient: ascSrv.Client(),
		},
	}, appDir)
	if err != nil {
		t.Fatalf("API-key publish -store appstore failed without web session: %v", err)
	}
}

func TestPublishAppStoreCreateExpiredSession(t *testing.T) {
	srv := newFakeAppleCreateServer(t)
	cacheDir := t.TempDir()
	srv.seedCachedSession(t, cacheDir, "dev@example.com")
	// Rotate server cookie so cached session gets 401.
	srv.mu.Lock()
	srv.sessionCookie = "rotated-cookie"
	srv.mu.Unlock()

	appDir := t.TempDir()
	writeFiles(t, appDir, map[string]string{
		"nsgo.yaml": "name: Expired App\nid: com.example.expired\nversion: 1.0\n",
	})

	_, err := publishAppStoreCreate(t.Context(), appStoreCreateOptions{
		autoRename: true,
		webOptions: srv.clientOptions(),
	}, appDir)
	if err == nil || !strings.Contains(err.Error(), "nsgo publish apple login") {
		t.Fatalf("got %v, want session-expired error with login instructions", err)
	}
}

func TestPublishAppStoreCreateRaceConflictAndAutoRename(t *testing.T) {
	t.Run("409 race with matching app succeeds as no-op without auto-rename", func(t *testing.T) {
		srv := newFakeAppleCreateServer(t)
		cacheDir := t.TempDir()
		srv.seedCachedSession(t, cacheDir, "dev@example.com")
		srv.raceApp = &appleWebAppRecord{
			ID:       "999001",
			Name:     "Race App",
			BundleID: "com.example.race",
			SKU:      "RACE-SKU",
		}

		res, err := publishAppStoreCreate(t.Context(), appStoreCreateOptions{
			name:       "Race App",
			bundleID:   "com.example.race",
			sku:        "RACE-SKU",
			autoRename: true,
			webOptions: srv.clientOptions(),
		}, t.TempDir())
		if err != nil {
			t.Fatalf("race create: %v", err)
		}
		if !res.AlreadyExists || res.App.ID != "999001" {
			t.Fatalf("unexpected race result: %+v", res)
		}
		if srv.writeCount() != 1 {
			t.Fatalf("writeCount = %d, want 1 (no auto-rename retry)", srv.writeCount())
		}
	})

	t.Run("409 race with mismatched SKU fails without auto-rename", func(t *testing.T) {
		srv := newFakeAppleCreateServer(t)
		cacheDir := t.TempDir()
		srv.seedCachedSession(t, cacheDir, "dev@example.com")
		srv.raceApp = &appleWebAppRecord{
			ID:       "999002",
			Name:     "Race App",
			BundleID: "com.example.race",
			SKU:      "OTHER-SKU",
		}

		_, err := publishAppStoreCreate(t.Context(), appStoreCreateOptions{
			name:       "Race App",
			bundleID:   "com.example.race",
			sku:        "NEW-SKU",
			autoRename: true,
			webOptions: srv.clientOptions(),
		}, t.TempDir())
		if err == nil || !strings.Contains(err.Error(), "does not match requested") {
			t.Fatalf("got %v, want mismatch error", err)
		}
		if srv.writeCount() != 1 {
			t.Fatalf("writeCount = %d, want 1 (must not auto-rename past bundle conflict)", srv.writeCount())
		}
	})

	t.Run("409 race with SKU held by another bundle ID fails without auto-rename", func(t *testing.T) {
		srv := newFakeAppleCreateServer(t)
		cacheDir := t.TempDir()
		srv.seedCachedSession(t, cacheDir, "dev@example.com")
		srv.raceApp = &appleWebAppRecord{
			ID:       "999003",
			Name:     "Other App",
			BundleID: "com.example.other",
			SKU:      "SHARED-SKU",
		}

		_, err := publishAppStoreCreate(t.Context(), appStoreCreateOptions{
			name:       "New App",
			bundleID:   "com.example.new",
			sku:        "SHARED-SKU",
			autoRename: true,
			webOptions: srv.clientOptions(),
		}, t.TempDir())
		if err == nil || !strings.Contains(err.Error(), "SKU \"SHARED-SKU\" is already used") {
			t.Fatalf("got %v, want SKU collision error", err)
		}
		if srv.writeCount() != 1 {
			t.Fatalf("writeCount = %d, want 1", srv.writeCount())
		}
	})

	t.Run("duplicate name by another account triggers auto-rename", func(t *testing.T) {
		srv := newFakeAppleCreateServer(t)
		cacheDir := t.TempDir()
		srv.seedCachedSession(t, cacheDir, "dev@example.com")
		srv.takenNames["Hello"] = true
		srv.takenNames["Hello - hello"] = true

		res, err := publishAppStoreCreate(t.Context(), appStoreCreateOptions{
			name:       "Hello",
			bundleID:   "com.example.hello",
			sku:        "HELLO-SKU",
			autoRename: true,
			webOptions: srv.clientOptions(),
		}, t.TempDir())
		if err != nil {
			t.Fatalf("auto-rename create: %v", err)
		}
		if res.App.Name != "Hello - hello-2" {
			t.Fatalf("created Name = %q, want %q", res.App.Name, "Hello - hello-2")
		}
	})

	t.Run("duplicate name with auto-rename=false fails with hint", func(t *testing.T) {
		srv := newFakeAppleCreateServer(t)
		cacheDir := t.TempDir()
		srv.seedCachedSession(t, cacheDir, "dev@example.com")
		srv.takenNames["Hello"] = true

		_, err := publishAppStoreCreate(t.Context(), appStoreCreateOptions{
			name:       "Hello",
			bundleID:   "com.example.hello",
			sku:        "HELLO-SKU",
			autoRename: false,
			webOptions: srv.clientOptions(),
		}, t.TempDir())
		if err == nil || !strings.Contains(err.Error(), "already in use") {
			t.Fatalf("got %v, want duplicate app name hint", err)
		}
	})

	t.Run("missing companyName error explains -company-name", func(t *testing.T) {
		srv := newFakeAppleCreateServer(t)
		cacheDir := t.TempDir()
		srv.seedCachedSession(t, cacheDir, "dev@example.com")
		srv.requireCoName = true

		_, err := publishAppStoreCreate(t.Context(), appStoreCreateOptions{
			name:       "First App",
			bundleID:   "com.example.first",
			sku:        "FIRST-SKU",
			autoRename: true,
			webOptions: srv.clientOptions(),
		}, t.TempDir())
		if err == nil || !strings.Contains(err.Error(), "-company-name") {
			t.Fatalf("got %v, want company name hint", err)
		}

		// Providing companyName succeeds.
		res, err := publishAppStoreCreate(t.Context(), appStoreCreateOptions{
			name:        "First App",
			bundleID:    "com.example.first",
			sku:         "FIRST-SKU",
			companyName: "Example LLC",
			autoRename:  true,
			webOptions:  srv.clientOptions(),
		}, t.TempDir())
		if err != nil {
			t.Fatalf("create with companyName: %v", err)
		}
		if res.App.ID == "" {
			t.Fatal("expected created app ID")
		}
	})
}

func TestPublishAppStoreCreateUserAccess(t *testing.T) {
	t.Run("access full sets GRANT via web API without API key", func(t *testing.T) {
		srv := newFakeAppleCreateServer(t)
		cacheDir := t.TempDir()
		srv.seedCachedSession(t, cacheDir, "dev@example.com")

		res, err := publishAppStoreCreate(t.Context(), appStoreCreateOptions{
			name:       "Full Access App",
			bundleID:   "com.example.full",
			sku:        "FULL-1",
			access:     "full",
			autoRename: true,
			webOptions: srv.clientOptions(),
		}, t.TempDir())
		if err != nil {
			t.Fatalf("create with -access full: %v", err)
		}
		if res.Access != "full" || srv.lastPermissionOp != "GRANT" {
			t.Fatalf("access=%q op=%q, want full / GRANT", res.Access, srv.lastPermissionOp)
		}
	})

	t.Run("access limited without users sets REVOKE via web API", func(t *testing.T) {
		srv := newFakeAppleCreateServer(t)
		cacheDir := t.TempDir()
		srv.seedCachedSession(t, cacheDir, "dev@example.com")

		res, err := publishAppStoreCreate(t.Context(), appStoreCreateOptions{
			name:       "Limited App",
			bundleID:   "com.example.limited",
			sku:        "LIM-1",
			access:     "limited",
			autoRename: true,
			webOptions: srv.clientOptions(),
		}, t.TempDir())
		if err != nil {
			t.Fatalf("create with -access limited: %v", err)
		}
		if res.Access != "limited" || srv.lastPermissionOp != "REVOKE" {
			t.Fatalf("access=%q op=%q, want limited / REVOKE", res.Access, srv.lastPermissionOp)
		}
	})

	t.Run("access limited with specific users validates and grants visibleApps", func(t *testing.T) {
		srv := newFakeAppleCreateServer(t)
		cacheDir := t.TempDir()
		srv.seedCachedSession(t, cacheDir, "dev@example.com")

		var granted []string
		ascSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			switch {
			case r.Method == http.MethodGet && (r.URL.Path == "/v1/users/u1" || r.URL.Path == "/v1/users/u2"):
				id := strings.TrimPrefix(r.URL.Path, "/v1/users/")
				_ = json.NewEncoder(w).Encode(map[string]any{
					"data": map[string]any{
						"type":       "users",
						"id":         id,
						"attributes": map[string]any{"allAppsVisible": false},
					},
				})
			case r.Method == http.MethodPost && strings.HasSuffix(r.URL.Path, "/relationships/visibleApps"):
				userID := strings.TrimSuffix(strings.TrimPrefix(r.URL.Path, "/v1/users/"), "/relationships/visibleApps")
				granted = append(granted, userID)
				w.WriteHeader(http.StatusNoContent)
			default:
				w.WriteHeader(http.StatusNotFound)
			}
		}))
		defer ascSrv.Close()

		res, err := publishAppStoreCreate(t.Context(), appStoreCreateOptions{
			name:       "Scoped App",
			bundleID:   "com.example.scoped",
			sku:        "SCOPED-1",
			access:     "limited",
			users:      []string{"u1", "u2"},
			autoRename: true,
			webOptions: srv.clientOptions(),
			appStoreClient: &appStoreClient{
				baseURL:    ascSrv.URL,
				httpClient: ascSrv.Client(),
			},
		}, t.TempDir())
		if err != nil {
			t.Fatalf("create with limited users: %v", err)
		}
		if srv.lastPermissionOp != "REVOKE" {
			t.Fatalf("permission op = %q, want REVOKE", srv.lastPermissionOp)
		}
		if !slices.Equal(granted, []string{"u1", "u2"}) || !slices.Equal(res.Users, []string{"u1", "u2"}) {
			t.Fatalf("granted=%v res.Users=%v, want [u1 u2]", granted, res.Users)
		}
	})

	t.Run("user preflight rejects unknown or allAppsVisible user before POST /apps", func(t *testing.T) {
		srv := newFakeAppleCreateServer(t)
		cacheDir := t.TempDir()
		srv.seedCachedSession(t, cacheDir, "dev@example.com")

		ascSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			switch r.URL.Path {
			case "/v1/users/admin":
				_ = json.NewEncoder(w).Encode(map[string]any{
					"data": map[string]any{
						"type":       "users",
						"id":         "admin",
						"attributes": map[string]any{"allAppsVisible": true},
					},
				})
			default:
				w.WriteHeader(http.StatusNotFound)
				_, _ = w.Write([]byte(`{"errors":[{"code":"NOT_FOUND","title":"Not Found"}]}`))
			}
		}))
		defer ascSrv.Close()

		ascClient := &appStoreClient{baseURL: ascSrv.URL, httpClient: ascSrv.Client()}

		_, err := publishAppStoreCreate(t.Context(), appStoreCreateOptions{
			name:           "Preflight App",
			bundleID:       "com.example.preflight",
			sku:            "PRE-1",
			access:         "limited",
			users:          []string{"missing"},
			webOptions:     srv.clientOptions(),
			appStoreClient: ascClient,
		}, t.TempDir())
		if err == nil || !strings.Contains(err.Error(), "unknown App Store Connect user ID") {
			t.Fatalf("got %v, want unknown user error", err)
		}

		_, err = publishAppStoreCreate(t.Context(), appStoreCreateOptions{
			name:           "Preflight App",
			bundleID:       "com.example.preflight",
			sku:            "PRE-1",
			access:         "limited",
			users:          []string{"admin"},
			webOptions:     srv.clientOptions(),
			appStoreClient: ascClient,
		}, t.TempDir())
		if err == nil || !strings.Contains(err.Error(), "already has access to all apps") {
			t.Fatalf("got %v, want allAppsVisible error", err)
		}
		if srv.writeCount() != 0 {
			t.Fatalf("failed preflight sent %d Iris writes, want 0", srv.writeCount())
		}
	})

	t.Run("partial grant failure rolls back already-granted users", func(t *testing.T) {
		srv := newFakeAppleCreateServer(t)
		cacheDir := t.TempDir()
		srv.seedCachedSession(t, cacheDir, "dev@example.com")

		var rolledBack []string
		ascSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			switch {
			case r.Method == http.MethodGet && (r.URL.Path == "/v1/users/u1" || r.URL.Path == "/v1/users/u2"):
				id := strings.TrimPrefix(r.URL.Path, "/v1/users/")
				_ = json.NewEncoder(w).Encode(map[string]any{
					"data": map[string]any{
						"type":       "users",
						"id":         id,
						"attributes": map[string]any{"allAppsVisible": false},
					},
				})
			case r.Method == http.MethodPost && r.URL.Path == "/v1/users/u1/relationships/visibleApps":
				w.WriteHeader(http.StatusNoContent)
			case r.Method == http.MethodPost && r.URL.Path == "/v1/users/u2/relationships/visibleApps":
				w.WriteHeader(http.StatusInternalServerError)
				_, _ = w.Write([]byte(`{"errors":[{"code":"UNEXPECTED_ERROR","title":"Boom"}]}`))
			case r.Method == http.MethodDelete && strings.HasSuffix(r.URL.Path, "/relationships/visibleApps"):
				userID := strings.TrimSuffix(strings.TrimPrefix(r.URL.Path, "/v1/users/"), "/relationships/visibleApps")
				rolledBack = append(rolledBack, userID)
				w.WriteHeader(http.StatusNoContent)
			default:
				w.WriteHeader(http.StatusNotFound)
			}
		}))
		defer ascSrv.Close()

		_, err := publishAppStoreCreate(t.Context(), appStoreCreateOptions{
			name:       "Rollback App",
			bundleID:   "com.example.rollback",
			sku:        "RB-1",
			access:     "limited",
			users:      []string{"u1", "u2"},
			autoRename: true,
			webOptions: srv.clientOptions(),
			appStoreClient: &appStoreClient{
				baseURL:    ascSrv.URL,
				httpClient: ascSrv.Client(),
			},
		}, t.TempDir())
		if err == nil || !strings.Contains(err.Error(), `grant app access to user "u2"`) {
			t.Fatalf("got %v, want grant error for u2", err)
		}
		if !slices.Equal(rolledBack, []string{"u1", "u2"}) {
			t.Fatalf("rolledBack = %v, want [u1 u2]", rolledBack)
		}
	})
}

func TestAutoRenameFormattingHelpers(t *testing.T) {
	if got := bundleIDNameSuffix("com.example.my_app"); got != "my-app" {
		t.Errorf("bundleIDNameSuffix = %q, want my-app", got)
	}
	if got := autoRenameCandidate("Hello", "hello", 0); got != "Hello - hello" {
		t.Errorf("attempt 0 = %q, want Hello - hello", got)
	}
	if got := autoRenameCandidate("Hello", "hello", 2); got != "Hello - hello-3" {
		t.Errorf("attempt 2 = %q, want Hello - hello-3", got)
	}
	long := formatAppNameWithSuffix(strings.Repeat("VeryLongAppName", 3), "app")
	if len([]rune(long)) > appStoreTitleMax {
		t.Errorf("truncated name %q exceeds %d runes", long, appStoreTitleMax)
	}
}

func TestLoadStoreListingsAcceptsCreateFields(t *testing.T) {
	dir := t.TempDir()
	writeFiles(t, dir, map[string]string{
		"nsgo.yaml": "name: Hello\nid: com.example.hello\nversion: 1.0\n",
		"store/listing.yaml": strings.Join([]string{
			"version: 1",
			"default_locale: en-US",
			"app_store:",
			"  platforms: [macos]",
			"  sku: HELLO-MAC",
			"  company_name: Example Inc",
			"  user_access: full",
		}, "\n") + "\n",
		"store/en-US/listing.yaml": strings.Join([]string{
			"version: 1",
			"title: Hello",
			"description: A macOS app.",
			"support_url: https://example.com/support",
		}, "\n") + "\n",
	})
	p, err := load(dir)
	if err != nil {
		t.Fatal(err)
	}
	listings, err := loadStoreListings(filepath.Join(dir, "store"), p)
	if err != nil {
		t.Fatalf("loadStoreListings failed with create fields: %v", err)
	}
	if listings.Manifest.AppStore.Platform != "macos" {
		t.Errorf("Platform = %q, want macos (from platforms[0])", listings.Manifest.AppStore.Platform)
	}
	if err := listings.validate([]string{storeTargetAppStore}); err != nil {
		t.Fatalf("listings.validate failed: %v", err)
	}
	// Ensure no stray files were created in dir.
	if _, err := os.Stat(filepath.Join(dir, "store", "listing.yaml")); err != nil {
		t.Fatal(err)
	}
}

func TestPublishAppleWebCreateRouting(t *testing.T) {
	t.Setenv(appleWebAuthSessionDirEnv, t.TempDir())
	t.Setenv(appleWebIDEnv, "")

	err := publishAppleWeb(t.Context(), []string{"create", "-name", "CLI Route App", "-bundle-id", "com.example.route", t.TempDir()})
	if err == nil || !strings.Contains(err.Error(), "nsgo publish apple login") {
		t.Fatalf("publishAppleWeb(create) = %v, want login instructions", err)
	}

	err = publishAppleWeb(t.Context(), []string{"bogus"})
	if err == nil || !strings.Contains(err.Error(), "create") {
		t.Fatalf("publishAppleWeb(bogus) = %v, want error mentioning create", err)
	}
}
