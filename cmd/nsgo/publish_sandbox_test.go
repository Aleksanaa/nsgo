package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"
)

func TestSandboxNormalizationAndValidation(t *testing.T) {
	t.Run("territory", func(t *testing.T) {
		valid := map[string]string{
			"USA": "USA",
			"usa": "USA",
			"US":  "USA",
			"us":  "USA",
			"JP":  "JPN",
			"JPN": "JPN",
			"GB":  "GBR",
			"UK":  "GBR",
			"CN":  "CHN",
			"TW":  "TWN",
			"HK":  "HKG",
			"DE":  "DEU",
			"XK":  "XKS",
			"XKS": "XKS",
		}
		for in, want := range valid {
			got, err := normalizeSandboxTerritoryCode(in)
			if err != nil {
				t.Errorf("normalizeSandboxTerritoryCode(%q) error: %v", in, err)
				continue
			}
			if got != want {
				t.Errorf("normalizeSandboxTerritoryCode(%q) = %q, want %q", in, got, want)
			}
		}
		for _, bad := range []string{"", " ", "ZZ", "ZZZ", "001", "EU", "123", "United States", "US1"} {
			if got, err := normalizeSandboxTerritoryCode(bad); err == nil {
				t.Errorf("normalizeSandboxTerritoryCode(%q) = %q, want error", bad, got)
			}
		}
	})

	t.Run("renewalRate", func(t *testing.T) {
		valid := map[string]sandboxRenewalRate{
			"":                                      "",
			"MONTHLY_RENEWAL_EVERY_ONE_HOUR":        sandboxRenewalEveryOneHour,
			"monthly-renewal-every-thirty-minutes":  sandboxRenewalEveryThirtyMinutes,
			"monthly renewal every fifteen minutes": sandboxRenewalEveryFifteenMinutes,
			"MONTHLY_RENEWAL_EVERY_FIVE_MINUTES":    sandboxRenewalEveryFiveMinutes,
			"MONTHLY_RENEWAL_EVERY_THREE_MINUTES":   sandboxRenewalEveryThreeMinutes,
		}
		for in, want := range valid {
			got, err := normalizeSandboxRenewalRate(in)
			if err != nil {
				t.Errorf("normalizeSandboxRenewalRate(%q) error: %v", in, err)
				continue
			}
			if got != want {
				t.Errorf("normalizeSandboxRenewalRate(%q) = %q, want %q", in, got, want)
			}
		}
		if _, err := normalizeSandboxRenewalRate("DAILY"); err == nil {
			t.Fatal("expected error for invalid renewal rate")
		}
	})

	t.Run("email", func(t *testing.T) {
		got, err := validateSandboxEmail(" tester+us@example.com ")
		if err != nil || got != "tester+us@example.com" {
			t.Fatalf("validateSandboxEmail valid = (%q, %v)", got, err)
		}
		for _, bad := range []string{"", "not-an-email", "Tester <tester@example.com>"} {
			if _, err := validateSandboxEmail(bad); err == nil {
				t.Errorf("validateSandboxEmail(%q) succeeded, want error", bad)
			}
		}
	})

	t.Run("password", func(t *testing.T) {
		if _, err := validateSandboxPassword("ValidPass1"); err != nil {
			t.Fatalf("unexpected error for valid password: %v", err)
		}
		for _, bad := range []string{"", "Short1a", "alllower1", "ALLUPPER1", "NoDigitsHere"} {
			if _, err := validateSandboxPassword(bad); err == nil {
				t.Errorf("validateSandboxPassword(%q) succeeded, want error", bad)
			}
		}
	})

	t.Run("splitUniqueCSV", func(t *testing.T) {
		got := splitUniqueCSV(" id-1, id-2 , id-1, , id-3 ")
		want := []string{"id-1", "id-2", "id-3"}
		if strings.Join(got, ",") != strings.Join(want, ",") {
			t.Fatalf("splitUniqueCSV = %v, want %v", got, want)
		}
	})

	t.Run("normalizeASCNextPath", func(t *testing.T) {
		got, err := normalizeASCNextPath("https://api.example.test/v2/sandboxTesters?cursor=abc&limit=200", "https://api.example.test")
		if err != nil || got != "/v2/sandboxTesters?cursor=abc&limit=200" {
			t.Fatalf("same-host next = (%q, %v)", got, err)
		}
		if _, err := normalizeASCNextPath("https://evil.example.test/v2/sandboxTesters", "https://api.example.test"); err == nil {
			t.Fatal("expected error for cross-host pagination link")
		}
		if _, err := normalizeASCNextPath("https://user:pass@api.example.test/v2/sandboxTesters", "https://api.example.test"); err == nil {
			t.Fatal("expected error for userinfo in pagination link")
		}
	})
}

// --- Fake App Store Connect v2 Sandbox API Server ---

type fakeASCSandboxServer struct {
	t *testing.T

	mu            sync.Mutex
	server        *httptest.Server
	testers       []ascSandboxTester
	pageSize      int
	loopNext      bool
	crossHostNext bool
	notFoundPatch bool
	notFoundClear bool

	patchCalls []struct {
		ID   string
		Body ascSandboxTesterUpdateRequest
	}
	clearCalls []ascSandboxClearHistoryRequest
}

