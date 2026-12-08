//go:build darwin && !ios

package macos

import (
	"bytes"
	"os"
	"os/exec"
	"testing"

	"github.com/ebitengine/purego/objc"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/engine"
	"github.com/nsgo-dev/nsgo/internal/platform/apple"
)

// A window made transparent is borderless and clear, still takes the keyboard and Close's Cmd+W and keeps its content's size; made framed again it has its title bar and opaque background back. Off the taskbar it is out of the Window menu and Cmd+`. Its environment reports both, and a panel's neither, and says whether the window is transparent now.
func TestTransparentWindow(t *testing.T) {
	onMain(func() {
		loadAppKit()
		pool := objc.ID(apple.Class("NSAutoreleasePool")).Send(selNew)
		defer pool.Send(sel("drain"))
		window := objc.ID(classWindow).Send(selAlloc).Send(sel("initWithContentRect:styleMask:backing:defer:"),
			apple.Rect(0, 0, 160, 100), uint(styleTitled|styleClosable|styleMiniaturizable|styleResizable), uint(2), false)
		window.Send(sel("setReleasedWhenClosed:"), false)
		s := newSurface(Options{Width: 160, Height: 100}, false)
		s.window, s.id = window, 1
		window.Send(sel("setContentView:"), s.native)
		// Torn down on the main queue, as destroy does: setTransparent(false) lays the title bar out again in a block applyTitleBar queues there, which sends to this window when a later test runs the main run loop. Released now, the window is gone by then and that block messages freed memory. newSurface registered the surface too; left in surfaces, a later window allocated at this window's address would be taken for it.
		defer apple.OnMain(func() {
			delete(surfaces, s)
			delete(views, s.native)
			s.native.Send(selRelease)
			window.Send(sel("close"))
			window.Send(selRelease)
		})
		content := func() apple.CGSize {
			return objc.Send[apple.CGRect](window, sel("contentRectForFrameRect:"), objc.Send[apple.CGRect](window, sel("frame"))).Size
		}
		size := content()

		s.setTransparent(true)
		if mask := objc.Send[uint](window, selStyleMask); mask&(styleTitled|styleClosable) != 0 {
			t.Errorf("a transparent window has style mask %#x; want it borderless", mask)
		}
		if objc.Send[bool](window, sel("isOpaque")) {
			t.Error("a transparent window is opaque")
		}
		if !objc.Send[bool](window, sel("canBecomeKeyWindow")) {
			t.Error("a transparent window cannot take the keyboard")
		}
		closeItem := objc.ID(apple.Class("NSMenuItem")).Send(selAlloc).Send(sel("initWithTitle:action:keyEquivalent:"),
			apple.NSString("Close"), sel("performClose:"), apple.NSString("w"))
		defer closeItem.Send(selRelease)
		if !objc.Send[bool](window, sel("validateMenuItem:"), closeItem) {
			t.Error("a transparent window disables Close and Cmd+W")
		}
		if got := content(); got != size {
			t.Errorf("a transparent window's content is %v; want %v kept", got, size)
		}
		if s.titleBarArea() != (driver.Edges{}) {
			t.Errorf("a transparent window reports a title bar of %v", s.titleBarArea())
		}
		if !s.environment().WindowTransparent {
			t.Error("a transparent window's environment says it is not transparent")
		}

		s.setTransparent(false)
		if mask := objc.Send[uint](window, selStyleMask); mask&styleTitled == 0 {
			t.Errorf("a framed window has style mask %#x; want it titled", mask)
		}
		if !objc.Send[bool](window, sel("isOpaque")) {
			t.Error("a framed window is not opaque")
		}
		if got := content(); got != size {
			t.Errorf("a framed window's content is %v; want %v kept", got, size)
		}
		if s.environment().WindowTransparent {
			t.Error("a window framed again still says it is transparent")
		}

		if env := s.environment(); !env.CanMakeWindowsTransparent || !env.CanSkipTaskbar {
			t.Errorf("a window of its own reports transparency %v and skipping the taskbar %v; want both", env.CanMakeWindowsTransparent, env.CanSkipTaskbar)
		}
		s.kind = driver.SurfacePanel
		if env := s.environment(); env.CanMakeWindowsTransparent || env.CanSkipTaskbar {
			t.Error("a panel reports a window's transparency or skipping the taskbar")
		}
		s.kind = driver.SurfaceWindow

		s.setSkipTaskbar(true)
		if !objc.Send[bool](window, sel("isExcludedFromWindowsMenu")) || objc.Send[uint](window, sel("collectionBehavior"))&ignoresCycle == 0 {
			t.Error("a window off the taskbar is in the Window menu or Cmd+`")
		}
		s.setSkipTaskbar(false)
		if objc.Send[bool](window, sel("isExcludedFromWindowsMenu")) || objc.Send[uint](window, sel("collectionBehavior"))&ignoresCycle != 0 {
			t.Error("a window back on the taskbar stays out of the Window menu or Cmd+`")
		}
	})
}

