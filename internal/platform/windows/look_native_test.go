//go:build windows

package windows

import (
	"testing"
	"time"
	"unsafe"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/internal/driver"
)

// TestWindowShadowKeepsTheSystemFrame checks NoShadow against DWM's state and the frame's metrics: a window with the system's title bar keeps its non-client rendering and frame, NoShadow or not, while one with a hidden title bar loses DWM's non-client rendering and its non-client area, keeping its resize edges, and gets both back with the shadow.
func TestWindowShadowKeepsTheSystemFrame(t *testing.T) {
	if testing.Short() {
		t.Skip("opens a window")
	}
	get := dwmapi.NewProc("DwmGetWindowAttribute")
	ncEnabled := func(t *testing.T, hwnd uintptr) bool {
		t.Helper()
		enabled := int32(-1)
		if hr, _, _ := get.Call(hwnd, dwmwaNCRenderingEnabled, uintptr(unsafe.Pointer(&enabled)), 4); failed(hr) {
			t.Fatalf("DwmGetWindowAttribute: %#x", hr)
		}
		return enabled != 0
	}
	// frame returns how much taller and wider the window is than its client area, in pixels.
	frame := func(hwnd uintptr) (int32, int32) {
		var outer, client rect
		getWindowRect.Call(hwnd, uintptr(unsafe.Pointer(&outer)))
		getClientRect.Call(hwnd, uintptr(unsafe.Pointer(&client)))
		return outer.Right - outer.Left - client.Right, outer.Bottom - outer.Top - client.Bottom
	}
	for _, opened := range []bool{false, true} {
		name := "changed"
		if opened {
			name = "opened"
		}
		t.Run(name, func(t *testing.T) {
			started := make(chan struct{})
			hwnd := startAppWith(t, func(*core.Scope) core.Node {
				close(started)
				return core.View{}
			}, Options{Title: "nsgo-shadow-" + name, Width: 180, Height: 100, NoShadow: opened})
			select {
			case <-started:
			case <-time.After(5 * time.Second):
				t.Fatal("the app did not start")
			}
			onMain(t, hwnd, func(w *window) {
				w.windowCommand(&driver.WindowCommand{Action: driver.WindowSetShadow, On: true})
				framedX, framedY := frame(hwnd)
				w.windowCommand(&driver.WindowCommand{Action: driver.WindowSetShadow, On: false})
				if !ncEnabled(t, hwnd) {
					t.Error("NoShadow turned off DWM's non-client rendering of a window with the system's title bar")
				}
				if x, y := frame(hwnd); x != framedX || y != framedY || framedY <= 0 {
					t.Errorf("NoShadow changed the system frame from %dx%d to %dx%d", framedX, framedY, x, y)
				}
				style, _, _ := getWindowLongPtrW.Call(hwnd, gwlStyle)
				if style&wsCaption != wsCaption || w.hwnd != hwnd {
					t.Error("NoShadow took the caption or replaced the window")
				}

				// Hiding the title bar of a shadowless window takes its shadow and its whole non-client area.
				w.windowCommand(&driver.WindowCommand{Action: driver.WindowSetTitleBar, TitleBar: driver.TitleBarHidden})
				if ncEnabled(t, hwnd) {
					t.Error("a shadowless window with a hidden title bar kept DWM's non-client rendering")
				}
				if x, y := frame(hwnd); x != 0 || y != 0 {
					t.Errorf("a shadowless window kept a %dx%d non-client frame", x, y)
				}
				var outer rect
				getWindowRect.Call(hwnd, uintptr(unsafe.Pointer(&outer)))
				at := func(x, y int32) uintptr { return uintptr(uint32(uint16(int16(y)))<<16 | uint32(uint16(int16(x)))) }
				for _, c := range []struct {
					name string
					x, y int32
					want uintptr
				}{
					{"left", outer.Left + 1, (outer.Top + outer.Bottom) / 2, htLeft},
					{"right", outer.Right - 2, (outer.Top + outer.Bottom) / 2, htRight},
					{"bottom", (outer.Left + outer.Right) / 2, outer.Bottom - 2, htBottom},
					{"bottom left", outer.Left + 1, outer.Bottom - 2, htBottomLeft},
					{"top", (outer.Left + outer.Right) / 2, outer.Top + 1, htTop},
				} {
					if got := w.ncHitTest(at(c.x, c.y)); got != c.want {
						t.Errorf("hit test at the %s edge = %d, want %d", c.name, got, c.want)
					}
				}

				// The shadow returns with the non-client area of a hidden title bar.
				w.windowCommand(&driver.WindowCommand{Action: driver.WindowSetShadow, On: true})
				if !ncEnabled(t, hwnd) {
					t.Error("restoring the shadow left DWM's non-client rendering off")
				}
				if x, _ := frame(hwnd); x <= 0 {
					t.Error("restoring the shadow left the hidden title bar's window without its side borders")
				}
				if w.hwnd != hwnd {
					t.Error("changing the shadow replaced the window")
				}
			})
		})
	}
}

