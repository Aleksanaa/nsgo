package nsgotest

import (
	"slices"
	"strings"
	"testing"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/desktop"
	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/mobile"
)

func TestClosedSurfaceStepNamesItsWindow(t *testing.T) {
	if Target() != "" {
		t.Skip("checks the diagnostic in the headless model")
	}
	message := fails(t, func(tb testing.TB) {
		app := StartApp(tb, func(cx *core.Scope) {
			cx.SetMainView(func(*core.Scope) core.Node { return core.View{} })
			desktop.OpenWindow(cx, desktop.WindowOptions{Title: "Inspector", Width: 180, Height: 120},
				func(*core.Scope) core.Node { return core.Text{Content: "Property"} })
		}, Environment(core.Environment{OS: core.OSMacOS, Idiom: core.IdiomDesktop}))

		window := app.Surface("title:Inspector")
		if !window.Close() {
			t.Fatal("Inspector did not close")
		}
		window.Find("text:Property")
	})
	if !strings.Contains(message, `surface "Inspector" is closed`) {
		t.Fatalf("a step on a closed surface reported %q", message)
	}
}

func TestSurfaceConfigRecordsOpeningOptions(t *testing.T) {
	if Target() != "" {
		t.Skip("checks the headless model")
	}
	limits := desktop.WindowConstraints{MinWidth: 100, MinHeight: 80}
	app := StartApp(t, func(cx *core.Scope) {
		cx.SetMainView(func(*core.Scope) core.Node { return core.View{} })
		desktop.OpenWindow(cx, desktop.WindowOptions{
			Title: "Inspector", Width: 180, Height: 120, Workspaces: desktop.WindowWorkspacesAll,
			Constraints: limits, NoShadow: true,
		}, func(*core.Scope) core.Node { return core.Text{Content: "Property"} })
	}, Environment(core.Environment{OS: core.OSMacOS, Idiom: core.IdiomDesktop}))

	config := app.Surface("title:Inspector").Config()
	if config.ID == 0 || config.Kind != SurfaceWindow || config.Main || config.Title != "Inspector" ||
		config.Width != 180 || config.Height != 120 || config.Constraints != limits ||
		!config.NoShadow || config.Workspaces != desktop.WindowWorkspacesAll {
		t.Fatalf("Inspector opened as %+v", config)
	}
	if !slices.Contains(app.Opened, config) {
		t.Fatalf("opened surfaces = %+v, want Inspector %+v", app.Opened, config)
	}
}

func TestSurfaceConfigRecordsDockedPanel(t *testing.T) {
	if Target() != "" {
		t.Skip("checks the headless model")
	}
	app := StartApp(t, func(cx *core.Scope) {
		cx.SetMainView(func(*core.Scope) core.Node { return core.View{} })
		desktop.OpenPanel(cx, desktop.PanelOptions{Width: 220, Height: 80, NoActivate: true,
			Dock: desktop.PanelDock{Edge: core.PlaceBottom, Display: "screen-2", Margin: 12}},
			func(*core.Scope) core.Node { return core.View{} })
	}, Environment(core.Environment{OS: core.OSMacOS, Idiom: core.IdiomDesktop}))
	config := app.Surface("index:1").Config()
	want := desktop.PanelDock{Edge: core.PlaceBottom, Display: "screen-2", Margin: 12}
	if config.Dock != want || !config.NoActivate || config.Width != 220 || config.Height != 80 {
		t.Fatalf("docked panel opened as %+v", config)
	}
}

func TestSurfaceConfigRecordsExactFramePanel(t *testing.T) {
	if Target() != "" {
		t.Skip("checks the headless model")
	}
	frame := desktop.WindowFrame{X: 0, Y: 0, Move: true, Width: 1728, Height: 1117}
	app := StartApp(t, func(cx *core.Scope) {
		cx.SetMainView(func(*core.Scope) core.Node { return core.View{} })
		desktop.OpenPanel(cx, desktop.PanelOptions{
			Frame:       frame,
			Transparent: true,
			NoAnimation: true,
		}, func(*core.Scope) core.Node { return core.View{} })
	}, Environment(core.Environment{OS: core.OSMacOS, Idiom: core.IdiomDesktop}))
	config := app.Surface("index:1").Config()
	if config.Kind != SurfacePanel || config.Frame != frame || config.Width != 1728 || config.Height != 1117 ||
		!config.Transparent || !config.NoAnimation {
		t.Fatalf("exact-frame panel opened as %+v", config)
	}
}