// TestTitleBarLayoutOutlivesItsWindow releases a window right after setTransparent(false) queued applyTitleBar's layout on the main queue, then runs the main run loop, with NSZombieEnabled so that any message to the freed window aborts. The queued block holds the window until it has run and leaves a surface that closed meanwhile alone, so no path that releases the window directly depends on destroy queueing its release after the block (#689).
func TestTitleBarLayoutOutlivesItsWindow(t *testing.T) {
	// NSZombieEnabled is read as the process starts, so the release runs in a process of its own.
	if os.Getenv("NSGO_TEST_TITLE_BAR_PROCESS") != t.Name() {
		cmd := exec.Command(os.Args[0], "-test.run=^"+t.Name()+"$", "-test.v", "-test.timeout=30s")
		cmd.Env = append(os.Environ(), "NSGO_TEST_TITLE_BAR_PROCESS="+t.Name(), "NSZombieEnabled=YES")
		if out, err := cmd.CombinedOutput(); err != nil || !bytes.Contains(out, []byte("\nPASS\n")) {
			t.Fatalf("the queued title bar layout messaged its released window (%v):\n%s", err, out)
		}
		return
	}
	onMain(func() {
		loadAppKit()
		spin := func() {
			for range 5 {
				objc.ID(apple.Class("NSRunLoop")).Send(sel("mainRunLoop")).Send(sel("runUntilDate:"), objc.ID(apple.Class("NSDate")).Send(sel("dateWithTimeIntervalSinceNow:"), 0.02))
			}
		}
		for _, closed := range []bool{false, true} {
			pool := objc.ID(apple.Class("NSAutoreleasePool")).Send(selNew)
			window := objc.ID(classWindow).Send(selAlloc).Send(sel("initWithContentRect:styleMask:backing:defer:"),
				apple.Rect(0, 0, 160, 100), uint(styleTitled|styleClosable|styleMiniaturizable|styleResizable), uint(2), false)
			window.Send(sel("setReleasedWhenClosed:"), false)
			s := newSurface(Options{Width: 160, Height: 100}, false)
			s.window, s.id = window, 1
			window.Send(sel("setContentView:"), s.native)
			s.setTransparent(true)
			s.setTransparent(false) // queues applyTitleBar's layout
			s.closed = closed
			delete(surfaces, s)
			delete(views, s.native)
			s.native.Send(selRelease)
			window.Send(sel("close"))
			window.Send(selRelease)
			pool.Send(sel("drain"))
			spin()
		}
	})
}

