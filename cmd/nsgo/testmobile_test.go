package main

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"hash/crc32"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

// A malformed Android pipe can end before TestMain starts the host. The marked error must end the run immediately, without waiting for logcat (a stream that stays open) or accepting an earlier run's failure.
func TestReadMarkedRunReportsRuntimeFailureBeforeStart(t *testing.T) {
	for _, started := range []bool{false, true} {
		t.Run(map[bool]string{false: "before start", true: "after start"}[started], func(t *testing.T) {
			r, w := io.Pipe()
			t.Cleanup(func() { r.Close(); w.Close() })
			deadline := time.AfterFunc(5*time.Second, func() { w.Close() })
			defer deadline.Stop()
			go func() {
				io.WriteString(w, "nsgo-test-error old an earlier failure\n")
				if started {
					io.WriteString(w, "nsgo-test-start t1\n")
				}
				io.WriteString(w, "nsgo-test-error t1 NSGo pipe: stdout is reserved; call nsgotest.Main from TestMain\r\n")
			}()
			code, err := readMarkedRun(r, "t1", &strings.Builder{}, func() error {
				t.Error("waited for the device log to end")
				return errors.New("ended")
			}, nil)
			if code != -1 || err == nil || err.Error() != "NSGo pipe: stdout is reserved; call nsgotest.Main from TestMain" {
				t.Fatalf("code %d, err %v", code, err)
			}
		})
	}
}

func TestReadMarkedRunKeepsThisRunsOutput(t *testing.T) {
	lines := strings.Join([]string{
		"Launched application with dev.nsgo.app bundle identifier.",
		"nsgo-test-start old",
		"from an earlier run",
		"nsgo-test-start t1\r",
		"=== RUN   TestA",
		"nsgo-screenshot ~YQ 1/1 iVBOR",
		"--- PASS: TestA (0.01s)",
		"nsgo-test-exit t1 3",
		"after the mark",
	}, "\n")
	var out strings.Builder
	code, err := readMarkedRun(strings.NewReader(lines), "t1", &out, func() error { return errors.New("ended") }, nil)
	if err != nil || code != 3 {
		t.Fatalf("code %d, err %v", code, err)
	}
	if want := "=== RUN   TestA\nnsgo-screenshot ~YQ 1/1 iVBOR\n--- PASS: TestA (0.01s)\n"; out.String() != want {
		t.Errorf("out %q, want %q", out.String(), want)
	}
}

func TestReadMarkedRunEndsAtItsExitMarkWithoutAStart(t *testing.T) {
	lines := strings.Join([]string{
		"--- FAIL: TestEarlier (0.01s)",
		"nsgo-test-exit old 1",
		"=== RUN   TestFast",
		"scroll_test.go:13: checks a desktop mouse and touchpad, unavailable on android",
		"--- SKIP: TestFast (0.00s)",
		"PASS",
		"nsgo-test-exit t1 0",
	}, "\n")
	var out strings.Builder
	code, err := readMarkedRun(strings.NewReader(lines), "t1", &out, func() error { return errors.New("waited for the log to end") }, nil)
	if err != nil || code != 0 {
		t.Fatalf("code %d, err %v", code, err)
	}
	want := "=== RUN   TestFast\nscroll_test.go:13: checks a desktop mouse and touchpad, unavailable on android\n--- SKIP: TestFast (0.00s)\nPASS\n"
	if out.String() != want {
		t.Fatalf("out %q, want %q", out.String(), want)
	}
}

func TestReadMarkedRunWithoutAnExitMark(t *testing.T) {
	ended := errors.New("ended")
	if _, err := readMarkedRun(strings.NewReader("nsgo-test-start t1\n=== RUN TestA\n"), "t1", &strings.Builder{}, func() error { return ended }, nil); err != ended {
		t.Errorf("err %v", err)
	}
	if _, err := readMarkedRun(strings.NewReader("nsgo-test-start t1\nnsgo-test-exit t1 x\n"), "t1", &strings.Builder{}, func() error { return ended }, nil); err == nil || err == ended {
		t.Errorf("a mark without a code: %v", err)
	}
}

func TestWriteAndroidTimeoutReport(t *testing.T) {
	var out strings.Builder
	writeAndroidTimeoutReport(&out, "run-1", []byte("nsgo-test-start run-1\n=== RUN TestIME\n"), "native detail\n")
	if got := out.String(); !strings.Contains(got, "host started: true") || !strings.Contains(got, "native detail") {
		t.Fatalf("report = %q", got)
	}
	out.Reset()
	writeAndroidTimeoutReport(&out, "run-2", []byte("launcher detail\n"), "")
	if got := out.String(); !strings.Contains(got, "host started: false") || !strings.Contains(got, "launcher detail") {
		t.Fatalf("pre-start report = %q", got)
	}
}

