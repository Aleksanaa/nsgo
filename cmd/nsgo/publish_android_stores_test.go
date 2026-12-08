package main

import (
	"bytes"
	"context"
	"crypto/md5"
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/hex"
	"encoding/json"
	"encoding/pem"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/cmd/nsgo/apk"
	androidruntime "github.com/nsgo-dev/nsgo/internal/platform/android/runtime"
)

var testChannelAPKKey = sync.OnceValues(apk.NewKey)

func writeChannelReleaseProject(t *testing.T, channels ...string) (string, *project, map[string]string) {
	t.Helper()
	dir := t.TempDir()
	var sb strings.Builder
	sb.WriteString(`name: StarGame
id: dev.example.stargame
version: 2.1.0
build_number: 20100
android:
  channels:
`)
	for _, ch := range channels {
		if ch == "appgallery" {
			sb.WriteString("    appgallery:\n      app_id: \"100999888\"\n")
		} else {
			sb.WriteString("    " + ch + ": {}\n")
		}
	}
	writeFiles(t, dir, map[string]string{
		"nsgo.yaml": sb.String(),
		"store/listing.yaml": `version: 1
default_locale: zh-Hans
`,
		"store/zh-Hans/listing.yaml": `version: 1
title: 星际游戏
short_description: 太空冒险
`,
		"store/zh-Hans/description.md":   "中文简介\n",
		"store/zh-Hans/release_notes.md": "修复联机闪退并优化帧率。\n",
		"store/en-US/listing.yaml": `version: 1
title: StarGame
short_description: Space adventure
`,
		"store/en-US/description.md":   "English description.\n",
		"store/en-US/release_notes.md": "Fixed multiplayer crash and improved frame rate.\n",
	})

	p, err := load(dir)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(p.releaseDir(), 0o755); err != nil {
		t.Fatal(err)
	}
	key, err := testChannelAPKKey()
	if err != nil {
		t.Fatal(err)
	}
	var base bytes.Buffer
	if err := apk.Write(&base, androidruntime.Manifest, apk.Manifest{
		Package:     p.ID,
		Label:       p.Name,
		VersionName: p.Version,
		VersionCode: p.VersionCode(),
	}, []apk.File{
		{Name: "classes.dex", Data: []byte("dex-bytes")},
		{Name: "lib/arm64-v8a/libnsgo.so", Data: []byte("elf-bytes")},
	}, key); err != nil {
		t.Fatal(err)
	}

	paths := make(map[string]string, len(channels))
	for _, ch := range channels {
		stamped, err := apk.StampChannel(base.Bytes(), ch)
		if err != nil {
			t.Fatal(err)
		}
		dst := filepath.Join(p.releaseDir(), p.releaseName("android_arm64", "-"+ch+".apk"))
		if err := os.WriteFile(dst, stamped, 0o644); err != nil {
			t.Fatal(err)
		}
		paths[ch] = dst
	}
	return dir, p, paths
}