// TestWindowExcludedFromCapture reads the screen under an opaque magenta window and a smaller green one it owns, which stays above it, the green one opened with ExcludeFromCapture: the screen shows magenta where the green window is until that window is no longer excluded, then green; the magenta window shows until it is excluded from capture, what is behind it while it is, and itself again once it is not (#2826).
func TestWindowExcludedFromCapture(t *testing.T) {
	if testing.Short() {
		t.Skip("opens a window")
	}
	if windowsBuild() < excludeFromCaptureBuild {
		t.Skip("WDA_EXCLUDEFROMCAPTURE needs Windows 10 version 2004")
	}
	getAffinity := user32.NewProc("GetWindowDisplayAffinity")
	affinity := func(hwnd uintptr) uint32 {
		var got uint32
		if ok, _, _ := getAffinity.Call(hwnd, uintptr(unsafe.Pointer(&got))); ok == 0 {
			t.Fatal("GetWindowDisplayAffinity failed")
		}
		return got
	}
	const magenta, green = 0xff00ff, 0x00ff00
	fill := func(rgb uint32) func(*core.Scope) core.Node {
		return func(*core.Scope) core.Node {
			return core.View{Style: core.Style{FlexGrow: 1, Background: driver.RGB(rgb)}}
		}
	}
	backTitle, frontTitle := "nsgo-capture-excluded-back", "nsgo-capture-excluded-front"
	root := startAppWith(t, core.AppRoot(func(cx *core.Scope) {
		cx.SetShutdownMode(core.ShutdownOnExplicit)
		back := cx.OpenWindow(core.WindowOptions{Title: backTitle, Width: 200, Height: 140}, fill(magenta))
		cx.OpenWindow(core.WindowOptions{Title: frontTitle, Width: 120, Height: 80, Parent: back, ExcludeFromCapture: true}, fill(green))
	}), Options{Title: "nsgo-capture-excluded-host", Width: 200, Height: 100, Hidden: true})
	back, front := waitForWindow(t, backTitle, nil), waitForWindow(t, frontTitle, nil)
	if got := affinity(front); got != wdaExcludeFromCapture {
		t.Errorf("a window opened with ExcludeFromCapture has display affinity %#x; want %#x", got, wdaExcludeFromCapture)
	}
	// Both have the same frame, so placed at the same corner the green window's client area covers the top left of the magenta one's.
	var under, beside [2]int32
	onMain(t, root, func(*window) {
		for _, hwnd := range []uintptr{back, front} {
			setWindowPos.Call(hwnd, 0, 100, 100, 0, 0, swpNoSize|swpNoZOrder|swpNoActivate)
		}
	})
	onMain(t, back, func(w *window) {
		under, beside = [2]int32{w.px(60), w.px(40)}, [2]int32{w.px(180), w.px(120)}
		if !w.environment().CanExcludeFromCapture {
			t.Error("a window of its own on Windows 10 version 2004 or later says it cannot be excluded from capture")
		}
	})
	if got, ok := waitForPixel(t, back, beside[0], beside[1], magenta, 5*time.Second); !ok {
		t.Skipf("the screen shows %06x, not the window, as in a session without a display", got)
	}
	set := func(hwnd uintptr, on bool) {
		onMain(t, hwnd, func(w *window) {
			w.windowCommand(&driver.WindowCommand{Action: driver.WindowSetExcludedFromCapture, On: on})
		})
	}

	if got, ok := waitForPixel(t, back, under[0], under[1], magenta, 3*time.Second); !ok {
		t.Errorf("the screen shows %06x where a window opened with ExcludeFromCapture is; want the magenta window behind it", got)
	}
	set(front, false)
	if got := affinity(front); got != wdaNone {
		t.Errorf("a window no longer excluded has display affinity %#x; want none", got)
	}
	if got, ok := waitForPixel(t, back, under[0], under[1], green, 3*time.Second); !ok {
		t.Errorf("the screen shows %06x where a window no longer excluded is; want its %06x", got, green)
	}

	set(back, true)
	if got := affinity(back); got != wdaExcludeFromCapture {
		t.Errorf("an excluded window has display affinity %#x; want %#x", got, wdaExcludeFromCapture)
	}
	gone := false
	for deadline := time.Now().Add(3 * time.Second); time.Now().Before(deadline); {
		if _, shown := waitForPixel(t, back, beside[0], beside[1], magenta, 100*time.Millisecond); !shown {
			gone = true
			break
		}
	}
	if !gone {
		t.Error("the screen still shows a window excluded from capture")
	}

	set(back, false)
	if got := affinity(back); got != wdaNone {
		t.Errorf("a window no longer excluded has display affinity %#x; want none", got)
	}
	if got, ok := waitForPixel(t, back, beside[0], beside[1], magenta, 3*time.Second); !ok {
		t.Errorf("the screen shows %06x under a window no longer excluded; want the window's %06x", got, magenta)
	}
}

