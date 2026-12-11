package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func TestDevReloadMetricsAndEndpoint(t *testing.T) {
	srv, err := startDevServer("127.0.0.1", 0)
	if err != nil {
		t.Fatal(err)
	}
	defer srv.close()
	srv.setTarget("native")

	// Unauthenticated GET /_nsgo/metrics must be rejected.
	resp, err := http.Get(srv.url() + "/_nsgo/metrics")
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("unauthenticated GET /_nsgo/metrics = %d, want 401", resp.StatusCode)
	}

	// Populate state across all three categories: window, nav, and DevKeep.
	postState := func(body string) {
		t.Helper()
		req, _ := http.NewRequest(http.MethodPost, srv.url()+"/_nsgo/state", strings.NewReader(body))
		req.Header.Set(tokenHeader, srv.token)
		req.Header.Set("Content-Type", "application/json")
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		resp.Body.Close()
		if resp.StatusCode != http.StatusNoContent {
			t.Fatalf("POST /_nsgo/state = %d, want 204", resp.StatusCode)
		}
	}
	postState(`{"nsgo:win:main":{"frame":{"Width":900,"Height":700}},"nsgo:win:key:inspector":{"frame":{"Width":320,"Height":480}},"nsgo:nav:string#0":["home","settings"],"tab":"billing"}`)

	readsBefore := srv.stateReadCount()
	req, _ := http.NewRequest(http.MethodGet, srv.url()+"/_nsgo/state", nil)
	req.Header.Set(tokenHeader, srv.token)
	resp, err = http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if got := srv.lastRestoredStateCount(readsBefore); got != 4 {
		t.Fatalf("lastRestoredStateCount = %d, want 4", got)
	}

	counts := srv.stateCounts()
	if counts != (devStateCounts{Total: 4, Window: 2, Nav: 1, Kept: 1}) {
		t.Fatalf("stateCounts = %+v, want {Total:4 Window:2 Nav:1 Kept:1}", counts)
	}

	m := devReloadMetrics{
		Cycle:           1,
		Trigger:         "file",
		Target:          "native",
		BuildMode:       "go-inplace",
		GraphReused:     true,
		Overlap:         true,
		Outcome:         "ready",
		DetectMs:        25,
		BuildMs:         210,
		HandoffMs:       8,
		StartMs:         12,
		ReadyMs:         65,
		TotalMs:         320,
		StateKeys:       counts.Total,
		WindowStateKeys: counts.Window,
		NavStateKeys:    counts.Nav,
		KeptStateKeys:   counts.Kept,
		StateRestored:   4,
	}
	srv.recordReload(m)

	mReq, _ := http.NewRequest(http.MethodGet, srv.url()+"/_nsgo/metrics", nil)
	mReq.Header.Set(tokenHeader, srv.token)
	mResp, err := http.DefaultClient.Do(mReq)
	if err != nil {
		t.Fatal(err)
	}
	var snap devMetricsSnapshot
	if err := json.NewDecoder(mResp.Body).Decode(&snap); err != nil {
		mResp.Body.Close()
		t.Fatal(err)
	}
	mResp.Body.Close()

	if snap.Target != "native" || snap.StateKeys != 4 || snap.WindowStateKeys != 2 || snap.NavStateKeys != 1 || snap.KeptStateKeys != 1 {
		t.Fatalf("metrics snapshot counts = %+v", snap)
	}
	if snap.StateReads != 1 || snap.StateWrites != 1 {
		t.Fatalf("metrics reads/writes = %d/%d, want 1/1", snap.StateReads, snap.StateWrites)
	}
	if snap.LastReload == nil || snap.LastReload.TotalMs != 320 || snap.LastReload.BuildMode != "go-inplace" || snap.LastReload.StateRestored != 4 {
		t.Fatalf("metrics lastReload = %+v", snap.LastReload)
	}

	summary := formatReloadSummary(m)
	for _, want := range []string{"reload #1:", "320ms edit-to-visible", "detect 25ms", "build 210ms [go-inplace]", "handoff 8ms", "start 12ms", "ready 65ms", "state: 4 keys (2 window, 1 nav, 1 kept), restored 4"} {
		if !strings.Contains(summary, want) {
			t.Errorf("summary %q missing %q", summary, want)
		}
	}

	rollbackSummary := formatReloadSummary(devReloadMetrics{Cycle: 2, Outcome: "rollback", TotalMs: 140, BuildMs: 100, BuildMode: "go-staged"})
	if !strings.Contains(rollbackSummary, "rolled back") || !strings.Contains(rollbackSummary, "kept previous run") {
		t.Errorf("unexpected rollback summary: %q", rollbackSummary)
	}

	// DELETE /_nsgo/state drops freed keys from the server store.
	delReq, _ := http.NewRequest(http.MethodDelete, srv.url()+"/_nsgo/state", strings.NewReader(`["nsgo:nav:string#0"]`))
	delReq.Header.Set(tokenHeader, srv.token)
	delReq.Header.Set("Content-Type", "application/json")
	delResp, err := http.DefaultClient.Do(delReq)
	if err != nil {
		t.Fatal(err)
	}
	delResp.Body.Close()
	if delResp.StatusCode != http.StatusNoContent {
		t.Fatalf("DELETE /_nsgo/state = %d, want 204", delResp.StatusCode)
	}
	if afterDel := srv.stateCounts(); afterDel != (devStateCounts{Total: 3, Window: 2, Nav: 0, Kept: 1}) {
		t.Fatalf("stateCounts after DELETE = %+v, want {Total:3 Window:2 Nav:0 Kept:1}", afterDel)
	}
}