func TestPublishAppGalleryConnectFakeServer(t *testing.T) {
	dir, _, apkPaths := writeChannelReleaseProject(t, "appgallery")

	var (
		mu             sync.Mutex
		calls          []string
		uploadedBytes  []byte
		uploadedName   string
		updatedFileURL string
		langNotes      = map[string]string{}
		submittedAppID string
	)

	var srv *httptest.Server
	srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		calls = append(calls, r.Method+" "+r.URL.Path)
		mu.Unlock()

		w.Header().Set("Content-Type", "application/json")
		switch {
		case r.Method == http.MethodPost && r.URL.Path == "/oauth2/v1/token":
			var body map[string]string
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				http.Error(w, err.Error(), 400)
				return
			}
			if body["grant_type"] != "client_credentials" || body["client_id"] != "ag-client" || body["client_secret"] != "ag-secret" {
				http.Error(w, "invalid client", 401)
				return
			}
			_ = json.NewEncoder(w).Encode(map[string]any{"access_token": "tok-123", "expires_in": 172800})

		case r.Method == http.MethodGet && r.URL.Path == "/publish/v2/upload-url":
			if r.Header.Get("Authorization") != "Bearer tok-123" || r.Header.Get("client_id") != "ag-client" {
				http.Error(w, "unauthorized", 401)
				return
			}
			if r.URL.Query().Get("appId") != "100999888" || r.URL.Query().Get("suffix") != "apk" {
				http.Error(w, "bad query", 400)
				return
			}
			_ = json.NewEncoder(w).Encode(map[string]any{
				"ret":       map[string]any{"code": 0, "msg": "success"},
				"uploadUrl": srv.URL + "/upload-target",
				"authCode":  "auth-xyz",
			})

		case r.Method == http.MethodPost && r.URL.Path == "/upload-target":
			if err := r.ParseMultipartForm(16 << 20); err != nil {
				http.Error(w, err.Error(), 400)
				return
			}
			if r.FormValue("authCode") != "auth-xyz" || r.FormValue("fileCount") != "1" {
				http.Error(w, "bad multipart form", 400)
				return
			}
			file, header, err := r.FormFile("file")
			if err != nil {
				http.Error(w, err.Error(), 400)
				return
			}
			data, _ := io.ReadAll(file)
			file.Close()
			mu.Lock()
			uploadedBytes = data
			uploadedName = header.Filename
			mu.Unlock()
			_ = json.NewEncoder(w).Encode(map[string]any{
				"result": map[string]any{
					"UploadFileRsp": map[string]any{
						"ifSuccess": 1,
						"fileInfoList": []map[string]any{
							{"fileDestUlr": "https://cdn.example/pkg/stargame.apk"},
						},
					},
				},
			})

		case r.Method == http.MethodPut && r.URL.Path == "/publish/v2/app-file-info":
			var body struct {
				FileType int `json:"fileType"`
				Files    []struct {
					FileName    string `json:"fileName"`
					FileDestURL string `json:"fileDestUrl"`
				} `json:"files"`
			}
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				http.Error(w, err.Error(), 400)
				return
			}
			if body.FileType != 5 || len(body.Files) != 1 {
				http.Error(w, "bad file info", 400)
				return
			}
			mu.Lock()
			updatedFileURL = body.Files[0].FileDestURL
			mu.Unlock()
			_ = json.NewEncoder(w).Encode(map[string]any{"ret": map[string]any{"code": 0, "msg": "success"}})

		case r.Method == http.MethodPut && r.URL.Path == "/publish/v2/app-language-info":
			var body struct {
				Lang        string `json:"lang"`
				NewFeatures string `json:"newFeatures"`
			}
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				http.Error(w, err.Error(), 400)
				return
			}
			mu.Lock()
			langNotes[body.Lang] = body.NewFeatures
			mu.Unlock()
			_ = json.NewEncoder(w).Encode(map[string]any{"ret": map[string]any{"code": 0, "msg": "success"}})

		case r.Method == http.MethodPost && r.URL.Path == "/publish/v2/app-submit":
			mu.Lock()
			submittedAppID = r.URL.Query().Get("appId")
			mu.Unlock()
			_ = json.NewEncoder(w).Encode(map[string]any{"ret": map[string]any{"code": 0, "msg": "success"}})

		default:
			http.Error(w, "unexpected route: "+r.Method+" "+r.URL.Path, 404)
		}
	}))
	defer srv.Close()

	t.Setenv("NSGO_APPGALLERY_CLIENT_ID", "ag-client")
	t.Setenv("NSGO_APPGALLERY_CLIENT_SECRET", "ag-secret")
	t.Setenv("NSGO_APPGALLERY_API_URL", srv.URL)
	t.Setenv("NSGO_APPGALLERY_APP_ID", "")

	err := publishWithContext(context.Background(), publishOptions{
		store: "appgallery",
	}, dir)
	if err != nil {
		t.Fatalf("publish appgallery: %v", err)
	}

	wantBytes, err := os.ReadFile(apkPaths["appgallery"])
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(uploadedBytes, wantBytes) {
		t.Fatalf("uploaded APK bytes mismatch (%d vs %d)", len(uploadedBytes), len(wantBytes))
	}
	if uploadedName != filepath.Base(apkPaths["appgallery"]) {
		t.Fatalf("uploaded filename = %q, want %q", uploadedName, filepath.Base(apkPaths["appgallery"]))
	}
	if updatedFileURL != "https://cdn.example/pkg/stargame.apk" {
		t.Fatalf("updated fileDestUrl = %q", updatedFileURL)
	}
	if langNotes["zh-CN"] != "修复联机闪退并优化帧率。" || langNotes["en-US"] != "Fixed multiplayer crash and improved frame rate." {
		t.Fatalf("langNotes = %+v", langNotes)
	}
	if submittedAppID != "100999888" {
		t.Fatalf("submittedAppID = %q, want 100999888", submittedAppID)
	}

	// Verify -changes-not-sent-for-review skips app-submit.
	submittedAppID = ""
	err = publishWithContext(context.Background(), publishOptions{
		store:       "appgallery",
		playRelease: playListingReleaseOptions{changesNotSentForReview: true},
	}, dir)
	if err != nil {
		t.Fatalf("publish appgallery draft: %v", err)
	}
	if submittedAppID != "" {
		t.Fatalf("draft publish unexpectedly called app-submit for %q", submittedAppID)
	}
}