func TestReadAndroidTimeoutResultUsesDumpedExitMark(t *testing.T) {
	var out strings.Builder
	code, err, ok := readAndroidTimeoutResult(&out, "run-1", []byte("nsgo-test-start run-1\n"), "nsgo-test-start run-1\n--- PASS: TestA (0.00s)\nnsgo-test-exit run-1 0\n")
	if !ok || code != 0 || err != nil {
		t.Fatalf("code=%d err=%v ok=%t, want exit code 0", code, err, ok)
	}
	if out.Len() != 0 {
		t.Fatalf("timeout report = %q, want none for a recovered result", out.String())
	}
}

func TestReadAndroidTimeoutResultReportsDumpedErrorMark(t *testing.T) {
	var out strings.Builder
	code, err, ok := readAndroidTimeoutResult(&out, "run-2", []byte("nsgo-test-start run-2\n"), "nsgo-test-start run-2\nnsgo-test-error run-2 runtime failed\n")
	if !ok || code != -1 || err == nil || err.Error() != "runtime failed" {
		t.Fatalf("code=%d err=%v ok=%t, want runtime error", code, err, ok)
	}
}

// Exercise the launcher process itself: simctl can fail after a fast app has already reported its result, or exit either way after the app has crashed.
func TestSimulatorTestReadsTheAppsExitCode(t *testing.T) {
	for _, tc := range []struct {
		name, body, output string
		wantCode           int
		wantError          string
	}{
		{name: "fast app before launch failure", body: `printf 'nsgo-test-start %s\n--- PASS: TestFast (0.00s)\nnsgo-test-exit %s 0\n' "$SIMCTL_CHILD_NSGO_TEST_RUN" "$SIMCTL_CHILD_NSGO_TEST_RUN"
echo 'The process did launch, but has since exited or crashed' >&2
exit 3
`, output: "--- PASS: TestFast", wantCode: 0},
		{name: "failed app with successful launcher", body: `printf 'nsgo-test-start %s\n--- FAIL: TestFast (0.00s)\nnsgo-test-exit %s 7\n' "$SIMCTL_CHILD_NSGO_TEST_RUN" "$SIMCTL_CHILD_NSGO_TEST_RUN"
`, output: "--- FAIL: TestFast", wantCode: 7},
		{name: "crashed app with successful launcher", body: `printf 'nsgo-test-start %s\n=== RUN   TestCrash\n' "$SIMCTL_CHILD_NSGO_TEST_RUN"
echo 'panic: simulator crash fixture' >&2
`, output: "panic: simulator crash fixture", wantCode: -1, wantError: "without its exit code"},
		{name: "crashed app with failing launcher", body: `printf 'nsgo-test-start %s\n=== RUN   TestCrash\n' "$SIMCTL_CHILD_NSGO_TEST_RUN"
echo 'panic: simulator crash fixture' >&2
exit 2
`, output: "panic: simulator crash fixture", wantCode: -1, wantError: "without its exit code"},
		{name: "launch failure", body: "echo 'Simulator device failed to launch' >&2\nexit 4\n", output: "failed to launch", wantCode: -1, wantError: "launch simulator app"},
		{name: "host never started", body: "echo 'ok without a host'\n", output: "ok without a host", wantCode: -1, wantError: "nsgotest.Main"},
		{name: "completed app with lingering launcher", body: `printf 'nsgo-test-start %s\n--- PASS: TestFast (0.00s)\nnsgo-test-exit %s 0\n' "$SIMCTL_CHILD_NSGO_TEST_RUN" "$SIMCTL_CHILD_NSGO_TEST_RUN"
exec sleep 30
`, output: "--- PASS: TestFast", wantCode: 0},
		{name: "runtime error with lingering launcher", body: `printf 'nsgo-test-error %s runtime fixture failure\n' "$SIMCTL_CHILD_NSGO_TEST_RUN"
exec sleep 30
`, wantCode: -1, wantError: "runtime fixture failure"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			checkXcrun(t, "case \"$2\" in terminate) exit 0;; esac\n"+tc.body)
			ctx, cancel := context.WithTimeout(t.Context(), 2*time.Second)
			defer cancel()
			var output strings.Builder
			code, err := (simulatorTest{udid: "simulator", id: "dev.nsgo.test", timeout: 2 * time.Second}).run(ctx, []string{"-test.run=^TestFast$"}, nil, &output)
			if code != tc.wantCode || tc.wantError == "" && err != nil || tc.wantError != "" && (err == nil || !strings.Contains(err.Error(), tc.wantError)) {
				t.Fatalf("code=%d err=%v, want code=%d error=%q; output:\n%s", code, err, tc.wantCode, tc.wantError, output.String())
			}
			if !strings.Contains(output.String(), tc.output) {
				t.Fatalf("output lost %q: %s", tc.output, output.String())
			}
			// A lingering launcher must end with the marked result, not hold the run until the test's deadline.
			if ctx.Err() != nil {
				t.Fatal("the run waited for the launcher until its deadline")
			}
		})
	}
}