func TestHandoffDevProcessStateMachine(t *testing.T) {
	t.Run("overlap_ready_retires_old_after_ready", func(t *testing.T) {
		var oldStopped, newStopped atomic.Bool
		oldProc := devRunningProcess{stop: func() { oldStopped.Store(true) }, exited: make(chan error, 1)}
		readyCh := make(chan struct{})
		ended := false
		beginReady := func() (string, <-chan struct{}, func()) {
			return "r1", readyCh, func() { ended = true }
		}
		ho := handoffDevProcess(t.Context(), oldProc, true, 2*time.Second, beginReady, func(context.Context) (app, error) {
			if oldStopped.Load() {
				t.Error("old process stopped before new process started")
			}
			go func() {
				time.Sleep(15 * time.Millisecond)
				if oldStopped.Load() {
					t.Error("old process stopped before ready signal")
				}
				close(readyCh)
			}()
			return app{
				stop: func() { newStopped.Store(true) },
				wait: func(ctx context.Context) error { <-ctx.Done(); return nil },
			}, nil
		})
		if ho.outcome != "ready" || ho.err != nil || ho.rolledBack || !ho.started {
			t.Fatalf("handoff outcome = %+v, want ready without error", ho)
		}
		if !oldStopped.Load() {
			t.Fatal("old process was not stopped after ready")
		}
		if newStopped.Load() || !ended {
			t.Fatalf("newStopped=%t ended=%t, want false/true", newStopped.Load(), ended)
		}
	})

	t.Run("overlap_timeout_retires_old_and_keeps_new", func(t *testing.T) {
		var oldStopped, newStopped atomic.Bool
		oldProc := devRunningProcess{stop: func() { oldStopped.Store(true) }, exited: make(chan error, 1)}
		readyCh := make(chan struct{})
		beginReady := func() (string, <-chan struct{}, func()) {
			return "r2", readyCh, func() {}
		}
		ho := handoffDevProcess(t.Context(), oldProc, true, 30*time.Millisecond, beginReady, func(context.Context) (app, error) {
			return app{
				stop: func() { newStopped.Store(true) },
				wait: func(ctx context.Context) error { <-ctx.Done(); return nil },
			}, nil
		})
		if ho.outcome != "timeout" || ho.err != nil || ho.rolledBack || !ho.started {
			t.Fatalf("handoff outcome = %+v, want timeout", ho)
		}
		if !oldStopped.Load() || newStopped.Load() {
			t.Fatalf("oldStopped=%t newStopped=%t, want true/false", oldStopped.Load(), newStopped.Load())
		}
	})

	t.Run("overlap_start_failure_keeps_old_running", func(t *testing.T) {
		var oldStopped atomic.Bool
		oldExited := make(chan error, 1)
		oldProc := devRunningProcess{stop: func() { oldStopped.Store(true) }, exited: oldExited}
		wantErr := errors.New("exec failed")
		beginReady := func() (string, <-chan struct{}, func()) {
			return "r3", make(chan struct{}), func() {}
		}
		ho := handoffDevProcess(t.Context(), oldProc, true, time.Second, beginReady, func(context.Context) (app, error) {
			return app{}, wantErr
		})
		if ho.outcome != "start-error" || !ho.rolledBack || !errors.Is(ho.err, wantErr) || !ho.started {
			t.Fatalf("handoff outcome = %+v, want start-error rollback", ho)
		}
		if oldStopped.Load() {
			t.Fatal("old process was stopped despite start failure rollback")
		}
		if ho.proc.exited != oldExited {
			t.Fatal("rollback did not preserve previous process exit channel")
		}
	})

	t.Run("overlap_crash_before_ready_rolls_back_to_old", func(t *testing.T) {
		var oldStopped, newStopped atomic.Bool
		oldExited := make(chan error, 1)
		oldProc := devRunningProcess{stop: func() { oldStopped.Store(true) }, exited: oldExited}
		wantErr := errors.New("panic: init failed")
		beginReady := func() (string, <-chan struct{}, func()) {
			return "r4", make(chan struct{}), func() {}
		}
		ho := handoffDevProcess(t.Context(), oldProc, true, time.Second, beginReady, func(context.Context) (app, error) {
			return app{
				stop: func() { newStopped.Store(true) },
				wait: func(context.Context) error { return wantErr },
			}, nil
		})
		if ho.outcome != "rollback" || !ho.rolledBack || !errors.Is(ho.err, wantErr) || !ho.started {
			t.Fatalf("handoff outcome = %+v, want rollback", ho)
		}
		if oldStopped.Load() {
			t.Fatal("old process was stopped when new process crashed before ready")
		}
		if !newStopped.Load() {
			t.Fatal("failed new process stop/cleanup hook was not called on rollback")
		}
		if ho.proc.exited != oldExited {
			t.Fatal("rollback did not keep previous process exit channel")
		}
	})

	t.Run("non_overlap_stops_old_before_starting_new", func(t *testing.T) {
		var oldStopped atomic.Bool
		oldProc := devRunningProcess{stop: func() { oldStopped.Store(true) }}
		ho := handoffDevProcess(t.Context(), oldProc, false, time.Second, nil, func(context.Context) (app, error) {
			if !oldStopped.Load() {
				t.Error("non-overlap started new process before stopping old")
			}
			return app{stop: func() {}}, nil
		})
		if ho.outcome != "started" || ho.err != nil || !ho.started {
			t.Fatalf("handoff outcome = %+v, want started", ho)
		}
	})
}