func TestStatusBarRecordsResolvedSettings(t *testing.T) {
	if Target() != "" {
		t.Skip("checks the headless model")
	}
	app := Start(t, func(cx *core.Scope) core.Node {
		cx.SetStatusBar(core.StatusBarSetting{Foreground: core.StatusBarLight, Animated: core.ToggleOn})
		return core.View{TestID: "hide", Style: core.Style{Height: core.Pt(20)}, OnPress: func(core.PressEvent) {
			cx.SetStatusBar(core.StatusBarSetting{Hidden: core.ToggleOn})
		}}
	}, Environment(core.Environment{OS: core.OSIOS}))
	if want := (StatusBarConfig{Style: core.StatusBarLight, Animated: true}); app.StatusBar != want {
		t.Fatalf("status bar = %+v, want %+v", app.StatusBar, want)
	}
	app.Press("id:hide")
	if want := (StatusBarConfig{Style: core.StatusBarLight, Hidden: true, Animated: true}); app.StatusBar != want {
		t.Fatalf("status bar = %+v, want %+v", app.StatusBar, want)
	}
}

// Immersive full screen reaches the model, so a test can see a game turn it on and off (#2255).
func TestStatusBarRecordsImmersive(t *testing.T) {
	if Target() != "" {
		t.Skip("checks the headless model")
	}
	var app *App
	app = Start(t, func(cx *core.Scope) core.Node {
		return core.View{TestID: "toggle", Style: core.Style{Height: core.Pt(20)}, OnPress: func(core.PressEvent) {
			mobile.Immersive(cx, !app.StatusBar.Immersive)
		}}
	}, Environment(core.Environment{OS: core.OSAndroid}))
	if app.StatusBar.Immersive {
		t.Fatal("immersive on at start")
	}
	app.Press("id:toggle")
	if !app.StatusBar.Immersive {
		t.Fatal("mobile.Immersive(cx, true) did not reach the model")
	}
	app.Press("id:toggle")
	if app.StatusBar.Immersive {
		t.Fatal("mobile.Immersive(cx, false) did not reach the model")
	}
}

func TestSurfaceWindowRecordsPanelCommands(t *testing.T) {
	if Target() != "" {
		t.Skip("checks the headless model")
	}
	var (
		panel      *desktop.Window
		panelScope *core.Scope
		dark       *core.Signal[bool]
	)
	app := StartApp(t, func(cx *core.Scope) {
		cx.SetMainView(func(*core.Scope) core.Node { return core.View{} })
		panel = desktop.OpenPanel(cx, desktop.PanelOptions{Width: 200, Height: 80}, func(cx *core.Scope) core.Node {
			panelScope = cx
			dark = core.NewSignal(cx, false)
			return core.View{
				TestID: "hud",
				StyleFunc: func() core.Style {
					bg := core.RGB(0xf6f6f6)
					if dark.Get() {
						bg = core.RGB(0x1e2030)
					}
					return core.Style{Width: core.Pt(200), Height: core.Pt(80), Background: bg}
				},
			}
		})
	}, Environment(core.Environment{OS: core.OSMacOS, Idiom: core.IdiomDesktop}))

	surface := app.Surface("id:hud")
	if !surface.Config().Hidden {
		t.Fatalf("panel opened with Hidden = false")
	}
	if got := surface.Window(); len(got) != 0 {
		t.Fatalf("initial panel window commands = %+v, want none", got)
	}

	frame := core.WindowFrame{X: 120, Y: 240, Width: 300, Height: 90, Move: true}
	anchor := core.Bounds{Origin: core.Point{X: 40, Y: 60}, Size: core.Size{Width: 10, Height: 20}}
	movedAnchor := core.Bounds{Origin: core.Point{X: 80, Y: 90}, Size: core.Size{Width: 12, Height: 18}}
	app.Post(func() {
		desktop.SetWindowFrame(panelScope, frame)
		panel.Show()
		if err := panel.ShowAt(anchor, core.PlaceBottom); err != nil {
			t.Errorf("ShowAt: %v", err)
		}
		if err := panel.MoveTo(movedAnchor, core.PlaceTop); err != nil {
			t.Errorf("MoveTo: %v", err)
		}
		panel.Focus()
		panel.Hide()
		dark.Set(true)
	})

	want := []WindowRequest{
		{Action: WindowSetFrame, Frame: frame},
		{Action: WindowShow},
		{Action: WindowShow, AnchorBounds: anchor, Placement: driver.WindowPlaceBottom},
		{Action: WindowSetAnchor, AnchorBounds: movedAnchor, Placement: driver.WindowPlaceTop},
		{Action: WindowOrderFront},
		{Action: WindowHide},
	}
	got := surface.Window()
	if !slices.Equal(got, want) {
		t.Fatalf("panel window commands = %+v, want %+v", got, want)
	}
	if len(app.Window) != 0 {
		t.Fatalf("main window commands = %+v, want none", app.Window)
	}

	// Mutating the returned slice does not affect the recorded history.
	got[0].Action = WindowClose
	if again := surface.Window(); !slices.Equal(again, want) {
		t.Fatalf("panel window commands after caller mutation = %+v, want %+v", again, want)
	}

	// Recorded commands stay readable on the handle after the panel closes.
	app.Post(func() { panel.Close() })
	if afterClose := surface.Window(); !slices.Equal(afterClose, want) {
		t.Fatalf("panel window commands after close = %+v, want %+v", afterClose, want)
	}
}