func TestSimulatorTestSpawnsAPlainProcess(t *testing.T) {
	checkXcrun(t, `[ "$1 $2 $3 $4" = "simctl spawn simulator /app/Plain" ] || exit 9
[ "$SIMCTL_CHILD_KEY" = value ] || exit 8
echo "--- FAIL: TestFast ($5)"
exit 3
`)
	var output strings.Builder
	code, err := (simulatorTest{udid: "simulator", id: "dev.nsgo.test", binary: "/app/Plain"}).run(t.Context(), []string{"-test.run=^TestFast$"}, []string{"KEY=value"}, &output)
	if code != 3 || err != nil || !strings.Contains(output.String(), "--- FAIL: TestFast (-test.run=^TestFast$)") {
		t.Fatalf("code=%d err=%v output=%q", code, err, output.String())
	}
}

// devicectl bridges a native Go panic to stderr even when it succeeds as a launcher. The actual process pipe must retain that diagnostic for the reader.
func TestIOSDeviceTestPreservesPanicDiagnostics(t *testing.T) {
	checkXcrun(t, `[ "$DEVICECTL_CHILD_NSGO_TEST_TARGET" = ios ] || exit 9
printf 'nsgo-test-start %s\n' "$DEVICECTL_CHILD_NSGO_TEST_RUN"
echo 'panic: device fixture failed before the first test' >&2
exit 2
`)
	cmd, logs, err := iosDeviceTestProcess(t.Context(), "phone", "dev.nsgo.test", "current", []string{"-test.run=^TestA$"}, []string{"NSGO_TEST_TARGET=ios"})
	if err != nil {
		t.Fatal(err)
	}
	defer logs.Close()
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	var output strings.Builder
	code, readErr := readMarkedRun(logs, "current", &output, func() error { return errors.New("device ended without its exit mark") }, nil)
	waitErr := cmd.Wait()
	if code != -1 || readErr == nil || waitErr == nil || !strings.Contains(output.String(), "panic: device fixture failed before the first test") {
		t.Fatalf("code=%d read=%v wait=%v output=%q", code, readErr, waitErr, output.String())
	}
}

// The launch and the test have deadlines of their own (#647): the launch's ends at the host's start mark, and -timeout counts from there, so a slow launch does not fail a fast test and a long test is not cut off by the launch's limit.
func TestSimulatorTestDeadlines(t *testing.T) {
	const marks = `printf 'nsgo-test-start %s\n' "$SIMCTL_CHILD_NSGO_TEST_RUN"
`
	const pass = `printf -- '--- PASS: TestFast (0.00s)\nnsgo-test-exit %s 0\n' "$SIMCTL_CHILD_NSGO_TEST_RUN"
`
	for _, tc := range []struct {
		name, body              string
		timeout, launchTimeout  time.Duration
		wantCode                int
		wantError, wantNotError string
		output                  string
	}{
		{name: "slow launch, fast test", body: "sleep 2\n" + marks + pass,
			timeout: time.Second, launchTimeout: 10 * time.Second, wantCode: 0, output: "--- PASS: TestFast"},
		{name: "test outlasts the launch limit", body: marks + "sleep 2\n" + pass,
			timeout: 10 * time.Second, launchTimeout: time.Second, wantCode: 0, output: "--- PASS: TestFast"},
		{name: "test outlasts the launch limit without a deadline", body: marks + "sleep 2\n" + pass,
			launchTimeout: time.Second, wantCode: 0, output: "--- PASS: TestFast"},
		{name: "test runs past its deadline", body: "sleep 2\n" + marks + "echo '=== RUN   TestSlow'\nexec sleep 30\n",
			timeout: time.Second, launchTimeout: 10 * time.Second, wantCode: -1, wantError: "the test took over 1s", output: "=== RUN   TestSlow"},
		{name: "launch never starts the host", body: "echo 'waiting for SpringBoard' >&2\nexec sleep 30\n",
			timeout: 10 * time.Second, launchTimeout: time.Second, wantCode: -1, wantError: "launch simulator app: the test host did not start within 1s", wantNotError: "took over", output: "waiting for SpringBoard"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			checkXcrun(t, "case \"$2\" in terminate) exit 0;; esac\n"+tc.body)
			// Only a guard against a hung run: the runner owns the deadlines, as runTargetTests leaves them to it.
			ctx, cancel := context.WithTimeout(t.Context(), 20*time.Second)
			defer cancel()
			var output strings.Builder
			start := time.Now()
			code, err := (simulatorTest{udid: "simulator", id: "dev.nsgo.test", timeout: tc.timeout, launchTimeout: tc.launchTimeout}).run(ctx, nil, nil, &output)
			if code != tc.wantCode || tc.wantError == "" && err != nil || tc.wantError != "" && (err == nil || !strings.Contains(err.Error(), tc.wantError)) || tc.wantNotError != "" && err != nil && strings.Contains(err.Error(), tc.wantNotError) {
				t.Fatalf("code=%d err=%v, want code=%d error=%q; output:\n%s", code, err, tc.wantCode, tc.wantError, output.String())
			}
			if !strings.Contains(output.String(), tc.output) {
				t.Fatalf("output lost %q: %s", tc.output, output.String())
			}
			if elapsed := time.Since(start); elapsed > 10*time.Second {
				t.Fatalf("the run took %v", elapsed)
			}
		})
	}
}