func TestDesktopSessionOverlapPolicy(t *testing.T) {
	normal := devOptions{nativeDir: t.TempDir()}
	for _, tc := range []struct {
		name string
		s    session
	}{
		{"macos", macSession(normal)},
		{"windows", windowsSession(normal)},
		{"linux", linuxSession(normal)},
	} {
		if !tc.s.overlap {
			t.Errorf("%s normal dev session has overlap = false, want true", tc.name)
		}
		if tc.s.watch == nil {
			t.Errorf("%s normal dev session has watch = nil", tc.name)
		}
	}

	for _, tc := range []struct {
		name string
		opts devOptions
	}{
		{"release", devOptions{release: true, nativeDir: t.TempDir()}},
		{"debug", devOptions{debug: true, debugger: &devDebugger{}, nativeDir: t.TempDir()}},
		{"automation", devOptions{automation: true, nativeDir: t.TempDir()}},
	} {
		if macSession(tc.opts).overlap || windowsSession(tc.opts).overlap || linuxSession(tc.opts).overlap {
			t.Errorf("overlap enabled for %s mode; want false", tc.name)
		}
	}
}

func TestLinuxDevStageAtomicSwapAssetFastPathAndRollback(t *testing.T) {
	dir := t.TempDir()
	writeFiles(t, dir, map[string]string{
		"go.mod":             "module linuxdevprobe\n\ngo 1.26\n",
		"nsgo.yaml":          "name: Probe\nid: dev.nsgo.linuxdevprobe\nversion: 1.0.0\n",
		"main.go":            "package main\nfunc main() {}\n",
		"resources/note.txt": "r1",
		"resources/drop.txt": "bye",
	})
	p, err := load(dir)
	if err != nil {
		t.Fatal(err)
	}
	p.prepareDev(devOptions{})
	p.devGoFingerprint = "go-v1"
	outDir := filepath.Join(t.TempDir(), "linux")
	bin := filepath.Join(outDir, p.Name)
	notePath := filepath.Join(outDir, "note.txt")
	dropPath := filepath.Join(outDir, "drop.txt")

	var stage linuxDevStage
	defer stage.cleanupRetired()

	// 1. Initial full build.
	mode, err := stage.build(t.Context(), p, outDir, "amd64")
	if err != nil {
		t.Fatal(err)
	}
	if mode != "full" || p.devBuildMode != "full" {
		t.Fatalf("initial build mode = %q/%q, want full", mode, p.devBuildMode)
	}
	binBefore, err := os.Stat(bin)
	if err != nil {
		t.Fatal(err)
	}

	// 2. Asset-only change (unchanged devGoFingerprint): sync resources without recompiling Go.
	writeFiles(t, dir, map[string]string{"resources/note.txt": "r2-assets-only"})
	if err := os.Remove(filepath.Join(dir, "resources", "drop.txt")); err != nil {
		t.Fatal(err)
	}
	mode, err = stage.build(t.Context(), p, outDir, "amd64")
	if err != nil {
		t.Fatal(err)
	}
	if mode != "assets-only" || p.devBuildMode != "assets-only" {
		t.Fatalf("asset-only build mode = %q/%q, want assets-only", mode, p.devBuildMode)
	}
	binAfterAsset, err := os.Stat(bin)
	if err != nil {
		t.Fatal(err)
	}
	if !os.SameFile(binBefore, binAfterAsset) {
		t.Fatal("asset-only edit rewrote the binary instead of reusing it")
	}
	gotNote, err := os.ReadFile(notePath)
	if err != nil || string(gotNote) != "r2-assets-only" {
		t.Fatalf("synced resource = %q, err = %v; want r2-assets-only", gotNote, err)
	}
	if _, err := os.Stat(dropPath); !os.IsNotExist(err) {
		t.Fatalf("deleted resource drop.txt still exists: %v", err)
	}

	// 3. Go-only edit: atomic sibling rename gives binary a new inode while keeping resources untouched.
	writeFiles(t, dir, map[string]string{"main.go": "package main\nfunc main() { _ = 1 }\n"})
	p.devGoFingerprint = "go-v2"
	noteBeforeGo, err := os.Stat(notePath)
	if err != nil {
		t.Fatal(err)
	}
	mode, err = stage.build(t.Context(), p, outDir, "amd64")
	if err != nil {
		t.Fatal(err)
	}
	if mode != "go-inplace" || p.devBuildMode != "go-inplace" {
		t.Fatalf("go-only build mode = %q/%q, want go-inplace", mode, p.devBuildMode)
	}
	binAfterGo, err := os.Stat(bin)
	if err != nil {
		t.Fatal(err)
	}
	if os.SameFile(binAfterAsset, binAfterGo) {
		t.Fatal("go-only edit overwrote running binary inode instead of atomic rename")
	}
	noteAfterGo, err := os.Stat(notePath)
	if err != nil {
		t.Fatal(err)
	}
	if !os.SameFile(noteBeforeGo, noteAfterGo) {
		t.Fatal("go-only edit rewrote unchanged resource file")
	}

	// 4. Failed Go build must keep the previous working binary intact.
	writeFiles(t, dir, map[string]string{"main.go": "package main\nfunc main() { invalid }\n"})
	p.devGoFingerprint = "go-v3-bad"
	if _, err := stage.build(t.Context(), p, outDir, "amd64"); err == nil {
		t.Fatal("invalid Go code unexpectedly built")
	}
	binAfterFail, err := os.Stat(bin)
	if err != nil || !os.SameFile(binAfterGo, binAfterFail) {
		t.Fatalf("failed build altered previous binary: err=%v", err)
	}

	// 5. Config change triggers full build via sibling stage and retires previous dir cleanly.
	writeFiles(t, dir, map[string]string{
		"main.go":   "package main\nfunc main() { _ = 2 }\n",
		"nsgo.yaml": "name: Probe\nid: dev.nsgo.linuxdevprobe\nversion: 1.0.1\n",
	})
	p, err = load(dir)
	if err != nil {
		t.Fatal(err)
	}
	p.prepareDev(devOptions{})
	p.devGoFingerprint = "go-v4"
	mode, err = stage.build(t.Context(), p, outDir, "amd64")
	if err != nil {
		t.Fatal(err)
	}
	if mode != "full" {
		t.Fatalf("nsgo.yaml edit mode = %q, want full", mode)
	}
	stage.cleanupRetired()
	entries, err := os.ReadDir(filepath.Dir(outDir))
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		if strings.Contains(e.Name(), ".retired-") || strings.Contains(e.Name(), ".nsgo-linux-stage-") {
			t.Errorf("leftover staging/retired directory: %s", e.Name())
		}
	}
}

