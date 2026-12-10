package windowstate_test

import (
	"context"
	"math"
	"slices"
	"sync/atomic"
	"testing"
	"time"

	_ "github.com/nsgo-dev/nsgo"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

func TestMain(m *testing.M) { nsgotest.Main(m) }

func TestPanelPlacementKeepsNativeFocus(t *testing.T)     { checkPanelPlacement(t, false) }
func TestPanelPlacementOnMixedScaleDisplays(t *testing.T) { checkPanelPlacement(t, true) }

func TestAppScopeCleanupMainWindow(t *testing.T) { checkAppScopeCleanup(t, false) }
func TestAppScopeCleanupPanelOnly(t *testing.T)  { checkAppScopeCleanup(t, true) }

func TestRootViewScopeCleanup(t *testing.T) {
	var cleanups atomic.Int32
	if !t.Run("view", func(t *testing.T) {
		app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
			cx.Cleanup(func() { cleanups.Add(1) })
			return core.View{TestID: "content", Style: core.Style{FlexGrow: 1}}
		})
		app.Find("id:content")
		if got := cleanups.Load(); got != 0 {
			t.Fatalf("view ran %d cleanups while still mounted", got)
		}
	}) {
		return
	}
	if got := cleanups.Load(); got != 1 {
		t.Errorf("after the subtest: view ran %d cleanups, want 1", got)
	}
}

func checkAppScopeCleanup(t *testing.T, panelOnly bool) {
	t.Helper()
	var opts []nsgotest.Option
	native := nsgotest.Target() != ""
	switch nsgotest.Target() {
	case "":
		opts = append(opts, nsgotest.Environment(core.Environment{OS: core.OSMacOS, Idiom: core.IdiomDesktop}))
	case "macos", "windows", "linux":
	default:
		t.Skip("requires desktop windows")
	}
	var appCleanups, surfaceCleanups, quitHooks atomic.Int32
	if !t.Run("app", func(t *testing.T) {
		app := nsgotest.StartApp(t, func(cx *core.Scope) {
			cx.Cleanup(func() { appCleanups.Add(1) })
			cx.OnQuit(func(context.Context) { quitHooks.Add(1) })
			cx.OnQuitRequest(func(q *core.QuitRequest) {
				quitHooks.Add(1)
				q.Cancel()
			})
			content := func(cx *core.Scope) core.Node {
				cx.Cleanup(func() { surfaceCleanups.Add(1) })
				cx.CurrentWindow().OnClosing(cx, func(c *core.WindowClosing) {
					quitHooks.Add(1)
					c.Cancel()
				})
				return core.View{TestID: "content", Style: core.Style{FlexGrow: 1}}
			}
			if panelOnly {
				cx.SetShutdownMode(core.ShutdownOnExplicit)
				cx.OpenPanel(core.PanelOptions{Width: 120, Height: 60, NoActivate: true}, content).Show()
			} else {
				cx.SetMainView(content)
			}
		}, opts...)
		surface := app.Surface("id:content")
		surface.Find("id:content")
		if native {
			app.WaitUntil(5*time.Second, func() bool { return surface.WindowState().Visible })
		}
		if appCleanups.Load() != 0 || surfaceCleanups.Load() != 0 {
			t.Fatal("teardown ran while the surface was still in use")
		}
	}) {
		return
	}
	// A subtest's native app must finish cleaning up before control returns to the parent.
	if a, s, q := appCleanups.Load(), surfaceCleanups.Load(), quitHooks.Load(); a != 1 || s != 1 || q != 0 {
		t.Errorf("after the subtest: app cleanups = %d, surface cleanups = %d, quit/close hooks = %d; want 1, 1, 0", a, s, q)
	}
}

