package nsgotest

import (
	"strings"
	"testing"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/desktop"
)

func TestHotKeyRunsRegisteredCallback(t *testing.T) {
	if Target() != "" {
		t.Skip("checks the headless model")
	}
	app := Start(t, func(cx *core.Scope) core.Node {
		recording := core.NewSignal(cx, false)
		desktop.RegisterHotKey(cx, "mod+shift+6", func() {
			recording.Set(!recording.Get())
		})
		return core.Text{ContentFunc: func() string {
			if recording.Get() {
				return "recording"
			}
			return "idle"
		}}
	})

	app.Find("text:idle")
	app.HotKey("mod+shift+6")
	app.Find("text:recording")
	app.HotKey("Shift+Mod+6")
	app.Find("text:idle")
}

func TestHotKeyTrayOnlyAppWithoutMainWindow(t *testing.T) {
	if Target() != "" {
		t.Skip("checks the headless model")
	}
	var tray *desktop.Tray
	var recording bool
	app := StartApp(t, func(cx *core.Scope) {
		tray = desktop.NewTray(cx, desktop.TrayOptions{Title: "Idle"})
		desktop.RegisterHotKey(cx, "mod+shift+6", func() {
			recording = !recording
			if recording {
				tray.SetTitle("REC")
			} else {
				tray.SetTitle("Idle")
			}
		})
	}, Environment(core.Environment{OS: core.OSMacOS, Idiom: core.IdiomDesktop}))

	if got := app.Tray("index:0").Title; got != "Idle" {
		t.Fatalf("initial tray title = %q, want Idle", got)
	}
	app.HotKey("mod+shift+6")
	if got := app.Tray("index:0").Title; got != "REC" {
		t.Fatalf("tray title after HotKey = %q, want REC", got)
	}
	app.HotKey("cmd+shift+6")
	if got := app.Tray("index:0").Title; got != "Idle" {
		t.Fatalf("tray title after cmd+shift+6 = %q, want Idle", got)
	}
}

func TestHotKeyNormalizationAndPlatformMod(t *testing.T) {
	if Target() != "" {
		t.Skip("checks the headless model")
	}
	for _, tc := range []struct {
		name      string
		os        core.OS
		matchKey  string
		rejectKey string
	}{
		{"macos", core.OSMacOS, "cmd+shift+6", "ctrl+shift+6"},
		{"windows", core.OSWindows, "ctrl+shift+6", "cmd+shift+6"},
		{"linux", core.OSLinux, "ctrl+shift+6", "cmd+shift+6"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var fires int
			app := Start(t, func(cx *core.Scope) core.Node {
				desktop.RegisterHotKey(cx, "mod+shift+6", func() { fires++ })
				desktop.RegisterHotKey(cx, "Alt+Return", func() { fires += 10 })
				return core.View{}
			}, Environment(core.Environment{OS: tc.os, Idiom: core.IdiomDesktop}))

			app.HotKey(tc.matchKey)
			app.HotKey("option + enter")
			if fires != 11 {
				t.Fatalf("fires = %d, want 11", fires)
			}

			msg := fails(t, func(tb testing.TB) {
				sub := Start(tb, func(cx *core.Scope) core.Node {
					desktop.RegisterHotKey(cx, "mod+shift+6", func() {})
					return core.View{}
				}, Environment(core.Environment{OS: tc.os, Idiom: core.IdiomDesktop}))
				sub.HotKey(tc.rejectKey)
			})
			if !strings.Contains(msg, "no live global shortcut") {
				t.Fatalf("HotKey(%q) on %s reported %q", tc.rejectKey, tc.name, msg)
			}
		})
	}
}