func TestWindowsDevStageAssetAndGoFastPaths(t *testing.T) {
	dir := t.TempDir()
	writeFiles(t, dir, map[string]string{
		"go.mod":             "module windevprobe\n\ngo 1.26\n",
		"nsgo.yaml":          "name: WinProbe\nid: dev.nsgo.windevprobe\nversion: 1.0.0\n",
		"main.go":            "package main\nfunc main() {}\n",
		"resources/note.txt": "r1",
	})
	p, err := load(dir)
	if err != nil {
		t.Fatal(err)
	}
	opts := devOptions{nativeDir: t.TempDir()}
	p.prepareDev(opts)
	p.devGoFingerprint = "win-go-v1"

	var stage windowsDevStage
	defer stage.close()

	// 1. Initial full build.
	dir1, mode, err := stage.build(t.Context(), p, opts, "amd64")
	if err != nil {
		t.Fatal(err)
	}
	if mode != "full" {
		t.Fatalf("build 1 mode = %q, want full", mode)
	}
	exe1Bytes, err := os.ReadFile(filepath.Join(dir1, p.Name+".exe"))
	if err != nil {
		t.Fatal(err)
	}

	// 2. Asset-only change (same devGoFingerprint): fresh versioned app-* dir reusing .exe without recompiling Go.
	writeFiles(t, dir, map[string]string{"resources/note.txt": "r2-win-asset"})
	dir2, mode, err := stage.build(t.Context(), p, opts, "amd64")
	if err != nil {
		t.Fatal(err)
	}
	if mode != "assets-only" {
		t.Fatalf("build 2 mode = %q, want assets-only", mode)
	}
	if dir2 == dir1 {
		t.Fatal("Windows asset-only build reused locked directory instead of staging fresh app-* dir")
	}
	exe2Bytes, err := os.ReadFile(filepath.Join(dir2, p.Name+".exe"))
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(exe1Bytes, exe2Bytes) {
		t.Fatal("asset-only build did not reuse previous .exe bytes")
	}
	gotNote, err := os.ReadFile(filepath.Join(dir2, "note.txt"))
	if err != nil || string(gotNote) != "r2-win-asset" {
		t.Fatalf("build 2 resource = %q, err = %v; want r2-win-asset", gotNote, err)
	}

	// 3. Go-only edit: fresh app-* dir using go-staged fast path.
	writeFiles(t, dir, map[string]string{"main.go": "package main\nfunc main() { _ = 42 }\n"})
	p.devGoFingerprint = "win-go-v2"
	dir3, mode, err := stage.build(t.Context(), p, opts, "amd64")
	if err != nil {
		t.Fatal(err)
	}
	if mode != "go-staged" {
		t.Fatalf("build 3 mode = %q, want go-staged", mode)
	}
	if gotNote, err := os.ReadFile(filepath.Join(dir3, "note.txt")); err != nil || string(gotNote) != "r2-win-asset" {
		t.Fatalf("build 3 resource = %q, err = %v; want r2-win-asset", gotNote, err)
	}

	// Retiring older staged dirs cleans them up cleanly.
	stage.retireDir(dir1)
	stage.retireDir(dir2)
	stage.claimDir(dir3)
	stage.retireDir(dir3)
	entries, err := os.ReadDir(opts.nativeDir)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 0 {
		t.Fatalf("leftover staged dirs after retire: %v", entries)
	}
}

