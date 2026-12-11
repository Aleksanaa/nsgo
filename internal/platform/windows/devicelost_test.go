//go:build windows

package windows

import (
	"slices"
	"syscall"
	"testing"
	"time"
	"unsafe"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

type fakeLostCOM struct {
	vtbl *[128]uintptr
	name string
	log  *[]string

	presentHR     uintptr
	present1HR    uintptr
	presentCalls  int
	present1Calls int
}

var fakeLostCOMVtbl = [128]uintptr{
	comRelease: syscall.NewCallback(func(f *fakeLostCOM) uintptr {
		if f.log != nil {
			*f.log = append(*f.log, "release:"+f.name)
		}
		return 0
	}),
	dcompCommit: syscall.NewCallback(func(f *fakeLostCOM) uintptr {
		if f.log != nil {
			*f.log = append(*f.log, "commit:"+f.name)
		}
		return 0
	}),
	swapPresent: syscall.NewCallback(func(f *fakeLostCOM, sync, flags uintptr) uintptr {
		f.presentCalls++
		return f.presentHR
	}),
	visualSetContent: syscall.NewCallback(func(f *fakeLostCOM, content uintptr) uintptr {
		if f.log != nil {
			if content == 0 {
				*f.log = append(*f.log, "clearContent:"+f.name)
			} else {
				*f.log = append(*f.log, "setContent:"+f.name)
			}
		}
		return 0
	}),
	swapPresent1: syscall.NewCallback(func(f *fakeLostCOM, sync, flags, params uintptr) uintptr {
		f.present1Calls++
		return f.present1HR
	}),
}

func newFakeLostCOM(name string, log *[]string) (*fakeLostCOM, *comObject) {
	f := &fakeLostCOM{vtbl: &fakeLostCOMVtbl, name: name, log: log}
	return f, (*comObject)(unsafe.Pointer(f))
}

func saveDeviceLostGlobals(t *testing.T) {
	t.Helper()
	origWindows := windows
	origMainGfx := mainGfx
	origGen := gfxGeneration
	origRecovery := gfxRecovery
	origSetTimer := setTimerFn
	origKillTimer := killTimerFn
	origInvalidate := invalidateRectFn
	origNow := deviceLostNowFn
	origDeviceLost := deviceLostFn
	origGPU := gpus.Load()
	origDestroy := destroyWindowFn
	origPostQuit := postQuitMessageFn
	origUIADisconnect := uiaDisconnectHwndFn
	t.Cleanup(func() {
		windows = origWindows
		mainGfx = origMainGfx
		gfxGeneration = origGen
		gfxRecovery = origRecovery
		setTimerFn = origSetTimer
		killTimerFn = origKillTimer
		invalidateRectFn = origInvalidate
		deviceLostNowFn = origNow
		deviceLostFn = origDeviceLost
		gpus.Store(origGPU)
		destroyWindowFn = origDestroy
		postQuitMessageFn = origPostQuit
		uiaDisconnectHwndFn = origUIADisconnect
	})
	windows = map[uintptr]*window{}
	gfxRecovery = deviceLostBackoff{}
	gpus.Store(nil)
}

func TestDeviceLostMultiWindowTeardownAndRedrawOrder(t *testing.T) {
	saveDeviceLostGlobals(t)

	var log []string
	var invalidated []uintptr
	var notifyHRs []uint32
	var recovered []uintptr

	now := time.Unix(1_700_000_000, 0)
	deviceLostNowFn = func() time.Time { return now }
	setTimerFn = func(hwnd, id, elapse uintptr) uintptr {
		t.Errorf("unexpected SetTimer(%d, %d, %d) on first device loss", hwnd, id, elapse)
		return 1
	}
	killTimerFn = func(hwnd, id uintptr) {}
	invalidateRectFn = func(hwnd uintptr) {
		invalidated = append(invalidated, hwnd)
		log = append(log, "invalidate:"+string(rune('0'+hwnd/100)))
	}
	mainGfx = &gfx{releaseCanvasShade: func() { log = append(log, "release:mainGfx") }}
	startGen := gfxGeneration
	deviceLostFn = func() {
		log = append(log, "deviceLost:begin")
		deviceLost()
		log = append(log, "deviceLost:end")
	}
	gpus.Store(&gpuOps{
		notifyLost: func(w *window, hr uint32, _ string) {
			notifyHRs = append(notifyHRs, hr)
			log = append(log, "gpuNotifyLost:"+string(rune('0'+w.hwnd/100)))
		},
		recover: func(w *window) {
			recovered = append(recovered, w.hwnd)
		},
	})

	makeComp := func(tag string, w *window) *composition {
		_, base := newFakeLostCOM(tag+".base", &log)
		_, dev := newFakeLostCOM(tag+".dcomp", &log)
		_, layerVis := newFakeLostCOM(tag+".layerVis", &log)
		_, layerSwap := newFakeLostCOM(tag+".layerSwap", &log)
		_, layerTgt := newFakeLostCOM(tag+".layerTgt", &log)
		_, baseSwap := newFakeLostCOM(tag+".baseSwapRef", &log)
		return &composition{
			w:        w,
			device:   dev,
			base:     base,
			baseSwap: baseSwap,
			layers: []*layer{{
				visual:     layerVis,
				swap:       layerSwap,
				target:     layerTgt,
				generation: startGen,
			}},
		}
	}
	makeSwap := func(tag string) *swapChain {
		_, s := newFakeLostCOM(tag+".swap", &log)
		_, tgt := newFakeLostCOM(tag+".target", &log)
		return &swapChain{swap: s, target: tgt, generation: startGen}
	}
	makePopup := func(tag string, w *window) *overlayPopup {
		_, vis := newFakeLostCOM(tag+".popupVis", &log)
		_, dev := newFakeLostCOM(tag+".popupDcomp", &log)
		return &overlayPopup{
			w:      w,
			hwnd:   w.hwnd + 1,
			visual: vis,
			device: dev,
			swap:   makeSwap(tag + ".popup"),
		}
	}

	w1 := &window{hwnd: 100, primary: true}
	w1.swap = makeSwap("w1")
	w1.composition = makeComp("w1", w1)
	p1 := makePopup("w1", w1)
	w1.overlayPopups = []*overlayPopup{p1}

	w2 := &window{hwnd: 200, hostWindow: w1, kind: driver.SurfaceWindow}
	w2.swap = makeSwap("w2")
	w2.composition = makeComp("w2", w2)
	p2 := makePopup("w2", w2)
	w2.overlayPopups = []*overlayPopup{p2}

	tray := &window{hwnd: 300, hostWindow: w1, kind: driver.SurfaceTrayIcon, trayID: 1}
	closing := &window{hwnd: 400, hostWindow: w1, kind: driver.SurfacePanel, destroying: true}
	closing.swap = makeSwap("w4")

	for _, w := range []*window{w1, w2, tray, closing} {
		windows[w.hwnd] = w
	}

	// Trigger device loss from w1 with DXGI_ERROR_DEVICE_HUNG.
	w1.lostHR(dxgiHRErrDeviceHung)

	if mainGfx != nil {
		t.Fatal("mainGfx remained non-nil after lostHR")
	}
	if gfxGeneration != startGen+1 {
		t.Fatalf("gfxGeneration = %d, want %d", gfxGeneration, startGen+1)
	}

	// Every window and popup must have released its swap chain and detached composition.
	for name, w := range map[string]*window{"w1": w1, "w2": w2, "closing": closing} {
		if w.swap != nil {
			t.Errorf("%s.swap was not released and cleared", name)
		}
	}
	for name, p := range map[string]*overlayPopup{"p1": p1, "p2": p2} {
		if p.swap != nil {
			t.Errorf("%s.swap was not released and cleared", name)
		}
	}
	for name, c := range map[string]*composition{"w1": w1.composition, "w2": w2.composition} {
		if c.baseSwap != nil || !c.dirty {
			t.Errorf("%s.composition not marked lost: baseSwap=%v dirty=%v", name, c.baseSwap, c.dirty)
		}
		if c.layers[0].swap != nil || c.layers[0].target != nil {
			t.Errorf("%s.composition layer swap/target still held", name)
		}
	}

	// Verify strict ordering: all GPU notifyLost, composition detach/release,
	// popup detach/release, and window swapchain releases happen BEFORE deviceLost:begin,
	// and invalidations happen AFTER deviceLost:end.
	devBegin := slices.Index(log, "deviceLost:begin")
	devEnd := slices.Index(log, "deviceLost:end")
	if devBegin < 0 || devEnd < devBegin {
		t.Fatalf("missing deviceLost markers in log: %v", log)
	}
	mustBefore := []string{
		"gpuNotifyLost:1", "gpuNotifyLost:2", "gpuNotifyLost:3", "gpuNotifyLost:4",
		"clearContent:w1.layerVis", "release:w1.layerTgt", "release:w1.layerSwap", "clearContent:w1.base", "commit:w1.dcomp",
		"clearContent:w1.popupVis", "commit:w1.popupDcomp", "release:w1.popup.target", "release:w1.popup.swap",
		"release:w1.target", "release:w1.swap",
		"clearContent:w2.layerVis", "release:w2.layerTgt", "release:w2.layerSwap", "clearContent:w2.base", "commit:w2.dcomp",
		"clearContent:w2.popupVis", "commit:w2.popupDcomp", "release:w2.popup.target", "release:w2.popup.swap",
		"release:w2.target", "release:w2.swap",
		"release:w4.target", "release:w4.swap",
	}
	for _, ev := range mustBefore {
		idx := slices.Index(log, ev)
		if idx < 0 || idx > devBegin {
			t.Errorf("event %q at index %d, want before deviceLost:begin (%d)\nlog: %v", ev, idx, devBegin, log)
		}
	}
	for _, ev := range []string{"invalidate:1", "invalidate:2"} {
		idx := slices.Index(log, ev)
		if idx < 0 || idx < devEnd {
			t.Errorf("event %q at index %d, want after deviceLost:end (%d)\nlog: %v", ev, idx, devEnd, log)
		}
	}

	if !slices.Equal(invalidated, []uintptr{100, 200}) {
		t.Fatalf("invalidated = %v, want [100 200]", invalidated)
	}
	if !w1.damage.whole || !w2.damage.whole || !tray.damage.whole {
		t.Errorf("damage.whole flags = w1:%v w2:%v tray:%v, want all true", w1.damage.whole, w2.damage.whole, tray.damage.whole)
	}
	if !tray.trayDrawPending {
		t.Error("tray surface was not queued to redraw")
	}
	if closing.damage.whole {
		t.Error("destroying window was scheduled for redraw")
	}
	if !slices.Equal(notifyHRs, []uint32{dxgiHRErrDeviceHung, dxgiHRErrDeviceHung, dxgiHRErrDeviceHung, dxgiHRErrDeviceHung}) {
		t.Errorf("notifyHRs = %x, want four DXGI_ERROR_DEVICE_HUNG", notifyHRs)
	}

	// Drain posted GPU recovery tasks on live windows and verify closing was skipped.
	for _, w := range []*window{w1, w2, tray, closing} {
		w.mu.Lock()
		tasks := slices.Clone(w.tasks)
		w.tasks = nil
		w.mu.Unlock()
		for _, fn := range tasks {
			// Skip tray's queued drawTray task (which touches Win32) by running only
			// after trayDrawPending was already verified; run GPU recover tasks on w1/w2.
			if w != tray {
				fn()
			}
		}
	}
	if !slices.Equal(recovered, []uintptr{100, 200}) {
		t.Errorf("GPU recovered windows = %v, want [100 200]", recovered)
	}
}

func TestSwapChainPresentDoesNotFallbackOnDeviceLostHR(t *testing.T) {
	dirty := []rect{{0, 0, 10, 10}}

	lostHRs := []struct {
		name string
		hr   uintptr
	}{
		{"DEVICE_REMOVED", uintptr(dxgiHRErrDeviceRemoved)},
		{"DEVICE_HUNG", uintptr(dxgiHRErrDeviceHung)},
		{"DEVICE_RESET", uintptr(dxgiHRErrDeviceReset)},
		{"DRIVER_INTERNAL_ERROR", uintptr(dxgiHRErrDriverInternalError)},
		{"D2DERR_RECREATE_TARGET", uintptr(d2dHRErrRecreateTarget)},
		{"DEVICE_HUNG_SIGNEXT", ^uintptr(0xffffffff) | uintptr(dxgiHRErrDeviceHung)},
	}
	for _, tc := range lostHRs {
		fake, obj := newFakeLostCOM(tc.name, nil)
		fake.present1HR = tc.hr
		fake.presentHR = 0
		s := &swapChain{swap: obj, drawn: true}
		got := s.present(dirty, false)
		if !isDeviceLostHR(got) {
			t.Errorf("%s: present returned 0x%x, want device-lost HR", tc.name, got)
		}
		if fake.present1Calls != 1 || fake.presentCalls != 0 {
			t.Errorf("%s: Present1=%d Present=%d, want 1 and 0 (no fallback on device loss)", tc.name, fake.present1Calls, fake.presentCalls)
		}
	}

	// Ordinary non-device-loss Present1 failure must still fall back to Present.
	fake, obj := newFakeLostCOM("ordinary", nil)
	fake.present1HR = 0x80070057 // E_INVALIDARG
	fake.presentHR = 0
	s := &swapChain{swap: obj, drawn: true}
	if got := s.present(dirty, false); got != 0 {
		t.Fatalf("ordinary Present1 fallback returned 0x%x, want 0", got)
	}
	if fake.present1Calls != 1 || fake.presentCalls != 1 {
		t.Fatalf("ordinary Present1=%d Present=%d, want 1 and 1", fake.present1Calls, fake.presentCalls)
	}
}

func TestDeviceLostConsecutiveBackoffAndReset(t *testing.T) {
	saveDeviceLostGlobals(t)

	now := time.Unix(1_700_000_000, 0)
	deviceLostNowFn = func() time.Time { return now }

	type timerCall struct {
		hwnd   uintptr
		id     uintptr
		elapse uintptr
	}
	var sets []timerCall
	var kills [][2]uintptr
	var invalidated []uintptr

	setTimerFn = func(hwnd, id, elapse uintptr) uintptr {
		sets = append(sets, timerCall{hwnd, id, elapse})
		return 1
	}
	killTimerFn = func(hwnd, id uintptr) {
		kills = append(kills, [2]uintptr{hwnd, id})
	}
	invalidateRectFn = func(hwnd uintptr) {
		invalidated = append(invalidated, hwnd)
	}

	w1 := &window{hwnd: 100, primary: true}
	w2 := &window{hwnd: 200, hostWindow: w1, kind: driver.SurfaceWindow}
	windows[w1.hwnd] = w1
	windows[w2.hwnd] = w2

	// Failure #1: immediate redraw on all windows, no timer.
	w1.lostHR(dxgiHRErrDriverInternalError)
	if len(sets) != 0 {
		t.Fatalf("failure #1 armed timer %+v, want none", sets)
	}
	if !slices.Equal(invalidated, []uintptr{100, 200}) {
		t.Fatalf("failure #1 invalidated = %v, want [100 200]", invalidated)
	}
	if gfxRecovery.pending {
		t.Fatal("failure #1 left recovery pending")
	}

	// Failure #2..#8: exponential timer backoff, ZERO immediate InvalidateRect calls.
	wantMs := []uintptr{50, 100, 200, 400, 800, 1600, 2000, 2000}
	for i, want := range wantMs {
		invalidated = nil
		now = now.Add(time.Duration(want) * time.Millisecond)
		w1.lostHR(dxgiHRErrDeviceRemoved)
		if len(invalidated) != 0 {
			t.Fatalf("failure #%d immediately invalidated %v instead of throttling", i+2, invalidated)
		}
		if len(sets) != i+1 {
			t.Fatalf("failure #%d SetTimer count = %d, want %d", i+2, len(sets), i+1)
		}
		got := sets[i]
		if got.hwnd != 100 || got.id != deviceLostTimer || got.elapse != want {
			t.Fatalf("failure #%d SetTimer = %+v, want {100 %d %d}", i+2, got, deviceLostTimer, want)
		}
		if !gfxRecovery.pending || gfxRecovery.timerHwnd != 100 {
			t.Fatalf("failure #%d state = %+v, want pending on hwnd 100", i+2, gfxRecovery)
		}
	}

	// While backoff timer is pending, frame() must not touch D3D and must mark damage.whole.
	w2.damage.whole = false
	w2.frame()
	if !w2.damage.whole {
		t.Fatal("frame() during pending backoff did not mark damage.whole")
	}

	// Timer firing clears pending, kills timer, and schedules redraw on EVERY live window.
	invalidated = nil
	kills = nil
	w1.onDeviceLostTimer()
	if gfxRecovery.pending || gfxRecovery.timerHwnd != 0 {
		t.Fatalf("after onDeviceLostTimer: %+v", gfxRecovery)
	}
	if !slices.Equal(kills, [][2]uintptr{{100, deviceLostTimer}}) {
		t.Fatalf("kills on timer fire = %v, want [[100 %d]]", kills, deviceLostTimer)
	}
	if !slices.Equal(invalidated, []uintptr{100, 200}) {
		t.Fatalf("invalidated on timer fire = %v, want [100 200]", invalidated)
	}

	// Successful paint resets consecutive failure counter so next loss is immediate again.
	deviceLostSucceeded()
	if gfxRecovery.consecutive != 0 {
		t.Fatalf("consecutive after success = %d, want 0", gfxRecovery.consecutive)
	}
	invalidated = nil
	setsBefore := len(sets)
	w2.lostHR(dxgiHRErrDeviceReset)
	if len(sets) != setsBefore {
		t.Fatalf("first failure after success armed a timer: %+v", sets[setsBefore:])
	}
	if !slices.Equal(invalidated, []uintptr{100, 200}) {
		t.Fatalf("first failure after success invalidated = %v, want [100 200]", invalidated)
	}
}

func TestDeviceLostTimerCleanupAndTransferOnDestroy(t *testing.T) {
	saveDeviceLostGlobals(t)

	now := time.Unix(1_700_000_000, 0)
	deviceLostNowFn = func() time.Time { return now }

	var sets [][3]uintptr
	var kills [][2]uintptr
	setTimerFn = func(hwnd, id, elapse uintptr) uintptr {
		sets = append(sets, [3]uintptr{hwnd, id, elapse})
		return 1
	}
	killTimerFn = func(hwnd, id uintptr) {
		kills = append(kills, [2]uintptr{hwnd, id})
	}
	invalidateRectFn = func(uintptr) {}
	destroyWindowFn = func(hwnd uintptr) {
		if w := windows[hwnd]; w != nil {
			w.onDestroy(hwnd)
		}
	}
	postQuitMessageFn = func(uintptr) {}
	uiaDisconnectHwndFn = func(uintptr) {}

	w1 := &window{hwnd: 100, primary: true}
	w2 := &window{hwnd: 200, hostWindow: w1, kind: driver.SurfaceWindow}
	windows[w1.hwnd] = w1
	windows[w2.hwnd] = w2

	// Two consecutive losses arm deviceLostTimer on w2.
	w2.lostHR(dxgiHRErrDeviceRemoved)
	now = now.Add(10 * time.Millisecond)
	w2.lostHR(dxgiHRErrDeviceRemoved)
	if gfxRecovery.timerHwnd != 200 || !gfxRecovery.pending {
		t.Fatalf("recovery state = %+v, want pending on hwnd 200", gfxRecovery)
	}

	// Destroying w2 kills timer on 200 and transfers it to remaining live window 100.
	sets = nil
	kills = nil
	w2.onDestroy(w2.hwnd)
	if !slices.Equal(kills, [][2]uintptr{{200, deviceLostTimer}}) {
		t.Fatalf("w2 destroy kills = %v, want [[200 %d]]", kills, deviceLostTimer)
	}
	if !slices.Equal(sets, [][3]uintptr{{100, deviceLostTimer, 50}}) {
		t.Fatalf("w2 destroy timer transfer = %v, want [[100 %d 50]]", sets, deviceLostTimer)
	}
	if gfxRecovery.timerHwnd != 100 || !gfxRecovery.pending {
		t.Fatalf("after w2 destroy state = %+v, want pending on hwnd 100", gfxRecovery)
	}

	// Destroying the last window (w1) kills timer on 100 and resets all backoff state.
	sets = nil
	kills = nil
	w1.onDestroy(w1.hwnd)
	if !slices.Equal(kills, [][2]uintptr{{100, deviceLostTimer}}) {
		t.Fatalf("w1 destroy kills = %v, want [[100 %d]]", kills, deviceLostTimer)
	}
	if len(sets) != 0 {
		t.Fatalf("w1 destroy spuriously armed timers: %v", sets)
	}
	if gfxRecovery != (deviceLostBackoff{}) {
		t.Fatalf("after last window closed, gfxRecovery = %+v, want zero value", gfxRecovery)
	}
}