func TestWindowStateReadsNativeVisibility(t *testing.T) {
	var scope *core.Scope
	app := nsgotest.StartApp(t, func(cx *core.Scope) {
		scope = cx
		cx.SetMainView(func(*core.Scope) core.Node { return core.View{TestID: "main"} })
	})
	window := app.Surface("id:main")
	app.WaitUntil(5*time.Second, func() bool { return window.WindowState().Visible })
	initial := window.WindowState()
	if initial.Frame.Width <= 0 || initial.Frame.Height <= 0 {
		t.Fatalf("native window has no frame: %+v", initial)
	}
	app.Post(func() { scope.MainWindow().Hide() })
	app.WaitUntil(5*time.Second, func() bool { return !window.WindowState().Visible })
	if state := window.WindowState(); state.Focused {
		t.Fatalf("hidden native window kept the keyboard: %+v", state)
	}
	app.Post(func() { scope.MainWindow().Show() })
	app.WaitUntil(5*time.Second, func() bool { return window.WindowState().Visible })
}

// A window opened maximized shows maximized, larger than the size it asked for, and its content reads Maximized from its first frame rather than after the platform's first report (#2816).
func TestWindowOpensMaximized(t *testing.T) {
	switch nsgotest.Target() {
	case "macos", "windows", "linux":
	default:
		t.Skip("requires native desktop windows")
	}
	var seen []bool
	app := nsgotest.StartApp(t, func(cx *core.Scope) {
		cx.OpenWindow(core.WindowOptions{Width: 320, Height: 200, Maximized: true}, func(cx *core.Scope) core.Node {
			cx.Effect(func() { seen = append(seen, cx.Env().Maximized()) })
			return core.View{TestID: "big", Style: core.Style{Width: core.Pct(100), Height: core.Pct(100)}}
		})
	})
	big := app.Surface("id:big")
	app.WaitUntil(5*time.Second, func() bool { return big.WindowState().Visible })
	app.WaitUntil(5*time.Second, func() bool {
		size := big.Find("id:big").Frame.Size
		return size.Width > 320 && size.Height > 200
	})
	if len(seen) == 0 || slices.Contains(seen, false) {
		t.Fatalf("the window's content read Maximized %v, want true from its first frame", seen)
	}
}

// A window opened with a hidden title bar shows without the system's: its content fills the window at the size it asked for, the window's frame having no title bar above it, and the content reads the bar's height from its first frame and the area the platform's controls keep once the window shows, macOS's traffic lights on the left and Windows' caption buttons on the right (#2851).
func TestWindowOpensWithHiddenTitleBar(t *testing.T) {
	switch nsgotest.Target() {
	case "macos", "windows", "linux":
	default:
		t.Skip("requires native desktop windows")
	}
	var seen []core.Edges
	app := nsgotest.StartApp(t, func(cx *core.Scope) {
		cx.OpenWindow(core.WindowOptions{Width: 320, Height: 200, TitleBar: core.TitleBarHidden, TitleBarHeight: 40}, func(cx *core.Scope) core.Node {
			cx.Effect(func() { seen = append(seen, cx.Env().TitleBar()) })
			return core.View{TestID: "bare", Style: core.Style{Width: core.Pct(100), Height: core.Pct(100)}}
		})
	})
	bare := app.Surface("id:bare")
	app.WaitUntil(5*time.Second, func() bool { return bare.WindowState().Visible })
	app.WaitUntil(5*time.Second, func() bool {
		size := bare.Find("id:bare").Frame.Size
		return math.Abs(float64(size.Width-320)) <= 1 && math.Abs(float64(size.Height-200)) <= 1
	})
	// Windows keeps its resize border below and beside the client area, a few points, where a title bar takes about 30.
	if frame := bare.WindowState().Frame; frame.Height-200 >= 20 {
		t.Fatalf("the window's frame %+v has a title bar above its 200-point content", frame)
	}
	if len(seen) == 0 || slices.ContainsFunc(seen, func(e core.Edges) bool { return e.Top != 40 }) {
		t.Fatalf("the window's content read TitleBar %v, want 40 points on top from its first frame", seen)
	}
	last := seen[len(seen)-1]
	switch nsgotest.Target() {
	case "macos":
		if last.Left <= 0 || last.Right != 0 {
			t.Fatalf("TitleBar %+v, want the traffic lights' width on the left", last)
		}
	case "windows":
		if last.Right <= 0 || last.Left != 0 {
			t.Fatalf("TitleBar %+v, want the caption buttons' width on the right", last)
		}
	}
}