func TestMacDevAssetOnlyFastPath(t *testing.T) {
	if runtime.GOOS != "darwin" {
		t.Skip("macOS .app bundle build needs darwin codesign")
	}
	dir := t.TempDir()
	writeFiles(t, dir, map[string]string{
		"go.mod":             "module macassetprobe\n\ngo 1.26\n",
		"nsgo.yaml":          "name: AssetProbe\nid: dev.nsgo.macassetprobe\nversion: 1.0.0\n",
		"main.go":            "package main\nimport \"fmt\"\nfunc main() { fmt.Println(\"v1\") }\n",
		"resources/note.txt": "v1",
		"resources/old.txt":  "remove-me",
	})
	p, err := load(dir)
	if err != nil {
		t.Fatal(err)
	}
	p.prepareDev(devOptions{})
	p.devGoFingerprint = "mac-go-v1"
	outDir := filepath.Join(t.TempDir(), "macos")
	var bundle macDevBundle
	defer bundle.close()
	inPlace, err := bundle.build(t.Context(), p, outDir, runtime.GOARCH)
	if err != nil {
		t.Fatal(err)
	}
	if inPlace || p.devBuildMode != "full" {
		t.Fatalf("first build: inPlace=%t mode=%q, want false/full", inPlace, p.devBuildMode)
	}
	app := filepath.Join(bundle.currentDir(), p.Name+".app")
	bin := filepath.Join(app, "Contents", "MacOS", p.Name)
	plist := filepath.Join(app, "Contents", "Info.plist")
	resNote := filepath.Join(app, "Contents", "Resources", "note.txt")
	resOld := filepath.Join(app, "Contents", "Resources", "old.txt")
	plistBefore, err := os.Stat(plist)
	if err != nil {
		t.Fatal(err)
	}

	// Edit resources while keeping devGoFingerprint unchanged. Also change main.go
	// without bumping devGoFingerprint to prove go build is not invoked on the
	// asset-only fast path (codesign re-seals the Mach-O binary in place).
	writeFiles(t, dir, map[string]string{
		"main.go":            "package main\nimport \"fmt\"\nfunc main() { fmt.Println(\"should-not-compile\") }\n",
		"resources/note.txt": "v2-fast",
	})
	if err := os.Remove(filepath.Join(dir, "resources", "old.txt")); err != nil {
		t.Fatal(err)
	}
	inPlace, err = bundle.build(t.Context(), p, outDir, runtime.GOARCH)
	if err != nil {
		t.Fatal(err)
	}
	if !inPlace || p.devBuildMode != "assets-only" {
		t.Fatalf("asset-only build: inPlace=%t mode=%q, want true/assets-only", inPlace, p.devBuildMode)
	}
	plistAfter, err := os.Stat(plist)
	if err != nil {
		t.Fatal(err)
	}
	if !os.SameFile(plistBefore, plistAfter) {
		t.Fatal("asset-only macOS reload rewrote Info.plist instead of updating resources in place")
	}
	out, err := exec.Command(bin).Output()
	if err != nil || strings.TrimSpace(string(out)) != "v1" {
		t.Fatalf("asset-only macOS reload binary output = %q (err=%v), want v1 (no Go recompile)", out, err)
	}
	if got, err := os.ReadFile(resNote); err != nil || string(got) != "v2-fast" {
		t.Fatalf("synced resource = %q, err = %v; want v2-fast", got, err)
	}
	if _, err := os.Stat(resOld); !os.IsNotExist(err) {
		t.Fatalf("deleted resource old.txt still present: %v", err)
	}
	if err := run(t.Context(), "codesign", "--verify", "--strict", app); err != nil {
		t.Fatalf("asset-only build signature invalid: %v", err)
	}
}

