package main

import (
	"bufio"
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"
)

// iosTestRunner installs the test build in sys's simulator (-device's, else the booted one, else the newest iPhone or Apple TV) and launches it for each test, its output streamed back. A package whose TestMain starts the native test host runs as the app, its result read between the host's marks; any other package, a library's among them, runs as a plain process through simctl spawn.
func iosTestRunner(ctx context.Context, p *project, sys *appleOS, dir string, opts testOptions) (targetRunner, error) {
	test := testProject(p)
	app, err := buildIOSApp(ctx, test, sys, dir, true)
	if err != nil {
		return targetRunner{}, err
	}
	udid, err := bootSimulator(ctx, sys, opts.device)
	if err != nil {
		return targetRunner{}, err
	}
	if err := run(ctx, "xcrun", "simctl", "install", udid, app); err != nil {
		return targetRunner{}, err
	}
	simulator := simulatorTest{udid: udid, id: test.ID, timeout: opts.timeout, launchTimeout: simulatorLaunchTimeout}
	target := sys.target + "_simulator"
	hosted, err := linksPlatform(ctx, p, target)
	if err != nil {
		return targetRunner{}, err
	}
	if hosted {
		// Only nsgotest.Main starts the host that writes the marks; a package that links it without a TestMain runs its tests as a plain process, as before the marks.
		funcs, err := testFuncs(ctx, p, target)
		if err != nil {
			return targetRunner{}, err
		}
		hosted = slices.Contains(funcs, "TestMain")
	}
	if !hosted {
		simulator.binary = filepath.Join(app, p.Name)
	}
	// The test host's start mark starts a hosted test's deadline, so the app's launch, which a busy machine can stretch to minutes, does not count against it. A plain process has no mark and keeps the run's deadline.
	return targetRunner{run: simulator.run, close: func() { simulator.close(ctx) }, timesFromStart: hosted}, nil
}

// simulatorLaunchTimeout bounds how long a simulator app may take to start the test host, which -timeout does not cover.
const simulatorLaunchTimeout = 5 * time.Minute

var (
	errSimulatorLaunchTimeout = errors.New("the simulator app's launch timed out")
	errSimulatorTestTimeout   = errors.New("the simulator test timed out")
	errDeviceLaunchTimeout    = errors.New("the device app's launch timed out")
	errDeviceTestTimeout      = errors.New("the device test timed out")
	errAndroidNoMarkedResult  = errors.New("the Android log dump has no marked result")
)

type markedRunResult struct {
	code int
	err  error
}

// readAndroidMarkedRun watches the streaming log and periodically checks a
// fresh logcat dump. The stream can miss a completed run's exit mark while the
// device still retains it in logcat.
func readAndroidMarkedRun(ctx context.Context, lines io.Reader, token string, out io.Writer, d device, ended func() error, onStart func(), stop func()) (int, error) {
	// The stream can end before it delivers the result line of a run that
	// skipped: the device's log keeps that line, and what the stream wrote
	// says where the log resumes.
	var streamed bytes.Buffer
	out = io.MultiWriter(out, &streamed)
	result := make(chan markedRunResult, 1)
	go func() {
		code, err := readMarkedRun(lines, token, out, ended, onStart)
		result <- markedRunResult{code: code, err: err}
	}()
	ticker := time.NewTicker(2 * time.Second)
	defer ticker.Stop()
	for {
		select {
		case r := <-result:
			if !hasTestResult(streamed.String()) {
				supplementAndroidLog(token, streamed.String(), androidLogDump(ctx, d), out)
			}
			return r.code, r.err
		case <-ctx.Done():
			return -1, ctx.Err()
		case <-ticker.C:
			pollCtx, cancel := context.WithTimeout(context.Background(), time.Second)
			dump, _ := d.output(pollCtx, "logcat", "-d", "-v", "raw", "-s", "nsgo:I")
			cancel()
			if code, err, ok := readAndroidDumpMark(dump, token); ok {
				stop()
				<-result
				supplementAndroidLog(token, streamed.String(), dump, out)
				return code, err
			}
		}
	}
}