func TestHotKeyWindowScopedRegistrationLifecycle(t *testing.T) {
	if Target() != "" {
		t.Skip("checks the headless model")
	}
	var win *desktop.Window
	var fires int
	app := StartApp(t, func(cx *core.Scope) {
		cx.SetMainView(func(*core.Scope) core.Node { return core.Text{Content: "main"} })
		win = desktop.OpenWindow(cx, desktop.WindowOptions{Title: "Recorder"}, func(wcx *core.Scope) core.Node {
			desktop.RegisterHotKey(wcx, "mod+shift+6", func() { fires++ })
			return core.Text{Content: "recorder"}
		})
	}, Environment(core.Environment{OS: core.OSMacOS, Idiom: core.IdiomDesktop}))

	app.HotKey("mod+shift+6")
	if fires != 1 {
		t.Fatalf("fires while window open = %d, want 1", fires)
	}

	app.Post(func() { win.Close() })
	app.Settle()

	msg := fails(t, func(tb testing.TB) {
		var w *desktop.Window
		sub := StartApp(tb, func(cx *core.Scope) {
			cx.SetMainView(func(*core.Scope) core.Node { return core.Text{Content: "main"} })
			w = desktop.OpenWindow(cx, desktop.WindowOptions{Title: "Recorder"}, func(wcx *core.Scope) core.Node {
				desktop.RegisterHotKey(wcx, "mod+shift+6", func() {})
				return core.Text{Content: "recorder"}
			})
		}, Environment(core.Environment{OS: core.OSMacOS, Idiom: core.IdiomDesktop}))
		sub.Post(func() { w.Close() })
		sub.HotKey("mod+shift+6")
	})
	if !strings.Contains(msg, "no live global shortcut") {
		t.Fatalf("HotKey after window close reported %q", msg)
	}
}

func TestHotKeyDuplicateOwnerPromotion(t *testing.T) {
	if Target() != "" {
		t.Skip("checks the headless model")
	}
	var showFirst *core.Signal[bool]
	var got []string
	app := Start(t, func(cx *core.Scope) core.Node {
		showFirst = core.NewSignal(cx, true)
		return core.View{Children: []core.Node{
			core.Show{When: showFirst.Get, Then: func(scx *core.Scope) core.Node {
				desktop.RegisterHotKey(scx, "Ctrl+Alt+K", func() { got = append(got, "first") })
				return core.Text{Content: "first"}
			}},
			core.Show{When: func() bool { return true }, Then: func(scx *core.Scope) core.Node {
				desktop.RegisterHotKey(scx, "ctrl+alt+k", func() { got = append(got, "second") })
				return core.Text{Content: "second"}
			}},
		}}
	})

	// While both are mounted, the first owns the shortcut and the duplicate is taken.
	app.HotKey("ctrl+alt+k")
	if len(got) != 1 || got[0] != "first" {
		t.Fatalf("got = %v, want [first]", got)
	}

	// Disposing the first registration promotes the second to registered.
	app.Post(func() { showFirst.Set(false) })
	app.HotKey("ctrl+alt+k")
	if len(got) != 2 || got[1] != "second" {
		t.Fatalf("got after promotion = %v, want [first second]", got)
	}
}

func TestHotKeyDiagnostics(t *testing.T) {
	if Target() != "" {
		t.Skip("checks the headless model")
	}

	msg := fails(t, func(tb testing.TB) {
		app := Start(tb, func(cx *core.Scope) core.Node { return core.View{} })
		app.HotKey("mod+shift+6")
	})
	if !strings.Contains(msg, "no live global shortcut") {
		t.Fatalf("unregistered HotKey reported %q", msg)
	}

	msg = fails(t, func(tb testing.TB) {
		app := Start(tb, func(cx *core.Scope) core.Node {
			desktop.RegisterHotKey(cx, "mod+shift+6", func() {})
			return core.View{}
		}, HotKeyTaken("mod+shift+6"))
		app.HotKey("mod+shift+6")
	})
	if !strings.Contains(msg, "taken") {
		t.Fatalf("taken HotKey reported %q", msg)
	}

	msg = fails(t, func(tb testing.TB) {
		app := Start(tb, func(cx *core.Scope) core.Node {
			desktop.RegisterHotKey(cx, "alt+space", func() {})
			return core.View{}
		}, HotKeyUnsupported("alt+space"))
		app.HotKey("alt+space")
	})
	if !strings.Contains(msg, "unsupported") {
		t.Fatalf("unsupported HotKey reported %q", msg)
	}

	msg = fails(t, func(tb testing.TB) {
		var enabled *core.Signal[bool]
		app := Start(tb, func(cx *core.Scope) core.Node {
			enabled = core.NewSignal(cx, true)
			return core.Show{When: enabled.Get, Then: func(scx *core.Scope) core.Node {
				desktop.RegisterHotKey(scx, "mod+shift+6", func() {})
				return core.Text{Content: "active"}
			}}
		})
		app.HotKey("mod+shift+6")
		app.Post(func() { enabled.Set(false) })
		app.HotKey("mod+shift+6")
	})
	if !strings.Contains(msg, "no live global shortcut") {
		t.Fatalf("unmounted HotKey reported %q", msg)
	}
}