func TestSimulatorStopIsBounded(t *testing.T) {
	checkXcrun(t, "exec sleep 30\n")
	start := time.Now()
	(simulatorTest{udid: "simulator", id: "dev.nsgo.test"}).stop(t.Context())
	if elapsed := time.Since(start); elapsed > 7*time.Second {
		t.Fatalf("simulator cleanup took %v after its deadline", elapsed)
	}
}

// A timed-out test stops the app, which later tests launch again; only the run's end uninstalls the test build (#898).
func TestSimulatorCloseUninstallsTheTestBuild(t *testing.T) {
	log := filepath.Join(t.TempDir(), "calls")
	checkXcrun(t, "echo \"$*\" >> '"+log+"'\n")
	s := simulatorTest{udid: "simulator", id: "dev.example.app.nsgotest"}
	s.stop(t.Context())
	s.close(t.Context())
	data, err := os.ReadFile(log)
	if err != nil {
		t.Fatal(err)
	}
	want := "simctl terminate simulator dev.example.app.nsgotest\nsimctl terminate simulator dev.example.app.nsgotest\nsimctl uninstall simulator dev.example.app.nsgotest\n"
	if string(data) != want {
		t.Fatalf("xcrun calls:\n%s\nwant:\n%s", data, want)
	}
}

func TestIOSDeviceCloseUninstallsTheTestBuild(t *testing.T) {
	log := filepath.Join(t.TempDir(), "calls")
	// Simulate an already-uninstalled app on the second call to confirm close ignores uninstall errors.
	checkXcrun(t, "echo \"$*\" >> '"+log+"'\nif [ -f '"+log+".gone' ]; then echo 'app is not installed' >&2; exit 1; fi\ntouch '"+log+".gone'\n")
	d := iosDeviceTest{udid: "phone-udid", name: "iPhone", id: "dev.example.app.nsgotest"}
	d.close(t.Context())
	d.close(t.Context())
	data, err := os.ReadFile(log)
	if err != nil {
		t.Fatal(err)
	}
	want := "devicectl device uninstall app --device phone-udid dev.example.app.nsgotest\ndevicectl device uninstall app --device phone-udid dev.example.app.nsgotest\n"
	if string(data) != want {
		t.Fatalf("xcrun calls:\n%s\nwant:\n%s", data, want)
	}
}

func TestIOSDeviceCloseIsBounded(t *testing.T) {
	checkXcrun(t, "exec sleep 30\n")
	start := time.Now()
	(iosDeviceTest{udid: "phone-udid", name: "iPhone", id: "dev.example.app.nsgotest", cleanupTimeout: 200 * time.Millisecond}).close(t.Context())
	if elapsed := time.Since(start); elapsed > 3*time.Second {
		t.Fatalf("device cleanup took %v after its deadline", elapsed)
	}
}

func TestIOSDeviceTestRunAndTimeoutInterruptsLauncher(t *testing.T) {
	for _, tc := range []struct {
		name, body string
		timeout    time.Duration
		wantCode   int
		wantError  string
		wantOutput string
	}{
		{
			name: "pass",
			body: `[ "$1 $2 $3 $4 $5 $6 $7 $8" = "devicectl device process launch --console --terminate-existing --device phone-udid" ] || exit 9
[ "$9" = "dev.example.app.nsgotest" ] || exit 8
printf 'nsgo-test-start %s\n--- PASS: TestFast (0.00s)\nnsgo-test-exit %s 0\n' "$DEVICECTL_CHILD_NSGO_TEST_RUN" "$DEVICECTL_CHILD_NSGO_TEST_RUN"
`,
			timeout:    2 * time.Second,
			wantCode:   0,
			wantOutput: "--- PASS: TestFast",
		},
		{
			name: "fail",
			body: `printf 'nsgo-test-start %s\n--- FAIL: TestBroken (0.00s)\nnsgo-test-exit %s 1\n' "$DEVICECTL_CHILD_NSGO_TEST_RUN" "$DEVICECTL_CHILD_NSGO_TEST_RUN"
`,
			timeout:    2 * time.Second,
			wantCode:   1,
			wantOutput: "--- FAIL: TestBroken",
		},
		{
			name: "timeout sends interrupt",
			body: `pid=""
trap '[ -n "$pid" ] && kill "$pid" 2>/dev/null; echo interrupted; exit 130' INT
printf 'nsgo-test-start %s\n=== RUN   TestSlow\n' "$DEVICECTL_CHILD_NSGO_TEST_RUN"
sleep 30 &
pid=$!
wait "$pid"
`,
			timeout:    200 * time.Millisecond,
			wantCode:   -1,
			wantError:  "the test took over 200ms",
			wantOutput: "interrupted",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			checkXcrun(t, tc.body)
			ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
			defer cancel()
			var output strings.Builder
			start := time.Now()
			d := iosDeviceTest{udid: "phone-udid", name: "iPhone", id: "dev.example.app.nsgotest", timeout: tc.timeout, launchTimeout: 2 * time.Second}
			code, err := d.run(ctx, []string{"-test.run=^TestFast$"}, nil, &output)
			if code != tc.wantCode || tc.wantError == "" && err != nil || tc.wantError != "" && (err == nil || !strings.Contains(err.Error(), tc.wantError)) {
				t.Fatalf("code=%d err=%v, want code=%d error=%q; output:\n%s", code, err, tc.wantCode, tc.wantError, output.String())
			}
			if !strings.Contains(output.String(), tc.wantOutput) {
				t.Fatalf("output lost %q:\n%s", tc.wantOutput, output.String())
			}
			if elapsed := time.Since(start); elapsed > 3*time.Second {
				t.Fatalf("device test took %v", elapsed)
			}
		})
	}
}