func checkPanelPlacement(t *testing.T, mixedScale bool) {
	t.Helper()
	switch nsgotest.Target() {
	case "macos", "windows", "linux":
	default:
		t.Skip("requires native desktop windows")
	}
	var scope *core.Scope
	var panel *core.Window
	var displays []core.DisplayInfo
	app := nsgotest.StartApp(t, func(cx *core.Scope) {
		scope = cx
		displays = cx.Env().Displays()
		cx.SetMainView(func(cx *core.Scope) core.Node {
			value := core.NewSignal(cx, "")
			return core.View{TestID: "main", Children: []core.Node{
				core.Input{TestID: "field", AutoFocus: true, Value: value.Get, OnChange: value.Set,
					Style: core.Style{Width: core.Pt(240), Height: core.Pt(40)}},
			}}
		})
		panel = cx.OpenPanel(core.PanelOptions{Width: 120, Height: 60, NoActivate: true}, func(*core.Scope) core.Node {
			return core.View{TestID: "panel", Style: core.Style{Background: core.RGB(0x334455)}}
		})
	})
	if len(displays) == 0 {
		t.Fatal("the native environment reported no display")
	}
	display := displays[0]
	if mixedScale {
		found := false
		for _, candidate := range displays[1:] {
			if candidate.Scale != display.Scale {
				display = candidate
				found = true
				break
			}
		}
		if !found {
			t.Skip("requires a second native display with a different scale")
		}
	}
	area := display.VisibleFrame
	if area.Size.Width < 500 || area.Size.Height < 300 {
		t.Skip("the native display's work area is too small for this fixture")
	}
	main := app.Surface("id:main")
	popup := app.Surface("id:panel")
	app.Post(func() { scope.MainWindow().Focus() })
	main.Type("id:field", "A")
	app.WaitUntil(5*time.Second, func() bool { return main.WindowState().Focused })
	if state := popup.WindowState(); state.Visible || state.Focused {
		t.Fatalf("new hidden panel state: %+v", state)
	}
	anchor := core.Bounds{Origin: core.Point{X: area.Origin.X + 160, Y: area.Origin.Y + 80}, Size: core.Size{Width: 120, Height: 20}}
	check := func(x, y core.Points, visible bool) {
		t.Helper()
		app.WaitUntil(5*time.Second, func() bool {
			s := popup.WindowState()
			return s.Visible == visible && (!visible || s.Frame.Move && near(s.Frame.X, x) && near(s.Frame.Y, y))
		})
		state := popup.WindowState()
		if state.Focused || !main.WindowState().Focused {
			t.Fatalf("panel changed native focus: panel%+v main%+v", state, main.WindowState())
		}
		if visible && (!near(state.Frame.Width, 120) || !near(state.Frame.Height, 60)) {
			t.Fatalf("native panel size: %+v", state.Frame)
		}
	}
	app.Post(func() {
		if err := panel.ShowAt(anchor, core.PlaceBottom); err != nil {
			t.Error(err)
		}
	})
	check(anchor.Origin.X, anchor.Origin.Y+26, true)
	// Moving preserves visibility and the other window's keyboard focus.
	anchor.Origin.X += 70
	anchor.Origin.Y += 40
	moved := anchor
	app.Post(func() {
		if err := panel.MoveTo(moved, core.PlaceRight); err != nil {
			t.Error(err)
		}
	})
	x, y := moved.Origin.X+126, moved.Origin.Y-20
	check(x, y, true)
	app.Post(panel.Hide)
	check(x, y, false)
	app.Post(panel.Focus)
	check(x, y, true)
	app.Post(panel.Toggle)
	check(x, y, false)
	app.Post(panel.Toggle)
	check(x, y, true)
	main.Type("id:field", "b")
	if got := main.Find("id:field").Text; got != "Ab" {
		t.Fatalf("keyboard/caret after panel placement: %q", got)
	}
}

func near(a, b core.Points) bool { return math.Abs(float64(a-b)) <= 1 }
