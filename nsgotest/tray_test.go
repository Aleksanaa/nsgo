package nsgotest

import (
	"bytes"
	"errors"
	"fmt"
	"runtime"
	"strings"
	"testing"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/desktop"
	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/testhost"
)

func TestClickTrayByIndexAndTitle(t *testing.T) {
	if Target() != "" {
		t.Skip("checks the headless model")
	}
	var primary int
	var selected int
	app := StartApp(t, func(cx *core.Scope) {
		desktop.NewTray(cx, desktop.TrayOptions{Title: "status", OnClick: func() { primary++ }})
		desktop.NewTray(cx, desktop.TrayOptions{Title: "tools", Menu: func() []core.MenuItem {
			return []core.MenuItem{{Label: "Settings", OnSelect: func() { selected++ }}}
		}})
		cx.SetMainView(func(*core.Scope) core.Node { return core.Text{Content: "main"} })
	}, Environment(core.Environment{OS: core.OSMacOS, Idiom: core.IdiomDesktop}))

	app.ClickTrayIndex(0, core.MouseButtonLeft)
	if primary != 1 {
		t.Fatalf("primary clicks = %d, want 1", primary)
	}

	want := core.Bounds{Origin: core.Point{X: 10, Y: 20}, Size: core.Size{Width: 30, Height: 22}}
	app.ClickTrayTitle("tools", core.MouseButtonRight, want)
	app.ChoosePopup("Settings")
	if selected != 1 {
		t.Fatalf("menu selections = %d, want 1", selected)
	}
}

func TestClickTrayReportsUnavailableBoundsByDefault(t *testing.T) {
	if Target() != "" {
		t.Skip("checks the headless model")
	}
	var available bool
	app := StartApp(t, func(cx *core.Scope) {
		var tray *desktop.Tray
		tray = desktop.NewTray(cx, desktop.TrayOptions{Title: "status", OnClick: func() {
			_, available = tray.ClickBounds()
		}})
		cx.SetMainView(func(*core.Scope) core.Node { return core.Text{Content: "main"} })
	}, Environment(core.Environment{OS: core.OSMacOS, Idiom: core.IdiomDesktop}))
	app.ClickTray("title:status", core.MouseButtonLeft)
	if available {
		t.Fatal("headless tray click unexpectedly reported bounds")
	}
}

func TestSetTrayVisibleDrivesTheAppsFallback(t *testing.T) {
	if Target() != "" {
		t.Skip("checks the headless model")
	}
	app := StartApp(t, func(cx *core.Scope) {
		tray := desktop.NewTray(cx, desktop.TrayOptions{Title: "recording"})
		cx.SetMainView(func(*core.Scope) core.Node {
			return core.Show{When: tray.Visible, Then: func(*core.Scope) core.Node { return core.Text{Content: "in the menu bar"} },
				Else: func(*core.Scope) core.Node { return core.Text{Content: "Stop recording"} }}
		})
	}, Environment(core.Environment{OS: core.OSMacOS, Idiom: core.IdiomDesktop}))
	if !app.Exists("text:in the menu bar") || app.Exists("text:Stop recording") {
		t.Fatalf("visible tray: %s", app.Dump())
	}
	app.SetTrayVisible("title:recording", false)
	if !app.Exists("text:Stop recording") {
		t.Fatalf("hidden tray showed no fallback: %s", app.Dump())
	}
	app.SetTrayVisible("index:0", true)
	if app.Exists("text:Stop recording") {
		t.Fatalf("fallback stayed after the tray showed again: %s", app.Dump())
	}
}

