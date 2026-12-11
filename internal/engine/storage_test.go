package engine

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/internal/driver"
)

func TestAppDirs(t *testing.T) {
	env := map[string]string{"HOME": "/h", "APPDATA": `C:\r`, "LOCALAPPDATA": `C:\l`}
	get := func(k string) string { return env[k] }
	for _, c := range []struct{ goos, id, data, cache, logs string }{
		{"darwin", "dev.app", "/h/Library/Application Support/dev.app", "/h/Library/Caches/dev.app", "/h/Library/Logs/dev.app"},
		{"darwin", "a/b", "/h/Library/Application Support/default", "/h/Library/Caches/default", "/h/Library/Logs/default"},
		{"ios", "", "/h/Library/Application Support/default", "/h/Library/Caches/default", "/h/Library/Application Support/default/logs"},
		{"linux", "../x", "/h/.local/share/default", "/h/.cache/default", "/h/.local/state/default"},
		{"windows", "dev.app", filepath.Join(`C:\r`, "dev.app"), filepath.Join(`C:\l`, "dev.app"), filepath.Join(`C:\l`, "dev.app", "Logs")},
		{"windows", "..", filepath.Join(`C:\r`, "default"), filepath.Join(`C:\l`, "default"), filepath.Join(`C:\l`, "default", "Logs")},
		{"android", "dev.app", "", "", ""},
		{"js", "dev.app", "", "", ""},
	} {
		data, cache, logs := appDirs(c.goos, c.id, get)
		if data != filepath.FromSlash(c.data) && data != c.data || cache != filepath.FromSlash(c.cache) && cache != c.cache {
			t.Errorf("%s %q: %q, %q; want %q, %q", c.goos, c.id, data, cache, c.data, c.cache)
		}
		if logs != filepath.FromSlash(c.logs) && logs != c.logs {
			t.Errorf("%s %q: logs %q, want %q", c.goos, c.id, logs, c.logs)
		}
	}
	if data, cache, logs := appDirs("linux", "a", func(string) string { return "" }); data != "" || cache != "" || logs != "" {
		t.Errorf("without a home: %q, %q, %q", data, cache, logs)
	}
	if _, _, logs := appDirs("windows", "a", func(k string) string { return map[string]string{"APPDATA": `C:\r`}[k] }); logs != "" {
		t.Errorf("without LOCALAPPDATA: logs %q", logs)
	}
	env["NSGO_DATA_DIR"], env["NSGO_CACHE_DIR"] = "/app/files", "/app/cache"
	if data, cache, logs := appDirs("android", "dev.app", get); data != "/app/files" || cache != "/app/cache" || logs != filepath.Join(data, "logs") {
		t.Errorf("Android runtime paths: data %q, cache %q, logs %q", data, cache, logs)
	}
	env["XDG_STATE_HOME"] = "/state"
	for id, want := range map[string]string{"dev.app": "/state/dev.app", "default": "/state/default", "": "/state/default"} {
		if _, _, logs := appDirs("linux", id, get); logs != filepath.FromSlash(want) {
			t.Errorf("XDG_STATE_HOME, %q: logs %q, want %q", id, logs, want)
		}
	}
}

// graphOn returns storage for a graph over store.
func graphOn(store *core.Store) core.Storage {
	return core.NewRoot(core.RootOptions{Post: func(func()) {}, Storage: store}).Storage()
}

func TestFileStorage(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "app")
	store := OpenFileStorage(dir)
	if OpenFileStorage(dir) != store {
		t.Fatal("a second open made another store")
	}
	s := graphOn(store)
	s.SetItem("a", "1")
	s.SetItem("b", "2")
	s.RemoveItem("a")
	SyncStorage()
	data, err := os.ReadFile(filepath.Join(dir, "storage.json"))
	if err != nil || string(data) != `{"b":"2"}` {
		t.Fatalf("storage.json = %s, %v", data, err)
	}

	// A file that does not parse is set aside, not overwritten.
	other := filepath.Join(t.TempDir(), "app")
	os.MkdirAll(other, 0o755)
	os.WriteFile(filepath.Join(other, "storage.json"), []byte("{oops"), 0o644)
	s = graphOn(OpenFileStorage(other))
	if keys := s.Keys(); len(keys) != 0 {
		t.Fatalf("keys = %v", keys)
	}
	s.SetItem("c", "3")
	SyncStorage()
	if data, _ := os.ReadFile(filepath.Join(other, "storage.json.corrupt")); string(data) != "{oops" {
		t.Fatalf("set aside: %s", data)
	}
	if data, _ := os.ReadFile(filepath.Join(other, "storage.json")); string(data) != `{"c":"3"}` {
		t.Fatalf("storage.json = %s", data)
	}
}