// androidLogDump reads the device's log, which keeps a run's lines after the
// stream ended without them.
func androidLogDump(ctx context.Context, d device) string {
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), time.Second)
	defer cancel()
	dump, _ := d.output(ctx, "logcat", "-d", "-v", "raw", "-s", "nsgo:I")
	return dump
}

// supplementAndroidLog writes to out the run's lines the stream did not
// deliver: the device's log hands a test's result line over after the exit
// mark that ended the stream.
func supplementAndroidLog(token, streamed, dump string, out io.Writer) {
	if hasTestResult(streamed) {
		return
	}
	io.WriteString(out, androidLogRest(token, streamed, dump))
}

// androidLogRest returns the lines of dump after those already streamed, in
// the form readMarkedRun writes: from the run's start mark, and without marks.
func androidLogRest(token, streamed, dump string) string {
	if !strings.Contains(dump, "nsgo-test-start "+token) && !strings.Contains(dump, "nsgo-test-exit "+token) {
		return ""
	}
	if i := strings.Index(dump, "nsgo-test-start "+token+"\n"); i >= 0 {
		dump = dump[i+len("nsgo-test-start "+token+"\n"):]
	}
	var lines strings.Builder
	for line := range strings.SplitSeq(strings.TrimSuffix(dump, "\n"), "\n") {
		line = strings.TrimRight(line, "\r")
		if strings.HasPrefix(line, "nsgo-test-start ") ||
			strings.HasPrefix(line, "nsgo-test-exit ") ||
			strings.HasPrefix(line, "nsgo-test-error ") {
			continue
		}
		lines.WriteString(line)
		lines.WriteByte('\n')
	}
	_, after, ok := strings.Cut(lines.String(), streamed)
	if !ok {
		return ""
	}
	return after
}

// hasTestResult reports whether out holds a result line that parseTestOutput reads.
func hasTestResult(out string) bool {
	for line := range strings.SplitSeq(out, "\n") {
		if testLine.MatchString(strings.TrimLeft(line, " \t")) {
			return true
		}
	}
	return false
}

func deviceLaunchError(ctx context.Context, what string, err error) error {
	if errors.Is(context.Cause(ctx), errDeviceLaunchTimeout) {
		return fmt.Errorf("launch %s: the test host did not start within %v", what, simulatorLaunchTimeout)
	}
	return fmt.Errorf("%s: %w", what, err)
}

type simulatorTest struct {
	udid, id      string
	binary        string        // the test binary inside the app, for a package that does not start the native host: it runs as a plain process through simctl spawn
	timeout       time.Duration // the test's own deadline, from the host's start mark; 0 for none
	launchTimeout time.Duration // the deadline for the host's start mark; 0 for simulatorLaunchTimeout
}

func (s simulatorTest) stop(ctx context.Context) {
	// A stalled CoreSimulator must not turn a test timeout into an unbounded wait during cleanup. The test's context may be cancelled.
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
	defer cancel()
	_ = run(ctx, "xcrun", "simctl", "terminate", s.udid, s.id)
}

// close ends the run: it stops the app and uninstalls the test build, whose ID is the test's own (testProject), so the app's installed build and its data stay as they were. A test that timed out stops the app alone, as later tests launch it again.
func (s simulatorTest) close(ctx context.Context) {
	s.stop(ctx)
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
	defer cancel()
	_ = run(ctx, "xcrun", "simctl", "uninstall", s.udid, s.id)
}

