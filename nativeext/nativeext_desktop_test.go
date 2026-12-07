//go:build (darwin && !ios) || (linux && !android && (amd64 || arm64)) || (windows && (amd64 || arm64))

package nativeext

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"
	"unsafe"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

// manualScheduler lets tests queue and deterministically step engine tasks.
type manualScheduler struct {
	mu       sync.Mutex
	queue    []func()
	disposed bool
	ran      int
}

func (s *manualScheduler) Post(fn func()) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.disposed {
		return false
	}
	s.queue = append(s.queue, fn)
	return true
}

func (s *manualScheduler) Disposed() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.disposed
}

func (s *manualScheduler) Drain() int {
	n := 0
	for {
		s.mu.Lock()
		if len(s.queue) == 0 {
			s.mu.Unlock()
			return n
		}
		fn := s.queue[0]
		s.queue = s.queue[1:]
		s.mu.Unlock()
		fn()
		s.mu.Lock()
		s.ran++
		s.mu.Unlock()
		n++
	}
}

func (s *manualScheduler) Pending() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return len(s.queue)
}

var (
	fixtureOnce sync.Once
	fixturePath string
	fixtureSHA  string
	fixtureErr  error
)

func buildFixtureLibrary(t *testing.T) (path, sha string) {
	t.Helper()
	fixtureOnce.Do(func() {
		dir, err := os.MkdirTemp("", "nsgo-nativeext-fixture-*")
		if err != nil {
			fixtureErr = err
			return
		}
		src, err := filepath.Abs(filepath.Join("testdata", "extfixture.c"))
		if err != nil {
			fixtureErr = err
			return
		}
		inc, err := filepath.Abs("include")
		if err != nil {
			fixtureErr = err
			return
		}
		_, format, ok := CurrentTarget()
		if !ok {
			fixtureErr = ErrUnsupported
			return
		}
		out := filepath.Join(dir, "libextfixture."+string(format))
		var cmd *exec.Cmd
		switch runtime.GOOS {
		case "darwin":
			cc, err := findCompiler("cc", "clang", "gcc")
			if err != nil {
				fixtureErr = err
				return
			}
			cmd = exec.Command(cc, "-shared", "-fPIC", "-Wall", "-Wextra", "-Werror", "-I"+inc, "-o", out, src, "-pthread")
		case "linux":
			cc, err := findCompiler("cc", "clang", "gcc")
			if err != nil {
				fixtureErr = err
				return
			}
			cmd = exec.Command(cc, "-shared", "-fPIC", "-Wall", "-Wextra", "-Werror", "-I"+inc, "-o", out, src, "-pthread")
		case "windows":
			if cc, err := findCompiler("clang", "gcc", "cc"); err == nil {
				cmd = exec.Command(cc, "-shared", "-I"+inc, "-o", out, src)
			} else if cl, err := exec.LookPath("cl"); err == nil {
				cmd = exec.Command(cl, "/nologo", "/LD", "/I"+inc, "/Fe:"+out, src)
				cmd.Dir = dir
			} else {
				fixtureErr = errors.New("no C compiler found on PATH")
				return
			}
		default:
			fixtureErr = ErrUnsupported
			return
		}
		if output, err := cmd.CombinedOutput(); err != nil {
			fixtureErr = fmt.Errorf("compile fixture: %v\n%s", err, output)
			return
		}
		sum, err := FileSHA256(out)
		if err != nil {
			fixtureErr = err
			return
		}
		fixturePath, fixtureSHA = out, sum
	})
	if fixtureErr != nil {
		if strings.Contains(fixtureErr.Error(), "no C compiler") {
			t.Skip(fixtureErr.Error())
		}
		t.Fatalf("buildFixtureLibrary: %v", fixtureErr)
	}
	return fixturePath, fixtureSHA
}

func findCompiler(names ...string) (string, error) {
	for _, n := range names {
		if p, err := exec.LookPath(n); err == nil {
			return p, nil
		}
	}
	return "", errors.New("no C compiler found on PATH")
}

