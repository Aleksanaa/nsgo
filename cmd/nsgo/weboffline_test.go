package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	projectcfg "github.com/nsgo-dev/nsgo/project"
)

// TestWebOfflineRelease exercises packaged apps with HTTP caching disabled.
// A live old page can still load its assets while a new release installs.
func TestWebOfflineRelease(t *testing.T) {
	if testing.Short() {
		t.Skip("builds two web releases")
	}
	if _, err := findBrowser(); err != nil {
		t.Skip(err)
	}
	root, err := filepath.Abs("../..")
	if err != nil {
		t.Fatal(err)
	}
	sum, err := os.ReadFile(filepath.Join(root, "go.sum"))
	if err != nil {
		t.Fatal(err)
	}
	appDir := t.TempDir()
	writeFiles(t, appDir, map[string]string{
		"go.mod":    "module example.com/offline\n\ngo 1.27.5\n\nrequire github.com/nsgo-dev/nsgo v0.0.0\n\nreplace github.com/nsgo-dev/nsgo => " + root + "\n",
		"go.sum":    string(sum),
		"nsgo.yaml": "name: Example\nid: com.example.offline\nweb:\n  offline: true\n",
		"main.go": `package main

import (
	_ "embed"

	"github.com/nsgo-dev/nsgo"
	"github.com/nsgo-dev/nsgo/core"
)

//go:embed payload.bin
var payload []byte

func main() {
	nsgo.Run(func(*core.Scope) core.Node {
		return core.Text{Content: "Release " + core.App().Version + string(payload[:1]) }
	})
}
`,
	})
	payload, err := os.Create(filepath.Join(appDir, "payload.bin"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := payload.WriteString("!"); err != nil {
		payload.Close()
		t.Fatal(err)
	}
	if err := payload.Truncate(20 << 20); err != nil {
		payload.Close()
		t.Fatal(err)
	}
	if err := payload.Close(); err != nil {
		t.Fatal(err)
	}
	t.Setenv("GOFLAGS", "-mod=mod")
	t.Setenv("GOWORK", "off")
	p, err := load(appDir)
	if err != nil {
		t.Fatal(err)
	}
	p.Release = true
	build := func(version, asset string) (string, webApp) {
		t.Helper()
		p.Version = version
		writeFiles(t, appDir, map[string]string{"resources/sound clip.bin": asset})
		dir := t.TempDir()
		if err := buildWeb(t.Context(), p, dir, false); err != nil {
			t.Fatal(err)
		}
		data, err := os.ReadFile(filepath.Join(dir, "nsgo.json"))
		if err != nil {
			t.Fatal(err)
		}
		var app webApp
		if err := json.Unmarshal(data, &app); err != nil {
			t.Fatal(err)
		}
		info, err := os.Stat(filepath.Join(dir, app.Wasm))
		if err != nil {
			t.Fatal(err)
		}
		if info.Size() < 30<<20 {
			t.Fatalf("test module is only %d bytes", info.Size())
		}
		return dir, app
	}
	oldDir, oldApp := build("1.0.0", "old-generation")
	newDir, newApp := build("2.0.0", "new-generation")
	if oldApp.Wasm == newApp.Wasm {
		t.Fatal("both releases use the same module")
	}
	p.Web.Offline = projectcfg.WebOfflineConfig{}
	plainDir, plainApp := build("2.0.0", "new-generation")
	if plainApp.Wasm != newApp.Wasm || plainApp.Loader != newApp.Loader {
		t.Fatal("enabling offline delivery changed the app module or loader")
	}
	if _, err := os.Stat(filepath.Join(plainDir, offlineWorkerName)); !os.IsNotExist(err) {
		t.Fatalf("a default build has a service worker: %v", err)
	}
	plainPage, err := os.ReadFile(filepath.Join(plainDir, "index.html"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(plainPage), `href="manifest.webmanifest"`) {
		t.Fatal("a default build's page lost its existing manifest")
	}

	var deployed atomic.Bool
	var disconnected atomic.Bool
	var oldDownloads atomic.Int64
	oldFiles := http.StripPrefix("/game/", http.FileServer(http.Dir(oldDir)))
	newFiles := http.StripPrefix("/game/", http.FileServer(http.Dir(newDir)))
	oldModule := oldApp.WasmGzip
	if oldModule == "" {
		oldModule = oldApp.Wasm
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if disconnected.Load() {
			conn, _, err := http.NewResponseController(w).Hijack()
			if err == nil {
				conn.Close()
			}
			return
		}
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("Content-Security-Policy", strictPolicy)
		if r.URL.Path == "/observer" {
			w.Header().Set("Content-Type", "text/html")
			fmt.Fprint(w, "<!doctype html><title>Observer</title>")
			return
		}
		if deployed.Load() {
			newFiles.ServeHTTP(w, r)
			return
		}
		if r.URL.Path == "/game/"+oldModule {
			oldDownloads.Add(1)
		}
		oldFiles.ServeHTTP(w, r)
	}))
	defer server.Close()
	browser, err := startBrowser(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	defer browser.close()

	open := func(path string) (*webPage, string) {
		t.Helper()
		raw, err := browser.call("", "Target.createTarget", map[string]any{"url": "about:blank"})
		if err != nil {
			t.Fatal(err)
		}
		var target struct{ TargetID string }
		if err := json.Unmarshal(raw, &target); err != nil {
			t.Fatal(err)
		}
		raw, err = browser.call("", "Target.attachToTarget", map[string]any{"targetId": target.TargetID, "flatten": true})
		if err != nil {
			t.Fatal(err)
		}
		var attached struct{ SessionID string }
		if err := json.Unmarshal(raw, &attached); err != nil {
			t.Fatal(err)
		}
		pg := &webPage{b: browser, session: attached.SessionID}
		if _, err := pg.call("Page.navigate", map[string]any{"url": server.URL + path}); err != nil {
			t.Fatal(err)
		}
		return pg, target.TargetID
	}
	closeTab := func(id string) {
		t.Helper()
		if _, err := browser.call("", "Target.closeTarget", map[string]any{"targetId": id}); err != nil {
			t.Fatal(err)
		}
	}
	eval := func(pg *webPage, expression string) any {
		t.Helper()
		raw, err := pg.call("Runtime.evaluate", map[string]any{"expression": expression, "returnByValue": true, "awaitPromise": true})
		if err != nil {
			t.Fatal(err)
		}
		var result struct{ Result struct{ Value any } }
		if err := json.Unmarshal(raw, &result); err != nil {
			t.Fatal(err)
		}
		return result.Result.Value
	}
	wait := func(pg *webPage, expression string, want any) {
		t.Helper()
		deadline := time.Now().Add(25 * time.Second)
		for {
			if got := eval(pg, expression); got == want {
				return
			} else if time.Now().After(deadline) {
				t.Fatalf("%s = %v, want %v", expression, got, want)
			}
			time.Sleep(100 * time.Millisecond)
		}
	}
	cacheNames := `caches.keys().then(names => names.filter(name => name.startsWith("nsgo-offline:")).join(","))`
	assetURL := func(app webApp) string {
		return (&url.URL{Path: "/game/" + app.Resources["sound clip.bin"]}).EscapedPath()
	}
	readAsset := func(app webApp) string {
		return fmt.Sprintf("fetch(%q).then(r => r.text())", assetURL(app))
	}
	observer, _ := open("/observer")
	old, oldID := open("/game/")
	wait(old, `document.body?.innerText`, "Release 1.0.0!")
	wait(old, `Boolean(navigator.serviceWorker.controller)`, true)
	initialCache, _ := eval(observer, cacheNames).(string)
	if initialCache == "" || strings.Contains(initialCache, ",") {
		t.Fatalf("expected one installed offline cache, got %q", initialCache)
	}
	downloads := oldDownloads.Load()
	if downloads == 0 {
		t.Fatalf("first visit never downloaded %s", oldModule)
	}
	returning, returningID := open("/game/index.html?second=1")
	wait(returning, `document.body?.innerText`, "Release 1.0.0!")
	if got := oldDownloads.Load(); got != downloads {
		t.Fatalf("second visit downloaded the module again (%d -> %d)", downloads, got)
	}
	closeTab(returningID)

	deployed.Store(true)
	current, currentID := open("/game/?update=1")
	wait(current, `document.body?.innerText`, "Release 2.0.0!")
	wait(current, readAsset(newApp), "new-generation")
	wait(old, readAsset(oldApp), "old-generation")
	wait(observer, `navigator.serviceWorker.getRegistration("/game/").then(r => r?.waiting?.state)`, "installed")
	// The new page is still controlled by the old worker while the old tab
	// lives. Both generations' verified assets must work without the server.
	disconnected.Store(true)
	wait(current, readAsset(newApp), "new-generation")
	wait(old, readAsset(oldApp), "old-generation")
	disconnected.Store(false)
	closeTab(oldID)
	closeTab(currentID)
	wait(observer, `navigator.serviceWorker.getRegistration("/game/").then(r => r?.active?.state === "activated" && !r?.waiting)`, true)
	newCache, _ := eval(observer, cacheNames).(string)
	if newCache == "" || newCache == initialCache || strings.Contains(newCache, ",") {
		t.Fatalf("new cache = %q, old cache = %q", newCache, initialCache)
	}

	server.Close()
	offline, _ := open("/game/index.html?offline=1")
	wait(offline, `document.body?.innerText`, "Release 2.0.0!")
	wait(offline, readAsset(newApp), "new-generation")
	rangeRead := fmt.Sprintf(`fetch(%q, { headers: { Range: "bytes=4-7" } }).then(async r => r.status + " " + await r.text())`, assetURL(newApp))
	wait(offline, rangeRead, "206 gene")
}

func parseOfflineWorkerManifest(t *testing.T, source string) (version string, precache, runtime []offlineFile) {
	t.Helper()
	vMatch := regexp.MustCompile(`(?m)^const version = "([^"]+)";$`).FindStringSubmatch(source)
	if vMatch == nil {
		t.Fatalf("missing version in %s", offlineWorkerName)
	}
	fMatch := regexp.MustCompile(`(?m)^const files = (\[.*\]);$`).FindStringSubmatch(source)
	if fMatch == nil {
		t.Fatalf("missing files in %s", offlineWorkerName)
	}
	rMatch := regexp.MustCompile(`(?m)^const runtime = (\[.*\]);$`).FindStringSubmatch(source)
	if rMatch == nil {
		t.Fatalf("missing runtime in %s", offlineWorkerName)
	}
	if err := json.Unmarshal([]byte(fMatch[1]), &precache); err != nil {
		t.Fatalf("unmarshal files: %v", err)
	}
	if err := json.Unmarshal([]byte(rMatch[1]), &runtime); err != nil {
		t.Fatalf("unmarshal runtime: %v", err)
	}
	return vMatch[1], precache, runtime
}

func offlineFileURLs(list []offlineFile) []string {
	urls := make([]string, len(list))
	for i, f := range list {
		urls[i] = f.URL
	}
	return urls
}

func TestWriteOfflineWorkerSplit(t *testing.T) {
	dir := t.TempDir()
	writeFiles(t, dir, map[string]string{
		"index.html":       "<!doctype html>",
		"app.wasm":         "wasm-bytes",
		"level1/map.json":  `{"level":1}`,
		"level2/map.json":  `{"level":2}`,
		"level2/music.bin": "0123456789",
	})
	if err := writeOfflineWorker(dir,
		[]string{"index.html", "app.wasm", "level1/map.json", "app.wasm"},
		[]string{"level2/map.json", "level1/map.json", "level2/music.bin"},
	); err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(filepath.Join(dir, offlineWorkerName))
	if err != nil {
		t.Fatal(err)
	}
	v1, precache, runtime := parseOfflineWorkerManifest(t, string(raw))
	if want := []string{"./app.wasm", "./index.html", "./level1/map.json"}; !slices.Equal(offlineFileURLs(precache), want) {
		t.Fatalf("files = %v, want %v", offlineFileURLs(precache), want)
	}
	if want := []string{"./level2/map.json", "./level2/music.bin"}; !slices.Equal(offlineFileURLs(runtime), want) {
		t.Fatalf("runtime = %v, want %v", offlineFileURLs(runtime), want)
	}
	for _, f := range append(slices.Clone(precache), runtime...) {
		if !strings.HasPrefix(f.Integrity, "sha256-") {
			t.Errorf("file %s missing sha256 integrity: %q", f.URL, f.Integrity)
		}
	}

	// Changing runtime assets must change the worker version hash.
	if err := writeOfflineWorker(dir,
		[]string{"index.html", "app.wasm", "level1/map.json"},
		[]string{"level2/map.json"},
	); err != nil {
		t.Fatal(err)
	}
	raw2, err := os.ReadFile(filepath.Join(dir, offlineWorkerName))
	if err != nil {
		t.Fatal(err)
	}
	v2, _, _ := parseOfflineWorkerManifest(t, string(raw2))
	if v1 == v2 {
		t.Fatalf("version did not change when runtime list changed (%s)", v1)
	}
}

func TestWebOfflinePrecacheManifest(t *testing.T) {
	t.Setenv("GOWORK", "off")
	t.Setenv("GOFLAGS", "")

	build := func(offlineYAML string) (webApp, []string, []string) {
		t.Helper()
		dir := t.TempDir()
		writeFiles(t, dir, map[string]string{
			"go.mod":                    "module example.com/precache\n\ngo 1.27.5\n",
			"main.go":                   "package main\n\nfunc main() {}\n",
			"nsgo.yaml":                 "name: Precache\nweb:\n  offline:\n" + offlineYAML,
			"resources/level1/map.json": `{"level":1}`,
			"resources/level1/sub/a.go": "level1-sub",
			"resources/level2/map.json": `{"level":2}`,
			"resources/level2/bgm.bin":  "0123456789",
		})
		if offlineYAML == "true\n" {
			writeFiles(t, dir, map[string]string{
				"nsgo.yaml": "name: Precache\nweb:\n  offline: true\n",
			})
		}
		p, err := load(dir)
		if err != nil {
			t.Fatal(err)
		}
		out := t.TempDir()
		if err := buildWeb(t.Context(), p, out, false); err != nil {
			t.Fatal(err)
		}
		var app webApp
		data, err := os.ReadFile(filepath.Join(out, "nsgo.json"))
		if err != nil {
			t.Fatal(err)
		}
		if err := json.Unmarshal(data, &app); err != nil {
			t.Fatal(err)
		}
		sw, err := os.ReadFile(filepath.Join(out, offlineWorkerName))
		if err != nil {
			t.Fatal(err)
		}
		_, precache, runtime := parseOfflineWorkerManifest(t, string(sw))
		return app, offlineFileURLs(precache), offlineFileURLs(runtime)
	}

	t.Run("offline true caches everything", func(t *testing.T) {
		app, precache, runtime := build("true\n")
		if len(runtime) != 0 {
			t.Fatalf("offline: true put %v in runtime, want empty", runtime)
		}
		for rel, hashed := range app.Resources {
			if !slices.Contains(precache, "./"+hashed) {
				t.Errorf("offline: true omitted resource %s (%s) from precache", rel, hashed)
			}
		}
	})

	t.Run("precache glob splits level1 and level2", func(t *testing.T) {
		app, precache, runtime := build("    precache: [resources/level1/**]\n    runtime: cache-first\n")
		wasmCore := app.WasmGzip
		if wasmCore == "" {
			wasmCore = app.Wasm
		}
		for _, core := range []string{"./index.html", "./" + wasmCore, "./" + app.Loader, "./" + app.Exec} {
			if !slices.Contains(precache, core) {
				t.Errorf("core file %s missing from precache %v", core, precache)
			}
		}
		for _, rel := range []string{"level1/map.json", "level1/sub/a.go"} {
			url := "./" + app.Resources[rel]
			if !slices.Contains(precache, url) || slices.Contains(runtime, url) {
				t.Errorf("level1 resource %s (%s) not solely in precache (precache=%v runtime=%v)", rel, url, precache, runtime)
			}
		}
		for _, rel := range []string{"level2/map.json", "level2/bgm.bin"} {
			url := "./" + app.Resources[rel]
			if slices.Contains(precache, url) || !slices.Contains(runtime, url) {
				t.Errorf("level2 resource %s (%s) not solely in runtime (precache=%v runtime=%v)", rel, url, precache, runtime)
			}
		}
	})
}

// TestWebOfflinePrecacheAndRuntimeCache verifies that with
// precache: ["resources/level1/**"], a first visit downloads only precached
// files plus the module and loader, and visiting level 2 online caches it so
// level 2 loads offline (including Range requests).
func TestWebOfflinePrecacheAndRuntimeCache(t *testing.T) {
	if testing.Short() {
		t.Skip("builds a web release and runs a headless browser")
	}
	if _, err := findBrowser(); err != nil {
		t.Skip(err)
	}
	root, err := filepath.Abs("../..")
	if err != nil {
		t.Fatal(err)
	}
	sum, err := os.ReadFile(filepath.Join(root, "go.sum"))
	if err != nil {
		t.Fatal(err)
	}
	appDir := t.TempDir()
	writeFiles(t, appDir, map[string]string{
		"go.mod": "module example.com/offlineprecache\n\ngo 1.27.5\n\nrequire github.com/nsgo-dev/nsgo v0.0.0\n\nreplace github.com/nsgo-dev/nsgo => " + root + "\n",
		"go.sum": string(sum),
		"nsgo.yaml": `name: Precache Game
id: com.example.offlineprecache
web:
  offline:
    precache:
      - resources/level1/**
    runtime: cache-first
`,
		"resources/level1/data.txt":  "level-1-content",
		"resources/level2/data.txt":  "level-2-content",
		"resources/level2/music.bin": "0123456789",
		"resources/level3/data.txt":  "level-3-content",
		"main.go": `package main

import (
	"github.com/nsgo-dev/nsgo"
	"github.com/nsgo-dev/nsgo/core"
)

func main() {
	nsgo.Run(func(*core.Scope) core.Node {
		return core.Text{Content: "Precache ready"}
	})
}
`,
	})
	t.Setenv("GOFLAGS", "-mod=mod")
	t.Setenv("GOWORK", "off")
	p, err := load(appDir)
	if err != nil {
		t.Fatal(err)
	}
	p.Release = true
	siteDir := t.TempDir()
	if err := buildWeb(t.Context(), p, siteDir, false); err != nil {
		t.Fatal(err)
	}
	var app webApp
	data, err := os.ReadFile(filepath.Join(siteDir, "nsgo.json"))
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(data, &app); err != nil {
		t.Fatal(err)
	}

	var mu sync.Mutex
	hits := map[string]int{}
	files := http.StripPrefix("/game/", http.FileServer(http.Dir(siteDir)))
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		hits[r.URL.Path]++
		mu.Unlock()
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("Content-Security-Policy", strictPolicy)
		files.ServeHTTP(w, r)
	}))
	defer server.Close()
	hitCount := func(path string) int {
		mu.Lock()
		defer mu.Unlock()
		return hits[path]
	}

	browser, err := startBrowser(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	defer browser.close()

	open := func(path string) (*webPage, string) {
		t.Helper()
		raw, err := browser.call("", "Target.createTarget", map[string]any{"url": "about:blank"})
		if err != nil {
			t.Fatal(err)
		}
		var target struct{ TargetID string }
		if err := json.Unmarshal(raw, &target); err != nil {
			t.Fatal(err)
		}
		raw, err = browser.call("", "Target.attachToTarget", map[string]any{"targetId": target.TargetID, "flatten": true})
		if err != nil {
			t.Fatal(err)
		}
		var attached struct{ SessionID string }
		if err := json.Unmarshal(raw, &attached); err != nil {
			t.Fatal(err)
		}
		pg := &webPage{b: browser, session: attached.SessionID}
		if _, err := pg.call("Page.navigate", map[string]any{"url": server.URL + path}); err != nil {
			t.Fatal(err)
		}
		return pg, target.TargetID
	}
	eval := func(pg *webPage, expression string) any {
		t.Helper()
		raw, err := pg.call("Runtime.evaluate", map[string]any{"expression": expression, "returnByValue": true, "awaitPromise": true})
		if err != nil {
			t.Fatal(err)
		}
		var result struct{ Result struct{ Value any } }
		if err := json.Unmarshal(raw, &result); err != nil {
			t.Fatal(err)
		}
		return result.Result.Value
	}
	wait := func(pg *webPage, expression string, want any) {
		t.Helper()
		deadline := time.Now().Add(25 * time.Second)
		for {
			if got := eval(pg, expression); got == want {
				return
			} else if time.Now().After(deadline) {
				t.Fatalf("%s = %v, want %v", expression, got, want)
			}
			time.Sleep(100 * time.Millisecond)
		}
	}

	resPath := func(rel string) string {
		return (&url.URL{Path: "/game/" + app.Resources[rel]}).EscapedPath()
	}
	level1URL := resPath("level1/data.txt")
	level2URL := resPath("level2/data.txt")
	level2MusicURL := resPath("level2/music.bin")
	level3URL := resPath("level3/data.txt")

	pg, pgID := open("/game/")
	wait(pg, `document.body?.innerText`, "Precache ready")
	wait(pg, `Boolean(navigator.serviceWorker.controller)`, true)

	// First visit downloads precached level1 assets, and NOT level2 or level3.
	if hitCount(level1URL) == 0 {
		t.Fatalf("first visit did not precache %s", level1URL)
	}
	if hitCount(level2URL) != 0 || hitCount(level2MusicURL) != 0 || hitCount(level3URL) != 0 {
		t.Fatalf("first visit downloaded non-precached resources: level2=%d music=%d level3=%d",
			hitCount(level2URL), hitCount(level2MusicURL), hitCount(level3URL))
	}

	// Visit level 2 online (both normal fetch and a Range request on audio/binary).
	wait(pg, fmt.Sprintf(`fetch(%q).then(r => r.text())`, level2URL), "level-2-content")
	wait(pg, fmt.Sprintf(`fetch(%q, { headers: { Range: "bytes=2-5" } }).then(async r => r.status + " " + await r.text())`, level2MusicURL), "206 2345")
	if hitCount(level2URL) != 1 || hitCount(level2MusicURL) != 1 {
		t.Fatalf("expected one network fetch per visited level2 asset, got level2=%d music=%d",
			hitCount(level2URL), hitCount(level2MusicURL))
	}
	if _, err := browser.call("", "Target.closeTarget", map[string]any{"targetId": pgID}); err != nil {
		t.Fatal(err)
	}

	// Go offline: level 1 (precached) and level 2 (visited online) must load;
	// level 3 (never visited) must fail.
	server.Close()
	offlinePg, _ := open("/game/index.html?offline=1")
	wait(offlinePg, `document.body?.innerText`, "Precache ready")
	wait(offlinePg, fmt.Sprintf(`fetch(%q).then(r => r.text())`, level1URL), "level-1-content")
	wait(offlinePg, fmt.Sprintf(`fetch(%q).then(r => r.text())`, level2URL), "level-2-content")
	wait(offlinePg, fmt.Sprintf(`fetch(%q).then(r => r.text())`, level2MusicURL), "0123456789")
	wait(offlinePg, fmt.Sprintf(`fetch(%q, { headers: { Range: "bytes=4-7" } }).then(async r => r.status + " " + await r.text())`, level2MusicURL), "206 4567")
	wait(offlinePg, fmt.Sprintf(`fetch(%q).then(() => "loaded", () => "failed")`, level3URL), "failed")
}