func newFakeASCSandboxServer(t *testing.T, testers []ascSandboxTester) *fakeASCSandboxServer {
	t.Helper()
	f := &fakeASCSandboxServer{
		t:       t,
		testers: append([]ascSandboxTester(nil), testers...),
	}
	f.server = httptest.NewServer(http.HandlerFunc(f.handle))
	t.Cleanup(f.server.Close)
	return f
}

func (f *fakeASCSandboxServer) client() *appStoreClient {
	return &appStoreClient{
		baseURL:    f.server.URL,
		httpClient: f.server.Client(),
		tokenFunc: func(context.Context) (string, error) {
			return "fake-jwt-token", nil
		},
	}
}

func (f *fakeASCSandboxServer) deps(stdout *bytes.Buffer) sandboxCommandDeps {
	return sandboxCommandDeps{
		stdout: stdout,
		newASC: func() (*appStoreClient, error) {
			return f.client(), nil
		},
	}
}

func (f *fakeASCSandboxServer) handle(w http.ResponseWriter, r *http.Request) {
	if r.Header.Get("Authorization") != "Bearer fake-jwt-token" {
		http.Error(w, `{"errors":[{"code":"UNAUTHORIZED","title":"Unauthorized"}]}`, http.StatusUnauthorized)
		return
	}

	f.mu.Lock()
	defer f.mu.Unlock()

	switch {
	case r.Method == http.MethodGet && r.URL.Path == "/v2/sandboxTesters":
		offset := 0
		if cur := r.URL.Query().Get("cursor"); cur != "" {
			fmt.Sscanf(cur, "%d", &offset)
		}
		size := f.pageSize
		if size <= 0 {
			size = len(f.testers)
			if size == 0 {
				size = 1
			}
		}
		end := min(offset+size, len(f.testers))
		var slice []ascSandboxTester
		if offset < len(f.testers) {
			slice = f.testers[offset:end]
		}
		resp := ascSandboxTestersListResponse{Data: slice}
		if f.crossHostNext {
			resp.Links.Next = "https://other-host.invalid/v2/sandboxTesters?cursor=1"
		} else if f.loopNext {
			resp.Links.Next = f.server.URL + r.URL.RequestURI()
		} else if end < len(f.testers) {
			resp.Links.Next = fmt.Sprintf("%s/v2/sandboxTesters?cursor=%d&limit=%d", f.server.URL, end, size)
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(resp)

	case r.Method == http.MethodPatch && strings.HasPrefix(r.URL.Path, "/v2/sandboxTesters/"):
		if f.notFoundPatch {
			w.WriteHeader(http.StatusNotFound)
			_, _ = w.Write([]byte(`{"errors":[{"code":"NOT_FOUND","title":"Not Found"}]}`))
			return
		}
		id := strings.TrimPrefix(r.URL.Path, "/v2/sandboxTesters/")
		var req ascSandboxTesterUpdateRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		f.patchCalls = append(f.patchCalls, struct {
			ID   string
			Body ascSandboxTesterUpdateRequest
		}{ID: id, Body: req})

		for i := range f.testers {
			if f.testers[i].ID == id {
				if req.Data.Attributes.Territory != nil {
					f.testers[i].Attributes.Territory = *req.Data.Attributes.Territory
					f.testers[i].Attributes.AppStoreTerritory = *req.Data.Attributes.Territory
				}
				if req.Data.Attributes.InterruptPurchases != nil {
					v := *req.Data.Attributes.InterruptPurchases
					f.testers[i].Attributes.InterruptPurchases = &v
				}
				if req.Data.Attributes.SubscriptionRenewalRate != nil {
					f.testers[i].Attributes.SubscriptionRenewalRate = string(*req.Data.Attributes.SubscriptionRenewalRate)
				}
				w.Header().Set("Content-Type", "application/json")
				_ = json.NewEncoder(w).Encode(ascSandboxTesterSingleResponse{Data: f.testers[i]})
				return
			}
		}
		w.WriteHeader(http.StatusNotFound)

	case r.Method == http.MethodPost && r.URL.Path == "/v2/sandboxTestersClearPurchaseHistoryRequest":
		if f.notFoundClear {
			w.WriteHeader(http.StatusNotFound)
			_, _ = w.Write([]byte(`{"errors":[{"code":"NOT_FOUND","title":"Not Found"}]}`))
			return
		}
		var req ascSandboxClearHistoryRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		f.clearCalls = append(f.clearCalls, req)
		var resp ascSandboxClearHistoryResponse
		resp.Data.Type = ascResourceTypeSandboxTestersClearHistory
		resp.Data.ID = "clear-req-42"
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		_ = json.NewEncoder(w).Encode(resp)

	default:
		http.NotFound(w, r)
	}
}

func TestPublishSandboxList(t *testing.T) {
	testers := []ascSandboxTester{
		{
			Type: ascResourceTypeSandboxTesters,
			ID:   "tester-1",
			Attributes: ascSandboxTesterAttributes{
				FirstName:               "Jane",
				LastName:                "One",
				AccountName:             "jane@example.com",
				Territory:               "USA",
				InterruptPurchases:      new(false),
				SubscriptionRenewalRate: string(sandboxRenewalEveryOneHour),
			},
		},
		{
			Type: ascResourceTypeSandboxTesters,
			ID:   "tester-2",
			Attributes: ascSandboxTesterAttributes{
				FirstName:               "Ken",
				LastName:                "Two",
				Email:                   "ken@example.com",
				AppStoreTerritory:       "JPN",
				InterruptPurchases:      new(true),
				SubscriptionRenewalRate: string(sandboxRenewalEveryFiveMinutes),
			},
		},
		{
			Type: ascResourceTypeSandboxTesters,
			ID:   "tester-3",
			Attributes: ascSandboxTesterAttributes{
				FirstName:         "Amy",
				LastName:          "Three",
				AccountName:       "amy@example.com",
				AppStoreTerritory: "USA",
			},
		},
	}

	srv := newFakeASCSandboxServer(t, testers)
	srv.pageSize = 2

	t.Run("paginates all pages and writes table", func(t *testing.T) {
		var out bytes.Buffer
		if err := publishSandboxWithDeps(t.Context(), []string{"list"}, srv.deps(&out)); err != nil {
			t.Fatalf("list failed: %v", err)
		}
		text := out.String()
		for _, want := range []string{"tester-1", "jane@example.com", "tester-2", "ken@example.com", "JPN", "tester-3", "amy@example.com"} {
			if !strings.Contains(text, want) {
				t.Errorf("table output missing %q:\n%s", want, text)
			}
		}
	})

	t.Run("filters by territory alpha-2 and json output", func(t *testing.T) {
		var out bytes.Buffer
		if err := publishSandboxWithDeps(t.Context(), []string{"list", "-territory", "jp", "-json"}, srv.deps(&out)); err != nil {
			t.Fatalf("list -territory jp failed: %v", err)
		}
		var decoded struct {
			Data []ascSandboxTester `json:"data"`
		}
		if err := json.Unmarshal(out.Bytes(), &decoded); err != nil {
			t.Fatalf("decode json: %v\n%s", err, out.String())
		}
		if len(decoded.Data) != 1 || decoded.Data[0].ID != "tester-2" {
			t.Fatalf("filtered testers = %+v, want only tester-2", decoded.Data)
		}
	})

	t.Run("filters by email case-insensitively across pages", func(t *testing.T) {
		var out bytes.Buffer
		if err := publishSandboxWithDeps(t.Context(), []string{"list", "-email", "AMY@EXAMPLE.COM", "-json"}, srv.deps(&out)); err != nil {
			t.Fatalf("list -email failed: %v", err)
		}
		var decoded struct {
			Data []ascSandboxTester `json:"data"`
		}
		if err := json.Unmarshal(out.Bytes(), &decoded); err != nil {
			t.Fatalf("decode json: %v", err)
		}
		if len(decoded.Data) != 1 || decoded.Data[0].ID != "tester-3" {
			t.Fatalf("filtered testers = %+v, want only tester-3", decoded.Data)
		}
	})

	t.Run("respects limit", func(t *testing.T) {
		var out bytes.Buffer
		if err := publishSandboxWithDeps(t.Context(), []string{"list", "-limit", "1", "-json"}, srv.deps(&out)); err != nil {
			t.Fatalf("list -limit 1 failed: %v", err)
		}
		var decoded struct {
			Data []ascSandboxTester `json:"data"`
		}
		if err := json.Unmarshal(out.Bytes(), &decoded); err != nil {
			t.Fatalf("decode json: %v", err)
		}
		if len(decoded.Data) != 1 {
			t.Fatalf("got %d testers, want 1", len(decoded.Data))
		}
	})

	t.Run("rejects invalid limit before API call", func(t *testing.T) {
		var out bytes.Buffer
		err := publishSandboxWithDeps(t.Context(), []string{"list", "-limit", "201"}, sandboxCommandDeps{
			stdout: &out,
			newASC: func() (*appStoreClient, error) {
				t.Fatal("should not construct client on invalid flags")
				return nil, nil
			},
		})
		if err == nil || !strings.Contains(err.Error(), "-limit") {
			t.Fatalf("got err %v, want -limit error", err)
		}
	})

	t.Run("detects pagination loop and cross-host next link", func(t *testing.T) {
		loopSrv := newFakeASCSandboxServer(t, testers[:1])
		loopSrv.loopNext = true
		var out bytes.Buffer
		if err := publishSandboxWithDeps(t.Context(), []string{"list"}, loopSrv.deps(&out)); err == nil || !strings.Contains(err.Error(), "loop") {
			t.Fatalf("got err %v, want pagination loop error", err)
		}

		crossSrv := newFakeASCSandboxServer(t, testers[:1])
		crossSrv.crossHostNext = true
		if err := publishSandboxWithDeps(t.Context(), []string{"list"}, crossSrv.deps(&out)); err == nil || !strings.Contains(err.Error(), "host") {
			t.Fatalf("got err %v, want cross-host error", err)
		}
	})
}

func TestPublishSandboxUpdateAndClearHistory(t *testing.T) {
	testers := []ascSandboxTester{
		{
			Type: ascResourceTypeSandboxTesters,
			ID:   "tester-1",
			Attributes: ascSandboxTesterAttributes{
				AccountName:             "jane@example.com",
				Territory:               "USA",
				InterruptPurchases:      new(false),
				SubscriptionRenewalRate: string(sandboxRenewalEveryOneHour),
			},
		},
		{
			Type: ascResourceTypeSandboxTesters,
			ID:   "tester-dup-a",
			Attributes: ascSandboxTesterAttributes{
				AccountName: "dup@example.com",
				Territory:   "USA",
			},
		},
		{
			Type: ascResourceTypeSandboxTesters,
			ID:   "tester-dup-b",
			Attributes: ascSandboxTesterAttributes{
				AccountName: "dup@example.com",
				Territory:   "GBR",
			},
		},
	}

	srv := newFakeASCSandboxServer(t, testers)

	t.Run("update by email changes territory, renewal rate and interrupt purchases", func(t *testing.T) {
		var out bytes.Buffer
		err := publishSandboxWithDeps(t.Context(), []string{
			"update",
			"-email", "jane@example.com",
			"-territory", "jp",
			"-subscription-renewal-rate", "monthly-renewal-every-five-minutes",
			"-interrupt-purchases=true",
			"-json",
		}, srv.deps(&out))
		if err != nil {
			t.Fatalf("update failed: %v", err)
		}
		if len(srv.patchCalls) != 1 {
			t.Fatalf("patchCalls = %d, want 1", len(srv.patchCalls))
		}
		call := srv.patchCalls[0]
		if call.ID != "tester-1" || call.Body.Data.Type != ascResourceTypeSandboxTesters || call.Body.Data.ID != "tester-1" {
			t.Fatalf("unexpected patch target: %+v", call)
		}
		if call.Body.Data.Attributes.Territory == nil || *call.Body.Data.Attributes.Territory != "JPN" {
			t.Fatalf("territory = %v, want JPN", call.Body.Data.Attributes.Territory)
		}
		if call.Body.Data.Attributes.SubscriptionRenewalRate == nil || *call.Body.Data.Attributes.SubscriptionRenewalRate != sandboxRenewalEveryFiveMinutes {
			t.Fatalf("renewal rate = %v", call.Body.Data.Attributes.SubscriptionRenewalRate)
		}
		if call.Body.Data.Attributes.InterruptPurchases == nil || !*call.Body.Data.Attributes.InterruptPurchases {
			t.Fatalf("interruptPurchases = %v, want true", call.Body.Data.Attributes.InterruptPurchases)
		}

		var decoded struct {
			Data ascSandboxTester `json:"data"`
		}
		if err := json.Unmarshal(out.Bytes(), &decoded); err != nil {
			t.Fatalf("decode json: %v", err)
		}
		if decoded.Data.Attributes.Territory != "JPN" {
			t.Fatalf("response territory = %q, want JPN", decoded.Data.Attributes.Territory)
		}
	})

	t.Run("update refuses ambiguous email", func(t *testing.T) {
		var out bytes.Buffer
		err := publishSandboxWithDeps(t.Context(), []string{"update", "-email", "dup@example.com", "-territory", "US"}, srv.deps(&out))
		if err == nil || !strings.Contains(err.Error(), "multiple sandbox testers") {
			t.Fatalf("got err %v, want ambiguous match error", err)
		}
	})

	t.Run("update validates required flags before API call", func(t *testing.T) {
		var out bytes.Buffer
		noClientDeps := sandboxCommandDeps{
			stdout: &out,
			newASC: func() (*appStoreClient, error) {
				t.Fatal("should not construct client on validation failure")
				return nil, nil
			},
		}
		if err := publishSandboxWithDeps(t.Context(), []string{"update", "-territory", "US"}, noClientDeps); err == nil || !strings.Contains(err.Error(), "-id or -email") {
			t.Fatalf("got err %v, want -id or -email error", err)
		}
		if err := publishSandboxWithDeps(t.Context(), []string{"update", "-id", "tester-1", "-email", "jane@example.com", "-territory", "US"}, noClientDeps); err == nil || !strings.Contains(err.Error(), "not both") {
			t.Fatalf("got err %v, want not both error", err)
		}
		if err := publishSandboxWithDeps(t.Context(), []string{"update", "-id", "tester-1"}, noClientDeps); err == nil || !strings.Contains(err.Error(), "at least one") {
			t.Fatalf("got err %v, want missing update attribute error", err)
		}
	})

	t.Run("clear-history requires -confirm", func(t *testing.T) {
		var out bytes.Buffer
		err := publishSandboxWithDeps(t.Context(), []string{"clear-history", "-id", "tester-1"}, sandboxCommandDeps{
			stdout: &out,
			newASC: func() (*appStoreClient, error) {
				t.Fatal("should not construct client without -confirm")
				return nil, nil
			},
		})
		if err == nil || !strings.Contains(err.Error(), "-confirm") {
			t.Fatalf("got err %v, want -confirm error", err)
		}
	})

	t.Run("clear-history by email sends v2 clear request", func(t *testing.T) {
		var out bytes.Buffer
		err := publishSandboxWithDeps(t.Context(), []string{"clear-history", "-email", "jane@example.com", "-confirm", "-json"}, srv.deps(&out))
		if err != nil {
			t.Fatalf("clear-history failed: %v", err)
		}
		if len(srv.clearCalls) != 1 {
			t.Fatalf("clearCalls = %d, want 1", len(srv.clearCalls))
		}
		req := srv.clearCalls[0]
		if req.Data.Type != ascResourceTypeSandboxTestersClearHistory {
			t.Fatalf("clear type = %q", req.Data.Type)
		}
		relData := req.Data.Relationships.SandboxTesters.Data
		if len(relData) != 1 || relData[0].Type != ascResourceTypeSandboxTesters || relData[0].ID != "tester-1" {
			t.Fatalf("clear relationship data = %+v", relData)
		}

		var res sandboxClearHistoryResult
		if err := json.Unmarshal(out.Bytes(), &res); err != nil {
			t.Fatalf("decode json: %v", err)
		}
		if !res.Cleared || res.TesterID != "tester-1" || res.RequestID != "clear-req-42" {
			t.Fatalf("clear result = %+v", res)
		}
	})

	t.Run("handles 404 cleanly on update and clear-history", func(t *testing.T) {
		nf := newFakeASCSandboxServer(t, testers)
		nf.notFoundPatch = true
		nf.notFoundClear = true
		var out bytes.Buffer
		if err := publishSandboxWithDeps(t.Context(), []string{"update", "-id", "tester-1", "-territory", "US"}, nf.deps(&out)); err == nil || !strings.Contains(err.Error(), "not available") {
			t.Fatalf("update 404 err = %v", err)
		}
		if err := publishSandboxWithDeps(t.Context(), []string{"clear-history", "-id", "tester-1", "-confirm"}, nf.deps(&out)); err == nil || !strings.Contains(err.Error(), "not available") {
			t.Fatalf("clear-history 404 err = %v", err)
		}
	})
}

// --- Fake Apple Web Session Server for Sandbox Create & Delete ---

type fakeAppleSandboxWebServer struct {
	t *testing.T

	mu                    sync.Mutex
	server                *httptest.Server
	sessionCookie         string
	sessionValid          bool
	accounts              []appleWebSandboxAccount
	totalAccountsOverride *int
	calls                 []string
	validateBodies        []map[string]string
	createBodies          []map[string]string
	deleteBodies          [][]string

	deleteStatusCode       int
	listAfterDeleteFail    int
	keepAccountAfterDelete bool
	listCalls              int
	activeProviderID       int64
	switchedProviders      []int64
}

func newFakeAppleSandboxWebServer(t *testing.T, accounts []appleWebSandboxAccount) *fakeAppleSandboxWebServer {
	t.Helper()
	f := &fakeAppleSandboxWebServer{
		t:                t,
		sessionCookie:    "myacinfo-sandbox-valid",
		sessionValid:     true,
		accounts:         append([]appleWebSandboxAccount(nil), accounts...),
		activeProviderID: 101,
	}
	f.server = httptest.NewTLSServer(http.HandlerFunc(f.handle))
	t.Cleanup(f.server.Close)
	return f
}

func (f *fakeAppleSandboxWebServer) clientOptions() appleWebClientOptions {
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

func (f *fakeAppleSandboxWebServer) seedCachedSession(t *testing.T, cacheDir, email string) {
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
		ProviderName:     "Primary Team",
	}
	if err := saveAppleWebAuthSession(t.Context(), sess); err != nil {
		t.Fatalf("saveAppleWebAuthSession: %v", err)
	}
}

func (f *fakeAppleSandboxWebServer) handle(w http.ResponseWriter, r *http.Request) {
	f.mu.Lock()
	defer f.mu.Unlock()

	cookie, err := r.Cookie("myacinfo")
	if err != nil || cookie.Value != f.sessionCookie || !f.sessionValid {
		w.WriteHeader(http.StatusUnauthorized)
		_, _ = w.Write([]byte(`{"serviceErrors":[{"code":"UNAUTHORIZED"}]}`))
		return
	}

	f.calls = append(f.calls, r.Method+" "+r.URL.Path)

	switch {
	case r.Method == http.MethodGet && r.URL.Path == "/olympus/v1/session":
		available := []appleWebProviderInfo{
			{ProviderID: 101, PublicProviderID: "TEAM101AAA", Name: "Primary Team"},
			{ProviderID: 202, PublicProviderID: "TEAM202BBB", Name: "Second Team"},
		}
		active := available[0]
		for _, p := range available {
			if p.ProviderID == f.activeProviderID {
				active = p
				break
			}
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(appleWebAuthSessionInfo{
			Provider:           active,
			AvailableProviders: available,
			User: struct {
				EmailAddress string `json:"emailAddress"`
			}{EmailAddress: "dev@example.com"},
		})

	case r.Method == http.MethodPost && r.URL.Path == "/olympus/v1/session":
		var payload struct {
			Provider struct {
				ProviderID int64 `json:"providerId"`
			} `json:"provider"`
		}
		if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		f.activeProviderID = payload.Provider.ProviderID
		f.switchedProviders = append(f.switchedProviders, payload.Provider.ProviderID)
		w.WriteHeader(http.StatusOK)

	case r.Method == http.MethodPost && r.URL.Path == "/sandbox/v2/account/validateFields":
		f.assertSandboxHeaders(r)
		var body map[string]string
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		f.validateBodies = append(f.validateBodies, body)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"data":{}}`))

	case r.Method == http.MethodPost && r.URL.Path == "/sandbox/v2/account/create":
		f.assertSandboxHeaders(r)
		var body map[string]string
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		f.createBodies = append(f.createBodies, body)
		f.accounts = append(f.accounts, appleWebSandboxAccount{
			ID:          fmt.Sprintf("sb-%d", len(f.accounts)+1),
			IsInFamily:  new(false),
			FirstName:   body["firstName"],
			LastName:    body["lastName"],
			AccountName: body["acAccountName"],
			StoreFront:  body["storeFront"],
		})
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"data":{}}`))

	case r.Method == http.MethodGet && r.URL.Path == "/sandbox/v2/provider/account/list":
		f.assertSandboxHeaders(r)
		f.listCalls++
		if f.listCalls > 1 && f.listAfterDeleteFail != 0 {
			w.WriteHeader(f.listAfterDeleteFail)
			_, _ = w.Write([]byte(`{"serviceErrors":[{"code":"INTERNAL"}]}`))
			return
		}
		total := len(f.accounts)
		if f.totalAccountsOverride != nil {
			total = *f.totalAccountsOverride
		}
		accounts := f.accounts
		if accounts == nil {
			accounts = []appleWebSandboxAccount{}
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(appleWebSandboxAccountList{
			TotalAccounts:         total,
			TotalInactiveAccounts: 0,
			Accounts:              accounts,
		})

	case r.Method == http.MethodPost && r.URL.Path == "/sandbox/v2/account/delete":
		f.assertSandboxHeaders(r)
		var body struct {
			IDs []string `json:"ids"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		f.deleteBodies = append(f.deleteBodies, body.IDs)
		if f.deleteStatusCode != 0 {
			w.WriteHeader(f.deleteStatusCode)
			_, _ = w.Write([]byte(`{"serviceErrors":[{"code":"DELETE_FAILED"}]}`))
			return
		}
		if !f.keepAccountAfterDelete {
			delSet := make(map[string]bool, len(body.IDs))
			for _, id := range body.IDs {
				delSet[id] = true
			}
			var remaining []appleWebSandboxAccount
			for _, acc := range f.accounts {
				if !delSet[acc.ID] {
					remaining = append(remaining, acc)
				}
			}
			f.accounts = remaining
		}
		w.WriteHeader(http.StatusOK)

	default:
		http.NotFound(w, r)
	}
}

func (f *fakeAppleSandboxWebServer) assertSandboxHeaders(r *http.Request) {
	if got := r.Header.Get("Origin"); got != f.server.URL {
		f.t.Errorf("%s %s Origin = %q, want %q", r.Method, r.URL.Path, got, f.server.URL)
	}
	if got := r.Header.Get("Referer"); got != f.server.URL+"/access/users/sandbox" {
		f.t.Errorf("%s %s Referer = %q, want %q", r.Method, r.URL.Path, got, f.server.URL+"/access/users/sandbox")
	}
	if got := r.Header.Get("Content-Type"); got != "application/json" {
		f.t.Errorf("%s %s Content-Type = %q, want application/json", r.Method, r.URL.Path, got)
	}
}

func TestPublishSandboxCreateWeb(t *testing.T) {
	t.Run("requires -web opt-in", func(t *testing.T) {
		var out bytes.Buffer
		err := publishSandboxWithDeps(t.Context(), []string{
			"create",
			"-first-name", "Jane",
			"-last-name", "Tester",
			"-email", "jane+sb@example.com",
			"-password", "Password1",
			"-territory", "US",
		}, sandboxCommandDeps{stdout: &out})
		if err == nil || !strings.Contains(err.Error(), "-web") {
			t.Fatalf("got err %v, want -web opt-in error", err)
		}
	})

	t.Run("creates tester via cached web session in exact 3-step order", func(t *testing.T) {
		srv := newFakeAppleSandboxWebServer(t, nil)
		srv.seedCachedSession(t, t.TempDir(), "dev@example.com")
		t.Setenv(sandboxPasswordEnv, "EnvPassword9")

		var out bytes.Buffer
		err := publishSandboxWithDeps(t.Context(), []string{
			"create",
			"-web",
			"-first-name", "Jane",
			"-last-name", "Tester",
			"-email", "jane+sb@example.com",
			"-territory", "us",
			"-provider", "TEAM202BBB",
			"-json",
		}, sandboxCommandDeps{
			stdout:     &out,
			webOptions: srv.clientOptions(),
		})
		if err != nil {
			t.Fatalf("create failed: %v", err)
		}

		if len(srv.validateBodies) != 2 {
			t.Fatalf("validateFields calls = %d, want 2", len(srv.validateBodies))
		}
		if _, hasPass := srv.validateBodies[0]["acAccountPassword"]; hasPass {
			t.Fatal("first validateFields call must not include password")
		}
		if srv.validateBodies[1]["acAccountPassword"] != "EnvPassword9" {
			t.Fatalf("second validateFields password = %q", srv.validateBodies[1]["acAccountPassword"])
		}
		if len(srv.createBodies) != 1 {
			t.Fatalf("create calls = %d, want 1", len(srv.createBodies))
		}
		if got := srv.createBodies[0]["storeFront"]; got != "USA" {
			t.Fatalf("storeFront = %q, want USA", got)
		}
		if len(srv.switchedProviders) != 1 || srv.switchedProviders[0] != 202 {
			t.Fatalf("switchedProviders = %v, want [202]", srv.switchedProviders)
		}

		var res sandboxCreateResult
		if err := json.Unmarshal(out.Bytes(), &res); err != nil {
			t.Fatalf("decode json: %v", err)
		}
		if !res.Submitted || res.Email != "jane+sb@example.com" || res.Territory != "USA" {
			t.Fatalf("create result = %+v", res)
		}
	})

	t.Run("missing cached session gives sign-in guidance", func(t *testing.T) {
		t.Setenv(appleWebAuthSessionDirEnv, t.TempDir())
		t.Setenv(appleWebIDEnv, "")
		var out bytes.Buffer
		err := publishSandboxWithDeps(t.Context(), []string{
			"create",
			"-web",
			"-first-name", "Jane",
			"-last-name", "Tester",
			"-email", "jane+sb@example.com",
			"-password", "Password1",
			"-territory", "USA",
		}, sandboxCommandDeps{stdout: &out})
		if err == nil || !strings.Contains(err.Error(), "nsgo publish apple login") {
			t.Fatalf("got err %v, want login hint", err)
		}
	})

	t.Run("expired web session returns re-login hint", func(t *testing.T) {
		srv := newFakeAppleSandboxWebServer(t, nil)
		srv.seedCachedSession(t, t.TempDir(), "dev@example.com")
		srv.sessionValid = false
		var out bytes.Buffer
		err := publishSandboxWithDeps(t.Context(), []string{
			"create",
			"-web",
			"-first-name", "Jane",
			"-last-name", "Tester",
			"-email", "jane+sb@example.com",
			"-password", "Password1",
			"-territory", "USA",
		}, sandboxCommandDeps{
			stdout:     &out,
			webOptions: srv.clientOptions(),
		})
		if err == nil || !strings.Contains(err.Error(), "expired") || !strings.Contains(err.Error(), "nsgo publish apple login") {
			t.Fatalf("got err %v, want expired session login hint", err)
		}
	})
}

func TestPublishSandboxDeleteWeb(t *testing.T) {
	t.Run("requires -web, -id and -confirm", func(t *testing.T) {
		var out bytes.Buffer
		if err := publishSandboxWithDeps(t.Context(), []string{"delete", "-id", "sb-1", "-confirm"}, sandboxCommandDeps{stdout: &out}); err == nil || !strings.Contains(err.Error(), "-web") {
			t.Fatalf("missing -web err = %v", err)
		}
		if err := publishSandboxWithDeps(t.Context(), []string{"delete", "-web", "-confirm"}, sandboxCommandDeps{stdout: &out}); err == nil || !strings.Contains(err.Error(), "-id") {
			t.Fatalf("missing -id err = %v", err)
		}
		if err := publishSandboxWithDeps(t.Context(), []string{"delete", "-web", "-id", "sb-1"}, sandboxCommandDeps{stdout: &out}); err == nil || !strings.Contains(err.Error(), "-confirm") {
			t.Fatalf("missing -confirm err = %v", err)
		}
	})

	t.Run("preflights, deletes deduplicated IDs, and verifies removal", func(t *testing.T) {
		srv := newFakeAppleSandboxWebServer(t, []appleWebSandboxAccount{
			{ID: "sb-1", IsInFamily: new(false), AccountName: "one@example.com"},
			{ID: "sb-2", IsInFamily: new(false), AccountName: "two@example.com"},
			{ID: "sb-keep", IsInFamily: new(false), AccountName: "keep@example.com"},
		})
		srv.seedCachedSession(t, t.TempDir(), "dev@example.com")

		var out bytes.Buffer
		err := publishSandboxWithDeps(t.Context(), []string{
			"delete",
			"-web",
			"-id", "sb-1,sb-2,sb-1",
			"-confirm",
			"-json",
		}, sandboxCommandDeps{
			stdout:     &out,
			webOptions: srv.clientOptions(),
		})
		if err != nil {
			t.Fatalf("delete failed: %v", err)
		}
		if len(srv.deleteBodies) != 1 || strings.Join(srv.deleteBodies[0], ",") != "sb-1,sb-2" {
			t.Fatalf("deleteBodies = %v, want [[sb-1 sb-2]]", srv.deleteBodies)
		}
		if srv.listCalls != 2 {
			t.Fatalf("listCalls = %d, want 2 (preflight + verification)", srv.listCalls)
		}
		var res sandboxDeleteResult
		if err := json.Unmarshal(out.Bytes(), &res); err != nil {
			t.Fatalf("decode json: %v", err)
		}
		if !res.Deleted || strings.Join(res.IDs, ",") != "sb-1,sb-2" {
			t.Fatalf("delete result = %+v", res)
		}
	})

	t.Run("preflight refuses family member, missing isInFamily, missing ID, duplicate ID, and incomplete list", func(t *testing.T) {
		cases := []struct {
			name          string
			accounts      []appleWebSandboxAccount
			totalOverride *int
			targetID      string
			wantSubstr    string
		}{
			{
				name: "family member",
				accounts: []appleWebSandboxAccount{
					{ID: "sb-fam", IsInFamily: new(true)},
				},
				targetID:   "sb-fam",
				wantSubstr: "family member",
			},
			{
				name: "missing isInFamily",
				accounts: []appleWebSandboxAccount{
					{ID: "sb-nil", IsInFamily: nil},
				},
				targetID:   "sb-nil",
				wantSubstr: "omitted isInFamily",
			},
			{
				name: "missing account",
				accounts: []appleWebSandboxAccount{
					{ID: "sb-other", IsInFamily: new(false)},
				},
				targetID:   "sb-missing",
				wantSubstr: "was not found",
			},
			{
				name: "duplicate account in snapshot",
				accounts: []appleWebSandboxAccount{
					{ID: "sb-dup", IsInFamily: new(false)},
					{ID: "sb-dup", IsInFamily: new(false)},
				},
				targetID:   "sb-dup",
				wantSubstr: "appeared 2 times",
			},
			{
				name: "incomplete snapshot",
				accounts: []appleWebSandboxAccount{
					{ID: "sb-1", IsInFamily: new(false)},
				},
				totalOverride: new(51),
				targetID:      "sb-1",
				wantSubstr:    "incomplete snapshot",
			},
		}

		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				srv := newFakeAppleSandboxWebServer(t, tc.accounts)
				srv.totalAccountsOverride = tc.totalOverride
				srv.seedCachedSession(t, t.TempDir(), "dev@example.com")
				var out bytes.Buffer
				err := publishSandboxWithDeps(t.Context(), []string{
					"delete", "-web", "-id", tc.targetID, "-confirm",
				}, sandboxCommandDeps{
					stdout:     &out,
					webOptions: srv.clientOptions(),
				})
				if err == nil || !strings.Contains(err.Error(), tc.wantSubstr) {
					t.Fatalf("got err %v, want substring %q", err, tc.wantSubstr)
				}
				if len(srv.deleteBodies) != 0 {
					t.Fatalf("delete endpoint should not have been called on preflight failure")
				}
			})
		}
	})

	t.Run("reports unknown outcome on 500 delete or failed verification", func(t *testing.T) {
		// 500 during delete
		srv500 := newFakeAppleSandboxWebServer(t, []appleWebSandboxAccount{
			{ID: "sb-1", IsInFamily: new(false)},
		})
		srv500.deleteStatusCode = http.StatusInternalServerError
		srv500.seedCachedSession(t, t.TempDir(), "dev@example.com")
		var out bytes.Buffer
		err := publishSandboxWithDeps(t.Context(), []string{"delete", "-web", "-id", "sb-1", "-confirm"}, sandboxCommandDeps{
			stdout:     &out,
			webOptions: srv500.clientOptions(),
		})
		if err == nil || !strings.Contains(err.Error(), "outcome unknown") {
			t.Fatalf("delete 500 err = %v, want unknown outcome", err)
		}

		// 400 during delete (known rejection, not unknown outcome)
		srv400 := newFakeAppleSandboxWebServer(t, []appleWebSandboxAccount{
			{ID: "sb-1", IsInFamily: new(false)},
		})
		srv400.deleteStatusCode = http.StatusBadRequest
		srv400.seedCachedSession(t, t.TempDir(), "dev@example.com")
		err = publishSandboxWithDeps(t.Context(), []string{"delete", "-web", "-id", "sb-1", "-confirm"}, sandboxCommandDeps{
			stdout:     &out,
			webOptions: srv400.clientOptions(),
		})
		if err == nil || strings.Contains(err.Error(), "outcome unknown") || !strings.Contains(err.Error(), "HTTP 400") {
			t.Fatalf("delete 400 err = %v, want HTTP 400 API error", err)
		}

		// Account still present in verification snapshot
		srvStill := newFakeAppleSandboxWebServer(t, []appleWebSandboxAccount{
			{ID: "sb-1", IsInFamily: new(false)},
		})
		srvStill.keepAccountAfterDelete = true
		srvStill.seedCachedSession(t, t.TempDir(), "dev@example.com")
		err = publishSandboxWithDeps(t.Context(), []string{"delete", "-web", "-id", "sb-1", "-confirm"}, sandboxCommandDeps{
			stdout:     &out,
			webOptions: srvStill.clientOptions(),
		})
		if err == nil || !strings.Contains(err.Error(), "outcome unknown") || !strings.Contains(err.Error(), "still returned") {
			t.Fatalf("postcondition err = %v, want unknown outcome with still returned", err)
		}

		// Verification list fails with 500
		srvVerFail := newFakeAppleSandboxWebServer(t, []appleWebSandboxAccount{
			{ID: "sb-1", IsInFamily: new(false)},
		})
		srvVerFail.listAfterDeleteFail = http.StatusInternalServerError
		srvVerFail.seedCachedSession(t, t.TempDir(), "dev@example.com")
		err = publishSandboxWithDeps(t.Context(), []string{"delete", "-web", "-id", "sb-1", "-confirm"}, sandboxCommandDeps{
			stdout:     &out,
			webOptions: srvVerFail.clientOptions(),
		})
		if err == nil || !strings.Contains(err.Error(), "outcome unknown") {
			t.Fatalf("verification failure err = %v, want unknown outcome", err)
		}
	})
}

func TestPublishSandboxDispatchErrors(t *testing.T) {
	var out bytes.Buffer
	if err := publishSandboxWithDeps(t.Context(), nil, sandboxCommandDeps{stdout: &out}); err == nil || !strings.Contains(err.Error(), "use list, update, clear-history, create or delete") {
		t.Fatalf("empty args err = %v", err)
	}
	if err := publishSandboxWithDeps(t.Context(), []string{"bogus"}, sandboxCommandDeps{stdout: &out}); err == nil || !strings.Contains(err.Error(), "unknown subcommand") {
		t.Fatalf("unknown subcommand err = %v", err)
	}
}
