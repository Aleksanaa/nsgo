package main

import (
	"bytes"
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"testing"
	"time"
)

type fakeAppleAPIKeyRecord struct {
	KeyID            string
	Name             string
	Kind             string // "team" or "individual"
	IssuerID         string
	Roles            []string
	Active           bool
	AllAppsVisible   bool
	KeyType          string
	LastUsed         string
	GeneratedByID    string
	GeneratedByFirst string
	GeneratedByLast  string
	RevokedByID      string
	PrivateKeyPEM    []byte
	PublicKey        *ecdsa.PublicKey
	Downloaded       bool
}

type fakeAppleOlympusActorRecord struct {
	ID        string
	Roles     []string
	FirstName string
	LastName  string
}

type fakeAppleAPIKeysServer struct {
	t *testing.T

	mu                 sync.Mutex
	server             *httptest.Server
	sessionCookieValue string
	issuerID           string
	teamKeys           []*fakeAppleAPIKeyRecord
	individualKeys     []*fakeAppleAPIKeyRecord
	actors             []fakeAppleOlympusActorRecord
	teamListStatus     int
	teamPage2Status    int
	indListStatus      int
	actorGetStatus     int
	downloadFailStatus []int // per-attempt failure statuses before serving P8
	overrideP8Payload  string
	createCalls        int
	downloadCalls      int
	revokeCalls        int
	nextKeySeq         int
	teamPageSize       int
	indPageSize        int
	actorPageSize      int
}

func newFakeAppleAPIKeysServer(t *testing.T) *fakeAppleAPIKeysServer {
	t.Helper()
	f := &fakeAppleAPIKeysServer{
		t:                  t,
		sessionCookieValue: "myacinfo-admin-session",
		issuerID:           "69a6de70-0000-47e3-e053-5b8c7c11a4d1",
	}
	f.server = httptest.NewTLSServer(http.HandlerFunc(f.handle))
	t.Cleanup(f.server.Close)
	return f
}

func (f *fakeAppleAPIKeysServer) clientOptions() appleWebClientOptions {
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

func (f *fakeAppleAPIKeysServer) seedCachedSession(t *testing.T) {
	t.Helper()
	cacheDir := filepath.Join(t.TempDir(), "apple-web-cache")
	t.Setenv(appleWebAuthSessionDirEnv, cacheDir)
	t.Setenv(appleWebIDEnv, "")
	t.Setenv(appleWebProviderEnv, "")

	jar, err := newAppleWebCookieJar()
	if err != nil {
		t.Fatal(err)
	}
	ep := f.clientOptions().endpoints.normalized()
	sess := &appleWebAuthSession{
		Client:           newAppleWebHTTPClient(jar, f.clientOptions()),
		Endpoints:        ep,
		ProviderID:       101,
		PublicProviderID: "TEAM101AAA",
		ProviderName:     "Primary Team",
		TeamID:           "TEAM101AAA",
		UserEmail:        "admin@example.com",
	}
	jar.SetCookies(mustParseURL(t, ep.appStoreURL), []*http.Cookie{
		{Name: "myacinfo", Value: f.sessionCookieValue, Path: "/", Secure: true},
	})
	if err := saveAppleWebAuthSession(t.Context(), sess); err != nil {
		t.Fatalf("saveAppleWebAuthSession: %v", err)
	}
}

func mustParseURL(t *testing.T, raw string) *url.URL {
	t.Helper()
	u, err := url.Parse(raw)
	if err != nil {
		t.Fatal(err)
	}
	return u
}

func (f *fakeAppleAPIKeysServer) generateKeyPEM(t *testing.T) ([]byte, *ecdsa.PublicKey) {
	t.Helper()
	priv, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	der, err := x509.MarshalPKCS8PrivateKey(priv)
	if err != nil {
		t.Fatal(err)
	}
	return pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: der}), &priv.PublicKey
}

func (f *fakeAppleAPIKeysServer) checkAuth(w http.ResponseWriter, r *http.Request) bool {
	c, err := r.Cookie("myacinfo")
	if err != nil || c.Value != f.sessionCookieValue {
		w.WriteHeader(http.StatusUnauthorized)
		_, _ = w.Write([]byte(`{"errors":[{"code":"UNAUTHORIZED"}]}`))
		return false
	}
	return true
}