func TestFileStorageReadFailureBlocksWrites(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "storage.json")
	if err := os.Mkdir(path, 0o755); err != nil {
		t.Fatal(err)
	}
	s := graphOn(OpenFileStorage(dir))
	readErr := s.Err()
	if readErr == nil {
		t.Fatal("reading a directory as storage succeeded")
	}
	if err := s.SetItem("key", "value"); err != readErr {
		t.Fatalf("SetItem = %v, want %v", err, readErr)
	}
	SyncStorage()
	if stat, err := os.Stat(path); err != nil || !stat.IsDir() {
		t.Fatalf("unreadable storage was overwritten: %v, %v", stat, err)
	}
}

func TestAppGroupStorageHandoff(t *testing.T) {
	container := t.TempDir()
	clip, clipCache, clipLogs := AppGroupDirs("dev.example.cafe.Clip", container)
	app, appCache, appLogs := AppGroupDirs("dev.example.cafe", container)
	if clip != app || clipLogs != appLogs || clipCache == appCache {
		t.Fatalf("app and clip directories: %q, %q; cache %q, %q; logs %q, %q", app, clip, appCache, clipCache, appLogs, clipLogs)
	}
	if want := filepath.Join(container, "Library", "Application Support", "NSGo"); app != want {
		t.Fatalf("shared data = %q, want %q", app, want)
	}
	storage := graphOn(OpenFileStorage(clip))
	if err := storage.SetItem("order", "table 12: two coffees"); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(clip, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(clip, "receipt.txt"), []byte("paid"), 0o600); err != nil {
		t.Fatal(err)
	}
	SyncStorage()
	// A fresh backend loads the on-disk file, bypassing the process's
	// open-store cache, as the full app does after the clip has exited.
	loaded := graphOn(NewStorage(&fileStorage{path: filepath.Join(app, "storage.json")}))
	if got, ok := loaded.GetItem("order"); !ok || got != "table 12: two coffees" {
		t.Fatalf("full app's stored order = %q, %v", got, ok)
	}
	if got, err := os.ReadFile(filepath.Join(app, "receipt.txt")); err != nil || string(got) != "paid" {
		t.Fatalf("full app's receipt = %q, %v", got, err)
	}
}

func TestEngineMakesAppDirs(t *testing.T) {
	root := t.TempDir()
	opts := Options{Size: driver.Size{Width: 100, Height: 100}}
	opts.SetDirs(filepath.Join(root, "data"), filepath.Join(root, "cache"), filepath.Join(root, "logs"))
	var data, logs string
	r := &recorder{mounted: make(chan struct{}, 8)}
	e := Start(r, func(cx *core.Scope) core.Node {
		data = cx.DataDir()
		logs = cx.LogsDir()
		return core.View{}
	}, opts)
	<-r.mounted
	e.Close()
	if data != opts.DataDir {
		t.Fatalf("DataDir = %q", data)
	}
	if logs != opts.LogsDir {
		t.Fatalf("LogsDir = %q", logs)
	}
	for _, d := range []string{opts.DataDir, opts.CacheDir, opts.LogsDir} {
		if fi, err := os.Stat(d); err != nil || !fi.IsDir() {
			t.Fatalf("%s: %v", d, err)
		}
	}
}

// A host's data directory (nsgo.DataDir, an embedding's) moves the logs with the data, so an embedded app writes nothing in the system's directories for its ID.
func TestHostDataDirMovesLogs(t *testing.T) {
	root := t.TempDir()
	opts := Options{Size: driver.Size{Width: 100, Height: 100}}
	opts.SetDirs(filepath.Join(root, "system", "data"), filepath.Join(root, "system", "cache"), filepath.Join(root, "system", "logs"))
	host := filepath.Join(root, "host")
	opts.Host.DataDir = host
	var data, logs string
	r := &recorder{mounted: make(chan struct{}, 8)}
	e := Start(r, func(cx *core.Scope) core.Node {
		data, logs = cx.DataDir(), cx.LogsDir()
		return core.View{}
	}, opts)
	<-r.mounted
	e.Close()
	if want := filepath.Join(host, "logs"); data != host || logs != want {
		t.Fatalf("DataDir, LogsDir = %q, %q; want %q, %q", data, logs, host, want)
	}
	if fi, err := os.Stat(logs); err != nil || !fi.IsDir() {
		t.Fatalf("%s: %v", logs, err)
	}
	for _, d := range []string{"data", "logs"} {
		if _, err := os.Stat(filepath.Join(root, "system", d)); !os.IsNotExist(err) {
			t.Fatalf("the system's %s directory was made: %v", d, err)
		}
	}
}

// platformStorageRecorder implements only the private platform contract.
type platformStorageRecorder struct {
	changes []driver.StorageChange
}