func writeTestManifest(t *testing.T, libPath, sha, entry, unloadPolicy string, abiMajor, abiMinor uint32, reqCaps []string) string {
	t.Helper()
	target, format, ok := CurrentTarget()
	if !ok {
		t.Skip("desktop target required")
	}
	dir := t.TempDir()
	// Copy library into the manifest directory so relative paths work cleanly.
	dstRel := filepath.Join("lib", "ext."+string(format))
	dstAbs := filepath.Join(dir, dstRel)
	if err := os.MkdirAll(filepath.Dir(dstAbs), 0o755); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(libPath)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(dstAbs, data, 0o755); err != nil {
		t.Fatal(err)
	}
	var reqLines strings.Builder
	for _, c := range reqCaps {
		reqLines.WriteString("    - " + c + "\n")
	}
	if reqLines.Len() == 0 {
		reqLines.WriteString("    []\n")
	}
	if entry == "" {
		entry = DefaultEntrySymbol
	}
	if unloadPolicy == "" {
		unloadPolicy = string(UnloadResident)
	}
	shaLine := ""
	if sha != "" {
		shaLine = fmt.Sprintf("    sha256: %q\n", sha)
	}
	manifest := fmt.Sprintf(`schema_version: 1
id: com.nsgo.test.fixture
name: Fixture Extension
version: 1.0.0
abi:
  major: %d
  minor: %d
entry: %s
unload_policy: %s
capabilities:
  required:
%s  optional:
    - engine_post
    - host_service
    - resources
targets:
  %s:
    path: %s
    format: %s
%s    signature: "sig-test-v1"
`, abiMajor, abiMinor, entry, unloadPolicy, reqLines.String(), target, filepath.ToSlash(dstRel), format, shaLine)
	manifestPath := filepath.Join(dir, "nsgo-extension.yaml")
	if err := os.WriteFile(manifestPath, []byte(manifest), 0o600); err != nil {
		t.Fatal(err)
	}
	return manifestPath
}

func TestABILayoutMatchesCHeader(t *testing.T) {
	libPath, _ := buildFixtureLibrary(t)
	lib, err := openLibrary(libPath)
	if err != nil {
		t.Fatalf("openLibrary: %v", err)
	}
	fn, err := lookupSymbol(lib, "nsgo_test_layout")
	if err != nil {
		t.Fatalf("lookupSymbol(nsgo_test_layout): %v", err)
	}
	var got [16]uint64
	st := Status(int32(callNative(fn, uintptr(unsafe.Pointer(&got[0])), uintptr(len(got)))))
	runtime.KeepAlive(&got)
	if st != StatusOK {
		t.Fatalf("nsgo_test_layout returned %s", st)
	}
	want := [16]uint64{
		uint64(unsafe.Sizeof(cBytesV1{})),
		uint64(unsafe.Sizeof(cBufferV1{})),
		uint64(unsafe.Sizeof(cInvokeV1{})),
		uint64(unsafe.Sizeof(cHandshakeV1{})),
		uint64(unsafe.Sizeof(cHostV1{})),
		uint64(unsafe.Sizeof(cDescriptorV1{})),
		uint64(unsafe.Offsetof(cInvokeV1{}.callback)),
		uint64(unsafe.Offsetof(cInvokeV1{}.outHandle)),
		uint64(unsafe.Offsetof(cInvokeV1{}.output)),
		uint64(unsafe.Offsetof(cHostV1{}.hostHandle)),
		uint64(unsafe.Offsetof(cHostV1{}.fnLog)),
		uint64(unsafe.Offsetof(cHostV1{}.fnReleaseHandle)),
		uint64(unsafe.Offsetof(cDescriptorV1{}.id)),
		uint64(unsafe.Offsetof(cDescriptorV1{}.fnInitialize)),
		uint64(unsafe.Offsetof(cDescriptorV1{}.fnInvoke)),
		uint64(unsafe.Offsetof(cHandshakeV1{}.hostCapabilities)),
	}
	names := [16]string{
		"sizeof(bytes_v1)", "sizeof(buffer_v1)", "sizeof(invoke_v1)",
		"sizeof(handshake_v1)", "sizeof(host_v1)", "sizeof(descriptor_v1)",
		"offsetof(invoke_v1.callback)", "offsetof(invoke_v1.out_handle)", "offsetof(invoke_v1.output)",
		"offsetof(host_v1.host_handle)", "offsetof(host_v1.log)", "offsetof(host_v1.release_handle)",
		"offsetof(descriptor_v1.id)", "offsetof(descriptor_v1.initialize)", "offsetof(descriptor_v1.invoke)",
		"offsetof(handshake_v1.host_capabilities)",
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("%s: C=%d, Go=%d", names[i], got[i], want[i])
		}
	}
}