func TestPublishAppGalleryAppIDLookup(t *testing.T) {
	dir, _, _ := writeChannelReleaseProject(t, "xiaomi")
	// Use explicit APK stamped for appgallery without app_id configured to trigger appid-list lookup.
	p, err := load(dir)
	if err != nil {
		t.Fatal(err)
	}
	apkBytes, err := os.ReadFile(filepath.Join(p.releaseDir(), p.releaseName("android_arm64", "-xiaomi.apk")))
	if err != nil {
		t.Fatal(err)
	}
	agBytes, err := apk.StampChannel(apkBytes, "appgallery")
	if err != nil {
		t.Fatal(err)
	}
	agPath := filepath.Join(t.TempDir(), "app-appgallery.apk")
	if err := os.WriteFile(agPath, agBytes, 0o644); err != nil {
		t.Fatal(err)
	}

	lookedUp := false
	var srv *httptest.Server
	srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/oauth2/v1/token":
			_ = json.NewEncoder(w).Encode(map[string]any{"access_token": "t"})
		case "/publish/v2/appid-list":
			if r.URL.Query().Get("packageName") != "dev.example.stargame" {
				http.Error(w, "bad packageName", 400)
				return
			}
			lookedUp = true
			_ = json.NewEncoder(w).Encode(map[string]any{
				"ret":    map[string]any{"code": 0, "msg": "success"},
				"appids": []map[string]any{{"key": "dev.example.stargame", "value": "resolved-app-id"}},
			})
		case "/publish/v2/upload-url":
			if r.URL.Query().Get("appId") != "resolved-app-id" {
				http.Error(w, "wrong appId", 400)
				return
			}
			_ = json.NewEncoder(w).Encode(map[string]any{
				"ret":       map[string]any{"code": 0, "msg": "success"},
				"uploadUrl": srv.URL + "/upload",
				"authCode":  "code",
			})
		case "/upload":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"result": map[string]any{"UploadFileRsp": map[string]any{
					"ifSuccess":    1,
					"fileInfoList": []map[string]any{{"fileDestUlr": "https://cdn.example/a.apk"}},
				}},
			})
		case "/publish/v2/app-file-info", "/publish/v2/app-submit":
			_ = json.NewEncoder(w).Encode(map[string]any{"ret": map[string]any{"code": 0, "msg": "success"}})
		default:
			http.Error(w, "unexpected "+r.URL.Path, 404)
		}
	}))
	defer srv.Close()

	t.Setenv("NSGO_APPGALLERY_CLIENT_ID", "id")
	t.Setenv("NSGO_APPGALLERY_CLIENT_SECRET", "sec")
	t.Setenv("NSGO_APPGALLERY_API_URL", srv.URL)
	t.Setenv("NSGO_APPGALLERY_APP_ID", "")

	if err := publishWithContext(context.Background(), publishOptions{store: "appgallery"}, agPath); err != nil {
		t.Fatalf("publish with appid lookup: %v", err)
	}
	if !lookedUp {
		t.Fatal("expected appid-list lookup")
	}
}

