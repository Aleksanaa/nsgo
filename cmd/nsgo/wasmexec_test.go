package main

import (
	"compress/gzip"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/andybalholm/brotli"
)

var (
	testMainCleanupsMu sync.Mutex
	testMainCleanups   []func()
)

func addTestMainCleanup(fn func()) {
	testMainCleanupsMu.Lock()
	testMainCleanups = append(testMainCleanups, fn)
	testMainCleanupsMu.Unlock()
}

// TestMain has this test binary stand in for nsgo as the -exec of the js/wasm runs the tests start.
func TestMain(m *testing.M) {
	if len(os.Args) > 1 && os.Args[1] == wasmExecCommand {
		os.Exit(runWasmExec(os.Args[2:]))
	}
	// Release web tests compress multi-megabyte Wasm modules to verify content
	// encoding and asset serving, not compression ratio; fast levels keep valid
	// streams while avoiding tens of seconds of pure-Go Brotli-9 CPU per test.
	wasmBrotliLevel = brotli.BestSpeed
	wasmGzipLevel = gzip.BestSpeed
	code := m.Run()
	testMainCleanupsMu.Lock()
	cleanups := testMainCleanups
	testMainCleanups = nil
	testMainCleanupsMu.Unlock()
	for _, cleanup := range slices.Backward(cleanups) {
		cleanup()
	}
	os.Exit(code)
}

func TestWasmEnvKeepsWhatGoAndTheRunNeed(t *testing.T) {
	bin := t.TempDir()
	for _, tool := range wasmLauncherTools {
		if err := os.WriteFile(filepath.Join(bin, tool), []byte("#!/bin/sh\n"), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	env := []string{
		"PATH=/nowhere" + string(os.PathListSeparator) + bin, "HOME=/home/me", "TMPDIR=/tmp/x", "GODEBUG=x=1",
		"SHELL_THEME=" + strings.Repeat("x", 9000), "GOOS=js", "NSGO_TEST_RESOURCES=/r", "RUN_VAR=1", "OTHER=2",
		wasmExecLauncherEnv + "=/go/lib/wasm/go_js_wasm_exec", wasmExecKeepEnv + "=RUN_VAR",
	}
	got := wasmEnv(env, []string{"RUN_VAR", "GOOS"})
	want := []string{"HOME=/home/me", "TMPDIR=/tmp/x", "GODEBUG=x=1", "GOOS=js", "NSGO_TEST_RESOURCES=/r", "RUN_VAR=1", "PATH=" + bin}
	if !slices.Equal(got, want) {
		t.Fatalf("wasmEnv = %q, want %q", got, want)
	}
	// Without node on PATH, the launcher fails as it would have, with the whole PATH.
	if got := wasmEnv([]string{"PATH=/nowhere"}, nil); !slices.Equal(got, []string{"PATH=/nowhere"}) {
		t.Fatalf("wasmEnv without node = %q", got)
	}
}

func TestWasmTestExecOnlyForJSWasmWithoutAnExecOfItsOwn(t *testing.T) {
	js := map[string]string{"GOOS": "js", "GOARCH": "wasm", "GOROOT": "/go"}
	flags, env, err := wasmTestExec(js, []string{"-count=1"}, []string{"A=1", "B=2", "A=3"})
	if err != nil || len(flags) != 2 || flags[0] != "-exec" || !strings.HasSuffix(flags[1], " "+wasmExecCommand) {
		t.Fatalf("wasmTestExec = %q, %v", flags, err)
	}
	if !slices.Contains(env, wasmExecKeepEnv+"=A,B") {
		t.Errorf("env = %q, want %s=A,B", env, wasmExecKeepEnv)
	}
	for _, args := range [][]string{{"-exec=env -i node"}, {"-exec", "x"}, {"--exec=x"}} {
		if flags, _, _ := wasmTestExec(js, args, nil); flags != nil {
			t.Errorf("%q: wasmTestExec = %q, want the run's own -exec", args, flags)
		}
	}
	if flags, _, _ := wasmTestExec(js, []string{"-args", "-exec=x"}, nil); flags == nil {
		t.Error("an -exec after -args, the binary's own, kept nsgo's out")
	}
	if flags, _, _ := wasmTestExec(map[string]string{"GOOS": "linux", "GOARCH": "amd64"}, nil, nil); flags != nil {
		t.Errorf("linux: wasmTestExec = %q", flags)
	}
	for path, want := range map[string]string{"/a/nsgo": "/a/nsgo", "/a b/nsgo": "'/a b/nsgo'", "/a b/it's": `"/a b/it's"`} {
		if got := quoteExecWord(path); got != want {
			t.Errorf("quoteExecWord(%q) = %s, want %s", path, got, want)
		}
	}
}

// A js/wasm run starts under a large environment, which Go's wasm_exec.js refuses past 8 KiB, and its binary keeps the variables the run sets.
func TestRunTestsStartsJSWasmUnderALargeEnvironment(t *testing.T) {
	if testing.Short() {
		t.Skip("runs go test")
	}
	if _, err := exec.LookPath("node"); err != nil {
		t.Skip("no node to run js/wasm tests with")
	}
	dir := t.TempDir()
	writeFiles(t, dir, map[string]string{
		"go.mod":       "module wasmenv\n\ngo 1.26\n",
		"wasm_test.go": "package wasmenv\n\nimport (\n\t\"os\"\n\t\"testing\"\n)\n\nfunc TestEnv(t *testing.T) {\n\tif os.Getenv(\"WASM_PROBE\") != \"set\" || os.Getenv(\"WASM_BIG\") != \"\" {\n\t\tt.Fatalf(\"probe %q, big %d bytes\", os.Getenv(\"WASM_PROBE\"), len(os.Getenv(\"WASM_BIG\")))\n\t}\n\tif err := os.WriteFile(os.Getenv(\"WASM_MARK\"), []byte(\"ok\"), 0o644); err != nil {\n\t\tt.Fatal(err)\n\t}\n}\n",
	})
	t.Setenv("WASM_BIG", strings.Repeat("x", 10000))
	// Go's launcher on PATH, where go test finds it, as Go's wasm docs set it up.
	goroot, err := exec.Command("go", "env", "GOROOT").Output()
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", filepath.Join(strings.TrimSpace(string(goroot)), "lib", "wasm")+string(os.PathListSeparator)+os.Getenv("PATH"))
	p, err := loadForTest(dir, nil)
	if err != nil {
		t.Fatal(err)
	}
	mark := filepath.Join(t.TempDir(), "mark")
	env := []string{"GOOS=js", "GOARCH=wasm", "GOWORK=off", "GOFLAGS=", "WASM_PROBE=set", "WASM_MARK=" + mark}
	if err := runTests(t.Context(), p, testOptions{args: []string{"-count=1"}, env: env}); err != nil {
		t.Fatalf("runTests: %v", err)
	}
	if _, err := os.Stat(mark); err != nil {
		t.Fatalf("the js/wasm test did not run: %v", err)
	}
}