func TestPreLoadChecksAndIntegrityVerification(t *testing.T) {
	libPath, sha := buildFixtureLibrary(t)
	sched := &manualScheduler{}
	host := NewHost(nil, HostOptions{Scheduler: sched})

	t.Run("missing_sha256_and_verifier_rejected", func(t *testing.T) {
		mp := writeTestManifest(t, libPath, "", DefaultEntrySymbol, "", 1, 0, []string{"log"})
		if _, err := host.LoadManifest(context.Background(), mp, LoadOptions{}); !errors.Is(err, ErrIntegrityFailed) {
			t.Errorf("err = %v, want ErrIntegrityFailed", err)
		}
	})

	t.Run("wrong_sha256_rejected", func(t *testing.T) {
		mp := writeTestManifest(t, libPath, strings.Repeat("a", 64), DefaultEntrySymbol, "", 1, 0, []string{"log"})
		if _, err := host.LoadManifest(context.Background(), mp, LoadOptions{}); !errors.Is(err, ErrIntegrityFailed) {
			t.Errorf("err = %v, want ErrIntegrityFailed", err)
		}
	})

	t.Run("verifier_rejects_and_receives_metadata", func(t *testing.T) {
		mp := writeTestManifest(t, libPath, sha, DefaultEntrySymbol, "", 1, 0, []string{"log"})
		var seen VerificationInfo
		sentinel := errors.New("untrusted signer")
		_, err := host.LoadManifest(context.Background(), mp, LoadOptions{
			Verifier: func(_ context.Context, info VerificationInfo) error {
				seen = info
				return sentinel
			},
		})
		if !errors.Is(err, ErrIntegrityFailed) || !errors.Is(err, sentinel) {
			t.Fatalf("err = %v, want ErrIntegrityFailed wrapping sentinel", err)
		}
		if seen.SHA256 != sha || seen.Signature != "sig-test-v1" || seen.Manifest == nil || seen.Manifest.ID != "com.nsgo.test.fixture" {
			t.Errorf("unexpected VerificationInfo: %+v", seen)
		}
	})

	t.Run("manifest_abi_mismatch_before_load", func(t *testing.T) {
		mp := writeTestManifest(t, libPath, sha, DefaultEntrySymbol, "", 2, 0, []string{"log"})
		var abiErr *ABIMismatchError
		_, err := host.LoadManifest(context.Background(), mp, LoadOptions{})
		if !errors.Is(err, ErrABIMismatch) || !errors.As(err, &abiErr) {
			t.Fatalf("err = %v, want *ABIMismatchError", err)
		}
	})

	t.Run("manifest_capability_denied_before_load", func(t *testing.T) {
		mp := writeTestManifest(t, libPath, sha, DefaultEntrySymbol, "", 1, 0, []string{"log", "host_service"})
		var capErr *CapabilityError
		_, err := host.LoadManifest(context.Background(), mp, LoadOptions{AllowedCapabilities: CapLog})
		if !errors.Is(err, ErrCapabilityDenied) || !errors.As(err, &capErr) {
			t.Fatalf("err = %v, want *CapabilityError", err)
		}
		if capErr.Missing != CapHostService {
			t.Errorf("Missing = %s, want host_service", capErr.Missing)
		}
	})
}

func TestRuntimeABINegotiationFailures(t *testing.T) {
	libPath, sha := buildFixtureLibrary(t)
	sched := &manualScheduler{}
	host := NewHost(nil, HostOptions{Scheduler: sched, AllowUnload: true})

	cases := []struct {
		name   string
		entry  string
		caps   Capability
		wantIs error
	}{
		{"bad_major", "nsgo_test_entry_bad_major", CapAll, ErrABIMismatch},
		{"bad_minor", "nsgo_test_entry_bad_minor", CapAll, ErrABIMismatch},
		{"small_struct", "nsgo_test_entry_small_struct", CapAll, ErrABIMismatch},
		{"reject_handshake", "nsgo_test_entry_reject_handshake", CapAll, ErrABIMismatch},
		{"missing_id", "nsgo_test_entry_missing_id", CapAll, ErrInvalidDescriptor},
		{"missing_symbol", "nsgo_does_not_exist", CapAll, ErrNotFound},
		{"denied_capability", "nsgo_test_entry_extra_cap", CapLog, ErrCapabilityDenied},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := host.LoadBinary(context.Background(), libPath, LoadOptions{
				SHA256:              sha,
				EntrySymbol:         tc.entry,
				AllowedCapabilities: tc.caps,
				AllowUnload:         true,
			})
			if !errors.Is(err, tc.wantIs) {
				t.Errorf("LoadBinary(%s) err = %v, want %v", tc.entry, err, tc.wantIs)
			}
		})
	}

	t.Run("descriptor_demands_undeclared_manifest_capability", func(t *testing.T) {
		mp := writeTestManifest(t, libPath, sha, "nsgo_test_entry_extra_cap", string(UnloadAllow), 1, 0, []string{"log"})
		_, err := host.LoadManifest(context.Background(), mp, LoadOptions{AllowUnload: true})
		if !errors.Is(err, ErrInvalidDescriptor) {
			t.Errorf("err = %v, want ErrInvalidDescriptor", err)
		}
	})
}