func TestPublishXiaomiFakeServer(t *testing.T) {
	dir, _, apkPaths := writeChannelReleaseProject(t, "xiaomi")

	priv, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	pubDER, err := x509.MarshalPKIXPublicKey(&priv.PublicKey)
	if err != nil {
		t.Fatal(err)
	}
	pubPEM := pem.EncodeToMemory(&pem.Block{Type: "PUBLIC KEY", Bytes: pubDER})

	var gotUpdateDesc, gotPkg string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/devupload/dev/push" {
			http.Error(w, "bad route", 404)
			return
		}
		if err := r.ParseMultipartForm(16 << 20); err != nil {
			http.Error(w, err.Error(), 400)
			return
		}
		reqData := r.FormValue("RequestData")
		sigHex := r.FormValue("SIG")
		file, _, err := r.FormFile("apk")
		if err != nil {
			http.Error(w, err.Error(), 400)
			return
		}
		apkBytes, _ := io.ReadAll(file)
		file.Close()

		sigEnc, err := hex.DecodeString(sigHex)
		if err != nil {
			http.Error(w, "bad hex", 400)
			return
		}
		blockSize := priv.Size()
		var plain []byte
		for len(sigEnc) > 0 {
			chunk, err := rsa.DecryptPKCS1v15(rand.Reader, priv, sigEnc[:blockSize])
			if err != nil {
				http.Error(w, "decrypt failed: "+err.Error(), 400)
				return
			}
			plain = append(plain, chunk...)
			sigEnc = sigEnc[blockSize:]
		}
		var sigPayload struct {
			Password string `json:"password"`
			Sig      []struct {
				Name string `json:"name"`
				Hash string `json:"hash"`
			} `json:"sig"`
		}
		if err := json.Unmarshal(plain, &sigPayload); err != nil {
			http.Error(w, err.Error(), 400)
			return
		}
		if sigPayload.Password != "mi-secret" {
			http.Error(w, "bad password", 401)
			return
		}
		reqHash := md5.Sum([]byte(reqData))
		apkHash := md5.Sum(apkBytes)
		hashes := map[string]string{}
		for _, item := range sigPayload.Sig {
			hashes[item.Name] = item.Hash
		}
		if hashes["RequestData"] != hex.EncodeToString(reqHash[:]) || hashes["apk"] != hex.EncodeToString(apkHash[:]) {
			http.Error(w, "hash mismatch", 400)
			return
		}
		var parsed struct {
			UserName string `json:"userName"`
			AppInfo  struct {
				PackageName string `json:"packageName"`
				UpdateDesc  string `json:"updateDesc"`
			} `json:"appInfo"`
		}
		if err := json.Unmarshal([]byte(reqData), &parsed); err != nil {
			http.Error(w, err.Error(), 400)
			return
		}
		if parsed.UserName != "dev@example.com" {
			http.Error(w, "bad userName", 400)
			return
		}
		gotPkg = parsed.AppInfo.PackageName
		gotUpdateDesc = parsed.AppInfo.UpdateDesc
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{"result": 0, "message": "success"})
	}))
	defer srv.Close()

	t.Setenv("NSGO_XIAOMI_USER", "dev@example.com")
	t.Setenv("NSGO_XIAOMI_PASSWORD", "mi-secret")
	t.Setenv("NSGO_XIAOMI_PUBLIC_KEY", string(pubPEM))
	t.Setenv("NSGO_XIAOMI_API_URL", srv.URL)

	_ = apkPaths
	if err := publishWithContext(context.Background(), publishOptions{store: "xiaomi"}, dir); err != nil {
		t.Fatalf("publish xiaomi: %v", err)
	}
	if gotPkg != "dev.example.stargame" || gotUpdateDesc != "修复联机闪退并优化帧率。" {
		t.Fatalf("xiaomi got pkg=%q desc=%q", gotPkg, gotUpdateDesc)
	}
}