func (s simulatorTest) run(ctx context.Context, args, env []string, out io.Writer) (int, error) {
	if s.binary != "" {
		cmd := exec.CommandContext(ctx, "xcrun", append([]string{"simctl", "spawn", s.udid, s.binary}, args...)...)
		cmd.Env = os.Environ()
		for _, kv := range env {
			cmd.Env = append(cmd.Env, "SIMCTL_CHILD_"+kv)
		}
		cmd.Stdout, cmd.Stderr = out, out
		err := cmd.Run()
		if ctx.Err() != nil {
			return -1, testContextError(ctx, s.timeout)
		}
		if exit, ok := err.(*exec.ExitError); ok {
			return exit.ExitCode(), nil
		}
		if err != nil {
			return -1, err
		}
		return 0, nil
	}
	token := strconv.FormatInt(time.Now().UnixNano(), 36)
	launchTimeout := s.launchTimeout
	if launchTimeout <= 0 {
		launchTimeout = simulatorLaunchTimeout
	}
	// The launch and the test each have a deadline of their own: the launch's runs until the host's start mark, and the test's from there.
	runCtx, cancel := context.WithCancelCause(ctx)
	defer cancel(nil)
	launchTimer := time.AfterFunc(launchTimeout, func() { cancel(errSimulatorLaunchTimeout) })
	defer launchTimer.Stop()
	var testTimer *time.Timer
	cmd := exec.CommandContext(runCtx, "xcrun", append([]string{"simctl", "launch", "--console-pty",
		"--terminate-running-process", s.udid, s.id}, args...)...)
	cmd.Env = os.Environ()
	for _, kv := range env {
		cmd.Env = append(cmd.Env, "SIMCTL_CHILD_"+kv)
	}
	cmd.Env = append(cmd.Env, "SIMCTL_CHILD_NSGO_TEST_RUN="+token)
	logs, err := cmd.StdoutPipe()
	if err != nil {
		return -1, err
	}
	defer logs.Close()
	cmd.Stderr = cmd.Stdout
	if err := cmd.Start(); err != nil {
		return -1, err
	}
	var captured bytes.Buffer
	ended := false
	code, readErr := readMarkedRun(io.TeeReader(logs, &captured), token, out, func() error {
		ended = true
		return errors.New("the simulator app ended without its exit code")
	}, func() {
		launchTimer.Stop()
		if s.timeout > 0 && testTimer == nil {
			testTimer = time.AfterFunc(s.timeout, func() { cancel(errSimulatorTestTimeout) })
		}
	})
	launchTimer.Stop()
	if testTimer != nil {
		testTimer.Stop()
	}
	if !ended {
		// The host's result is final. CoreSimulator can keep its console bridge alive afterwards; it must not consume the test's deadline.
		cmd.Process.Kill()
	}
	waitErr := cmd.Wait()
	started := bytes.Contains(captured.Bytes(), []byte("nsgo-test-start "+token))
	if readErr != nil && !started {
		// readMarkedRun passes on only the run's own output; before the host started, the launcher's diagnostics are all there is.
		out.Write(captured.Bytes())
	}
	if ended && runCtx.Err() != nil {
		s.stop(ctx)
		switch cause := context.Cause(runCtx); {
		case errors.Is(cause, errSimulatorTestTimeout):
			return -1, timeoutError(s.timeout)
		case errors.Is(cause, errSimulatorLaunchTimeout):
			return -1, fmt.Errorf("launch simulator app: the test host did not start within %v", launchTimeout)
		}
		return -1, testContextError(ctx, s.timeout)
	}
	if ended && !started {
		if waitErr != nil {
			return -1, fmt.Errorf("launch simulator app: %w", waitErr)
		}
		return -1, errors.New("the simulator app ended before the test host started: TestMain must call nsgotest.Main")
	}
	// A fast app may report its result before simctl fails to attach, and a crashed one leaves no exit mark whatever simctl's status.
	return code, readErr
}

// iosDeviceCleanupTimeout bounds how long uninstalling the test build from an iPhone may take during cleanup.
const iosDeviceCleanupTimeout = 15 * time.Second

// iosDeviceTest runs tests in the test build installed on a physical iPhone under testProject's bundle ID and uninstalls that build when the run ends.
type iosDeviceTest struct {
	udid, name, id string
	timeout        time.Duration
	launchTimeout  time.Duration
	cleanupTimeout time.Duration
}