func TestLifecycleResidentUnloadAndStaleHandleSafety(t *testing.T) {
	libPath, sha := buildFixtureLibrary(t)
	sched := &manualScheduler{}
	var logs []string
	host := NewHost(nil, HostOptions{
		Scheduler: sched,
		Log: func(extID string, level LogLevel, msg string) {
			logs = append(logs, fmt.Sprintf("%s:%s:%s", extID, level, msg))
		},
	})

	mp := writeTestManifest(t, libPath, sha, DefaultEntrySymbol, string(UnloadResident), 1, 0, []string{"log"})
	ext, err := host.LoadManifest(context.Background(), mp, LoadOptions{})
	if err != nil {
		t.Fatalf("LoadManifest: %v", err)
	}
	if st := ext.Status(); st.State != StateLoaded || !st.Resident || st.RestartRequired {
		t.Fatalf("initial status = %+v", st)
	}
	if err := ext.Activate(); !errors.Is(err, ErrInvalidState) {
		t.Errorf("Activate before Initialize err = %v, want ErrInvalidState", err)
	}
	if err := ext.Deactivate(); !errors.Is(err, ErrInvalidState) {
		t.Errorf("Deactivate before Activate err = %v, want ErrInvalidState", err)
	}

	if err := ext.Initialize([]byte("mode=prod")); err != nil {
		t.Fatalf("Initialize: %v", err)
	}
	if err := ext.Initialize(nil); !errors.Is(err, ErrInvalidState) {
		t.Errorf("second Initialize err = %v, want ErrInvalidState", err)
	}
	if err := ext.Activate(); err != nil {
		t.Fatalf("Activate: %v", err)
	}
	// Large buffer response (> 4096 bytes) triggers automatic ERR_BUFFER_TOO_SMALL retry.
	big, err := ext.Invoke("big_response", nil)
	if err != nil || len(big) != 10000 || big[0] != 'X' || big[9999] != 'X' {
		t.Fatalf("big_response = (len %d, err %v)", len(big), err)
	}

	// Deactivate and re-activate.
	if err := ext.Deactivate(); err != nil {
		t.Fatalf("Deactivate: %v", err)
	}
	if err := ext.Deactivate(); err != nil {
		t.Errorf("idempotent Deactivate err = %v", err)
	}
	if _, err := ext.Invoke("stats", nil); !errors.Is(err, ErrInvalidState) {
		t.Errorf("Invoke while deactivated err = %v, want ErrInvalidState", err)
	}
	if err := ext.Activate(); err != nil {
		t.Fatalf("re-Activate: %v", err)
	}
	statsBytes, err := ext.Invoke("stats", nil)
	if err != nil {
		t.Fatalf("Invoke(stats): %v", err)
	}
	stats := string(statsBytes)
	for _, want := range []string{"init=1", "act=2", "deact=1", "dest=0", "cfg=mode=prod"} {
		if !strings.Contains(stats, want) {
			t.Errorf("stats %q missing %q", stats, want)
		}
	}

	slot := uint64(ext.instance)
	lib := ext.lib

	// Close keeps resident module mapped because UnloadPolicy is resident and SafeUnload is false.
	if err := ext.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}
	st := ext.Status()
	if st.State != StateClosed || !st.Resident || st.Unloaded || !st.RestartRequired {
		t.Fatalf("post-Close resident status = %+v", st)
	}
	if !host.RestartRequired() {
		t.Error("host.RestartRequired() = false, want true")
	}
	if err := ext.Close(); err != nil {
		t.Errorf("idempotent Close err = %v", err)
	}

	// Verify destroy ran and calling saved host callbacks with invalidated handle fails safely.
	staleFn, err := lookupSymbol(lib, "nsgo_test_stale_host_call")
	if err != nil {
		t.Fatalf("lookupSymbol(nsgo_test_stale_host_call): %v", err)
	}
	var postStatus int32
	logStatus := Status(int32(callNative(staleFn, uintptr(slot), uintptr(unsafe.Pointer(&postStatus)))))
	runtime.KeepAlive(&postStatus)
	if logStatus != StatusInvalidHandle || Status(postStatus) != StatusInvalidHandle {
		t.Errorf("stale host call statuses = (log=%s, post=%s), want invalid_handle", logStatus, Status(postStatus))
	}

	// Verify opt-in safe unload when host, load options, manifest, and extension flag all agree.
	unloadHost := NewHost(nil, HostOptions{Scheduler: sched, AllowUnload: true})
	unloadMP := writeTestManifest(t, libPath, sha, "nsgo_test_entry_safe_unload", string(UnloadAllow), 1, 0, []string{"log"})
	uExt, err := unloadHost.LoadManifest(context.Background(), unloadMP, LoadOptions{AllowUnload: true})
	if err != nil {
		t.Fatalf("LoadManifest(safe_unload): %v", err)
	}
	if err := uExt.Initialize(nil); err != nil {
		t.Fatalf("Initialize(safe_unload): %v", err)
	}
	if err := uExt.Close(); err != nil {
		t.Fatalf("Close(safe_unload): %v", err)
	}
	ust := uExt.Status()
	if ust.State != StateClosed || ust.Resident || !ust.Unloaded || ust.RestartRequired {
		t.Fatalf("post-Close safe-unload status = %+v", ust)
	}
	if unloadHost.RestartRequired() {
		t.Error("unloadHost.RestartRequired() = true, want false")
	}
	if len(logs) == 0 {
		t.Error("expected extension log entries during activation")
	}
}