func TestPublishOPPOFakeServer(t *testing.T) {
	dir, _, _ := writeChannelReleaseProject(t, "oppo")

	const secret = "oppo-secret"
	var gotPkg, gotDesc, gotVersionCode string
	var srv *httptest.Server
	srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/developer/v1/token":
			if r.URL.Query().Get("client_id") != "oppo-id" || r.URL.Query().Get("client_secret") != secret {
				http.Error(w, "bad creds", 401)
				return
			}
			_ = json.NewEncoder(w).Encode(map[string]any{"errno": 0, "data": map[string]any{"access_token": "oppo-tok"}})
		case "/resource/v1/upload/get-upload-url":
			params := map[string]string{
				"access_token": r.URL.Query().Get("access_token"),
				"timestamp":    r.URL.Query().Get("timestamp"),
			}
			if r.URL.Query().Get("api_sign") != hmacSHA256Params(params, secret) {
				http.Error(w, "bad sign", 401)
				return
			}
			_ = json.NewEncoder(w).Encode(map[string]any{
				"errno": 0,
				"data":  map[string]any{"upload_url": srv.URL + "/oppo-upload", "sign": "up-sign"},
			})
		case "/oppo-upload":
			if err := r.ParseMultipartForm(16 << 20); err != nil {
				http.Error(w, err.Error(), 400)
				return
			}
			if r.FormValue("type") != "apk" || r.FormValue("sign") != "up-sign" {
				http.Error(w, "bad upload fields", 400)
				return
			}
			_ = json.NewEncoder(w).Encode(map[string]any{
				"errno": 0,
				"data":  map[string]any{"url": "https://cdn.oppo.example/app.apk", "md5": "deadbeef"},
			})
		case "/resource/v1/app/upd":
			if err := r.ParseForm(); err != nil {
				http.Error(w, err.Error(), 400)
				return
			}
			params := map[string]string{}
			for k, v := range r.PostForm {
				if k != "api_sign" && len(v) > 0 {
					params[k] = v[0]
				}
			}
			if r.PostFormValue("api_sign") != hmacSHA256Params(params, secret) {
				http.Error(w, "bad update sign", 401)
				return
			}
			gotPkg = r.PostFormValue("pkg_name")
			gotVersionCode = r.PostFormValue("version_code")
			gotDesc = r.PostFormValue("update_desc")
			_ = json.NewEncoder(w).Encode(map[string]any{"errno": 0, "data": map[string]any{}})
		default:
			http.Error(w, "unexpected "+r.URL.Path, 404)
		}
	}))
	defer srv.Close()

	client := &oppoStoreClient{
		baseURL:      srv.URL,
		clientID:     "oppo-id",
		clientSecret: secret,
		httpClient:   srv.Client(),
		now:          func() time.Time { return time.Unix(1700000000, 0) },
	}
	err := publishWithContext(context.Background(), publishOptions{
		store:          "oppo",
		androidClients: &androidStoreClientSet{byStore: map[string]androidStorePublisher{"oppo": client}},
	}, dir)
	if err != nil {
		t.Fatalf("publish oppo: %v", err)
	}
	if gotPkg != "dev.example.stargame" || gotVersionCode != "20100" || gotDesc != "修复联机闪退并优化帧率。" {
		t.Fatalf("oppo got pkg=%q code=%q desc=%q", gotPkg, gotVersionCode, gotDesc)
	}
}