// close removes the test build installed under testProject's bundle ID so it does not stay on the phone beside the developer's own app; iOS terminates any running instance of it as part of uninstalling.
func (d iosDeviceTest) close(ctx context.Context) {
	timeout := d.cleanupTimeout
	if timeout <= 0 {
		timeout = iosDeviceCleanupTimeout
	}
	// The test's context may already be cancelled, and a stalled or disconnected device must not turn cleanup into an unbounded wait.
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), timeout)
	defer cancel()
	_ = run(ctx, "xcrun", "devicectl", "device", "uninstall", "app", "--device", d.udid, d.id)
}

func (d iosDeviceTest) run(ctx context.Context, args, env []string, out io.Writer) (int, error) {
	token := strconv.FormatInt(time.Now().UnixNano(), 36)
	launchTimeout := d.launchTimeout
	if launchTimeout <= 0 {
		launchTimeout = simulatorLaunchTimeout
	}
	runCtx, cancel := context.WithCancelCause(ctx)
	defer cancel(nil)
	launchTimer := time.AfterFunc(launchTimeout, func() { cancel(errDeviceLaunchTimeout) })
	defer launchTimer.Stop()
	// devicectl's console drops or stalls on a screenshot's few hundred kilobytes of chunks, so the test host saves each to a file in its container, which fetch copies back.
	env = append(slices.Clip(env), screenshotFileDirEnv+"="+iosScreenshotDir)
	cmd, logs, err := iosDeviceTestProcess(runCtx, d.udid, d.id, token, args, env)
	if err != nil {
		return -1, err
	}
	defer logs.Close()
	if err := cmd.Start(); err != nil {
		return -1, deviceLaunchError(runCtx, "app on "+d.name, err)
	}
	started := false
	var testTimer *time.Timer
	code, readErr := readMarkedRun(logs, token, out, func() error {
		if runCtx.Err() != nil {
			return runCtx.Err()
		}
		return fmt.Errorf("the app on %s ended without its exit code", d.name)
	}, func() {
		started = true
		launchTimer.Stop()
		if d.timeout > 0 {
			testTimer = time.AfterFunc(d.timeout, func() { cancel(errDeviceTestTimeout) })
		}
	})
	// The timers still bound an app that lingers after its marks, as devicectl returns only once it exits; on cancellation cmd.Cancel forwards an interrupt to the app and cmd.WaitDelay bounds the fallback kill.
	waitErr := cmd.Wait()
	launchTimer.Stop()
	if testTimer != nil {
		testTimer.Stop()
	}
	// A run that read its exit mark passed or failed on its own, even if a deadline fell just after.
	if readErr == nil {
		return code, nil
	}
	if runCtx.Err() != nil {
		switch cause := context.Cause(runCtx); {
		case errors.Is(cause, errDeviceTestTimeout):
			return -1, timeoutError(d.timeout)
		case errors.Is(cause, errDeviceLaunchTimeout):
			return -1, fmt.Errorf("launch app on %s: the test host did not start within %v", d.name, launchTimeout)
		}
		return -1, testContextError(ctx, d.timeout)
	}
	if !started && waitErr != nil {
		return -1, fmt.Errorf("launch app on %s: %w", d.name, waitErr)
	}
	return -1, readErr
}

// iosDeviceTestRunner signs the test build under testProject's bundle ID and installs it on an iPhone (-device's, else the only one connected), as nsgo dev -target ios does, and launches it with devicectl for each test, the test's environment as DEVICECTL_CHILD_ variables. devicectl bridges the app's standard output but not its exit code, so the test host marks this run's output and its code with the run's token.
func iosDeviceTestRunner(ctx context.Context, p *project, sys *appleOS, dir string, opts testOptions) (targetRunner, error) {
	test := testProject(p)
	device, err := selectIOSDevice(ctx, sys, opts.device)
	if err != nil {
		return targetRunner{}, err
	}
	team, err := iosTeam(ctx, opts.team)
	if err != nil {
		return targetRunner{}, err
	}
	app, err := buildIOSApp(ctx, test, sys, filepath.Join(dir, "app"), false)
	if err != nil {
		return targetRunner{}, err
	}
	if err := installOnIOSDevice(ctx, test, sys, app, filepath.Join(dir, "sign"), team, device); err != nil {
		return targetRunner{}, err
	}
	runner := iosDeviceTest{udid: device.UDID, name: device.Name, id: test.ID, timeout: opts.timeout, launchTimeout: simulatorLaunchTimeout}
	return targetRunner{
		run:            runner.run,
		close:          func() { runner.close(ctx) },
		timesFromStart: true,
		fetch:          func(file string) ([]byte, error) { return copyFromIOSContainer(ctx, device.UDID, test.ID, file) },
	}, nil
}