func TestHandleOwnershipAndCrossExtensionIsolation(t *testing.T) {
	libPath, sha := buildFixtureLibrary(t)
	sched := &manualScheduler{}
	host := NewHost(nil, HostOptions{Scheduler: sched})

	extA, err := host.LoadBinary(context.Background(), libPath, LoadOptions{SHA256: sha})
	if err != nil {
		t.Fatalf("load extA: %v", err)
	}
	extB, err := host.LoadBinary(context.Background(), libPath, LoadOptions{SHA256: sha})
	if err != nil {
		t.Fatalf("load extB: %v", err)
	}
	for _, e := range []*Extension{extA, extB} {
		if err := e.Initialize(nil); err != nil {
			t.Fatal(err)
		}
		if err := e.Activate(); err != nil {
			t.Fatal(err)
		}
	}

	h1Bytes, err := extA.Invoke("create_resource", nil)
	if err != nil {
		t.Fatalf("create_resource 1: %v", err)
	}
	h2Bytes, err := extA.Invoke("create_resource", nil)
	if err != nil {
		t.Fatalf("create_resource 2: %v", err)
	}
	h1, err := strconv.ParseUint(string(h1Bytes), 10, 64)
	if err != nil || h1 == 0 {
		t.Fatalf("invalid handle 1: %q (%v)", h1Bytes, err)
	}
	h2, err := strconv.ParseUint(string(h2Bytes), 10, 64)
	if err != nil || h2 == 0 || h2 == h1 {
		t.Fatalf("invalid handle 2: %q (%v)", h2Bytes, err)
	}

	// Extension B cannot release Extension A's handle.
	if _, err := extB.Invoke("release_handle", h1Bytes); !errors.Is(err, ErrInvalidHandle) {
		t.Errorf("cross-extension release_handle err = %v, want ErrInvalidHandle", err)
	}
	// Extension A releases h1 explicitly; second release fails with ErrInvalidHandle.
	if _, err := extA.Invoke("release_handle", h1Bytes); err != nil {
		t.Fatalf("explicit release_handle(h1): %v", err)
	}
	if _, err := extA.Invoke("release_handle", h1Bytes); !errors.Is(err, ErrInvalidHandle) {
		t.Errorf("double release_handle(h1) err = %v, want ErrInvalidHandle", err)
	}

	// Deactivate automatically releases remaining handle h2.
	slotA := uint64(extA.instance)
	libA := extA.lib
	if err := extA.Deactivate(); err != nil {
		t.Fatalf("Deactivate extA: %v", err)
	}
	countersFn, err := lookupSymbol(libA, "nsgo_test_counters")
	if err != nil {
		t.Fatal(err)
	}
	var counts [8]int32
	callNative(countersFn, uintptr(slotA), uintptr(unsafe.Pointer(&counts[0])), uintptr(len(counts)))
	runtime.KeepAlive(&counts)
	if counts[7] != 2 {
		t.Errorf("release_count = %d, want 2 (1 explicit + 1 automatic on deactivate)", counts[7])
	}
	_ = host.Close()
}