func TestPublishVivoFakeServer(t *testing.T) {
	dir, _, _ := writeChannelReleaseProject(t, "vivo")

	const secret = "vivo-secret"
	var gotPkg, gotSerial, gotDesc string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		ct := r.Header.Get("Content-Type")
		if strings.HasPrefix(ct, "multipart/form-data") {
			if err := r.ParseMultipartForm(16 << 20); err != nil {
				http.Error(w, err.Error(), 400)
				return
			}
			params := map[string]string{}
			for k, v := range r.MultipartForm.Value {
				if k != "sign" && len(v) > 0 {
					params[k] = v[0]
				}
			}
			if r.FormValue("sign") != hmacSHA256Params(params, secret) {
				http.Error(w, "bad upload sign", 401)
				return
			}
			if r.FormValue("method") != "app.upload.apk.app" {
				http.Error(w, "bad method", 400)
				return
			}
			_ = json.NewEncoder(w).Encode(map[string]any{
				"code": 0,
				"data": map[string]any{"serialnumber": "vivo-sn-42", "fileMd5": r.FormValue("fileMd5")},
			})
			return
		}
		if err := r.ParseForm(); err != nil {
			http.Error(w, err.Error(), 400)
			return
		}
		params := map[string]string{}
		for k, v := range r.PostForm {
			if k != "sign" && len(v) > 0 {
				params[k] = v[0]
			}
		}
		if r.PostFormValue("sign") != hmacSHA256Params(params, secret) {
			http.Error(w, "bad update sign", 401)
			return
		}
		if r.PostFormValue("method") != "app.sync.update.app" {
			http.Error(w, "bad update method", 400)
			return
		}
		gotPkg = r.PostFormValue("packageName")
		gotSerial = r.PostFormValue("apk")
		gotDesc = r.PostFormValue("updateDesc")
		_ = json.NewEncoder(w).Encode(map[string]any{"code": 0, "msg": "success"})
	}))
	defer srv.Close()

	t.Setenv("NSGO_VIVO_ACCESS_KEY", "vivo-ak")
	t.Setenv("NSGO_VIVO_ACCESS_SECRET", secret)
	t.Setenv("NSGO_VIVO_API_URL", srv.URL)

	if err := publishWithContext(context.Background(), publishOptions{store: "vivo"}, dir); err != nil {
		t.Fatalf("publish vivo: %v", err)
	}
	if gotPkg != "dev.example.stargame" || gotSerial != "vivo-sn-42" || gotDesc != "修复联机闪退并优化帧率。" {
		t.Fatalf("vivo got pkg=%q serial=%q desc=%q", gotPkg, gotSerial, gotDesc)
	}
}

func TestPublishTapTapManualAndDryRunValidation(t *testing.T) {
	dir, _, apkPaths := writeChannelReleaseProject(t, "appgallery", "taptap")

	// Dry-run succeeds with NO credentials set and makes no network requests.
	t.Setenv("NSGO_APPGALLERY_CLIENT_ID", "")
	t.Setenv("NSGO_APPGALLERY_CLIENT_SECRET", "")
	if err := publishWithContext(context.Background(), publishOptions{
		store:  "appgallery,taptap",
		dryRun: true,
	}, dir); err != nil {
		t.Fatalf("dry-run failed: %v", err)
	}

	// TapTap live publish succeeds as manual upload without any env credentials.
	if err := publishWithContext(context.Background(), publishOptions{
		store: "taptap",
	}, dir); err != nil {
		t.Fatalf("taptap manual publish failed: %v", err)
	}

	// Mismatched channel APK is rejected before reading credentials.
	err := publishWithContext(context.Background(), publishOptions{
		store: "appgallery",
	}, apkPaths["taptap"])
	if err == nil || !strings.Contains(err.Error(), `stamped for channel "taptap", not "appgallery"`) {
		t.Fatalf("expected channel mismatch error, got %v", err)
	}

	// Missing credentials error when actually uploading to AppGallery.
	err = publishWithContext(context.Background(), publishOptions{
		store: "appgallery",
	}, dir)
	if err == nil || !strings.Contains(err.Error(), "NSGO_APPGALLERY_CLIENT_ID") {
		t.Fatalf("expected missing credentials error, got %v", err)
	}

	// Explicit -release-notes file overrides store/ listings.
	notesFile := filepath.Join(t.TempDir(), "notes.md")
	if err := os.WriteFile(notesFile, []byte("Hotfix release notes\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := publishWithContext(context.Background(), publishOptions{
		store:        "taptap",
		releaseNotes: notesFile,
		dryRun:       true,
	}, dir); err != nil {
		t.Fatalf("release-notes dry-run failed: %v", err)
	}
}