// iosScreenshotDir is where, in its container, a test host on an iPhone saves its screenshots: tmp, which iOS clears on its own.
const iosScreenshotDir = "tmp/nsgo-screenshots"

// copyFromIOSContainer reads file, a path relative to the app id's data container on the device, with devicectl.
func copyFromIOSContainer(ctx context.Context, device, id, file string) ([]byte, error) {
	if !filepath.IsLocal(file) {
		return nil, fmt.Errorf("%q is not a path inside the app's container", file)
	}
	dir, err := os.MkdirTemp("", "nsgo-screenshot-")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(dir)
	dst := filepath.Join(dir, "shot.png")
	// The device's connection can time out a transfer now and then, as it can any devicectl request; copying again is harmless.
	for attempt := range 3 {
		if attempt > 0 {
			select {
			case <-ctx.Done():
				return nil, ctx.Err()
			case <-time.After(time.Second):
			}
		}
		cmd := exec.CommandContext(ctx, "xcrun", "devicectl", "device", "copy", "from", "--device", device,
			"--domain-type", "appDataContainer", "--domain-identifier", id, "--source", file, "--destination", dst)
		out, runErr := cmd.CombinedOutput()
		if runErr == nil {
			return os.ReadFile(dst)
		}
		err = fmt.Errorf("%w: %s", runErr, strings.TrimSpace(string(out)))
	}
	return nil, err
}

// iosDeviceTestProcess connects both bridged app streams to the marked-run reader: Go writes panic diagnostics to stderr, including failures before the first test begins. Discarding stderr leaves only devicectl's exit status.
func iosDeviceTestProcess(ctx context.Context, device, id, token string, args, env []string) (*exec.Cmd, io.ReadCloser, error) {
	cmd := exec.CommandContext(ctx, "xcrun", append([]string{"devicectl", "device", "process", "launch", "--console",
		// After --, devicectl takes the test's flags, as -test.run, for the app's rather than its own.
		"--terminate-existing", "--device", device, id, "--"}, args...)...)
	// devicectl --console forwards catchable signals to the app on the phone, so an interrupt stops it cleanly before WaitDelay falls back to killing devicectl.
	cmd.Cancel = func() error { return cmd.Process.Signal(os.Interrupt) }
	cmd.WaitDelay = 2 * time.Second
	cmd.Env = append(os.Environ(), "DEVICECTL_CHILD_NSGO_TEST_RUN="+token)
	for _, kv := range env {
		cmd.Env = append(cmd.Env, "DEVICECTL_CHILD_"+kv)
	}
	logs, err := cmd.StdoutPipe()
	if err != nil {
		return nil, nil, err
	}
	cmd.Stderr = cmd.Stdout
	return cmd, logs, nil
}