func TestTaskSchedulingCancellationAndErrorMapping(t *testing.T) {
	libPath, sha := buildFixtureLibrary(t)
	sched := &manualScheduler{}
	host := NewHost(nil, HostOptions{Scheduler: sched})

	if err := host.RegisterService("test.errors", "busy", ServiceOptions{}, func(_ *ServiceContext, _ ServiceRequest) ([]byte, error) {
		return nil, ErrBusy
	}); err != nil {
		t.Fatal(err)
	}

	ext, err := host.LoadBinary(context.Background(), libPath, LoadOptions{SHA256: sha})
	if err != nil {
		t.Fatal(err)
	}
	if err := ext.Initialize(nil); err != nil {
		t.Fatal(err)
	}
	if err := ext.Activate(); err != nil {
		t.Fatal(err)
	}

	// Host error mapping across ABI.
	if _, err := ext.Invoke("call_host_error", []byte("busy")); !errors.Is(err, ErrBusy) {
		t.Errorf("call_host_error(busy) = %v, want ErrBusy", err)
	}
	if _, err := ext.Invoke("call_host_error", []byte("unknown")); !errors.Is(err, ErrNotFound) {
		t.Errorf("call_host_error(unknown) = %v, want ErrNotFound", err)
	}

	// Explicit task cancellation before scheduler drains.
	tid1, err := ext.Invoke("post_task", []byte("N"))
	if err != nil {
		t.Fatalf("post_task 1: %v", err)
	}
	if _, err := ext.Invoke("cancel_task", tid1); err != nil {
		t.Fatalf("cancel_task 1: %v", err)
	}
	if _, err := ext.Invoke("cancel_task", tid1); !errors.Is(err, ErrNotFound) {
		t.Errorf("second cancel_task err = %v, want ErrNotFound", err)
	}

	// Normal task execution when scheduler drains.
	if _, err := ext.Invoke("post_task", []byte("N")); err != nil {
		t.Fatalf("post_task 2: %v", err)
	}
	sched.Drain()

	// Queued task drained with ERR_CANCELLED on Deactivate.
	if _, err := ext.Invoke("post_task", []byte("N")); err != nil {
		t.Fatalf("post_task 3: %v", err)
	}
	slot := uint64(ext.instance)
	lib := ext.lib
	if err := ext.Deactivate(); err != nil {
		t.Fatalf("Deactivate: %v", err)
	}
	// Draining scheduler after Deactivate must be a safe no-op (task already drained).
	sched.Drain()

	countersFn, err := lookupSymbol(lib, "nsgo_test_counters")
	if err != nil {
		t.Fatal(err)
	}
	var counts [8]int32
	callNative(countersFn, uintptr(slot), uintptr(unsafe.Pointer(&counts[0])), uintptr(len(counts)))
	runtime.KeepAlive(&counts)
	if counts[4] != 1 || counts[5] != 1 || counts[6] != 0 {
		t.Errorf("task counts (ok=%d, cancelled=%d, disposed=%d), want (1, 1, 0)", counts[4], counts[5], counts[6])
	}
	_ = host.Close()
}