// A window excluded from capture keeps its contents from other processes, its sharing type none, and has AppKit's read-only sharing back once it is not; a window and a panel of their own report that they can be, and a view a host embeds cannot (#2826).
func TestWindowExcludedFromCapture(t *testing.T) {
	onMain(func() {
		loadAppKit()
		pool := objc.ID(apple.Class("NSAutoreleasePool")).Send(selNew)
		defer pool.Send(sel("drain"))
		window := objc.ID(classWindow).Send(selAlloc).Send(sel("initWithContentRect:styleMask:backing:defer:"),
			apple.Rect(0, 0, 160, 100), uint(styleTitled|styleClosable), uint(2), false)
		window.Send(sel("setReleasedWhenClosed:"), false)
		s := newSurface(Options{Width: 160, Height: 100}, false)
		s.window, s.id = window, 1
		window.Send(sel("setContentView:"), s.native)
		defer apple.OnMain(func() {
			delete(surfaces, s)
			delete(views, s.native)
			s.native.Send(selRelease)
			window.Send(sel("close"))
			window.Send(selRelease)
		})
		const sharingNone, sharingReadOnly = 0, 1
		sharing := func() uint { return objc.Send[uint](window, sel("sharingType")) }
		if got := sharing(); got != sharingReadOnly {
			t.Fatalf("a new window has sharing type %d; want read-only", got)
		}

		s.command(&driver.WindowCommand{Action: driver.WindowSetExcludedFromCapture, On: true})
		if got := sharing(); got != sharingNone || !s.excludedFromCapture {
			t.Errorf("an excluded window has sharing type %d; want none", got)
		}
		s.command(&driver.WindowCommand{Action: driver.WindowSetExcludedFromCapture})
		if got := sharing(); got == sharingNone {
			// macOS 26 was seen to keep a window that has its window server window at none in a session without a display; the surface then still refuses Scope.Capture, as it is still excluded.
			if !s.excludedFromCapture {
				t.Error("a window the window server keeps out of captures says it is not excluded")
			}
			t.Log("the window server kept the window's sharing type at none")
		} else if got != sharingReadOnly || s.excludedFromCapture {
			t.Errorf("a window no longer excluded has sharing type %d; want read-only", got)
		}

		// A deferred window, which has no window server window yet, as one about to first show, takes both.
		deferred := objc.ID(classWindow).Send(selAlloc).Send(sel("initWithContentRect:styleMask:backing:defer:"),
			apple.Rect(0, 0, 160, 100), uint(styleTitled|styleClosable), uint(2), true)
		deferred.Send(sel("setReleasedWhenClosed:"), false)
		defer apple.OnMain(func() { deferred.Send(selRelease) })
		s.window = deferred
		s.setExcludedFromCapture(true)
		if got := objc.Send[uint](deferred, sel("sharingType")); got != sharingNone || !s.excludedFromCapture {
			t.Errorf("an excluded deferred window has sharing type %d; want none", got)
		}
		s.setExcludedFromCapture(false)
		if got := objc.Send[uint](deferred, sel("sharingType")); got != sharingReadOnly || s.excludedFromCapture {
			t.Errorf("a deferred window no longer excluded has sharing type %d; want read-only", got)
		}
		s.window = window

		if !s.environment().CanExcludeFromCapture {
			t.Error("a window of its own says it cannot be excluded from capture")
		}
		s.kind = driver.SurfacePanel
		if !s.environment().CanExcludeFromCapture {
			t.Error("a panel says it cannot be excluded from capture")
		}
		s.kind = driver.SurfaceWindow
		s.embedded = true
		if s.environment().CanExcludeFromCapture {
			t.Error("a view a host embeds says it can be excluded from capture")
		}
		s.embedded = false
	})
}

// On a test host window (s.test != nil), ExcludeFromCapture keeps the window's sharing type read-only so nsgotest screenshots read WindowServer's composite, while excludedFromCapture still tracks the exclusion state for Scope.Capture (#2879).
func TestTestHostWindowExcludedFromCaptureKeepsSharing(t *testing.T) {
	onMain(func() {
		loadAppKit()
		pool := objc.ID(apple.Class("NSAutoreleasePool")).Send(selNew)
		defer pool.Send(sel("drain"))
		window := objc.ID(classWindow).Send(selAlloc).Send(sel("initWithContentRect:styleMask:backing:defer:"),
			apple.Rect(0, 0, 160, 100), uint(styleTitled|styleClosable), uint(2), false)
		window.Send(sel("setReleasedWhenClosed:"), false)
		s := newSurface(Options{Width: 160, Height: 100}, false)
		s.window, s.id, s.test = window, 1, &testWindow{}
		window.Send(sel("setContentView:"), s.native)
		defer apple.OnMain(func() {
			delete(surfaces, s)
			delete(views, s.native)
			s.native.Send(selRelease)
			window.Send(sel("close"))
			window.Send(selRelease)
		})
		sharing := func() uint { return objc.Send[uint](window, sel("sharingType")) }

		s.command(&driver.WindowCommand{Action: driver.WindowSetExcludedFromCapture, On: true})
		if got := sharing(); got != windowSharingReadOnly || !s.excludedFromCapture {
			t.Errorf("test host excluded window: sharingType=%d excluded=%t; want read-only and true", got, s.excludedFromCapture)
		}
		if !s.environment().CanExcludeFromCapture {
			t.Error("test host window says it cannot be excluded from capture")
		}
		s.command(&driver.WindowCommand{Action: driver.WindowSetExcludedFromCapture})
		if got := sharing(); got != windowSharingReadOnly || s.excludedFromCapture {
			t.Errorf("test host unexcluded window: sharingType=%d excluded=%t; want read-only and false", got, s.excludedFromCapture)
		}
	})
}