// readMarkedRun copies to out the lines a test host writes between its run's start and exit marks, calls onStart, when it is not nil, at the start mark, and returns the code the exit mark gives, even with no start mark before it (preserving the lines written since the last prior mark), a marked runtime error even before the host starts, or ended's error when the lines end before it.
func readMarkedRun(lines io.Reader, token string, out io.Writer, ended func() error, onStart func()) (int, error) {
	sc := bufio.NewScanner(lines)
	sc.Buffer(make([]byte, 1<<16), 1<<22)
	started := false
	var preStart strings.Builder
	for sc.Scan() {
		line := strings.TrimRight(sc.Text(), "\r")
		switch {
		case strings.HasPrefix(line, "nsgo-test-error "+token+" "):
			return -1, errors.New(strings.TrimPrefix(line, "nsgo-test-error "+token+" "))
		case line == "nsgo-test-start "+token:
			started = true
			preStart.Reset()
			if onStart != nil {
				onStart()
			}
		// The exit mark bears this run's token, so it ends the run even when the device's log lost the start mark, as Android's has for a test that skipped or finished quickly.
		case strings.HasPrefix(line, "nsgo-test-exit "+token+" "):
			code, err := strconv.Atoi(strings.TrimPrefix(line, "nsgo-test-exit "+token+" "))
			if err != nil {
				return -1, fmt.Errorf("the test host's exit mark %q has no code", line)
			}
			if !started && preStart.Len() > 0 {
				io.WriteString(out, preStart.String())
			}
			return code, nil
		case !started:
			if strings.HasPrefix(line, "nsgo-test-start ") || strings.HasPrefix(line, "nsgo-test-exit ") || strings.HasPrefix(line, "nsgo-test-error ") {
				preStart.Reset()
				continue
			}
			preStart.WriteString(line)
			preStart.WriteByte('\n')
		default:
			io.WriteString(out, line+"\n")
		}
	}
	return -1, ended()
}

// androidTestRunner installs the test build on the device (-device's,
// else ANDROID_SERIAL's, else the only one connected) and starts its
// activity for each test, the test's arguments and environment in the
// intent; the app's output comes back through the device's log.
func androidTestRunner(ctx context.Context, p *project, dir string, opts testOptions) (targetRunner, error) {
	test := testProject(p)
	d, err := adbDevice(ctx, opts.device)
	if err != nil {
		return targetRunner{}, err
	}
	if err := d.prepareTestScreen(ctx); err != nil {
		return targetRunner{}, err
	}
	goarch, err := d.goarch(ctx)
	if err != nil {
		return targetRunner{}, err
	}
	apk, err := buildAndroidAPK(ctx, test, dir, goarch)
	if err != nil {
		return targetRunner{}, err
	}
	if err := d.run(ctx, "install", "-r", apk); err != nil {
		return targetRunner{}, err
	}
	return newAndroidTestRunner(ctx, d, test.ID, opts.timeout), nil
}

// androidScreenshotDir is where, in its private data directory, a test host on Android saves its screenshots: under cache, which Android clears on its own and run-as can read and remove between runs.
const androidScreenshotDir = "cache/nsgo-screenshots"

var androidCopyRetryDelay = time.Second