func TestEngineGoroutineCallbacksAndScopeDisposalWithNSGoTest(t *testing.T) {
	libPath, sha := buildFixtureLibrary(t)

	var (
		host          *Host
		ext           *Extension
		cmdCallback   *Callback
		cmdReleased   bool
		cardReleased  bool
		bgEventDone   = make(chan string, 2)
		bgInvokeDone  = make(chan string, 2)
		tsServiceDone = make(chan string, 2)
		lastCardTitle *core.Signal[string]
		lastCmdResult *core.Signal[string]
		engineSignal  *core.Signal[string]
		loadErr       error
	)

	root := func(cx *core.Scope) core.Node {
		lastCardTitle = core.NewSignal(cx, "none")
		lastCmdResult = core.NewSignal(cx, "none")
		engineSignal = core.NewSignal(cx, "waiting")

		host = NewHost(cx, HostOptions{})
		_ = host.RegisterService("app.commands", "register", ServiceOptions{}, func(sctx *ServiceContext, req ServiceRequest) ([]byte, error) {
			_, cb, err := sctx.BindHandle(func() {
				cmdReleased = true
			})
			if err != nil {
				return nil, err
			}
			cmdCallback = cb
			return []byte("registered"), nil
		})
		_ = host.RegisterService("app.ui", "register_card", ServiceOptions{}, func(sctx *ServiceContext, req ServiceRequest) ([]byte, error) {
			if _, _, err := sctx.BindHandle(func() {
				cardReleased = true
				lastCardTitle.Set("removed")
			}); err != nil {
				return nil, err
			}
			lastCardTitle.Set(string(req.Payload))
			return []byte("ok"), nil
		})
		_ = host.RegisterService("test.events", "task_ran", ServiceOptions{}, func(_ *ServiceContext, req ServiceRequest) ([]byte, error) {
			// Mutates a core.Signal, which is only safe on the engine goroutine.
			engineSignal.Set(string(req.Payload))
			bgEventDone <- string(req.Payload)
			return nil, nil
		})
		_ = host.RegisterService("test.engine", "echo", ServiceOptions{}, func(_ *ServiceContext, req ServiceRequest) ([]byte, error) {
			reply := "engine:" + string(req.Payload)
			engineSignal.Set(reply)
			bgInvokeDone <- reply
			return []byte(reply), nil
		})
		_ = host.RegisterService("test.concurrent", "ping", ServiceOptions{ThreadSafe: true}, func(_ *ServiceContext, req ServiceRequest) ([]byte, error) {
			tsServiceDone <- string(req.Payload)
			return []byte("pong"), nil
		})

		ext, loadErr = host.LoadBinary(context.Background(), libPath, LoadOptions{SHA256: sha})
		if loadErr == nil {
			loadErr = ext.Initialize([]byte("scope=test"))
		}
		if loadErr == nil {
			loadErr = ext.Activate()
		}
		return core.View{
			Children: []core.Node{
				core.Text{TestID: "card", ContentFunc: func() string { return lastCardTitle.Get() }},
				core.Text{TestID: "cmd", ContentFunc: func() string { return lastCmdResult.Get() }},
				core.Text{TestID: "engine", ContentFunc: func() string { return engineSignal.Get() }},
			},
		}
	}

	app := nsgotest.Start(t, root)
	if loadErr != nil {
		t.Fatalf("load/init/activate in root: %v", loadErr)
	}
	if !strings.Contains(app.Find("id:card").Text, "Fixture Card") {
		t.Fatalf("card text = %q, want Fixture Card", app.Find("id:card").Text)
	}
	if cmdCallback == nil {
		t.Fatal("command callback was not registered")
	}

	// Execute extension command callback on engine goroutine via PostTest.
	app.PostTest(func() {
		out, err := cmdCallback.Invoke([]byte("world"))
		if err != nil {
			t.Errorf("cmdCallback.Invoke: %v", err)
			return
		}
		lastCmdResult.Set(string(out))
	})
	app.Settle()
	if got := app.Find("id:cmd").Text; got != "cmd:world" {
		t.Fatalf("cmd text = %q, want cmd:world", got)
	}

	// Background C OS thread posts an engine task AND calls a ThreadSafe host service.
	app.PostTest(func() {
		if _, err := ext.Invoke("bg_post", nil); err != nil {
			t.Errorf("Invoke(bg_post): %v", err)
		}
	})
	app.Settle()
	select {
	case got := <-tsServiceDone:
		if got != "bg" {
			t.Errorf("threadsafe service payload = %q, want bg", got)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("timed out waiting for ThreadSafe host service call from background C thread")
	}
	waitChan := func(ch <-chan string, label string) string {
		deadline := time.Now().Add(3 * time.Second)
		for time.Now().Before(deadline) {
			app.Settle()
			select {
			case v := <-ch:
				return v
			default:
				time.Sleep(5 * time.Millisecond)
			}
		}
		t.Fatalf("timed out waiting for %s", label)
		return ""
	}
	if got := waitChan(bgEventDone, "post_engine task scheduled from background C thread"); got != "from_engine_task" {
		t.Errorf("engine task payload = %q, want from_engine_task", got)
	}
	app.Settle()
	if got := app.Find("id:engine").Text; got != "from_engine_task" {
		t.Errorf("engine text = %q, want from_engine_task", got)
	}

	// Detached background C OS thread calls an engine-bound host service and receives reply.
	app.PostTest(func() {
		if _, err := ext.Invoke("bg_invoke_detached", nil); err != nil {
			t.Errorf("Invoke(bg_invoke_detached): %v", err)
		}
	})
	app.Settle()
	if got := waitChan(bgInvokeDone, "background C thread engine-bound invoke_host"); got != "engine:from-bg" {
		t.Errorf("bg engine invoke = %q, want engine:from-bg", got)
	}

	// Wait briefly for the detached thread to record bg_invoke_status, then verify.
	deadline := time.Now().Add(3 * time.Second)
	var bgStatus string
	for time.Now().Before(deadline) {
		app.PostTest(func() {
			b, err := ext.Invoke("bg_status", nil)
			if err == nil {
				bgStatus = string(b)
			}
		})
		app.Settle()
		if strings.Contains(bgStatus, "reply=engine:from-bg") {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	if !strings.Contains(bgStatus, "log=0;post=0;ts=0;inv=0;reply=engine:from-bg") {
		t.Errorf("bg_status = %q, want all OK with reply=engine:from-bg", bgStatus)
	}

	// Explicit deactivation releases command and UI card handles on the engine goroutine.
	app.PostTest(func() {
		if err := ext.Deactivate(); err != nil {
			t.Errorf("Deactivate: %v", err)
		}
	})
	app.Settle()
	if !cmdReleased || !cardReleased {
		t.Errorf("releases on deactivate = (cmd=%t, card=%t), want (true, true)", cmdReleased, cardReleased)
	}
	if got := app.Find("id:card").Text; got != "removed" {
		t.Errorf("card text after deactivate = %q, want removed", got)
	}
	if _, err := cmdCallback.Invoke([]byte("after")); !errors.Is(err, ErrInvalidState) {
		t.Errorf("cmdCallback.Invoke after deactivate err = %v, want ErrInvalidState", err)
	}
}

func TestRuntimeCapabilityEnforcement(t *testing.T) {
	libPath, sha := buildFixtureLibrary(t)
	sched := &manualScheduler{}
	host := NewHost(nil, HostOptions{Scheduler: sched})

	// Grant ONLY CapLog: post_engine, create_resource, and invoke_host must fail with ErrCapabilityDenied.
	ext, err := host.LoadBinary(context.Background(), libPath, LoadOptions{
		SHA256:              sha,
		AllowedCapabilities: CapLog,
	})
	if err != nil {
		t.Fatalf("LoadBinary(CapLog): %v", err)
	}
	if err := ext.Initialize(nil); err != nil {
		t.Fatal(err)
	}
	if err := ext.Activate(); err != nil {
		t.Fatal(err)
	}
	if _, err := ext.Invoke("try_log", nil); err != nil {
		t.Errorf("try_log with CapLog err = %v", err)
	}
	if _, err := ext.Invoke("post_task", []byte("N")); !errors.Is(err, ErrCapabilityDenied) {
		t.Errorf("post_task without CapEnginePost err = %v, want ErrCapabilityDenied", err)
	}
	if _, err := ext.Invoke("create_resource", nil); !errors.Is(err, ErrCapabilityDenied) {
		t.Errorf("create_resource without CapResources err = %v, want ErrCapabilityDenied", err)
	}
	if _, err := ext.Invoke("call_host_error", []byte("any")); !errors.Is(err, ErrCapabilityDenied) {
		t.Errorf("invoke_host without CapHostService err = %v, want ErrCapabilityDenied", err)
	}
	_ = host.Close()
}

func TestScopeDisposalDrainsPendingTasksAndClosesExtension(t *testing.T) {
	libPath, sha := buildFixtureLibrary(t)
	sched := &manualScheduler{}
	host := NewHost(nil, HostOptions{Scheduler: sched})

	ext, err := host.LoadBinary(context.Background(), libPath, LoadOptions{SHA256: sha})
	if err != nil {
		t.Fatal(err)
	}
	if err := ext.Initialize(nil); err != nil {
		t.Fatal(err)
	}
	if err := ext.Activate(); err != nil {
		t.Fatal(err)
	}
	// Queue a task that will remain pending when the host/scope disposes.
	if _, err := ext.Invoke("post_task", []byte("N")); err != nil {
		t.Fatalf("post_task: %v", err)
	}
	slot := uint64(ext.instance)
	lib := ext.lib

	// Simulate scope disposal cleanup.
	if err := host.dispose(); err != nil {
		t.Fatalf("host.dispose: %v", err)
	}
	if st := ext.Status(); st.State != StateClosed || !st.Resident || !st.RestartRequired {
		t.Errorf("status after dispose = %+v", st)
	}

	countersFn, err := lookupSymbol(lib, "nsgo_test_counters")
	if err != nil {
		t.Fatal(err)
	}
	var counts [8]int32
	callNative(countersFn, uintptr(slot), uintptr(unsafe.Pointer(&counts[0])), uintptr(len(counts)))
	runtime.KeepAlive(&counts)
	// counts[3]=destroy_count, counts[6]=task_disposed_count
	if counts[3] != 1 || counts[6] != 1 {
		t.Errorf("post-dispose counters: destroy=%d, disposed_tasks=%d, want (1, 1)", counts[3], counts[6])
	}
}