// The default title bar blends with the content: given the color along its top, the window's background takes it and the bar turns transparent over it, the content staying below the bar with the title shown, and the bar reads in the appearance of that color. Without a color, with TitleBarSystem or behind a material, the bar is AppKit's opaque one over its window color (#2852).
func TestDefaultTitleBarBlends(t *testing.T) {
	onMain(func() {
		loadAppKit()
		pool := objc.ID(apple.Class("NSAutoreleasePool")).Send(selNew)
		defer pool.Send(sel("drain"))
		window := objc.ID(classWindow).Send(selAlloc).Send(sel("initWithContentRect:styleMask:backing:defer:"),
			apple.Rect(0, 0, 160, 100), uint(styleTitled|styleClosable|styleMiniaturizable|styleResizable), uint(2), false)
		window.Send(sel("setReleasedWhenClosed:"), false)
		s := newSurface(Options{Width: 160, Height: 100}, false)
		s.window, s.id = window, 1
		window.Send(sel("setContentView:"), s.native)
		// Torn down on the main queue, after the layout applyTitleBar queues there (TestTransparentWindow).
		defer apple.OnMain(func() {
			delete(surfaces, s)
			delete(views, s.native)
			s.native.Send(selRelease)
			window.Send(sel("close"))
			window.Send(selRelease)
		})
		windowColor := objc.ID(apple.Class("NSColor")).Send(sel("windowBackgroundColor"))
		check := func(name string, transparent bool, background objc.ID, look string) {
			t.Helper()
			if got := objc.Send[bool](window, sel("titlebarAppearsTransparent")); got != transparent {
				t.Errorf("%s: titlebarAppearsTransparent = %t, want %t", name, got, transparent)
			}
			if mask := objc.Send[uint](window, selStyleMask); mask&maskFullSize != 0 {
				t.Errorf("%s: style mask %#x has a full-size content view", name, mask)
			}
			if v := objc.Send[int](window, sel("titleVisibility")); v != titleVisible {
				t.Errorf("%s: title visibility %d", name, v)
			}
			if !objc.Send[bool](window, sel("isOpaque")) || !objc.Send[bool](window.Send(sel("backgroundColor")), sel("isEqual:"), background) {
				t.Errorf("%s: background %s, want %s", name, apple.GoString(window.Send(sel("backgroundColor")).Send(sel("description"))), apple.GoString(background.Send(sel("description"))))
			}
			got := ""
			if a := window.Send(selStandardButton, 0).Send(selSuperview).Send(sel("appearance")); a != 0 {
				got = apple.GoString(a.Send(sel("name")))
			}
			if got != look {
				t.Errorf("%s: title bar appearance %q, want %q", name, got, look)
			}
		}
		dark, light := driver.RGB(0x1e2030), driver.RGB(0xf6f6f6)
		check("before a color", false, windowColor, "")
		s.command(&driver.WindowCommand{Action: driver.WindowSetBackground, Color: dark})
		check("dark content", true, nsColor(dark), "NSAppearanceNameDarkAqua")
		s.command(&driver.WindowCommand{Action: driver.WindowSetBackground, Color: light})
		check("light content", true, nsColor(light), "NSAppearanceNameAqua")
		s.command(&driver.WindowCommand{Action: driver.WindowSetTitleBar, TitleBar: driver.TitleBarSystem})
		check("system title bar", false, windowColor, "")
		s.command(&driver.WindowCommand{Action: driver.WindowSetTitleBar, TitleBar: driver.TitleBarDefault})
		check("default again", true, nsColor(light), "NSAppearanceNameAqua")
		s.setMaterial(driver.WindowMaterialSidebar)
		if objc.Send[bool](window, sel("titlebarAppearsTransparent")) || objc.Send[bool](window, sel("isOpaque")) {
			t.Error("a window behind a material blends its title bar or is opaque")
		}
		s.setMaterial(driver.WindowMaterialNone)
		check("material gone", true, nsColor(light), "NSAppearanceNameAqua")
		s.command(&driver.WindowCommand{Action: driver.WindowSetBackground})
		check("no color", false, windowColor, "")
		s.command(&driver.WindowCommand{Action: driver.WindowSetBackground, Color: driver.RGBA(0x1e2030, 0.5)})
		check("translucent color", false, windowColor, "")

		// An embedded view never mutates its host window's titlebar transparency.
		s.embedded = true
		s.titleBar = driver.TitleBarHidden
		s.applyTitleBarLook()
		if objc.Send[bool](window, sel("titlebarAppearsTransparent")) {
			t.Error("an embedded surface changed its host window's titlebar transparency")
		}
		s.embedded = false
		s.titleBar = driver.TitleBarDefault
	})
}