func (f *fakeAppleAPIKeysServer) handle(w http.ResponseWriter, r *http.Request) {
	f.mu.Lock()
	defer f.mu.Unlock()

	if !f.checkAuth(w, r) {
		return
	}

	switch {
	case r.Method == http.MethodGet && r.URL.Path == "/olympus/v1/session":
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"user": map[string]any{"emailAddress": "admin@example.com"},
			"provider": map[string]any{
				"providerId":       101,
				"publicProviderId": "TEAM101AAA",
				"name":             "Primary Team",
			},
			"availableProviders": []map[string]any{
				{"providerId": 101, "publicProviderId": "TEAM101AAA", "name": "Primary Team"},
			},
		})
		return

	case r.Method == http.MethodPost && r.URL.Path == "/iris/v1/apiKeys":
		if r.Header.Get("X-CSRF-ITC") != "[asc-ui]" {
			w.WriteHeader(http.StatusForbidden)
			return
		}
		var req struct {
			Data struct {
				Type       string `json:"type"`
				Attributes struct {
					Nickname       string   `json:"nickname"`
					Roles          []string `json:"roles"`
					AllAppsVisible bool     `json:"allAppsVisible"`
					KeyType        string   `json:"keyType"`
				} `json:"attributes"`
			} `json:"data"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		f.createCalls++
		f.nextKeySeq++
		keyID := fmt.Sprintf("KEY%07d", f.nextKeySeq)
		pemBytes, pub := f.generateKeyPEM(f.t)
		rec := &fakeAppleAPIKeyRecord{
			KeyID:          keyID,
			Name:           req.Data.Attributes.Nickname,
			Kind:           appleAPIKeyKindTeam,
			IssuerID:       f.issuerID,
			Roles:          append([]string(nil), req.Data.Attributes.Roles...),
			Active:         true,
			AllAppsVisible: req.Data.Attributes.AllAppsVisible,
			KeyType:        req.Data.Attributes.KeyType,
			PrivateKeyPEM:  pemBytes,
			PublicKey:      pub,
		}
		f.teamKeys = append(f.teamKeys, rec)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		_ = json.NewEncoder(w).Encode(map[string]any{
			"data": map[string]any{
				"type": "apiKeys",
				"id":   rec.KeyID,
				"attributes": map[string]any{
					"nickname":       rec.Name,
					"roles":          rec.Roles,
					"allAppsVisible": rec.AllAppsVisible,
					"canDownload":    true,
					"isActive":       rec.Active,
					"keyType":        rec.KeyType,
				},
			},
		})
		return

	case r.Method == http.MethodGet && r.URL.Path == "/iris/v1/apiKeys":
		if f.teamListStatus != 0 {
			w.WriteHeader(f.teamListStatus)
			return
		}
		offset := 0
		if raw := r.URL.Query().Get("cursor"); raw != "" {
			_, _ = fmt.Sscanf(raw, "%d", &offset)
		}
		if offset > 0 && f.teamPage2Status != 0 {
			w.WriteHeader(f.teamPage2Status)
			return
		}
		end := len(f.teamKeys)
		if f.teamPageSize > 0 && offset+f.teamPageSize < end {
			end = offset + f.teamPageSize
		}
		data := make([]map[string]any, 0, end-offset)
		included := make([]map[string]any, 0)
		for _, k := range f.teamKeys[offset:end] {
			item := map[string]any{
				"type": "apiKeys",
				"id":   k.KeyID,
				"attributes": map[string]any{
					"nickname":       k.Name,
					"roles":          k.Roles,
					"allAppsVisible": k.AllAppsVisible,
					"isActive":       k.Active,
					"keyType":        k.KeyType,
					"lastUsed":       k.LastUsed,
				},
			}
			if k.GeneratedByID != "" {
				item["relationships"] = map[string]any{
					"createdBy": map[string]any{"data": map[string]any{"type": "users", "id": k.GeneratedByID}},
				}
				included = append(included, map[string]any{
					"type": "users",
					"id":   k.GeneratedByID,
					"attributes": map[string]any{
						"firstName": k.GeneratedByFirst,
						"lastName":  k.GeneratedByLast,
					},
				})
			}
			data = append(data, item)
		}
		links := map[string]any{}
		if end < len(f.teamKeys) {
			links["next"] = fmt.Sprintf("%s/iris/v1/apiKeys?cursor=%d", f.server.URL, end)
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"data":     data,
			"included": included,
			"links":    links,
		})
		return

	case r.Method == http.MethodGet && strings.HasPrefix(r.URL.Path, "/iris/v1/apiKeys/"):
		keyID := strings.TrimPrefix(r.URL.Path, "/iris/v1/apiKeys/")
		var rec *fakeAppleAPIKeyRecord
		for _, k := range f.teamKeys {
			if k.KeyID == keyID {
				rec = k
				break
			}
		}
		if r.URL.Query().Get("fields[apiKeys]") == "privateKey" {
			f.downloadCalls++
			if len(f.downloadFailStatus) > 0 {
				status := f.downloadFailStatus[0]
				f.downloadFailStatus = f.downloadFailStatus[1:]
				w.WriteHeader(status)
				return
			}
			if rec == nil || rec.Downloaded {
				w.WriteHeader(http.StatusNotFound)
				return
			}
			rec.Downloaded = true
			encoded := base64.StdEncoding.EncodeToString(rec.PrivateKeyPEM)
			if f.overrideP8Payload != "" {
				encoded = f.overrideP8Payload
			}
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(map[string]any{
				"data": map[string]any{
					"type": "apiKeys",
					"id":   rec.KeyID,
					"attributes": map[string]any{
						"privateKey": encoded,
					},
				},
			})
			return
		}
		if rec == nil {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"data": map[string]any{
				"type": "apiKeys",
				"id":   rec.KeyID,
				"attributes": map[string]any{
					"nickname":       rec.Name,
					"roles":          rec.Roles,
					"allAppsVisible": rec.AllAppsVisible,
					"canDownload":    !rec.Downloaded,
					"isActive":       rec.Active,
					"keyType":        rec.KeyType,
				},
				"relationships": map[string]any{
					"provider": map[string]any{
						"data": map[string]any{"type": "providers", "id": rec.IssuerID},
					},
				},
			},
		})
		return

	case r.Method == http.MethodPatch && strings.HasPrefix(r.URL.Path, "/iris/v1/apiKeys/"):
		keyID := strings.TrimPrefix(r.URL.Path, "/iris/v1/apiKeys/")
		f.revokeCalls++
		for _, k := range f.teamKeys {
			if k.KeyID == keyID {
				k.Active = false
				w.WriteHeader(http.StatusOK)
				_, _ = w.Write([]byte(`{"data":{"id":"` + keyID + `","type":"apiKeys","attributes":{"isActive":false}}}`))
				return
			}
		}
		w.WriteHeader(http.StatusNotFound)
		return

	case r.Method == http.MethodGet && r.URL.Path == "/iris/v2/apiKeys":
		if f.indListStatus != 0 {
			w.WriteHeader(f.indListStatus)
			return
		}
		offset := 0
		if raw := r.URL.Query().Get("cursor"); raw != "" {
			_, _ = fmt.Sscanf(raw, "%d", &offset)
		}
		end := len(f.individualKeys)
		if f.indPageSize > 0 && offset+f.indPageSize < end {
			end = offset + f.indPageSize
		}
		data := make([]map[string]any, 0, end-offset)
		for _, k := range f.individualKeys[offset:end] {
			item := map[string]any{
				"type": "apiKeys",
				"id":   k.KeyID,
				"attributes": map[string]any{
					"nickname": k.Name,
					"roles":    k.Roles,
					"isActive": k.Active,
					"keyType":  k.KeyType,
					"lastUsed": k.LastUsed,
				},
			}
			if k.GeneratedByID != "" {
				item["relationships"] = map[string]any{
					"createdByActor": map[string]any{"data": map[string]any{"type": "actors", "id": k.GeneratedByID}},
				}
			}
			data = append(data, item)
		}
		links := map[string]any{}
		if end < len(f.individualKeys) {
			links["next"] = fmt.Sprintf("%s/iris/v2/apiKeys?cursor=%d", f.server.URL, end)
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"data":  data,
			"links": links,
		})
		return

	case r.Method == http.MethodPatch && strings.HasPrefix(r.URL.Path, "/iris/v2/apiKeys/"):
		keyID := strings.TrimPrefix(r.URL.Path, "/iris/v2/apiKeys/")
		f.revokeCalls++
		for _, k := range f.individualKeys {
			if k.KeyID == keyID {
				k.Active = false
				w.WriteHeader(http.StatusOK)
				_, _ = w.Write([]byte(`{"data":{"id":"` + keyID + `","type":"apiKeys","attributes":{"isActive":false}}}`))
				return
			}
		}
		w.WriteHeader(http.StatusNotFound)
		return

	case r.Method == http.MethodGet && strings.HasPrefix(r.URL.Path, "/olympus/v1/actors/"):
		if f.actorGetStatus != 0 {
			w.WriteHeader(f.actorGetStatus)
			return
		}
		actorID := strings.TrimPrefix(r.URL.Path, "/olympus/v1/actors/")
		for _, a := range f.actors {
			if a.ID == actorID {
				w.Header().Set("Content-Type", "application/json")
				_ = json.NewEncoder(w).Encode(map[string]any{
					"data": map[string]any{
						"type": "actors",
						"id":   a.ID,
						"attributes": map[string]any{
							"roles": a.Roles,
						},
						"relationships": map[string]any{
							"person": map[string]any{"data": map[string]any{"type": "people", "id": "p-" + a.ID}},
						},
					},
					"included": []map[string]any{
						{
							"type": "people",
							"id":   "p-" + a.ID,
							"attributes": map[string]any{
								"firstName": a.FirstName,
								"lastName":  a.LastName,
							},
						},
					},
				})
				return
			}
		}
		w.WriteHeader(http.StatusNotFound)
		return

	case r.Method == http.MethodGet && r.URL.Path == "/olympus/v1/actors":
		offset := 0
		if raw := r.URL.Query().Get("cursor"); raw != "" {
			_, _ = fmt.Sscanf(raw, "%d", &offset)
		}
		end := len(f.actors)
		if f.actorPageSize > 0 && offset+f.actorPageSize < end {
			end = offset + f.actorPageSize
		}
		data := make([]map[string]any, 0, end-offset)
		included := make([]map[string]any, 0, end-offset)
		for _, a := range f.actors[offset:end] {
			data = append(data, map[string]any{
				"type":       "actors",
				"id":         a.ID,
				"attributes": map[string]any{"roles": a.Roles},
				"relationships": map[string]any{
					"person": map[string]any{"data": map[string]any{"type": "people", "id": "p-" + a.ID}},
				},
			})
			included = append(included, map[string]any{
				"type": "people",
				"id":   "p-" + a.ID,
				"attributes": map[string]any{
					"firstName": a.FirstName,
					"lastName":  a.LastName,
				},
			})
		}
		links := map[string]any{}
		if end < len(f.actors) {
			links["next"] = fmt.Sprintf("%s/olympus/v1/actors?cursor=%d", f.server.URL, end)
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"data":     data,
			"included": included,
			"links":    links,
		})
		return
	}

	w.WriteHeader(http.StatusNotFound)
}

func TestAppleAPIKeysCreateWritesP8AndMakesPublishIOSWork(t *testing.T) {
	fake := newFakeAppleAPIKeysServer(t)
	fake.seedCachedSession(t)

	outDir := filepath.Join(t.TempDir(), "ci-keys")
	p8Path := filepath.Join(outDir, "AuthKey_AppManager.p8")

	var stdout bytes.Buffer
	err := publishAppleAPIKeysCreate(t.Context(), []string{
		"-name", "CI Release",
		"-role", "app_manager",
		"-output", p8Path,
	}, fake.clientOptions(), &stdout)
	if err != nil {
		t.Fatalf("publishAppleAPIKeysCreate: %v", err)
	}

	// Verify output never leaks PEM material and prints all three CI env vars.
	outStr := stdout.String()
	if strings.Contains(outStr, "BEGIN PRIVATE KEY") {
		t.Fatalf("stdout leaked private key material: %s", outStr)
	}
	envVals := map[string]string{}
	for line := range strings.SplitSeq(strings.TrimSpace(outStr), "\n") {
		k, v, ok := strings.Cut(line, "=")
		if !ok {
			t.Fatalf("unexpected stdout line %q", line)
		}
		envVals[k] = v
	}
	if envVals["NSGO_APP_STORE_KEY"] != p8Path {
		t.Fatalf("NSGO_APP_STORE_KEY = %q, want %q", envVals["NSGO_APP_STORE_KEY"], p8Path)
	}
	if envVals["NSGO_APP_STORE_KEY_ID"] != "KEY0000001" {
		t.Fatalf("NSGO_APP_STORE_KEY_ID = %q, want KEY0000001", envVals["NSGO_APP_STORE_KEY_ID"])
	}
	if envVals["NSGO_APP_STORE_ISSUER"] != fake.issuerID {
		t.Fatalf("NSGO_APP_STORE_ISSUER = %q, want %q", envVals["NSGO_APP_STORE_ISSUER"], fake.issuerID)
	}

	// Verify the .p8 file exists, is mode 0600 on Unix, and contains a valid PKCS#8 P-256 key.
	info, err := os.Stat(p8Path)
	if err != nil {
		t.Fatalf("stat p8: %v", err)
	}
	if runtime.GOOS != "windows" && info.Mode().Perm() != 0o600 {
		t.Fatalf("p8 file mode = %o, want 0600", info.Mode().Perm())
	}
	p8Bytes, err := os.ReadFile(p8Path)
	if err != nil {
		t.Fatalf("read p8: %v", err)
	}
	if err := validateAppleAPIKeyP8(p8Bytes); err != nil {
		t.Fatalf("written p8 invalid: %v", err)
	}

	// Verify the printed env values directly make nsgo publish ios (appleUploader) work.
	for _, k := range append(appStoreKeyEnv[:], notaryKeyEnv[:]...) {
		t.Setenv(k, "")
	}
	for k, v := range envVals {
		t.Setenv(k, v)
	}
	uploader, err := newAppleUploader()
	if err != nil {
		t.Fatalf("newAppleUploader with printed values: %v", err)
	}
	defer uploader.close()

	pubKey := fake.teamKeys[0].PublicKey
	ascServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		auth := r.Header.Get("Authorization")
		if !strings.HasPrefix(auth, "Bearer ") {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		// Verify ES256 signature against the created key's public key.
		checkAppStoreToken(t, auth, &ecdsa.PrivateKey{PublicKey: *pubKey})
		switch r.URL.Path {
		case "/v1/apps":
			_, _ = w.Write([]byte(`{"data":[{"id":"app-1","attributes":{"bundleId":"dev.nsgo.demo"}}]}`))
		case "/v1/builds":
			_, _ = w.Write([]byte(`{"data":[]}`))
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer ascServer.Close()
	uploader.store.baseURL = ascServer.URL

	if _, err := uploader.checkBuild(t.Context(), appleUpload{
		bundle:   "dev.nsgo.demo",
		version:  "1.0.0",
		build:    "1",
		platform: "IOS",
	}); err != nil {
		t.Fatalf("uploader.checkBuild with created key failed: %v", err)
	}
}

func TestAppleAPIKeysCreateDownloadRetryAndCleanup(t *testing.T) {
	origWait := appleAPIKeyRetryWait
	appleAPIKeyRetryWait = func(context.Context, time.Duration) error { return nil }
	t.Cleanup(func() { appleAPIKeyRetryWait = origWait })

	t.Run("retries transient 404 and 503 then succeeds", func(t *testing.T) {
		fake := newFakeAppleAPIKeysServer(t)
		fake.seedCachedSession(t)
		fake.downloadFailStatus = []int{http.StatusNotFound, http.StatusServiceUnavailable}

		p8Path := filepath.Join(t.TempDir(), "retry-ok.p8")
		var out bytes.Buffer
		err := publishAppleAPIKeysCreate(t.Context(), []string{
			"-name", "Retry Key",
			"-role", "APP_MANAGER",
			"-output", p8Path,
		}, fake.clientOptions(), &out)
		if err != nil {
			t.Fatalf("expected retry success, got: %v", err)
		}
		if fake.downloadCalls != 3 {
			t.Fatalf("downloadCalls = %d, want 3", fake.downloadCalls)
		}
	})

	t.Run("does not retry invalid P8 and removes empty reserved file", func(t *testing.T) {
		fake := newFakeAppleAPIKeysServer(t)
		fake.seedCachedSession(t)
		fake.overrideP8Payload = base64.StdEncoding.EncodeToString([]byte("not-a-pem-key"))

		p8Path := filepath.Join(t.TempDir(), "bad.p8")
		var out bytes.Buffer
		err := publishAppleAPIKeysCreate(t.Context(), []string{
			"-name", "Bad P8 Key",
			"-role", "APP_MANAGER",
			"-output", p8Path,
		}, fake.clientOptions(), &out)
		if err == nil || !errors.Is(err, errAppleAPIKeyResponseInvalid) {
			t.Fatalf("expected errAppleAPIKeyResponseInvalid, got: %v", err)
		}
		if fake.downloadCalls != 1 {
			t.Fatalf("downloadCalls = %d, want 1 (must not retry invalid P8)", fake.downloadCalls)
		}
		if _, statErr := os.Stat(p8Path); !errors.Is(statErr, os.ErrNotExist) {
			t.Fatalf("expected reserved file %q to be removed, stat err = %v", p8Path, statErr)
		}
	})
}

func TestAppleAPIKeysCreateRefusesProjectRepoAndExistingFiles(t *testing.T) {
	fake := newFakeAppleAPIKeysServer(t)
	fake.seedCachedSession(t)

	t.Run("inside NSGo project", func(t *testing.T) {
		proj := t.TempDir()
		if err := os.WriteFile(filepath.Join(proj, "nsgo.yaml"), []byte("name: Demo\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		var out bytes.Buffer
		err := publishAppleAPIKeysCreate(t.Context(), []string{
			"-name", "CI",
			"-output", filepath.Join(proj, "keys", "AuthKey.p8"),
		}, fake.clientOptions(), &out)
		if err == nil || !strings.Contains(err.Error(), "NSGo project") {
			t.Fatalf("expected NSGo project refusal, got: %v", err)
		}
	})

	t.Run("inside Git repository", func(t *testing.T) {
		repo := t.TempDir()
		if err := os.Mkdir(filepath.Join(repo, ".git"), 0o755); err != nil {
			t.Fatal(err)
		}
		var out bytes.Buffer
		err := publishAppleAPIKeysCreate(t.Context(), []string{
			"-name", "CI",
			"-output", filepath.Join(repo, "sub", "AuthKey.p8"),
		}, fake.clientOptions(), &out)
		if err == nil || !strings.Contains(err.Error(), "Git repository") {
			t.Fatalf("expected Git repository refusal, got: %v", err)
		}
	})

	t.Run("existing file", func(t *testing.T) {
		existing := filepath.Join(t.TempDir(), "existing.p8")
		if err := os.WriteFile(existing, []byte("keep"), 0o600); err != nil {
			t.Fatal(err)
		}
		var out bytes.Buffer
		err := publishAppleAPIKeysCreate(t.Context(), []string{
			"-name", "CI",
			"-output", existing,
		}, fake.clientOptions(), &out)
		if err == nil || !strings.Contains(err.Error(), "already exists") {
			t.Fatalf("expected already exists refusal, got: %v", err)
		}
	})

	t.Run("symlink pointing inside NSGo project", func(t *testing.T) {
		if runtime.GOOS == "windows" {
			t.Skip("symlinks may require elevated privileges on Windows")
		}
		proj := t.TempDir()
		if err := os.WriteFile(filepath.Join(proj, "nsgo.yaml"), []byte("name: Demo\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		linkParent := t.TempDir()
		linkDir := filepath.Join(linkParent, "link-to-proj")
		if err := os.Symlink(proj, linkDir); err != nil {
			t.Fatal(err)
		}
		var out bytes.Buffer
		err := publishAppleAPIKeysCreate(t.Context(), []string{
			"-name", "CI",
			"-output", filepath.Join(linkDir, "AuthKey.p8"),
		}, fake.clientOptions(), &out)
		if err == nil || !strings.Contains(err.Error(), "NSGo project") {
			t.Fatalf("expected symlink NSGo project refusal, got: %v", err)
		}
	})

	t.Run("non-selectable team role ACCOUNT_HOLDER", func(t *testing.T) {
		var out bytes.Buffer
		err := publishAppleAPIKeysCreate(t.Context(), []string{
			"-name", "CI",
			"-role", "ACCOUNT_HOLDER",
			"-output", filepath.Join(t.TempDir(), "key.p8"),
		}, fake.clientOptions(), &out)
		if err == nil || !strings.Contains(err.Error(), "not a selectable team API key role") {
			t.Fatalf("expected non-selectable role error, got: %v", err)
		}
	})

	if fake.createCalls != 0 {
		t.Fatalf("createCalls = %d, want 0 (all invalid local paths/roles must fail before API call)", fake.createCalls)
	}
}

func TestAppleAPIKeysListPaginationAndFallback(t *testing.T) {
	fake := newFakeAppleAPIKeysServer(t)
	fake.seedCachedSession(t)
	fake.teamPageSize = 1
	fake.teamKeys = []*fakeAppleAPIKeyRecord{
		{KeyID: "TEAM1", Name: "Release Bot", Kind: appleAPIKeyKindTeam, Roles: []string{"APP_MANAGER"}, Active: true, LastUsed: "2026-12-01", GeneratedByID: "u1", GeneratedByFirst: "Ada", GeneratedByLast: "Lovelace"},
		{KeyID: "TEAM2", Name: "Old Bot", Kind: appleAPIKeyKindTeam, Roles: []string{"ADMIN"}, Active: false},
	}
	fake.individualKeys = []*fakeAppleAPIKeyRecord{
		{KeyID: "IND1", Name: "Personal", Kind: appleAPIKeyKindIndividual, Active: true, GeneratedByID: "actor-1"},
	}

	var out bytes.Buffer
	if err := publishAppleAPIKeysList(t.Context(), nil, fake.clientOptions(), &out); err != nil {
		t.Fatalf("publishAppleAPIKeysList: %v", err)
	}
	got := out.String()
	for _, want := range []string{"TEAM1", "Release Bot", "APP_MANAGER", "TEAM2", "revoked", "IND1", "individual"} {
		if !strings.Contains(got, want) {
			t.Errorf("list output missing %q:\n%s", want, got)
		}
	}

	// Team 403 falls back to individual keys.
	fake.teamListStatus = http.StatusForbidden
	out.Reset()
	if err := publishAppleAPIKeysList(t.Context(), nil, fake.clientOptions(), &out); err != nil {
		t.Fatalf("list with team 403 fallback: %v", err)
	}
	if !strings.Contains(out.String(), "IND1") || strings.Contains(out.String(), "TEAM1") {
		t.Fatalf("unexpected fallback output:\n%s", out.String())
	}

	// Mid-pagination error on team page 2 must NOT fall back silently.
	fake.teamListStatus = 0
	fake.teamPage2Status = http.StatusForbidden
	out.Reset()
	err := publishAppleAPIKeysList(t.Context(), nil, fake.clientOptions(), &out)
	if err == nil || !errors.Is(err, errAppleAPIKeyListPagination) {
		t.Fatalf("expected pagination error, got: %v", err)
	}
}

func TestAppleAPIKeysRevokePreflightAndVerify(t *testing.T) {
	fake := newFakeAppleAPIKeysServer(t)
	fake.seedCachedSession(t)
	fake.teamKeys = []*fakeAppleAPIKeyRecord{
		{KeyID: "ACTIVE1", Name: "CI", Kind: appleAPIKeyKindTeam, Roles: []string{"APP_MANAGER"}, Active: true},
		{KeyID: "DONE1", Name: "Old", Kind: appleAPIKeyKindTeam, Roles: []string{"SALES"}, Active: false},
	}
	fake.individualKeys = []*fakeAppleAPIKeyRecord{
		{KeyID: "IND1", Name: "Dev", Kind: appleAPIKeyKindIndividual, Active: true},
	}

	// Requires -confirm.
	if err := publishAppleAPIKeysRevoke(t.Context(), []string{"-key-id", "ACTIVE1"}, fake.clientOptions(), &bytes.Buffer{}); err == nil || !strings.Contains(err.Error(), "-confirm") {
		t.Fatalf("expected -confirm error, got: %v", err)
	}

	// Already inactive key is a verified no-op without PATCH.
	if err := publishAppleAPIKeysRevoke(t.Context(), []string{"-key-id", "DONE1", "-confirm"}, fake.clientOptions(), &bytes.Buffer{}); err != nil {
		t.Fatalf("revoke already-inactive key: %v", err)
	}
	if fake.revokeCalls != 0 {
		t.Fatalf("revokeCalls = %d, want 0 for already inactive key", fake.revokeCalls)
	}

	// Active team key is revoked and post-verified.
	if err := publishAppleAPIKeysRevoke(t.Context(), []string{"-key-id", "ACTIVE1", "-confirm"}, fake.clientOptions(), &bytes.Buffer{}); err != nil {
		t.Fatalf("revoke active team key: %v", err)
	}
	if fake.revokeCalls != 1 || fake.teamKeys[0].Active {
		t.Fatalf("expected ACTIVE1 revoked (calls=%d, active=%v)", fake.revokeCalls, fake.teamKeys[0].Active)
	}

	// Active individual key is revoked via Iris v2.
	if err := publishAppleAPIKeysRevoke(t.Context(), []string{"-key-id", "IND1", "-type", "individual", "-confirm"}, fake.clientOptions(), &bytes.Buffer{}); err != nil {
		t.Fatalf("revoke active individual key: %v", err)
	}
	if fake.revokeCalls != 2 || fake.individualKeys[0].Active {
		t.Fatalf("expected IND1 revoked (calls=%d, active=%v)", fake.revokeCalls, fake.individualKeys[0].Active)
	}

	// Missing key fails closed.
	if err := publishAppleAPIKeysRevoke(t.Context(), []string{"-key-id", "MISSING", "-confirm"}, fake.clientOptions(), &bytes.Buffer{}); err == nil || !strings.Contains(err.Error(), "not found") {
		t.Fatalf("expected not found error, got: %v", err)
	}
}

func TestAppleAPIKeysCheckAndActorRoleResolution(t *testing.T) {
	fake := newFakeAppleAPIKeysServer(t)
	fake.seedCachedSession(t)
	fake.teamKeys = []*fakeAppleAPIKeyRecord{
		{KeyID: "MGR1", Name: "Manager", Kind: appleAPIKeyKindTeam, Roles: []string{"APP_MANAGER"}, Active: true},
		{KeyID: "DEV1", Name: "Dev", Kind: appleAPIKeyKindTeam, Roles: []string{"DEVELOPER"}, Active: true},
		{KeyID: "SALES1", Name: "Sales", Kind: appleAPIKeyKindTeam, Roles: []string{"SALES"}, Active: true},
		{KeyID: "REV1", Name: "Revoked", Kind: appleAPIKeyKindTeam, Roles: []string{"ADMIN"}, Active: false},
	}
	fake.individualKeys = []*fakeAppleAPIKeyRecord{
		{KeyID: "IND_KEY", Name: "Alice Key", Kind: appleAPIKeyKindIndividual, Active: true, GeneratedByID: "actor-42"},
	}
	fake.actors = []fakeAppleOlympusActorRecord{
		{ID: "actor-1", Roles: []string{"SALES"}, FirstName: "Bob", LastName: "Smith"},
		{ID: "actor-42", Roles: []string{"ADMIN"}, FirstName: "Alice", LastName: "Jones"},
	}
	fake.actorGetStatus = http.StatusNotFound // Force fallback to paginated /olympus/v1/actors
	fake.actorPageSize = 1

	// APP_MANAGER passes uploads + metadata via env NSGO_APP_STORE_KEY_ID.
	t.Setenv(appStoreKeyEnv[1], "MGR1")
	t.Setenv(notaryKeyEnv[1], "")
	var out bytes.Buffer
	if err := publishAppleAPIKeysCheck(t.Context(), []string{"-steps", "uploads,metadata"}, fake.clientOptions(), &out); err != nil {
		t.Fatalf("APP_MANAGER uploads,metadata check failed: %v", err)
	}
	if !strings.Contains(out.String(), "roles: APP_MANAGER") {
		t.Fatalf("expected roles in output:\n%s", out.String())
	}

	// APP_MANAGER fails signing, naming ADMIN.
	out.Reset()
	err := publishAppleAPIKeysCheck(t.Context(), []string{"-key-id", "MGR1", "-steps", "signing"}, fake.clientOptions(), &out)
	if err == nil || !strings.Contains(err.Error(), "ADMIN") || !strings.Contains(err.Error(), "APP_MANAGER") {
		t.Fatalf("expected signing error naming ADMIN and APP_MANAGER, got: %v", err)
	}

	// DEVELOPER passes uploads, fails metadata naming APP_MANAGER or ADMIN.
	if err := publishAppleAPIKeysCheck(t.Context(), []string{"-key-id", "DEV1", "-steps", "uploads"}, fake.clientOptions(), &bytes.Buffer{}); err != nil {
		t.Fatalf("DEVELOPER uploads check failed: %v", err)
	}
	err = publishAppleAPIKeysCheck(t.Context(), []string{"-key-id", "DEV1", "-steps", "metadata"}, fake.clientOptions(), &bytes.Buffer{})
	if err == nil || !strings.Contains(err.Error(), "APP_MANAGER") || !strings.Contains(err.Error(), "DEVELOPER") {
		t.Fatalf("expected metadata error naming APP_MANAGER and DEVELOPER, got: %v", err)
	}

	// SALES fails uploads naming DEVELOPER, APP_MANAGER or ADMIN.
	err = publishAppleAPIKeysCheck(t.Context(), []string{"-key-id", "SALES1", "-steps", "uploads"}, fake.clientOptions(), &bytes.Buffer{})
	if err == nil || !strings.Contains(err.Error(), "DEVELOPER") || !strings.Contains(err.Error(), "APP_MANAGER") || !strings.Contains(err.Error(), "SALES") {
		t.Fatalf("expected uploads error naming missing roles and SALES, got: %v", err)
	}

	// Revoked key fails check even with ADMIN role.
	err = publishAppleAPIKeysCheck(t.Context(), []string{"-key-id", "REV1", "-steps", "uploads"}, fake.clientOptions(), &bytes.Buffer{})
	if err == nil || !strings.Contains(err.Error(), "revoked") {
		t.Fatalf("expected revoked error, got: %v", err)
	}

	// Individual key resolves actor roles via Olympus fallback list and passes signing+sales.
	out.Reset()
	if err := publishAppleAPIKeysCheck(t.Context(), []string{"-key-id", "IND_KEY", "-steps", "uploads,metadata,signing,sales"}, fake.clientOptions(), &out); err != nil {
		t.Fatalf("individual key actor role lookup failed: %v", err)
	}
	if !strings.Contains(out.String(), "role_source: actor") || !strings.Contains(out.String(), "roles: ADMIN") {
		t.Fatalf("expected actor role resolution in output:\n%s", out.String())
	}
}

func TestPublishPreflightRoleCheckFailsBeforeUpload(t *testing.T) {
	fake := newFakeAppleAPIKeysServer(t)
	fake.seedCachedSession(t)
	fake.teamKeys = []*fakeAppleAPIKeyRecord{
		{KeyID: "SALESONLY", Name: "Sales Only", Kind: appleAPIKeyKindTeam, Roles: []string{"SALES"}, Active: true},
		{KeyID: "DEVONLY", Name: "Dev Only", Kind: appleAPIKeyKindTeam, Roles: []string{"DEVELOPER"}, Active: true},
	}

	// 1. appleUploader.publish (nsgo publish ios|macos) fails BEFORE hitting App Store Connect API.
	t.Run("publish ios/macos uploader stops before API call", func(t *testing.T) {
		apiHits := 0
		asc := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			apiHits++
			w.WriteHeader(http.StatusOK)
		}))
		defer asc.Close()

		t.Setenv(appStoreKeyEnv[1], "SALESONLY")
		u := appleUploader{
			store: &appStoreClient{baseURL: asc.URL, httpClient: asc.Client()},
			keyID: "SALESONLY",
			roleCheck: func(ctx context.Context) error {
				_, err := verifyConfiguredAppleAPIKeyRole(ctx, appleAPIKeyRoleCheckOptions{
					keyID:      "SALESONLY",
					steps:      []applePublishStep{applePublishStepUploads},
					webOptions: fake.clientOptions(),
				})
				return err
			},
		}
		err := u.publish(t.Context(), "Demo.ipa", appleUpload{
			bundle: "dev.nsgo.demo", version: "1.0.0", build: "1", platform: "IOS",
		})
		if err == nil || !strings.Contains(err.Error(), "DEVELOPER") || !strings.Contains(err.Error(), "APP_MANAGER") {
			t.Fatalf("expected missing role error, got: %v", err)
		}
		if apiHits != 0 {
			t.Fatalf("App Store Connect API was called %d times, want 0", apiHits)
		}
	})

	// 2. publishStoreListings (nsgo publish -store appstore -check-role) fails BEFORE uploading metadata.
	t.Run("publish store listings stops before upload", func(t *testing.T) {
		dir := t.TempDir()
		storeDir := filepath.Join(dir, "store")
		enDir := filepath.Join(storeDir, "en-US")
		if err := os.MkdirAll(enDir, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(storeDir, "listing.yaml"), []byte("version: 1\ndefault_locale: en-US\napp_store:\n  bundle_id: dev.nsgo.demo\n  platform: ios\n  version: 1.0.0\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(enDir, "listing.yaml"), []byte("version: 1\ntitle: Demo\ndescription: A demo app.\nsupport_url: https://example.com/support\n"), 0o644); err != nil {
			t.Fatal(err)
		}

		apiHits := 0
		asc := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			apiHits++
			w.WriteHeader(http.StatusOK)
		}))
		defer asc.Close()

		t.Setenv(appStoreKeyEnv[1], "DEVONLY")
		err := publishStoreListings(t.Context(), storePublishOptions{
			stores:          []string{storeTargetAppStore},
			listingsDir:     storeDir,
			checkRole:       true,
			appStoreClient:  &appStoreClient{baseURL: asc.URL, httpClient: asc.Client()},
			appleWebOptions: fake.clientOptions(),
		}, dir)
		if err == nil || !strings.Contains(err.Error(), "APP_MANAGER") || !strings.Contains(err.Error(), "DEVELOPER") {
			t.Fatalf("expected missing APP_MANAGER role error, got: %v", err)
		}
		if apiHits != 0 {
			t.Fatalf("App Store Connect API was called %d times, want 0", apiHits)
		}
	})

	// 3. publishGameServices (nsgo publish games -store appstore -check-role) fails BEFORE syncing.
	t.Run("publish games stops before sync", func(t *testing.T) {
		dir := t.TempDir()
		gamesPath := filepath.Join(dir, "games.yaml")
		if err := os.WriteFile(gamesPath, []byte(`version: 1
default_locale: en-US
app_store:
  bundle_id: dev.nsgo.demo
achievements:
  - id: first_win
    points: 10
    locales:
      en-US:
        name: First Win
        before_earned: Win a game.
        after_earned: You won!
`), 0o644); err != nil {
			t.Fatal(err)
		}

		apiHits := 0
		asc := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			apiHits++
			w.WriteHeader(http.StatusOK)
		}))
		defer asc.Close()

		t.Setenv(appStoreKeyEnv[1], "DEVONLY")
		_, err := publishGameServices(t.Context(), gameServicesPublishOptions{
			store:           storeTargetAppStore,
			file:            gamesPath,
			checkRole:       true,
			appStoreClient:  &appStoreClient{baseURL: asc.URL, httpClient: asc.Client()},
			appleWebOptions: fake.clientOptions(),
		}, dir)
		if err == nil || !strings.Contains(err.Error(), "APP_MANAGER") || !strings.Contains(err.Error(), "DEVELOPER") {
			t.Fatalf("expected missing APP_MANAGER role error, got: %v", err)
		}
		if apiHits != 0 {
			t.Fatalf("App Store Connect API was called %d times, want 0", apiHits)
		}
	})

	// 4. Missing cached session guides user to nsgo publish apple login.
	t.Run("missing cached web session prints login instruction", func(t *testing.T) {
		t.Setenv(appleWebAuthSessionDirEnv, filepath.Join(t.TempDir(), "empty-cache"))
		t.Setenv(appStoreKeyEnv[1], "DEVONLY")
		err := publishAppleAPIKeysCheck(t.Context(), []string{"-steps", "uploads"}, fake.clientOptions(), &bytes.Buffer{})
		if err == nil || !strings.Contains(err.Error(), "nsgo publish apple login") {
			t.Fatalf("expected login instruction, got: %v", err)
		}
	})
}