func TestTrayAccessorsTrackIconTemplateTooltipTitleAndVisibility(t *testing.T) {
	if Target() != "" {
		t.Skip("checks the headless model")
	}
	idlePNG := []byte{0x89, 'P', 'N', 'G', 0x01}
	recordingPNG := []byte{0x89, 'P', 'N', 'G', 0x02}
	pausedPNG := []byte{0x89, 'P', 'N', 'G', 0x03}

	var tray *desktop.Tray
	state := 0
	app := StartApp(t, func(cx *core.Scope) {
		tray = desktop.NewTray(cx, desktop.TrayOptions{
			Title:    "Reel",
			Tooltip:  "Idle",
			Icon:     idlePNG,
			Template: true,
			OnClick: func() {
				state++
				switch state {
				case 1:
					tray.SetIcon(recordingPNG, false)
					tray.SetTooltip("Recording")
					tray.SetTitle("0:01")
				case 2:
					tray.SetIcon(pausedPNG, true)
					tray.SetTooltip("Paused")
					tray.SetTitle("Paused")
				}
			},
		})
	}, Environment(core.Environment{OS: core.OSMacOS, Idiom: core.IdiomDesktop}))

	trays := app.Trays()
	if len(trays) != 1 {
		t.Fatalf("len(Trays) = %d, want 1", len(trays))
	}
	got := app.Tray("title:Reel")
	if got.ID == 0 || got.Title != "Reel" || got.Tooltip != "Idle" || !bytes.Equal(got.Icon, idlePNG) || !got.Template || got.HasView || !got.Visible || got.Surface != nil {
		t.Fatalf("initial tray = %+v", got)
	}
	if byIndex := app.Tray("index:0"); byIndex.ID != got.ID || byIndex.Tooltip != got.Tooltip || !bytes.Equal(byIndex.Icon, got.Icon) {
		t.Fatalf("Tray(index:0) = %+v, want %+v", byIndex, got)
	}

	// Mutating the returned slice or source slice must not change the recorded icon.
	got.Icon[0] = 0x00
	idlePNG[0] = 0xff
	if !bytes.Equal(app.Tray("index:0").Icon, []byte{0x89, 'P', 'N', 'G', 0x01}) {
		t.Fatalf("icon bytes were aliased: %x", app.Tray("index:0").Icon)
	}

	// Click transitions to recording state.
	app.ClickTray("index:0", core.MouseButtonLeft)
	got = app.Tray("title:0:01")
	if got.Title != "0:01" || got.Tooltip != "Recording" || !bytes.Equal(got.Icon, recordingPNG) || got.Template || !got.Visible {
		t.Fatalf("recording tray = %+v", got)
	}

	// Hiding the tray updates Tray.Visible and stays false across option updates.
	app.SetTrayVisible("index:0", false)
	if app.Tray("index:0").Visible {
		t.Fatal("Tray.Visible stayed true after SetTrayVisible(false)")
	}
	app.ClickTray("index:0", core.MouseButtonLeft)
	got = app.Tray("title:Paused")
	if got.Title != "Paused" || got.Tooltip != "Paused" || !bytes.Equal(got.Icon, pausedPNG) || !got.Template || got.Visible {
		t.Fatalf("paused hidden tray = %+v", got)
	}

	// Showing the tray again flips Visible back to true.
	app.SetTrayVisible("title:Paused", true)
	if !app.Tray("index:0").Visible {
		t.Fatal("Tray.Visible stayed false after SetTrayVisible(true)")
	}
}

func TestTraysOmitRemovedIcons(t *testing.T) {
	if Target() != "" {
		t.Skip("checks the headless model")
	}
	var first, second *desktop.Tray
	app := StartApp(t, func(cx *core.Scope) {
		first = desktop.NewTray(cx, desktop.TrayOptions{Title: "first", Tooltip: "First"})
		second = desktop.NewTray(cx, desktop.TrayOptions{Title: "second", Tooltip: "Second"})
		cx.SetMainView(func(*core.Scope) core.Node { return core.Text{Content: "main"} })
	}, Environment(core.Environment{OS: core.OSMacOS, Idiom: core.IdiomDesktop}))

	if trays := app.Trays(); len(trays) != 2 || trays[0].Title != "first" || trays[1].Title != "second" {
		t.Fatalf("initial trays = %+v", trays)
	}

	app.Post(func() { first.Remove() })
	trays := app.Trays()
	if len(trays) != 1 || trays[0].Title != "second" || trays[0].Tooltip != "Second" {
		t.Fatalf("trays after removing first = %+v", trays)
	}
	if got := app.Tray("index:0"); got.Title != "second" {
		t.Fatalf("Tray(index:0) after removing first = %+v", got)
	}

	app.Post(func() { second.Remove() })
	if trays := app.Trays(); len(trays) != 0 {
		t.Fatalf("trays after removing all = %+v, want empty", trays)
	}
}