// Opening a window with TitleBarSystem keeps AppKit's opaque system title bar even once the core sends WindowSetBackground (#2852).
func TestOpenWindowTitleBarSystemDoesNotBlend(t *testing.T) {
	onMain(func() {
		loadAppKit()
		pool := objc.ID(apple.Class("NSAutoreleasePool")).Send(selNew)
		defer pool.Send(sel("drain"))
		owner := newSurface(Options{}, false)
		owner.engine = engine.Start(owner, func(*core.Scope) core.Node { return core.View{} }, engine.Options{})
		defer owner.destroy()
		title := t.Name()
		owner.openSurface(driver.SurfaceConfig{
			ID:       1,
			Width:    200,
			Height:   120,
			Title:    title,
			Hidden:   true,
			TitleBar: driver.TitleBarSystem,
		})
		var win *surface
		for s := range surfaces {
			if s.id == 1 && s.window != 0 && apple.GoString(s.window.Send(sel("title"))) == title {
				win = s
				break
			}
		}
		if win == nil {
			t.Fatal("window did not open")
		}
		defer win.destroy()
		if win.titleBar != driver.TitleBarSystem {
			t.Fatalf("opened titleBar = %v, want TitleBarSystem", win.titleBar)
		}
		win.command(&driver.WindowCommand{Action: driver.WindowSetBackground, Color: driver.RGB(0x1e2030)})
		if win.blendsTitleBar() {
			t.Error("a window opened with TitleBarSystem reports blendsTitleBar")
		}
		if objc.Send[bool](win.window, sel("titlebarAppearsTransparent")) {
			t.Error("a window opened with TitleBarSystem turned its title bar transparent")
		}
		windowColor := objc.ID(apple.Class("NSColor")).Send(sel("windowBackgroundColor"))
		if !objc.Send[bool](win.window.Send(sel("backgroundColor")), sel("isEqual:"), windowColor) {
			t.Error("a window opened with TitleBarSystem replaced AppKit's window background color")
		}
	})
}