func (*platformStorageRecorder) Load() (map[string]string, error) {
	return map[string]string{"kept": "old"}, nil
}

func (b *platformStorageRecorder) Write(c driver.StorageChange) {
	b.changes = append(b.changes, c)
}

func TestStorageBackendAdaptsHostChanges(t *testing.T) {
	backend := &platformStorageRecorder{}
	s := graphOn(NewStorage(backend))
	if v, ok := s.GetItem("kept"); !ok || v != "old" {
		t.Fatalf("loaded value = %q, %v", v, ok)
	}
	if err := s.SetItem("new", "value"); err != nil {
		t.Fatal(err)
	}
	s.RemoveItem("kept")
	s.Clear()
	want := []driver.StorageChange{
		{Op: driver.StorageSet, Key: "new", Value: "value"},
		{Op: driver.StorageRemove, Key: "kept"},
		{Op: driver.StorageClear},
	}
	if !slices.Equal(backend.changes, want) {
		t.Fatalf("platform changes = %#v, want %#v", backend.changes, want)
	}

	// No adapter is installed for an in-memory store.
	memory := graphOn(NewStorage(nil))
	if err := memory.SetItem("key", "value"); err != nil {
		t.Fatal(err)
	}
	memory.Clear()
	if len(memory.Keys()) != 0 {
		t.Fatal("in-memory storage retained a cleared key")
	}
}

func TestSetDirsPersistsAcrossEngineRestart(t *testing.T) {
	root := t.TempDir()
	dataDir := filepath.Join(root, "data")
	cacheDir := filepath.Join(root, "cache")
	logsDir := filepath.Join(dataDir, "logs")

	firstOpts := Options{Size: driver.Size{Width: 100, Height: 100}}
	firstOpts.SetDirs(dataDir, cacheDir, logsDir)
	if firstOpts.Storage == nil {
		t.Fatal("SetDirs left Storage nil")
	}

	r1 := &recorder{mounted: make(chan struct{}, 8)}
	e1 := Start(r1, func(cx *core.Scope) core.Node {
		store := cx.Storage()
		if err := store.SetItem("theme", "light"); err != nil {
			t.Errorf("SetItem theme: %v", err)
		}
		if err := store.SetItem("draft", "temp"); err != nil {
			t.Errorf("SetItem draft: %v", err)
		}
		return core.View{}
	}, firstOpts)
	<-r1.mounted
	e1.Close()
	SyncStorage()

	// Write a second update through the same store before simulating a cold
	// restart, ensuring an existing storage.json is atomically replaced.
	r1b := &recorder{mounted: make(chan struct{}, 8)}
	e1b := Start(r1b, func(cx *core.Scope) core.Node {
		store := cx.Storage()
		if err := store.SetItem("theme", "dark"); err != nil {
			t.Errorf("overwrite theme: %v", err)
		}
		store.RemoveItem("draft")
		if err := store.SetItem("locale", "zh-Hans"); err != nil {
			t.Errorf("SetItem locale: %v", err)
		}
		return core.View{}
	}, firstOpts)
	<-r1b.mounted
	e1b.Close()
	SyncStorage()

	storagePath := filepath.Join(dataDir, "storage.json")
	if _, err := os.Stat(storagePath + ".tmp"); !os.IsNotExist(err) {
		t.Fatalf("leftover temp file: %v", err)
	}

	// Evict the process's open-store cache so the next engine.Start must reload
	// storage.json from disk, as a restarted process does.
	openMu.Lock()
	delete(open, storagePath)
	openMu.Unlock()

	secondOpts := Options{Size: driver.Size{Width: 100, Height: 100}}
	secondOpts.SetDirs(dataDir, cacheDir, logsDir)
	var gotTheme, gotLocale string
	var hasTheme, hasLocale, hasDraft bool
	r2 := &recorder{mounted: make(chan struct{}, 8)}
	e2 := Start(r2, func(cx *core.Scope) core.Node {
		store := cx.Storage()
		gotTheme, hasTheme = store.GetItem("theme")
		gotLocale, hasLocale = store.GetItem("locale")
		_, hasDraft = store.GetItem("draft")
		return core.View{}
	}, secondOpts)
	<-r2.mounted
	e2.Close()

	if !hasTheme || gotTheme != "dark" {
		t.Fatalf("restarted theme = %q (%v), want dark (true)", gotTheme, hasTheme)
	}
	if !hasLocale || gotLocale != "zh-Hans" {
		t.Fatalf("restarted locale = %q (%v), want zh-Hans (true)", gotLocale, hasLocale)
	}
	if hasDraft {
		t.Fatal("removed key draft reappeared after restart")
	}
}