// The device's log can hand a test's result line to its exit mark after the
// stream ended, as a test that skipped on Android does: the run must report
// the skip the log kept instead of failing with an exit code of 0.
func TestReadAndroidMarkedRunRestoresTheResultTheStreamMissed(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("uses a POSIX shell stub for adb")
	}
	dump := strings.Join([]string{
		"launch noise",
		"nsgo-test-start t1",
		"=== RUN   TestFast",
		"scroll_test.go:13: checks a desktop mouse and touchpad, unavailable on android",
		"--- SKIP: TestFast (0.00s)",
		"PASS",
		"nsgo-test-exit t1 0",
	}, "\n") + "\n"
	adb := filepath.Join(t.TempDir(), "adb")
	script := "#!/bin/sh\ncat <<'EOF'\n" + dump + "EOF\n"
	if err := os.WriteFile(adb, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name   string
		stream string
	}{
		{"start mark seen", "nsgo-test-start t1\n=== RUN   TestFast\nnsgo-test-exit t1 0\n"},
		{"start mark lost", "=== RUN   TestFast\nnsgo-test-exit t1 0\n"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var out strings.Builder
			code, err := readAndroidMarkedRun(context.Background(), strings.NewReader(tc.stream), "t1", &out,
				device{adb: adb, serial: "emu"}, func() error { return errors.New("ended") }, nil, func() {
					t.Error("stopped the stream")
				})
			if err != nil || code != 0 {
				t.Fatalf("code %d, err %v", code, err)
			}
			if got := parseTestOutput("TestFast", 0, out.String(), code, nil); got.Status != "skip" {
				t.Fatalf("status %q, out %q", got.Status, out.String())
			}
		})
	}
}

func TestAndroidLogRest(t *testing.T) {
	withStart := strings.Join([]string{
		"launch noise",
		"nsgo-test-start t1",
		"=== RUN   TestFast",
		"--- SKIP: TestFast (0.00s)",
		"nsgo-test-exit t1 0",
	}, "\n") + "\n"
	// A run whose start mark the log lost keeps its launch noise.
	withoutStart := strings.Join([]string{
		"launch noise",
		"=== RUN   TestFast",
		"--- SKIP: TestFast (0.00s)",
		"nsgo-test-exit t1 0",
	}, "\n") + "\n"
	// A log that never held this run's marks is another run's.
	otherRun := strings.Join([]string{
		"launch noise",
		"=== RUN   TestFast",
		"--- SKIP: TestFast (0.00s)",
		"nsgo-test-exit old 0",
	}, "\n") + "\n"
	for _, tc := range []struct {
		name, dump, streamed, want string
	}{
		{"after the start mark", withStart, "=== RUN   TestFast\n", "--- SKIP: TestFast (0.00s)\n"},
		{"before the start mark", withoutStart, "launch noise\n=== RUN   TestFast\n", "--- SKIP: TestFast (0.00s)\n"},
		{"nothing streamed", withStart, "", "=== RUN   TestFast\n--- SKIP: TestFast (0.00s)\n"},
		{"a stream the log disagrees with", withStart, "other output\n", ""},
		{"another run's log", otherRun, "", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := androidLogRest("t1", tc.streamed, tc.dump); got != tc.want {
				t.Fatalf("rest %q, want %q", got, tc.want)
			}
		})
	}
}

func TestAndroidTestEnvSetsScreenshotDir(t *testing.T) {
	got := androidTestEnv("tok-1", []string{
		"NSGO_TEST_TARGET=android",
		"CUSTOM=value=with=equals",
		screenshotFileDirEnv + "=ignored/other",
	})
	if got["NSGO_TEST_RUN"] != "tok-1" {
		t.Errorf("NSGO_TEST_RUN = %q, want tok-1", got["NSGO_TEST_RUN"])
	}
	if got["NSGO_TEST_TARGET"] != "android" || got["CUSTOM"] != "value=with=equals" {
		t.Errorf("unexpected env map: %v", got)
	}
	if got[screenshotFileDirEnv] != androidScreenshotDir {
		t.Errorf("%s = %q, want %q", screenshotFileDirEnv, got[screenshotFileDirEnv], androidScreenshotDir)
	}
}

