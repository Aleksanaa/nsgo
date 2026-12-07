package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/nsgo-dev/nsgo/nativeext"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

func TestMain(m *testing.M) { nsgotest.Main(m) }

func compileWordCountExample(t *testing.T) string {
	t.Helper()
	target, format, ok := nativeext.CurrentTarget()
	if !ok {
		t.Skip("desktop target required")
	}
	dir := t.TempDir()
	libRel := filepath.Join("lib", "libwordcount."+string(format))
	libAbs := filepath.Join(dir, libRel)
	if err := os.MkdirAll(filepath.Dir(libAbs), 0o755); err != nil {
		t.Fatal(err)
	}
	src, err := filepath.Abs(filepath.Join("plugin", "wordcount.c"))
	if err != nil {
		t.Fatal(err)
	}
	inc, err := filepath.Abs(filepath.Join("..", "..", "nativeext", "include"))
	if err != nil {
		t.Fatal(err)
	}

	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "darwin", "linux":
		cc := findCC(t, "cc", "clang", "gcc")
		cmd = exec.Command(cc, "-shared", "-fPIC", "-Wall", "-Wextra", "-Werror", "-I"+inc, "-o", libAbs, src)
	case "windows":
		if cc, err := lookAny("clang", "gcc", "cc"); err == nil {
			cmd = exec.Command(cc, "-shared", "-I"+inc, "-o", libAbs, src)
		} else if cl, err := exec.LookPath("cl"); err == nil {
			cmd = exec.Command(cl, "/nologo", "/LD", "/I"+inc, "/Fe:"+libAbs, src)
			cmd.Dir = dir
		} else {
			t.Skip("no C compiler found on PATH")
		}
	default:
		t.Skip("unsupported OS")
	}
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("compile wordcount extension: %v\n%s", err, out)
	}
	sha, err := nativeext.FileSHA256(libAbs)
	if err != nil {
		t.Fatal(err)
	}
	manifest := fmt.Sprintf(`schema_version: 1
id: com.nsgo.example.wordcount
name: Word Count
version: 0.1.0
abi:
  major: 1
  minor: 0
unload_policy: resident
capabilities:
  required:
    - host_service
  optional:
    - log
targets:
  %s:
    path: %s
    format: %s
    sha256: %q
`, target, filepath.ToSlash(libRel), format, sha)
	manifestPath := filepath.Join(dir, "nsgo-extension.yaml")
	if err := os.WriteFile(manifestPath, []byte(manifest), 0o600); err != nil {
		t.Fatal(err)
	}
	return manifestPath
}

func lookAny(names ...string) (string, error) {
	for _, n := range names {
		if p, err := exec.LookPath(n); err == nil {
			return p, nil
		}
	}
	return "", fmt.Errorf("no compiler found")
}

func findCC(t *testing.T, names ...string) string {
	t.Helper()
	p, err := lookAny(names...)
	if err != nil {
		t.Skip("no C compiler found on PATH")
	}
	return p
}

func TestCommandAndUIContributionLifecycle(t *testing.T) {
	if !nativeext.Supported {
		t.Skip("desktop target required")
	}
	manifestPath := compileWordCountExample(t)

	var (
		host *nativeext.Host
		ext  *nativeext.Extension
	)
	app := nsgotest.Start(t, AppRoot(manifestPath, func(h *nativeext.Host, e *nativeext.Extension) {
		host, ext = h, e
	}), nsgotest.Size(720, 480))

	if ext == nil || host == nil {
		t.Fatalf("extension failed to load: status=%q", app.Find("id:status").Text)
	}
	if got := app.Find("id:panel-title-wordcount.panel").Text; got != "Word Count" {
		t.Fatalf("panel title = %q, want Word Count", got)
	}

	// Host-rendered button invokes extension command callback and updates host UI.
	app.Press("id:panel-action-wordcount.panel")
	if got := app.Find("id:result").Text; got != "5 words, 37 bytes" {
		t.Fatalf("command result = %q, want 5 words, 37 bytes", got)
	}

	// Deactivating removes the extension's declarative UI panel and command handle.
	app.Press("id:toggle-ext")
	if app.Exists("id:panel-wordcount.panel") {
		t.Error("UI contribution panel remained visible after deactivation")
	}
	if !strings.Contains(app.Find("id:status").Text, "deactivated") {
		t.Errorf("status = %q, want deactivated", app.Find("id:status").Text)
	}

	// Reactivating re-registers the UI panel and command cleanly.
	app.Press("id:toggle-ext")
	if !app.Exists("id:panel-wordcount.panel") {
		t.Error("UI contribution panel did not reappear after reactivation")
	}
	app.Press("id:panel-action-wordcount.panel")
	if got := app.Find("id:result").Text; got != "5 words, 37 bytes" {
		t.Fatalf("command result after reactivation = %q, want 5 words, 37 bytes", got)
	}

	// Closing keeps the module resident and reports RestartRequired.
	app.PostTest(func() {
		if err := host.Close(); err != nil {
			t.Errorf("host.Close: %v", err)
		}
	})
	app.Settle()
	if st := ext.Status(); st.State != nativeext.StateClosed || !st.Resident || !st.RestartRequired {
		t.Errorf("status after Close = %+v, want closed + resident + restart required", st)
	}
}