func newAndroidTestRunner(ctx context.Context, d device, id string, timeout time.Duration) targetRunner {
	stop := func(ctx context.Context) { d.run(ctx, "shell", "am", "force-stop", id) }
	return targetRunner{
		run: func(ctx context.Context, args, env []string, out io.Writer) (int, error) {
			runCtx, cancel := context.WithCancelCause(ctx)
			defer cancel(nil)
			launchTimer := time.AfterFunc(simulatorLaunchTimeout, func() { cancel(errDeviceLaunchTimeout) })
			defer launchTimer.Stop()
			if err := d.prepareTestScreen(runCtx); err != nil {
				return -1, deviceLaunchError(runCtx, "Android test app", err)
			}
			stop(runCtx)
			// Clear screenshots left by an earlier test or crashed run before starting this test; the current test's files stay until targetResult copies them after run returns.
			_ = clearAndroidScreenshots(runCtx, d, id)
			if err := d.run(runCtx, "logcat", "-c"); err != nil {
				return -1, deviceLaunchError(runCtx, "Android test app", err)
			}
			token := strconv.FormatInt(time.Now().UnixNano(), 36)
			payload, _ := json.Marshal(map[string]any{"args": args, "env": androidTestEnv(token, env)})
			cmd := exec.CommandContext(runCtx, d.adb, "-s", d.serial, "logcat", "-v", "raw", "-s", "nsgo:I")
			logs, err := cmd.StdoutPipe()
			if err != nil {
				return -1, err
			}
			if err := cmd.Start(); err != nil {
				return -1, deviceLaunchError(runCtx, "Android test app", err)
			}
			var captured bytes.Buffer
			defer func() {
				cmd.Process.Kill()
				cmd.Wait()
				stop(context.Background())
			}()
			if err := d.run(runCtx, "shell", "am", "start", "-S", "-n", id+androidComponent,
				"--es", "nsgo.test", base64.StdEncoding.EncodeToString(payload)); err != nil {
				if runCtx.Err() != nil {
					cmd.Process.Kill()
					cmd.Wait()
					androidTimeoutReport(out, token, captured.Bytes(), d)
				}
				return -1, deviceLaunchError(runCtx, "Android test app", err)
			}
			var testTimer *time.Timer
			code, readErr := readAndroidMarkedRun(runCtx, io.TeeReader(logs, &captured), token, out, d, func() error {
				if runCtx.Err() != nil {
					return runCtx.Err()
				}
				return errors.New("the device's log ended")
			}, func() {
				launchTimer.Stop()
				if timeout > 0 {
					testTimer = time.AfterFunc(timeout, func() { cancel(errDeviceTestTimeout) })
				}
			}, func() {
				cmd.Process.Kill()
				cmd.Wait()
			})
			launchTimer.Stop()
			if testTimer != nil {
				testTimer.Stop()
			}
			// A run that read its exit mark passed or failed on its own, even if a deadline fell just after.
			if readErr == nil {
				return code, nil
			}
			if runCtx.Err() != nil {
				cmd.Process.Kill()
				cmd.Wait()
				if code, resultErr, ok := androidTimeoutResult(out, token, captured.Bytes(), d); ok {
					return code, resultErr
				}
				switch cause := context.Cause(runCtx); {
				case errors.Is(cause, errDeviceTestTimeout):
					return -1, timeoutError(timeout)
				case errors.Is(cause, errDeviceLaunchTimeout):
					return -1, fmt.Errorf("launch Android test app: the test host did not start within %v", simulatorLaunchTimeout)
				}
				return -1, testContextError(ctx, timeout)
			}
			return -1, readErr
		},
		timesFromStart: true,
		fetch:          func(file string) ([]byte, error) { return copyFromAndroidContainer(ctx, d, id, file) },
		// Each test stops the app before and after it runs; the test build stays installed until the last test ends, then goes so it does not sit beside the app.
		close: func() {
			stop(context.Background())
			d.run(context.Background(), "uninstall", id)
		},
	}
}

// androidTestEnv builds the environment map for an Android test intent, setting NSGO_TEST_RUN and NSGO_TEST_SCREENSHOT_DIR so screenshots avoid logcat burst drops.
func androidTestEnv(token string, env []string) map[string]string {
	envMap := map[string]string{"NSGO_TEST_RUN": token}
	for _, kv := range env {
		k, v, _ := strings.Cut(kv, "=")
		envMap[k] = v
	}
	// Android's logd drops chunks from a large screenshot burst, so the test host saves each to a file in its container, which fetch copies back.
	envMap[screenshotFileDirEnv] = androidScreenshotDir
	return envMap
}

// clearAndroidScreenshots removes temporary screenshots from the test app's private cache directory before a test run.
func clearAndroidScreenshots(ctx context.Context, d device, id string) error {
	return d.run(ctx, "shell", "run-as", id, "rm", "-rf", androidScreenshotDir)
}

// isSafeAndroidContainerPath reports whether file is a local relative path safe to pass to adb exec-out run-as cat.
func isSafeAndroidContainerPath(file string) bool {
	if !filepath.IsLocal(file) || strings.HasPrefix(file, "-") {
		return false
	}
	return !strings.ContainsAny(file, "\\ \t\r\n'\"$`|&;<>()[]{}!*?~#")
}