func TestCopyFromAndroidContainer(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("uses a POSIX shell stub for adb")
	}
	oldDelay := androidCopyRetryDelay
	androidCopyRetryDelay = time.Millisecond
	t.Cleanup(func() { androidCopyRetryDelay = oldDelay })

	// Large >240 KB payload with raw binary bytes (NUL, LF, CRLF, 0xff) that would exceed Android logd's chunk burst threshold.
	largePNG := append([]byte("\x89PNG\r\n\x1a\n"), bytes.Repeat([]byte{0x00, 0x0a, 0x0d, 0x0a, 0xff, 0x7f, 0x42, 0x19}, 32000)...)
	fixtureDir := t.TempDir()
	shotPath := filepath.Join(fixtureDir, "shot.png")
	if err := os.WriteFile(shotPath, largePNG, 0o644); err != nil {
		t.Fatal(err)
	}
	callsLog := filepath.Join(fixtureDir, "calls.log")
	attemptFile := filepath.Join(fixtureDir, "attempts")

	adb := filepath.Join(fixtureDir, "adb")
	script := fmt.Sprintf(`#!/bin/sh
echo "$*" >> %q
if [ "$3" != "exec-out" ] || [ "$4" != "run-as" ] || [ "$6" != "cat" ]; then
	echo "unexpected args: $*" >&2
	exit 1
fi
case "$7" in
	cache/nsgo-screenshots/large.png)
		echo "adb: benign stderr notice" >&2
		cat %q
		;;
	cache/nsgo-screenshots/flaky.png)
		n=0
		[ -f %q ] && n=$(cat %q)
		n=$((n + 1))
		echo "$n" > %q
		if [ "$n" -lt 2 ]; then
			echo "adb: device temporarily offline" >&2
			exit 1
		fi
		cat %q
		;;
	cache/nsgo-screenshots/not-debuggable.png)
		echo "run-as: package not debuggable: $5"
		;;
	cache/nsgo-screenshots/missing.png)
		echo "cat: $7: No such file or directory"
		;;
	cache/nsgo-screenshots/empty.png)
		;;
	*)
		exit 1
		;;
esac
`, callsLog, shotPath, attemptFile, attemptFile, attemptFile, shotPath)
	if err := os.WriteFile(adb, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}

	d := device{adb: adb, serial: "R5CR1234"}
	const id = "dev.example.app.nsgotest"

	t.Run("copies large binary PNG cleanly without stderr corruption", func(t *testing.T) {
		got, err := copyFromAndroidContainer(t.Context(), d, id, "cache/nsgo-screenshots/large.png")
		if err != nil {
			t.Fatalf("copyFromAndroidContainer: %v", err)
		}
		if !bytes.Equal(got, largePNG) {
			t.Fatalf("copied %d bytes, want exact %d-byte PNG", len(got), len(largePNG))
		}
	})

	t.Run("retries transient adb failure", func(t *testing.T) {
		got, err := copyFromAndroidContainer(t.Context(), d, id, "cache/nsgo-screenshots/flaky.png")
		if err != nil {
			t.Fatalf("copyFromAndroidContainer retry: %v", err)
		}
		if !bytes.Equal(got, largePNG) {
			t.Fatalf("copied %d bytes after retry, want %d", len(got), len(largePNG))
		}
	})

	t.Run("reports run-as and cat errors even when exec-out exits 0", func(t *testing.T) {
		for _, tc := range []struct {
			file, want string
		}{
			{"cache/nsgo-screenshots/not-debuggable.png", "run-as: package not debuggable"},
			{"cache/nsgo-screenshots/missing.png", "No such file or directory"},
			{"cache/nsgo-screenshots/empty.png", "empty response from adb exec-out"},
		} {
			if _, err := copyFromAndroidContainer(t.Context(), d, id, tc.file); err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Errorf("%s: err = %v, want %q", tc.file, err, tc.want)
			}
		}
	})

	t.Run("rejects unsafe container paths before calling adb", func(t *testing.T) {
		before, _ := os.ReadFile(callsLog)
		for _, bad := range []string{
			"../outside.png",
			"/data/local/tmp/shot.png",
			"-n",
			"cache/nsgo-screenshots/shot;id.png",
			"cache/nsgo-screenshots/shot name.png",
			`cache\nsgo-screenshots\shot.png`,
		} {
			if _, err := copyFromAndroidContainer(t.Context(), d, id, bad); err == nil || !strings.Contains(err.Error(), "not a path inside the app's container") {
				t.Errorf("bad path %q: err = %v, want container path error", bad, err)
			}
		}
		after, _ := os.ReadFile(callsLog)
		if !bytes.Equal(before, after) {
			t.Errorf("unsafe paths invoked adb:\n%s", after[len(before):])
		}
	})

	t.Run("respects cancelled context", func(t *testing.T) {
		ctx, cancel := context.WithCancel(t.Context())
		cancel()
		if _, err := copyFromAndroidContainer(ctx, d, id, "cache/nsgo-screenshots/large.png"); err == nil {
			t.Fatal("copyFromAndroidContainer succeeded on cancelled context")
		}
	})
}

