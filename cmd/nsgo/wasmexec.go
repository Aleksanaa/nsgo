package main

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
)

// A js/wasm test binary starts in Go's wasm_exec.js, which copies its arguments and its whole environment below the module's data, into 8 KiB less what its pointers take, and refuses to start past that with "total length of command line and environment variables exceeds limit". go test hands the binary the go command's environment, which a usual shell's passes. So a headless nsgo test whose GOOS and GOARCH are js and wasm runs its binaries through nsgo itself, as go test's -exec, with wasmExecCommand: nsgo then starts Go's launcher, go_js_wasm_exec, with what Go's runtime reads and what the run sets alone. A run that passes its own -exec keeps it.

// wasmExecCommand is the command nsgo runs a js/wasm test binary with, as go test's -exec; usage does not list it.
const wasmExecCommand = "__wasmexec"

// wasmExecLauncherEnv names Go's launcher for the test binaries, and wasmExecKeepEnv, comma-separated, the variables the run sets, which they keep.
const (
	wasmExecLauncherEnv = "NSGO_WASM_EXEC_LAUNCHER"
	wasmExecKeepEnv     = "NSGO_WASM_EXEC_KEEP"
)

// wasmEnvKept are the variables a js/wasm test binary keeps whatever the run sets: those Go's runtime and packages read on js/wasm, the home and temporary directories, the locale, and go test's coverage directory.
var wasmEnvKept = []string{"HOME", "TMPDIR", "TZ", "ZONEINFO", "LANG", "LC_ALL", "GODEBUG", "GOGC", "GOMEMLIMIT", "GOMAXPROCS", "GOTRACEBACK", "GOCOVERDIR"}

// wasmTestExec returns go test's -exec flag that runs js/wasm test binaries through nsgo with a reduced environment, and the variables the go command needs for it, when goEnv's GOOS and GOARCH are js and wasm and args, the run's go test flags, pass no -exec of their own; nil otherwise. keep names the variables the run sets.
func wasmTestExec(goEnv map[string]string, args, keep []string) (flags, env []string, err error) {
	if goEnv["GOOS"] != "js" || goEnv["GOARCH"] != "wasm" || passesExec(args) {
		return nil, nil, nil
	}
	self, err := os.Executable()
	if err != nil {
		return nil, nil, fmt.Errorf("test: finding nsgo to run the js/wasm tests with: %w", err)
	}
	launcher, err := exec.LookPath("go_js_wasm_exec")
	if err != nil {
		// As the go command does, Go's own launcher when none is on PATH.
		launcher = filepath.Join(goEnv["GOROOT"], "lib", "wasm", "go_js_wasm_exec")
	}
	var names []string
	for _, kv := range keep {
		if name, _, ok := strings.Cut(kv, "="); ok && !slices.Contains(names, name) {
			names = append(names, name)
		}
	}
	return []string{"-exec", quoteExecWord(self) + " " + wasmExecCommand},
		[]string{wasmExecLauncherEnv + "=" + launcher, wasmExecKeepEnv + "=" + strings.Join(names, ",")}, nil
}

// passesExec reports whether go test flags args pass -exec, before the test binary's own after -args.
func passesExec(args []string) bool {
	for _, a := range args {
		if a == "-args" || a == "--args" {
			return false
		}
		if name, _, _ := strings.Cut(strings.TrimPrefix(a, "-"), "="); name == "exec" || name == "-exec" {
			return true
		}
	}
	return false
}

// quoteExecWord quotes path as one word of go test's -exec, which the go command splits as it does GOFLAGS: at spaces, outside single or double quotes.
func quoteExecWord(path string) string {
	if !strings.ContainsAny(path, " \t\n'\"") {
		return path
	}
	if !strings.Contains(path, "'") {
		return "'" + path + "'"
	}
	return `"` + path + `"`
}

// wasmLauncherTools are the programs Go's launcher, go_js_wasm_exec, a bash script, runs.
var wasmLauncherTools = []string{"bash", "dirname", "readlink", "node"}

// wasmEnv is the environment a js/wasm test binary runs in, from env: wasmEnvKept, NSGO_ variables but the wrapper's own, the variables keep names, and a PATH holding only the folders of wasmLauncherTools, or env's PATH when one is not found.
func wasmEnv(env, keep []string) []string {
	var out []string
	path := ""
	for _, kv := range env {
		name, value, ok := strings.Cut(kv, "=")
		switch {
		case !ok:
		case name == "PATH":
			path = value
		case name == wasmExecLauncherEnv || name == wasmExecKeepEnv:
		case slices.Contains(wasmEnvKept, name), strings.HasPrefix(name, "NSGO_"), slices.Contains(keep, name):
			out = append(out, kv)
		}
	}
	var dirs []string
	for _, tool := range wasmLauncherTools {
		found, err := lookPathIn(tool, path)
		if err != nil {
			dirs = nil
			break
		}
		if dir := filepath.Dir(found); !slices.Contains(dirs, dir) {
			dirs = append(dirs, dir)
		}
	}
	if dirs != nil {
		path = strings.Join(dirs, string(os.PathListSeparator))
	}
	return append(out, "PATH="+path)
}

// lookPathIn finds executable name in the folders of path, a PATH value.
func lookPathIn(name, path string) (string, error) {
	for _, dir := range filepath.SplitList(path) {
		if dir == "" {
			continue
		}
		p := filepath.Join(dir, name)
		if info, err := os.Stat(p); err == nil && !info.IsDir() && info.Mode()&0o111 != 0 {
			return p, nil
		}
	}
	return "", exec.ErrNotFound
}

// runWasmExec runs a js/wasm test binary and its arguments, args, with Go's launcher in the reduced environment, as go test's -exec: nsgo __wasmexec binary args...
func runWasmExec(args []string) int {
	launcher := os.Getenv(wasmExecLauncherEnv)
	if launcher == "" || len(args) == 0 {
		fmt.Fprintln(os.Stderr, "nsgo: "+wasmExecCommand+" runs js/wasm test binaries for nsgo test")
		return 2
	}
	var keep []string
	if names := os.Getenv(wasmExecKeepEnv); names != "" {
		keep = strings.Split(names, ",")
	}
	env := wasmEnv(os.Environ(), keep)
	// The launcher takes nsgo's place where a process can be replaced, so go test's signals and timeout reach it; elsewhere nsgo waits for it.
	if err := replaceProcess(launcher, args, env); !errors.Is(err, errors.ErrUnsupported) {
		fmt.Fprintln(os.Stderr, "nsgo: running "+launcher+": "+err.Error())
		return 1
	}
	cmd := exec.Command(launcher, args...)
	cmd.Env = env
	cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stdout, os.Stderr
	if err := cmd.Run(); err != nil {
		if exit, ok := errors.AsType[*exec.ExitError](err); ok && exit.ExitCode() > 0 {
			return exit.ExitCode()
		}
		fmt.Fprintln(os.Stderr, "nsgo: "+err.Error())
		return 1
	}
	return 0
}