// TestTitleBarSystemAtOpenDoesNotBlend verifies that opening either a main window (Run) or a child window (openSurface) with TitleBarSystem preserves the style so WindowSetBackground never blends its caption (#2852).
func TestTitleBarSystemAtOpenDoesNotBlend(t *testing.T) {
	if testing.Short() {
		t.Skip("opens windows")
	}
	dark := driver.RGB(0x1e2030)
	t.Run("main", func(t *testing.T) {
		started := make(chan struct{})
		hwnd := startAppWith(t, func(*core.Scope) core.Node {
			close(started)
			return core.View{Style: core.Style{FlexGrow: 1, Background: dark}}
		}, Options{Title: "nsgo-titlebar-system-main", Width: 180, Height: 100, TitleBar: driver.TitleBarSystem})
		select {
		case <-started:
		case <-time.After(5 * time.Second):
			t.Fatal("the app did not start")
		}
		onMain(t, hwnd, func(w *window) {
			if w.chrome.titleBar != driver.TitleBarSystem {
				t.Errorf("main window titleBar = %v, want TitleBarSystem", w.chrome.titleBar)
			}
			w.windowCommand(&driver.WindowCommand{Action: driver.WindowSetBackground, Color: dark})
			if w.blendsCaption() {
				t.Error("main window opened with TitleBarSystem still blends its caption")
			}
		})
	})
	t.Run("child", func(t *testing.T) {
		childTitle := "nsgo-titlebar-system-child"
		startAppWith(t, core.AppRoot(func(cx *core.Scope) {
			cx.SetShutdownMode(core.ShutdownOnExplicit)
			cx.OpenWindow(core.WindowOptions{Title: childTitle, Width: 180, Height: 100, TitleBar: core.TitleBarSystem}, func(*core.Scope) core.Node {
				return core.View{Style: core.Style{FlexGrow: 1, Background: dark}}
			})
		}), Options{Title: "nsgo-titlebar-system-host", Width: 180, Height: 100, Hidden: true})
		child := waitForWindow(t, childTitle, nil)
		onMain(t, child, func(w *window) {
			if w.chrome.titleBar != driver.TitleBarSystem {
				t.Errorf("child window titleBar = %v, want TitleBarSystem", w.chrome.titleBar)
			}
			w.windowCommand(&driver.WindowCommand{Action: driver.WindowSetBackground, Color: dark})
			if w.blendsCaption() {
				t.Error("child window opened with TitleBarSystem still blends its caption")
			}
		})
	})
}