// Android target tests pass NSGO_TEST_SCREENSHOT_DIR in the intent environment, clean temporary screenshots before each run, fetch large screenshots via targetRunner.fetch, and still accept inline base64 chunks when the test host falls back (#3449).
func TestAndroidTestRunnerScreenshotFetchAndFallback(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("uses a POSIX shell stub for adb")
	}
	oldDelay := androidCopyRetryDelay
	androidCopyRetryDelay = time.Millisecond
	t.Cleanup(func() { androidCopyRetryDelay = oldDelay })

	fixtureDir := t.TempDir()
	callsLog := filepath.Join(fixtureDir, "calls.log")
	payloadFile := filepath.Join(fixtureDir, "payload.b64")
	containerDir := filepath.Join(fixtureDir, "container")
	shotRel := androidScreenshotDir + "/shot-42-1.png"
	largePNG := append([]byte("\x89PNG\r\n\x1a\n"), bytes.Repeat([]byte("QHD-modal-blur-pixels-0123456789"), 8000)...)
	if len(largePNG) <= 200<<10 {
		t.Fatalf("test fixture PNG is %d bytes, want >200 KB", len(largePNG))
	}
	sumLarge := fmt.Sprintf("%d:%08x", len(largePNG), crc32.ChecksumIEEE(largePNG))

	fallbackPNG := []byte("\x89PNG\r\n\x1a\nfallback chunk payload")
	fallbackB64 := base64.StdEncoding.EncodeToString(fallbackPNG)
	sumFallback := fmt.Sprintf("%d:%08x", len(fallbackPNG), crc32.ChecksumIEEE(fallbackPNG))

	// Prepare a stale screenshot to confirm cleanup removes it before launch.
	stalePath := filepath.Join(containerDir, androidScreenshotDir, "stale.png")
	if err := os.MkdirAll(filepath.Dir(stalePath), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(stalePath, []byte("stale"), 0o644); err != nil {
		t.Fatal(err)
	}
	sourcePNG := filepath.Join(fixtureDir, "large.png")
	if err := os.WriteFile(sourcePNG, largePNG, 0o644); err != nil {
		t.Fatal(err)
	}

	modeFile := filepath.Join(fixtureDir, "mode")
	adb := filepath.Join(fixtureDir, "adb")
	script := fmt.Sprintf(`#!/bin/sh
echo "$*" >> %q
# Strip -s <serial>
shift 2
case "$1" in
	shell)
		shift
		case "$1 $2" in
			"dumpsys power")
				echo "mWakefulness=Awake"
				;;
			"dumpsys window")
				echo "showing=false"
				;;
			"dumpsys trust")
				printf 'Trust manager state:\n User "Owner" (id=0, flags=0x13) (current): trusted=0, trustManaged=0, deviceLocked=0, strongAuthRequired=0x0\n'
				;;
			"am force-stop")
				;;
			"run-as dev.example.app.nsgotest")
				if [ "$3" = "rm" ] && [ "$4" = "-rf" ]; then
					rm -rf %q/"$5"
				fi
				;;
			"am start")
				# Capture base64 payload after --es nsgo.test
				while [ "$#" -gt 0 ]; do
					if [ "$1" = "nsgo.test" ]; then
						printf '%%s' "$2" > %q
						break
					fi
					shift
				done
				mode=$(cat %q)
				if [ "$mode" = "file" ]; then
					mkdir -p %q/%s
					cp %q %q/%s
				fi
				;;
		esac
		;;
	logcat)
		if [ "$2" = "-c" ]; then
			exit 0
		fi
		# Wait briefly for am start to write the payload so we can read the run token.
		i=0
		while [ ! -s %q ] && [ "$i" -lt 100 ]; do
			sleep 0.02
			i=$((i + 1))
		done
		token=$( (base64 -d < %q 2>/dev/null || base64 -D < %q) | sed -n 's/.*"NSGO_TEST_RUN":"\([^"]*\)".*/\1/p' )
		mode=$(cat %q)
		echo "nsgo-test-start $token"
		echo "=== RUN   TestVisual"
		if [ "$mode" = "file" ]; then
			echo "nsgo-screenshot ~%s 1/1 %s @%s"
		else
			echo "nsgo-screenshot ~%s 1/1 %s %s"
		fi
		echo "--- PASS: TestVisual (0.01s)"
		echo "PASS"
		echo "nsgo-test-exit $token 0"
		;;
	exec-out)
		shift
		if [ "$1" = "run-as" ] && [ "$2" = "dev.example.app.nsgotest" ] && [ "$3" = "cat" ]; then
			cat %q/"$4"
		else
			exit 1
		fi
		;;
esac
`, callsLog, containerDir, payloadFile, modeFile, containerDir, androidScreenshotDir, sourcePNG, containerDir, shotRel,
		payloadFile, payloadFile, payloadFile, modeFile,
		base64.RawURLEncoding.EncodeToString([]byte("mobile_04_settings")), sumLarge, shotRel,
		base64.RawURLEncoding.EncodeToString([]byte("fallback_shot")), sumFallback, fallbackB64,
		containerDir)
	if err := os.WriteFile(adb, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}

	runner := newAndroidTestRunner(t.Context(), device{adb: adb, serial: "emu-1"}, "dev.example.app.nsgotest", 10*time.Second)
	if runner.fetch == nil {
		t.Fatal("android targetRunner.fetch is nil")
	}

	// 1. File-based capture for a >240 KB PNG screenshot.
	if err := os.WriteFile(modeFile, []byte("file"), 0o644); err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	code, err := runner.run(t.Context(), []string{"-test.run=^TestVisual$"}, []string{"NSGO_TEST_TARGET=android"}, &out)
	if err != nil || code != 0 {
		t.Fatalf("file mode run: code=%d err=%v out=%q", code, err, out.String())
	}
	// Stale screenshot was cleared before launch.
	if _, err := os.Stat(stalePath); !os.IsNotExist(err) {
		t.Fatalf("stale screenshot still present: err=%v", err)
	}
	// Intent payload carried NSGO_TEST_SCREENSHOT_DIR.
	rawPayload, err := os.ReadFile(payloadFile)
	if err != nil {
		t.Fatal(err)
	}
	decodedPayload, err := base64.StdEncoding.DecodeString(string(rawPayload))
	if err != nil {
		t.Fatal(err)
	}
	var intent struct {
		Env map[string]string `json:"env"`
	}
	if err := json.Unmarshal(decodedPayload, &intent); err != nil {
		t.Fatal(err)
	}
	if intent.Env[screenshotFileDirEnv] != androidScreenshotDir {
		t.Fatalf("intent %s = %q, want %q", screenshotFileDirEnv, intent.Env[screenshotFileDirEnv], androidScreenshotDir)
	}
	// targetResult fetches and saves the large PNG via runner.fetch.
	shotsDir := t.TempDir()
	res, saved := targetResult("TestVisual", 0, out.String(), code, err, shotsDir, map[string]bool{}, runner.fetch)
	if res.Status != "pass" || len(saved) != 1 {
		t.Fatalf("file mode result: status=%q msg=%q saved=%v", res.Status, res.Message, saved)
	}
	if got, err := os.ReadFile(filepath.Join(shotsDir, "mobile_04_settings.png")); err != nil || !bytes.Equal(got, largePNG) {
		t.Fatalf("saved large PNG mismatch: len=%d err=%v, want %d", len(got), err, len(largePNG))
	}

	// 2. Fallback: inline base64 chunks still work with runner.fetch wired, and the previous run's screenshot directory is cleared before the second run.
	if err := os.WriteFile(modeFile, []byte("chunks"), 0o644); err != nil {
		t.Fatal(err)
	}
	os.Remove(payloadFile)
	out.Reset()
	code, err = runner.run(t.Context(), []string{"-test.run=^TestVisual$"}, []string{"NSGO_TEST_TARGET=android"}, &out)
	if err != nil || code != 0 {
		t.Fatalf("fallback mode run: code=%d err=%v out=%q", code, err, out.String())
	}
	if _, err := os.Stat(filepath.Join(containerDir, shotRel)); !os.IsNotExist(err) {
		t.Fatalf("previous run's screenshot was not cleared before next run: err=%v", err)
	}
	res, saved = targetResult("TestVisual", 0, out.String(), code, err, shotsDir, map[string]bool{}, runner.fetch)
	if res.Status != "pass" || len(saved) != 1 {
		t.Fatalf("fallback mode result: status=%q msg=%q saved=%v", res.Status, res.Message, saved)
	}
	if got, err := os.ReadFile(filepath.Join(shotsDir, "fallback_shot.png")); err != nil || !bytes.Equal(got, fallbackPNG) {
		t.Fatalf("saved fallback PNG = %q (%v), want %q", got, err, fallbackPNG)
	}

	calls, _ := os.ReadFile(callsLog)
	if !strings.Contains(string(calls), "shell run-as dev.example.app.nsgotest rm -rf "+androidScreenshotDir) {
		t.Errorf("adb calls missing screenshot dir cleanup:\n%s", calls)
	}
	if !strings.Contains(string(calls), "exec-out run-as dev.example.app.nsgotest cat "+shotRel) {
		t.Errorf("adb calls missing exec-out screenshot fetch:\n%s", calls)
	}
}
