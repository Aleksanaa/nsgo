package main

import (
	"image/color"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/desktop"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

func TestMain(m *testing.M) { nsgotest.Main(m) }

func TestClickTrayOpensPanelAndScreenshots(t *testing.T) {
	opts := []nsgotest.Option{nsgotest.Storage(map[string]string{"tray.welcomed": "1"})}
	if nsgotest.Target() == "" {
		opts = append(opts, nsgotest.Environment(core.Environment{OS: core.OSMacOS, Idiom: core.IdiomDesktop}))
	}
	app := nsgotest.StartApp(t, App, opts...)

	panel := app.Surface("index:0")
	if nsgotest.Target() != "" {
		if state := panel.WindowState(); state.Visible {
			t.Fatalf("tray panel was visible before click: %+v", state)
		}
	}

	app.ClickTray("index:0", core.MouseButtonLeft)
	panel.Find("text:NSGo tray")

	if nsgotest.Target() != "" {
		app.WaitUntil(5*time.Second, func() bool { return panel.WindowState().Visible })
		panel.Screenshot("tray-panel")
		img := panel.Capture()
		size := img.Bounds().Size()
		if size.X < 280 || size.Y < 180 {
			t.Fatalf("tray panel capture size = %v, want at least 280x180", size)
		}
		// Clicking again toggles the panel back to hidden.
		app.ClickTray("index:0", core.MouseButtonLeft)
		app.WaitUntil(5*time.Second, func() bool { return !panel.WindowState().Visible })
	}
}

func TestClickTrayRunsOnClickAndCapturesCustomPanel(t *testing.T) {
	var opts []nsgotest.Option
	if nsgotest.Target() == "" {
		opts = append(opts, nsgotest.Environment(core.Environment{OS: core.OSMacOS, Idiom: core.IdiomDesktop}))
	}
	var clicks int
	app := nsgotest.StartApp(t, func(cx *core.Scope) {
		desktop.SetShutdownMode(cx, desktop.ShutdownOnExplicit)
		panel := desktop.OpenPanel(cx, desktop.PanelOptions{Width: 220, Height: 140, HideOnBlur: true},
			func(*core.Scope) core.Node {
				return core.View{
					TestID: "custom-tray-panel",
					Style:  core.Style{FlexGrow: 1, Background: core.RGB(0x1e40af)},
					Children: []core.Node{
						core.Text{Content: "Tray Clicked"},
					},
				}
			})
		desktop.NewTray(cx, desktop.TrayOptions{
			Title: "Custom",
			OnClick: func() {
				clicks++
				panel.Toggle()
			},
		})
	}, opts...)

	app.ClickTrayTitle("Custom", core.MouseButtonLeft)
	if clicks != 1 {
		t.Fatalf("OnClick count = %d, want 1", clicks)
	}
	panel := app.Surface("id:custom-tray-panel")
	panel.Find("text:Tray Clicked")

	if nsgotest.Target() != "" {
		app.WaitUntil(5*time.Second, func() bool { return panel.WindowState().Visible })
		panel.Screenshot("custom-tray-panel")
		img := panel.Capture()
		b := img.Bounds()
		got := color.RGBAModel.Convert(img.At(b.Min.X+b.Dx()/2, b.Min.Y+b.Dy()*3/4)).(color.RGBA)
		if got.B < 120 || got.R > 80 || got.A < 200 {
			t.Fatalf("panel capture pixel = %v, want blue panel background", got)
		}
	}
}

func TestClickTrayRightClickChoosesMenu(t *testing.T) {
	opts := []nsgotest.Option{nsgotest.Storage(map[string]string{"tray.welcomed": "1"})}
	if nsgotest.Target() == "" {
		opts = append(opts, nsgotest.Environment(core.Environment{OS: core.OSMacOS, Idiom: core.IdiomDesktop}))
	}
	app := nsgotest.StartApp(t, App, opts...)
	panel := app.Surface("index:0")

	app.ClickTray("index:0", core.MouseButtonRight)
	app.ChoosePopup("Count")
	panel.Find("text:1")
}