func TestWebDevAssetOnlyFastPath(t *testing.T) {
	dir := t.TempDir()
	writeFiles(t, dir, map[string]string{
		"go.mod":              "module webassetprobe\n\ngo 1.26\n",
		"nsgo.yaml":           "name: WebAssetProbe\nid: dev.nsgo.webassetprobe\nversion: 1.0.0\n",
		"main.go":             "package main\nfunc main() {}\n",
		"public/hello.txt":    "pub-v1",
		"resources/asset.txt": "res-v1",
	})
	p, err := load(dir)
	if err != nil {
		t.Fatal(err)
	}
	srv, err := startDevServer("127.0.0.1", 0)
	if err != nil {
		t.Fatal(err)
	}
	defer srv.close()
	opts := devOptions{server: srv}
	p.prepareDev(opts)
	p.devGoFingerprint = "web-go-v1"

	s := webDevBuildSession(opts)
	defer s.close()

	if err := s.build(t.Context(), p); err != nil {
		t.Fatal(err)
	}
	if p.devBuildMode != "full" {
		t.Fatalf("first web build mode = %q, want full", p.devBuildMode)
	}
	srv.mu.Lock()
	dir1 := srv.files
	srv.mu.Unlock()
	wasm1, err := os.ReadFile(filepath.Join(dir1, "app.wasm"))
	if err != nil {
		t.Fatal(err)
	}

	// Edit only public and resource files with identical devGoFingerprint: must reuse app.wasm.
	writeFiles(t, dir, map[string]string{
		"public/hello.txt":    "pub-v2",
		"resources/asset.txt": "res-v2",
	})
	if err := s.build(t.Context(), p); err != nil {
		t.Fatal(err)
	}
	if p.devBuildMode != "assets-only" {
		t.Fatalf("second web build mode = %q, want assets-only", p.devBuildMode)
	}
	srv.mu.Lock()
	dir2 := srv.files
	srv.mu.Unlock()
	wasm2, err := os.ReadFile(filepath.Join(dir2, "app.wasm"))
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(wasm1, wasm2) {
		t.Fatal("web asset-only reload did not reuse compiled app.wasm")
	}
	if got, err := os.ReadFile(filepath.Join(dir2, "hello.txt")); err != nil || string(got) != "pub-v2" {
		t.Fatalf("updated public file = %q, err = %v; want pub-v2", got, err)
	}
	if got, err := os.ReadFile(filepath.Join(dir2, "asset.txt")); err != nil || string(got) != "res-v2" {
		t.Fatalf("updated resource file = %q, err = %v; want res-v2", got, err)
	}
}

func TestDevStateRefusesAnOversizedBodyWith413(t *testing.T) {
	srv, err := startDevServer("127.0.0.1", 0)
	if err != nil {
		t.Fatal(err)
	}
	defer srv.close()
	post := func(body string) int {
		t.Helper()
		req, _ := http.NewRequest(http.MethodPost, srv.url()+"/_nsgo/state", strings.NewReader(body))
		req.Header.Set(tokenHeader, srv.token)
		req.Header.Set("Content-Type", "application/json")
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		resp.Body.Close()
		return resp.StatusCode
	}
	if code := post(`{"doc":"` + strings.Repeat("x", devStateLimit) + `"}`); code != http.StatusRequestEntityTooLarge {
		t.Fatalf("POST of an oversized body = %d, want 413", code)
	}
	if code := post(`{"doc":`); code != http.StatusBadRequest {
		t.Fatalf("POST of invalid JSON = %d, want 400", code)
	}
	if code := post(`{"doc":"` + strings.Repeat("x", devStateLimit-16) + `"}`); code != http.StatusNoContent {
		t.Fatalf("POST of a body at the limit = %d, want 204", code)
	}
}