func TestTrayViewExposesSurfaceContent(t *testing.T) {
	if Target() != "" {
		t.Skip("checks the headless model")
	}
	var label *core.Signal[string]
	var tray *desktop.Tray
	app := StartApp(t, func(cx *core.Scope) {
		label = core.NewSignal(cx, "Idle")
		tray = desktop.NewTray(cx, desktop.TrayOptions{
			Title:   "Reel",
			Tooltip: "Reel Idle",
			Width:   40,
			View: func(cx *core.Scope) core.Node {
				return core.View{
					TestID: "tray-root",
					Children: []core.Node{
						core.Dynamic(func(*core.Scope) core.Node {
							return core.Text{Content: label.Get()}
						}),
					},
				}
			},
		})
	}, Environment(core.Environment{OS: core.OSMacOS, Idiom: core.IdiomDesktop}))

	got := app.Tray("title:Reel")
	if !got.HasView || got.Surface == nil {
		t.Fatalf("view tray = %+v, want HasView and Surface", got)
	}
	cfg := got.Surface.Config()
	if cfg.Kind != SurfaceTrayIcon || cfg.Tray != got.ID || cfg.Width != 40 || cfg.Height != 22 {
		t.Fatalf("tray surface config = %+v", cfg)
	}
	got.Surface.Find("text:Idle")
	if byID := app.Surface("id:tray-root"); byID != got.Surface {
		t.Fatalf("Surface(id:tray-root) = %p, want %p", byID, got.Surface)
	}

	app.Post(func() {
		label.Set("REC")
		tray.SetTooltip("Recording")
	})
	got = app.Tray("index:0")
	if got.Tooltip != "Recording" {
		t.Fatalf("updated tooltip = %q, want Recording", got.Tooltip)
	}
	got.Surface.Find("text:REC")

	app.Post(func() { tray.Remove() })
	if len(app.Trays()) != 0 {
		t.Fatalf("Trays after Remove = %+v, want empty", app.Trays())
	}
	if len(app.Surfaces()) != 0 {
		t.Fatalf("Surfaces after Remove = %d, want 0", len(app.Surfaces()))
	}
}

func TestTraySelectorDiagnostics(t *testing.T) {
	if Target() != "" {
		t.Skip("checks the headless model")
	}
	msg := fails(t, func(tb testing.TB) {
		app := StartApp(tb, func(cx *core.Scope) {
			desktop.NewTray(cx, desktop.TrayOptions{Title: "dup"})
			desktop.NewTray(cx, desktop.TrayOptions{Title: "dup"})
		}, Environment(core.Environment{OS: core.OSMacOS, Idiom: core.IdiomDesktop}))
		app.Tray("title:dup")
	})
	if !strings.Contains(msg, "matched more than one icon") {
		t.Fatalf("duplicate title reported %q", msg)
	}

	msg = fails(t, func(tb testing.TB) {
		app := StartApp(tb, func(cx *core.Scope) {
			tr := desktop.NewTray(cx, desktop.TrayOptions{Title: "gone"})
			tr.Remove()
		}, Environment(core.Environment{OS: core.OSMacOS, Idiom: core.IdiomDesktop}))
		app.Tray("title:gone")
	})
	if !strings.Contains(msg, "matched no open icon") {
		t.Fatalf("removed tray reported %q", msg)
	}

	msg = fails(t, func(tb testing.TB) {
		app := StartApp(tb, func(cx *core.Scope) {}, Environment(core.Environment{OS: core.OSMacOS, Idiom: core.IdiomDesktop}))
		app.Tray("bad")
	})
	if !strings.Contains(msg, "invalid tray selector") {
		t.Fatalf("invalid selector reported %q", msg)
	}
}

type trayClickCall struct {
	id     uint32
	button driver.MouseButton
}

type trayRecordingSurface struct {
	recordingSurface
	clicks []trayClickCall
	err    error
}

func (s *trayRecordingSurface) ClickTray(id uint32, button driver.MouseButton) error {
	s.clicks = append(s.clicks, trayClickCall{id: id, button: button})
	return s.err
}

type traySkipTB struct {
	testing.TB
	skipped string
}

func (s *traySkipTB) Helper() {}
func (s *traySkipTB) Skip(args ...any) {
	s.skipped = strings.TrimSpace(fmt.Sprint(args...))
	runtime.Goexit()
}
func (s *traySkipTB) Skipf(format string, args ...any) {
	s.skipped = fmt.Sprintf(format, args...)
	runtime.Goexit()
}

