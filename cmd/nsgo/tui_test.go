package main

import (
	"context"
	"errors"
	"io"
	"os"
	"os/signal"
	"path/filepath"
	"runtime"
	"slices"
	"syscall"
	"testing"
	"time"
)

func init() {
	if os.Getenv("NSGO_TEST_TUI_HOLD") != "1" {
		return
	}
	sig := make(chan os.Signal, 1)
	signal.Notify(sig, os.Interrupt, syscall.SIGTERM)
	select {
	case <-sig:
	case <-time.After(30 * time.Second):
	}
	os.Exit(0)
}

func TestTerminalTargetsAndHostSelection(t *testing.T) {
	names, err := expandTargets([]string{"tui", "tui_windows_x64"})
	if err != nil {
		t.Fatal(err)
	}
	if len(names) != 6 {
		t.Fatalf("terminal packages: %v", names)
	}
	for _, target := range names {
		env, err := vetEnv(t.Context(), target)
		if err != nil {
			t.Fatal(err)
		}
		if !slices.Contains(env, "CGO_ENABLED=0") || !slices.Equal(targetTags(target), []string{"nsgotui"}) {
			t.Fatalf("%s: %v %v", target, env, targetTags(target))
		}
		if runnable(target) != (target == tuiTarget(runtime.GOOS, runtime.GOARCH)) {
			t.Errorf("wrong host selection for %s", target)
		}
	}
	if got, err := checkTestTarget(tuiTarget(runtime.GOOS, runtime.GOARCH), false); err != nil || got != "tui" {
		t.Fatalf("host terminal tests: %q %v", got, err)
	}
	for _, bad := range []string{"tui_plan9_x64", "tui_windows_riscv64", "tui_linux"} {
		if _, err := tuiEnv(bad); err == nil {
			t.Errorf("accepted %q", bad)
		}
	}
	linux := &machine{goos: "linux", goarch: "amd64", linuxLibs: []string{"GTK missing"}}
	if v := linux.run("tui_linux_x64"); !v.ok {
		t.Fatalf("terminal must not require GTK: %+v", v)
	}
}

func copyTestExecutable(t *testing.T, dst string) {
	t.Helper()
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	if os.Link(exe, dst) == nil {
		return
	}
	in, err := os.Open(exe)
	if err != nil {
		t.Fatal(err)
	}
	defer in.Close()
	out, err := os.OpenFile(dst, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o755)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := io.Copy(out, in); err != nil {
		out.Close()
		t.Fatal(err)
	}
	if err := out.Close(); err != nil {
		t.Fatal(err)
	}
}

func TestTUISessionStagesRebuildsAndCleansUp(t *testing.T) {
	p := &project{Dir: t.TempDir(), Name: "demo"}
	var builtDirs []string
	var call int
	builder := func(_ context.Context, proj *project, dir, target string) error {
		call++
		builtDirs = append(builtDirs, dir)
		if call == 2 {
			// Write partial artifacts before failing to ensure failed staging dirs are cleaned up.
			_ = os.WriteFile(filepath.Join(dir, "partial.tmp"), []byte("broken"), 0o600)
			return errors.New("compile error")
		}
		copyTestExecutable(t, tuiBinary(proj, dir, target))
		if err := os.MkdirAll(filepath.Join(dir, "resources"), 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(filepath.Join(dir, "resources", "data.txt"), []byte("v"+string(rune('0'+call))), 0o600); err != nil {
			return err
		}
		return os.WriteFile(filepath.Join(dir, "libnative.so"), []byte("lib"), 0o600)
	}

	srv, err := startDevServer("127.0.0.1", 0)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(srv.close)

	s := tuiSessionWithBuilder(devOptions{server: srv}, builder)
	t.Cleanup(s.close)
	t.Setenv("NSGO_TEST_TUI_HOLD", "1")

	// Build 1 succeeds and starts from its own staged directory.
	if err := s.build(t.Context(), p); err != nil {
		t.Fatalf("first build: %v", err)
	}
	dir1 := builtDirs[0]
	app1, err := s.start(t.Context(), p)
	if err != nil {
		t.Fatalf("first start: %v", err)
	}

	// Build 2 fails: Build 1's binary, resources and libraries must remain intact and no failed staging dir may linger.
	if err := s.build(t.Context(), p); err == nil {
		t.Fatal("second build unexpectedly succeeded")
	}
	dir2 := builtDirs[1]
	if _, err := os.Stat(dir2); !os.IsNotExist(err) {
		t.Fatalf("failed staging dir %s still exists: %v", dir2, err)
	}
	target := tuiTarget(runtime.GOOS, runtime.GOARCH)
	for _, keep := range []string{
		tuiBinary(p, dir1, target),
		filepath.Join(dir1, "resources", "data.txt"),
		filepath.Join(dir1, "libnative.so"),
	} {
		if _, err := os.Stat(keep); err != nil {
			t.Fatalf("failed rebuild disturbed running app file %s: %v", keep, err)
		}
	}
	entries, err := os.ReadDir(p.cache("dev", "tui"))
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 1 || entries[0].Name() != filepath.Base(dir1) {
		t.Fatalf("unexpected staging entries after failed build: %v", entries)
	}

	// Build 3 succeeds in a fresh directory; stopping app1 removes dir1 and start runs from dir3.
	if err := s.build(t.Context(), p); err != nil {
		t.Fatalf("third build: %v", err)
	}
	dir3 := builtDirs[2]
	if dir3 == dir1 {
		t.Fatalf("third build reused running directory %s", dir1)
	}
	app1.stop()
	if _, err := os.Stat(dir1); !os.IsNotExist(err) {
		t.Fatalf("previous build directory %s remained after stop: %v", dir1, err)
	}
	app2, err := s.start(t.Context(), p)
	if err != nil {
		t.Fatalf("second start: %v", err)
	}
	if _, err := os.Stat(filepath.Join(dir3, "resources", "data.txt")); err != nil {
		t.Fatalf("new build resource missing: %v", err)
	}
	app2.stop()
	s.close()
	if _, err := os.Stat(dir3); !os.IsNotExist(err) {
		t.Fatalf("latest build directory %s remained after stop: %v", dir3, err)
	}
}