func TestSurfaceWindowRecordsSecondaryAndMainWindow(t *testing.T) {
	if Target() != "" {
		t.Skip("checks the headless model")
	}
	var (
		mainScope      *core.Scope
		inspectorScope *core.Scope
		inspector      *desktop.Window
	)
	app := StartApp(t, func(cx *core.Scope) {
		cx.SetMainView(func(cx *core.Scope) core.Node {
			mainScope = cx
			return core.View{TestID: "main"}
		})
		inspector = desktop.OpenWindow(cx, desktop.WindowOptions{Title: "Inspector", Width: 240, Height: 180}, func(cx *core.Scope) core.Node {
			inspectorScope = cx
			return core.Text{Content: "Properties"}
		})
	}, Environment(core.Environment{OS: core.OSMacOS, Idiom: core.IdiomDesktop}))

	mainSurface := app.Surface("index:0")
	inspectorSurface := app.Surface("title:Inspector")
	wantFrame := core.WindowFrame{X: 300, Y: 100, Width: 280, Height: 200, Move: true}
	app.Post(func() {
		desktop.SetWindowLevel(mainScope, desktop.WindowLevelFloating)
		desktop.SetWindowFrame(inspectorScope, wantFrame)
		inspector.Hide()
		inspector.Show()
	})

	wantMain := []WindowRequest{{Action: WindowSetLevel, Level: desktop.WindowLevelFloating}}
	wantInspector := []WindowRequest{
		{Action: WindowSetFrame, Frame: wantFrame},
		{Action: WindowHide},
		{Action: WindowShow},
	}
	gotMain := mainSurface.Window()
	if !slices.Equal(gotMain, wantMain) || !slices.Equal(app.Window, wantMain) {
		t.Fatalf("main surface commands = %+v, app.Window = %+v, want %+v", gotMain, app.Window, wantMain)
	}
	gotMain[0].Action = WindowHide
	if !slices.Equal(app.Window, wantMain) {
		t.Fatalf("mutating main Surface.Window() changed app.Window to %+v", app.Window)
	}
	if gotInspector := inspectorSurface.Window(); !slices.Equal(gotInspector, wantInspector) {
		t.Fatalf("Inspector window commands = %+v, want %+v", gotInspector, wantInspector)
	}
}

func TestSurfaceWindowRecordsPanelWithoutMainWindow(t *testing.T) {
	if Target() != "" {
		t.Skip("checks the headless model")
	}
	var (
		panel      *desktop.Window
		panelScope *core.Scope
	)
	app := StartApp(t, func(cx *core.Scope) {
		panel = desktop.OpenPanel(cx, desktop.PanelOptions{Width: 180, Height: 60}, func(cx *core.Scope) core.Node {
			panelScope = cx
			return core.View{TestID: "tray-hud"}
		})
	}, Environment(core.Environment{OS: core.OSMacOS, Idiom: core.IdiomDesktop}))

	hud := app.Surface("id:tray-hud")
	wantFrame := core.WindowFrame{X: 50, Y: 30, Width: 200, Height: 70, Move: true}
	app.Post(func() {
		desktop.SetWindowFrame(panelScope, wantFrame)
		panel.Hide()
	})

	want := []WindowRequest{
		{Action: WindowSetFrame, Frame: wantFrame},
		{Action: WindowHide},
	}
	if got := hud.Window(); !slices.Equal(got, want) {
		t.Fatalf("tray HUD window commands = %+v, want %+v", got, want)
	}
	if len(app.Window) != 0 {
		t.Fatalf("app.Window = %+v, want none", app.Window)
	}
}