// TestWindowCapabilitiesMatchOpenedWindow checks that the app's own surface and
// a tray icon's surface report session-level WindowCapabilities before any
// window opens, that those answers match the per-window queries on a window and
// transparent panel opened afterwards, and that a host-embedded view reports
// zero capabilities (#2906).
func TestWindowCapabilitiesMatchOpenedWindow(t *testing.T) {
	onMain(func() {
		loadAppKit()
		pool := objc.ID(apple.Class("NSAutoreleasePool")).Send(selNew)
		defer pool.Send(sel("drain"))

		// App's own surface (no window yet).
		owner := newSurface(Options{}, false)
		owner.engine = engine.Start(owner, func(*core.Scope) core.Node { return core.View{} }, engine.Options{})
		defer owner.destroy()

		wantCaps := driver.WindowCapabilities{
			Place:              true,
			Level:              true,
			Transparent:        true,
			ExcludeFromCapture: true,
			SkipTaskbar:        true,
			Workspaces:         true,
			DockPanels:         true,
		}
		appEnv := owner.environment()
		if appEnv.WindowCapabilities != wantCaps {
			t.Fatalf("app scope WindowCapabilities = %+v, want %+v", appEnv.WindowCapabilities, wantCaps)
		}
		if appEnv.CanPlaceWindows || appEnv.CanSetWindowLevel || appEnv.CanMakeWindowsTransparent || appEnv.CanExcludeFromCapture || appEnv.CanSkipTaskbar || appEnv.CanSetWindowWorkspaces {
			t.Fatalf("app scope reported per-window capabilities true before opening a window: %+v", appEnv)
		}

		// Tray icon surface (embedded in status item button, no window of its own).
		tray := newSurface(Options{}, true)
		tray.kind = driver.SurfaceTrayIcon
		defer func() {
			delete(surfaces, tray)
			delete(views, tray.native)
			tray.native.Send(selRelease)
		}()
		trayEnv := tray.environment()
		if trayEnv.WindowCapabilities != wantCaps || !trayEnv.CanDockPanels {
			t.Fatalf("tray scope WindowCapabilities = %+v (CanDockPanels=%v), want %+v", trayEnv.WindowCapabilities, trayEnv.CanDockPanels, wantCaps)
		}
		if trayEnv.CanPlaceWindows || trayEnv.CanSetWindowLevel || trayEnv.CanMakeWindowsTransparent || trayEnv.CanExcludeFromCapture || trayEnv.CanSkipTaskbar {
			t.Fatalf("tray scope reported per-window capabilities true: %+v", trayEnv)
		}

		// Open a window and a transparent panel afterwards and compare with app-level answers.
		owner.openSurface(driver.SurfaceConfig{
			ID:                 1,
			Kind:               driver.SurfaceWindow,
			Width:              200,
			Height:             120,
			Title:              t.Name(),
			Hidden:             true,
			Transparent:        true,
			ExcludeFromCapture: true,
		})
		owner.openSurface(driver.SurfaceConfig{
			ID:                 2,
			Kind:               driver.SurfacePanel,
			Width:              180,
			Height:             90,
			Hidden:             true,
			Transparent:        true,
			ExcludeFromCapture: true,
		})
		var win, panel *surface
		for s := range surfaces {
			if s.windowOwner == owner && s.id == 1 {
				win = s
			} else if s.windowOwner == owner && s.id == 2 {
				panel = s
			}
		}
		if win == nil || panel == nil {
			t.Fatalf("surfaces did not open: win=%v panel=%v", win != nil, panel != nil)
		}
		defer win.destroy()
		defer panel.destroy()

		winEnv := win.environment()
		gotFromWindow := driver.WindowCapabilities{
			Place:              winEnv.CanPlaceWindows,
			Level:              winEnv.CanSetWindowLevel,
			Transparent:        winEnv.CanMakeWindowsTransparent,
			ExcludeFromCapture: winEnv.CanExcludeFromCapture,
			SkipTaskbar:        winEnv.CanSkipTaskbar,
			Workspaces:         winEnv.CanSetWindowWorkspaces,
			DockPanels:         winEnv.CanDockPanels,
		}
		if appEnv.WindowCapabilities != gotFromWindow {
			t.Errorf("app WindowCapabilities %+v != opened window per-window queries %+v", appEnv.WindowCapabilities, gotFromWindow)
		}
		panelEnv := panel.environment()
		if panelEnv.CanPlaceWindows != appEnv.WindowCapabilities.Place ||
			panelEnv.CanSetWindowLevel != appEnv.WindowCapabilities.Level ||
			panelEnv.WindowTransparent != appEnv.WindowCapabilities.Transparent ||
			panelEnv.CanExcludeFromCapture != appEnv.WindowCapabilities.ExcludeFromCapture ||
			panelEnv.CanDockPanels != appEnv.WindowCapabilities.DockPanels {
			t.Errorf("opened panel env (place=%v level=%v transparent=%v exclude=%v dock=%v) != app WindowCapabilities %+v",
				panelEnv.CanPlaceWindows, panelEnv.CanSetWindowLevel, panelEnv.WindowTransparent, panelEnv.CanExcludeFromCapture, panelEnv.CanDockPanels, appEnv.WindowCapabilities)
		}

		// A host-embedded view (NewView) reports zero WindowCapabilities.
		embedded := newSurface(Options{}, true)
		defer func() {
			delete(surfaces, embedded)
			delete(views, embedded.native)
			embedded.native.Send(selRelease)
		}()
		if embEnv := embedded.environment(); embEnv.WindowCapabilities != (driver.WindowCapabilities{}) || embEnv.CanDockPanels {
			t.Errorf("embedded view reported WindowCapabilities = %+v, CanDockPanels = %v; want zero", embEnv.WindowCapabilities, embEnv.CanDockPanels)
		}
	})
}