func TestTargetClickTray(t *testing.T) {
	if Target() != "" {
		t.Skip("checks target routing with fake surfaces")
	}

	t.Run("routes left and right clicks to root source", func(t *testing.T) {
		app := StartApp(t, func(cx *core.Scope) {
			desktop.NewTray(cx, desktop.TrayOptions{Title: "status"})
			desktop.NewTray(cx, desktop.TrayOptions{Title: "tools"})
			cx.SetMainView(func(*core.Scope) core.Node { return core.Text{Content: "main"} })
		}, Environment(core.Environment{OS: core.OSMacOS, Idiom: core.IdiomDesktop}))

		source := &trayRecordingSurface{}
		mainWindow := &recordingSurface{}
		app.target = &target{a: app, source: source, surface: mainWindow}
		defer func() { app.target = nil }()

		wantBounds := core.Bounds{Origin: core.Point{X: 10, Y: 20}, Size: core.Size{Width: 30, Height: 22}}
		app.ClickTrayIndex(0, core.MouseButtonLeft)
		app.ClickTrayTitle("tools", core.MouseButtonRight, wantBounds)

		if len(source.clicks) != 2 {
			t.Fatalf("recorded %d tray clicks, want 2: %+v", len(source.clicks), source.clicks)
		}
		if source.clicks[0] != (trayClickCall{id: 1, button: driver.MouseButtonLeft}) {
			t.Fatalf("first click = %+v, want {id:1 button:left}", source.clicks[0])
		}
		if source.clicks[1] != (trayClickCall{id: 2, button: driver.MouseButtonRight}) {
			t.Fatalf("second click = %+v, want {id:2 button:right}", source.clicks[1])
		}
	})

	t.Run("unsupported target skips before selector lookup", func(t *testing.T) {
		app := StartApp(t, func(cx *core.Scope) {
			cx.SetMainView(func(*core.Scope) core.Node { return core.Text{Content: "main"} })
		}, Environment(core.Environment{OS: core.OSIOS}))

		capTB := &traySkipTB{TB: t}
		app.t = capTB
		app.target = &target{a: app, surface: &recordingSurface{}}
		defer func() { app.target = nil; app.t = t }()

		reached := false
		done := make(chan struct{})
		go func() {
			defer close(done)
			app.ClickTray("index:0", core.MouseButtonLeft)
			reached = true
		}()
		<-done
		if reached {
			t.Fatal("ClickTray continued on a non-TraySurface host")
		}
		if !strings.Contains(capTB.skipped, "desktop targets") {
			t.Fatalf("skip reason = %q, want desktop targets hint", capTB.skipped)
		}
	})

	t.Run("ErrNoTray skips cleanly", func(t *testing.T) {
		app := StartApp(t, func(cx *core.Scope) {
			desktop.NewTray(cx, desktop.TrayOptions{Title: "status"})
		}, Environment(core.Environment{OS: core.OSLinux, Idiom: core.IdiomDesktop}))

		capTB := &traySkipTB{TB: t}
		app.t = capTB
		app.target = &target{a: app, surface: &trayRecordingSurface{err: testhost.ErrNoTray}}
		defer func() { app.target = nil; app.t = t }()

		reached := false
		done := make(chan struct{})
		go func() {
			defer close(done)
			app.ClickTray("title:status", core.MouseButtonLeft)
			reached = true
		}()
		<-done
		if reached {
			t.Fatal("ClickTray continued after ErrNoTray")
		}
		if !strings.Contains(capTB.skipped, testhost.ErrNoTray.Error()) {
			t.Fatalf("skip reason = %q, want %q", capTB.skipped, testhost.ErrNoTray.Error())
		}
	})

	t.Run("surface error fails the step", func(t *testing.T) {
		msg := fails(t, func(tb testing.TB) {
			app := StartApp(tb, func(cx *core.Scope) {
				desktop.NewTray(cx, desktop.TrayOptions{Title: "status"})
			}, Environment(core.Environment{OS: core.OSMacOS, Idiom: core.IdiomDesktop}))
			app.target = &target{a: app, surface: &trayRecordingSurface{err: errors.New("no tray icon 1")}}
			defer func() { app.target = nil }()
			app.ClickTray("title:status", core.MouseButtonLeft)
		})
		if !strings.Contains(msg, "no tray icon 1") {
			t.Fatalf("failure = %q, want backend error", msg)
		}
	})
}