// androidExecOutError detects remote command failures that adb exec-out writes onto stdout while exiting with code 0.
func androidExecOutError(out []byte) error {
	if len(out) == 0 {
		return errors.New("empty response from adb exec-out")
	}
	for _, prefix := range [][]byte{
		[]byte("run-as:"),
		[]byte("cat:"),
		[]byte("/system/bin/sh:"),
		[]byte("sh:"),
	} {
		if bytes.HasPrefix(out, prefix) {
			return errors.New(strings.TrimSpace(string(out)))
		}
	}
	return nil
}

// copyFromAndroidContainer reads file, a path relative to the debuggable app id's data directory on the device, with adb exec-out run-as.
func copyFromAndroidContainer(ctx context.Context, d device, id, file string) ([]byte, error) {
	if !isSafeAndroidContainerPath(file) {
		return nil, fmt.Errorf("%q is not a path inside the app's container", file)
	}
	var err error
	for attempt := range 3 {
		if attempt > 0 {
			select {
			case <-ctx.Done():
				return nil, ctx.Err()
			case <-time.After(androidCopyRetryDelay):
			}
		}
		cmd := exec.CommandContext(ctx, d.adb, "-s", d.serial, "exec-out", "run-as", id, "cat", file)
		var stderr bytes.Buffer
		cmd.Stderr = &stderr
		out, runErr := cmd.Output()
		if runErr == nil {
			if outErr := androidExecOutError(out); outErr == nil {
				return out, nil
			} else {
				err = outErr
				continue
			}
		}
		detail := strings.TrimSpace(stderr.String())
		if detail == "" {
			detail = strings.TrimSpace(string(out))
		}
		if detail != "" {
			err = fmt.Errorf("%w: %s", runErr, detail)
		} else {
			err = runErr
		}
	}
	return nil, err
}

const androidTimeoutLogTail = 128 << 10

// androidTimeoutReport captures the test's log before the runner clears it for the next test. The start mark distinguishes an app that never reached the host from a test that hung after it began.
func androidTimeoutReport(out io.Writer, token string, captured []byte, d device) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	dump, _ := d.output(ctx, "logcat", "-d", "-v", "raw", "-s", "nsgo:I")
	_, _, _ = readAndroidTimeoutResult(out, token, captured, dump)
}

func androidTimeoutResult(out io.Writer, token string, captured []byte, d device) (int, error, bool) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	dump, _ := d.output(ctx, "logcat", "-d", "-v", "raw", "-s", "nsgo:I")
	return readAndroidTimeoutResult(out, token, captured, dump)
}

func readAndroidTimeoutResult(out io.Writer, token string, captured []byte, dump string) (int, error, bool) {
	if dump == "" {
		dump = string(captured)
	}
	if code, err, ok := readAndroidDumpMark(dump, token); ok {
		return code, err, true
	}
	writeAndroidTimeoutReport(out, token, captured, dump)
	return -1, nil, false
}

func readAndroidDumpMark(dump, token string) (int, error, bool) {
	code, err := readMarkedRun(strings.NewReader(dump), token, io.Discard, func() error {
		return errAndroidNoMarkedResult
	}, nil)
	if errors.Is(err, errAndroidNoMarkedResult) {
		return -1, nil, false
	}
	return code, err, true
}

func writeAndroidTimeoutReport(out io.Writer, token string, captured []byte, dump string) {
	started := bytes.Contains(captured, []byte("nsgo-test-start "+token))
	if dump == "" {
		dump = string(captured)
	}
	lines := []byte(dump)
	if len(lines) > androidTimeoutLogTail {
		lines = lines[len(lines)-androidTimeoutLogTail:]
	}
	fmt.Fprintf(out, "nsgo: Android test timed out (host started: %t); last log lines:\n", started)
	if len(lines) > 0 {
		_, _ = out.Write(lines)
		if lines[len(lines)-1] != '\n' {
			_, _ = io.WriteString(out, "\n")
		}
	}
}