// On a test host window (w.opts.test != nil), setExcludedFromCapture tracks excludedFromCapture for Scope.Capture without applying WDA_EXCLUDEFROMCAPTURE so nsgotest screenshots capture real pixels (#2879).
func TestTestHostWindowExcludedFromCaptureKeepsAffinity(t *testing.T) {
	w := &window{opts: Options{test: &testOpen{}}}
	w.setExcludedFromCapture(true)
	if !w.excludedFromCapture {
		t.Fatal("test host window did not record excludedFromCapture=true")
	}
	w.setExcludedFromCapture(false)
	if w.excludedFromCapture {
		t.Fatal("test host window did not record excludedFromCapture=false")
	}
}

// TestWindowCapabilitiesMatchOpenedWindow checks that the app's hidden primary
// surface and a tray icon surface report session-level WindowCapabilities
// before any window opens, that those answers match the per-window queries on a
// transparent window opened afterwards, and that a host-embedded view reports
// zero capabilities (#2906).
func TestWindowCapabilitiesMatchOpenedWindow(t *testing.T) {
	if testing.Short() {
		t.Skip("opens windows")
	}
	childTitle := "nsgo-window-caps-child"
	appCapsCh := make(chan core.WindowCapabilities, 1)
	trayCapsCh := make(chan core.WindowCapabilities, 1)
	root := startAppWith(t, core.AppRoot(func(cx *core.Scope) {
		cx.SetShutdownMode(core.ShutdownOnExplicit)
		appCapsCh <- cx.Env().WindowCapabilities()
		cx.NewTray(core.TrayOptions{View: func(tray *core.Scope) core.Node {
			trayCapsCh <- tray.Env().WindowCapabilities()
			return core.View{}
		}})
		cx.OpenWindow(core.WindowOptions{Title: childTitle, Width: 180, Height: 100, Transparent: true}, func(*core.Scope) core.Node {
			return core.View{}
		})
	}), Options{Title: "nsgo-window-caps-host", Width: 180, Height: 100, Hidden: true})
	var appCaps, trayCaps core.WindowCapabilities
	select {
	case appCaps = <-appCapsCh:
	case <-time.After(5 * time.Second):
		t.Fatal("app scope did not report WindowCapabilities")
	}
	select {
	case trayCaps = <-trayCapsCh:
	case <-time.After(5 * time.Second):
		t.Fatal("tray scope did not report WindowCapabilities")
	}
	child := waitForWindow(t, childTitle, nil)
	onMain(t, root, func(w *window) {
		rootEnv := w.environment()
		if rootEnv.WindowCapabilities != appCaps {
			t.Errorf("app scope WindowCapabilities %+v != host env %+v", appCaps, rootEnv.WindowCapabilities)
		}
		if trayCaps != rootEnv.WindowCapabilities {
			t.Errorf("tray scope WindowCapabilities %+v != host env %+v", trayCaps, rootEnv.WindowCapabilities)
		}
		if rootEnv.CanPlaceWindows || rootEnv.CanSetWindowLevel || rootEnv.CanMakeWindowsTransparent || rootEnv.CanExcludeFromCapture || rootEnv.CanSkipTaskbar {
			t.Errorf("hidden app host reported per-window capabilities true: %+v", rootEnv)
		}
		w.embedded = true
		if embEnv := w.environment(); embEnv.WindowCapabilities != (driver.WindowCapabilities{}) || embEnv.CanDockPanels {
			t.Errorf("embedded view reported WindowCapabilities %+v, CanDockPanels %v; want zero", embEnv.WindowCapabilities, embEnv.CanDockPanels)
		}
		w.embedded = false
	})
	onMain(t, child, func(w *window) {
		winEnv := w.environment()
		gotFromWindow := driver.WindowCapabilities{
			Place:              winEnv.CanPlaceWindows,
			Level:              winEnv.CanSetWindowLevel,
			Transparent:        winEnv.CanMakeWindowsTransparent,
			ExcludeFromCapture: winEnv.CanExcludeFromCapture,
			SkipTaskbar:        winEnv.CanSkipTaskbar,
			Workspaces:         winEnv.CanSetWindowWorkspaces,
			DockPanels:         winEnv.CanDockPanels,
		}
		if appCaps != gotFromWindow {
			t.Errorf("app WindowCapabilities %+v != opened window per-window queries %+v", appCaps, gotFromWindow)
		}
	})
}
