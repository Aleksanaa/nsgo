//go:build nsgodev

package core

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"

	"github.com/nsgo-dev/nsgo/internal/devtools"
	"github.com/nsgo-dev/nsgo/internal/driver"
)

func TestDevKeepSavesAndRestoresSignalAcrossRestarts(t *testing.T) {
	devtools.LoadState(nil)
	t.Cleanup(func() { devtools.LoadState(nil) })

	// First run: register a signal, mutate it, snapshot state as devServer would.
	root1 := NewRoot(RootOptions{Post: func(func()) {}})
	count1 := NewSignal(root1, 1)
	DevKeep(root1, "counter", count1)
	count1.Set(42)
	snap := devtools.SnapshotState()
	root1.Dispose()

	// Simulated restart: clear in-memory state, reload snapshot from dev server.
	devtools.LoadState(nil)
	devtools.LoadState(snap)

	var seenOnFirstRender int
	h := newHost(t, Size{Width: 100, Height: 100}, func(cx *Scope) Node {
		count2 := NewSignal(cx, 1)
		DevKeep(cx, "counter", count2)
		seenOnFirstRender = count2.Get()
		return View{}
	})
	h.commit()
	if seenOnFirstRender != 42 {
		t.Fatalf("restored counter on first render = %d, want 42", seenOnFirstRender)
	}
}

func TestDevKeepFuncTypeMismatchAndUnserializable(t *testing.T) {
	devtools.LoadState(map[string]json.RawMessage{
		"num": json.RawMessage(`"not-an-int"`),
	})
	t.Cleanup(func() { devtools.LoadState(nil) })

	root := NewRoot(RootOptions{Post: func(func()) {}})
	defer root.Dispose()

	// Mismatched type must cleanly keep default value.
	num := NewSignal(root, 7)
	DevKeep(root, "num", num)
	if got := num.Get(); got != 7 {
		t.Fatalf("mismatched restore produced %d, want default 7", got)
	}

	// Unserializable values (func) must not panic and must not be stored.
	fn := NewSignalFunc(root, func() {}, nil)
	DevKeep(root, "bad-fn", fn)
	if _, ok := devtools.ReadState("bad-fn"); ok {
		t.Fatal("unserializable func value was unexpectedly stored")
	}

	// DevKeepFunc with custom struct round-trips cleanly.
	type filter struct {
		Query string
		Page  int
	}
	sig := NewSignal(root, filter{Query: "go", Page: 3})
	DevKeepFunc(root, "filter", sig.Get, sig.Set)
	snap := devtools.SnapshotState()

	devtools.LoadState(snap)
	root2 := NewRoot(RootOptions{Post: func(func()) {}})
	defer root2.Dispose()
	var restored filter
	sig2 := NewSignal(root2, filter{})
	DevKeepFunc(root2, "filter", sig2.Get, func(v filter) {
		restored = v
		sig2.Set(v)
	})
	if restored != (filter{Query: "go", Page: 3}) {
		t.Fatalf("restored filter = %+v, want {Query:go Page:3}", restored)
	}
}

func TestDevKeepStopsSavingAfterScopeDisposal(t *testing.T) {
	devtools.LoadState(nil)
	t.Cleanup(func() { devtools.LoadState(nil) })

	root := NewRoot(RootOptions{Post: func(func()) {}})
	defer root.Dispose()
	child := root.Child()
	sig := NewSignal(root, "before")
	DevKeep(child, "scoped", sig)
	sig.Set("saved")
	child.Dispose()
	sig.Set("after-dispose")

	raw, ok := devtools.ReadState("scoped")
	if !ok || string(raw) != `"saved"` {
		t.Fatalf("stored value after disposal = %q (%v), want %q", raw, ok, `"saved"`)
	}
}

func TestDevSecondaryWindowStateSnapshotRoundTrip(t *testing.T) {
	devtools.LoadState(nil)
	devtools.SetStateWriter(func(string, json.RawMessage) {}, func() {})
	t.Cleanup(func() {
		devtools.SetStateWriter(nil, nil)
		devtools.LoadState(nil)
	})

	// Run 1: open main window, a keyed secondary window, and a titled secondary window.
	var inspector1, preview1 *Window
	w1 := newWindows(t, func(cx *Scope) {
		cx.SetMainView(func(*Scope) Node { return View{} })
		inspector1 = cx.OpenWindow(WindowOptions{Key: "inspector", Title: "Inspector", Width: 300, Height: 400}, func(*Scope) Node {
			return View{}
		})
		preview1 = cx.OpenWindow(WindowOptions{Title: "Preview", Width: 400, Height: 300}, func(*Scope) Node {
			return View{}
		})
	})
	// Update primary window frame + secondary window frames, including maximized and fullscreen transitions.
	mainFrame := WindowFrame{X: 50, Y: 60, Width: 900, Height: 700, Move: true}
	w1.app.Surfaces()[0].SetEnvironment(driver.Environment{WindowFrame: mainFrame})

	inspectorFrame := WindowFrame{X: 980, Y: 100, Width: 360, Height: 520, Move: true}
	inspector1.t.SetEnvironment(driver.Environment{WindowFrame: inspectorFrame})
	// Maximizing keeps the regular frame while recording Maximized=true.
	inspector1.t.SetEnvironment(driver.Environment{WindowFrame: WindowFrame{X: 0, Y: 0, Width: 1920, Height: 1080, Move: true}, Maximized: true})
	// Minimized updates must be ignored so they do not overwrite the saved frame.
	inspector1.t.SetEnvironment(driver.Environment{WindowFrame: WindowFrame{X: -32000, Y: -32000, Width: 160, Height: 28, Move: true}, Minimized: true})

	previewFrame := WindowFrame{X: 200, Y: 140, Width: 640, Height: 480, Move: true}
	preview1.t.SetEnvironment(driver.Environment{WindowFrame: previewFrame})
	preview1.t.SetEnvironment(driver.Environment{WindowFrame: WindowFrame{X: 0, Y: 0, Width: 1920, Height: 1080, Move: true}, FullScreen: true})

	snap := devtools.SnapshotState()
	if _, ok := snap["nsgo:win:g0:main"]; !ok {
		t.Fatalf("missing primary window snapshot nsgo:win:g0:main in %v", snap)
	}
	if _, ok := snap["nsgo:win:g0:key:inspector"]; !ok {
		t.Fatalf("missing keyed secondary window snapshot in %v", snap)
	}
	if _, ok := snap["nsgo:win:g0:title:Preview#0"]; !ok {
		t.Fatalf("missing titled secondary window snapshot in %v", snap)
	}
	w1.root.Dispose()

	// Simulated restart: clear and reload snapshot from dev server.
	devtools.LoadState(nil)
	devtools.LoadState(snap)

	var preview2 *Window
	w2 := newWindows(t, func(cx *Scope) {
		cx.SetMainView(func(*Scope) Node { return View{} })
		cx.OpenWindow(WindowOptions{Key: "inspector", Title: "Inspector", Width: 300, Height: 400}, func(*Scope) Node {
			return View{}
		})
		preview2 = cx.OpenWindow(WindowOptions{Title: "Preview", Width: 400, Height: 300}, func(*Scope) Node {
			return View{}
		})
	})
	defer w2.root.Dispose()

	opened := w2.take(0, driver.ItemOpenSurface)
	if len(opened) != 3 {
		t.Fatalf("opened surfaces = %d, want 3 (main + 2 secondary)", len(opened))
	}
	inspCfg := opened[1].Surface()
	if inspCfg.Frame != inspectorFrame || inspCfg.Width != inspectorFrame.Width || inspCfg.Height != inspectorFrame.Height || !inspCfg.Maximized {
		t.Fatalf("restored inspector SurfaceConfig = %+v, want frame %+v maximized=true", inspCfg, inspectorFrame)
	}
	prevCfg := opened[2].Surface()
	if prevCfg.Frame != previewFrame || prevCfg.Width != previewFrame.Width || prevCfg.Height != previewFrame.Height || prevCfg.Maximized {
		t.Fatalf("restored preview SurfaceConfig = %+v, want frame %+v maximized=false", prevCfg, previewFrame)
	}
	// Preview had FullScreen=true, so attachDevWindowState must emit WindowSetFullScreen.
	previewCmds := w2.take(preview2.t.id, driver.ItemWindow)
	foundFS := false
	for _, item := range previewCmds {
		if cmd := item.Window(); cmd != nil && cmd.Action == driver.WindowSetFullScreen && cmd.On {
			foundFS = true
		}
	}
	if !foundFS {
		t.Fatalf("restored fullscreen preview emitted commands %+v, want WindowSetFullScreen(true)", previewCmds)
	}
}

func TestDevUnkeyedWindowReopenRestoresLastPositionAndBoundsKeys(t *testing.T) {
	devtools.LoadState(nil)
	devtools.SetStateWriter(func(string, json.RawMessage) {}, func() {})
	t.Cleanup(func() {
		devtools.SetStateWriter(nil, nil)
		devtools.LoadState(nil)
	})

	var appScope *Scope
	var settings *Window
	w1 := newWindows(t, func(cx *Scope) {
		appScope = cx
		cx.SetMainView(func(*Scope) Node { return View{} })
		settings = cx.OpenWindow(WindowOptions{Title: "Settings", Width: 320, Height: 240}, func(*Scope) Node {
			return View{}
		})
	})

	// Move initial Settings window to Frame A, close it, reopen and move through several frames.
	frameA := WindowFrame{X: 10, Y: 20, Width: 360, Height: 280, Move: true}
	settings.t.SetEnvironment(driver.Environment{WindowFrame: frameA})
	settings.Close()
	w1.commit()

	// Closing the only Settings window must drop its dead key.
	for k := range devtools.SnapshotState() {
		if strings.Contains(k, "title:Settings") {
			t.Fatalf("closed unkeyed window kept stale key %q", k)
		}
	}

	var lastFrame WindowFrame
	for i := range 5 {
		reopened := appScope.OpenWindow(WindowOptions{Title: "Settings", Width: 320, Height: 240}, func(*Scope) Node {
			return View{}
		})
		w1.commit()
		lastFrame = WindowFrame{X: Points(100 + i*40), Y: Points(80 + i*25), Width: Points(400 + i*10), Height: Points(300 + i*10), Move: true}
		reopened.t.SetEnvironment(driver.Environment{WindowFrame: lastFrame})
		if i < 4 {
			reopened.Close()
			w1.commit()
		}
	}

	// Open two more simultaneous unkeyed windows, then close them; stored keys must stay bounded by live windows.
	extra1 := appScope.OpenWindow(WindowOptions{Title: "Settings", Width: 320, Height: 240}, func(*Scope) Node { return View{} })
	extra2 := appScope.OpenWindow(WindowOptions{Title: "Settings", Width: 320, Height: 240}, func(*Scope) Node { return View{} })
	w1.commit()
	extra1.t.SetEnvironment(driver.Environment{WindowFrame: WindowFrame{X: 500, Y: 500, Width: 300, Height: 200, Move: true}})
	extra2.t.SetEnvironment(driver.Environment{WindowFrame: WindowFrame{X: 600, Y: 600, Width: 300, Height: 200, Move: true}})
	extra1.Close()
	extra2.Close()
	w1.commit()

	snap := devtools.SnapshotState()
	settingsKeys := 0
	for k := range snap {
		if strings.Contains(k, "title:Settings") {
			settingsKeys++
		}
	}
	if settingsKeys != 1 {
		t.Fatalf("stored Settings window keys = %d (%v), want 1", settingsKeys, snap)
	}
	w1.root.Dispose()

	// Simulated restart: first Settings window must restore lastFrame, not frameA.
	devtools.LoadState(nil)
	devtools.LoadState(snap)

	w2 := newWindows(t, func(cx *Scope) {
		cx.SetMainView(func(*Scope) Node { return View{} })
		cx.OpenWindow(WindowOptions{Title: "Settings", Width: 320, Height: 240}, func(*Scope) Node {
			return View{}
		})
	})
	defer w2.root.Dispose()

	opened := w2.take(0, driver.ItemOpenSurface)
	if len(opened) != 2 {
		t.Fatalf("opened surfaces = %d, want 2", len(opened))
	}
	cfg := opened[1].Surface()
	if cfg.Frame != lastFrame || cfg.Width != lastFrame.Width || cfg.Height != lastFrame.Height {
		t.Fatalf("restored Settings window = %+v, want last frame %+v (not stale %+v)", cfg, lastFrame, frameA)
	}
}

func TestDevNavRemountRestoresLastStackAndBoundsKeys(t *testing.T) {
	devtools.LoadState(nil)
	t.Cleanup(func() { devtools.LoadState(nil) })

	root1 := NewRoot(RootOptions{Post: func(func()) {}})
	// Mount and unmount a nav several times; each disposal must free its slot and drop its key.
	for i := range 4 {
		child := root1.Child()
		routes := NewSignalFunc(child, []string{"root"}, nil)
		DevKeepNav(child, routes.Get, routes.Set)
		routes.Set([]string{"root", "old-" + string(rune('a'+i))})
		child.Dispose()
		if snap := devtools.SnapshotState(); len(snap) != 0 {
			t.Fatalf("after unmount %d, stale nav keys remained: %v", i, snap)
		}
	}

	// Final live mount before restart.
	live := root1.Child()
	liveRoutes := NewSignalFunc(live, []string{"root"}, nil)
	DevKeepNav(live, liveRoutes.Get, liveRoutes.Set)
	liveRoutes.Set([]string{"root", "latest", "detail"})

	snap := devtools.SnapshotState()
	if len(snap) != 1 {
		t.Fatalf("stored nav keys = %d (%v), want 1", len(snap), snap)
	}
	root1.Dispose()

	// Simulated restart: fresh nav must restore ["root", "latest", "detail"].
	devtools.LoadState(nil)
	devtools.LoadState(snap)

	root2 := NewRoot(RootOptions{Post: func(func()) {}})
	defer root2.Dispose()
	restored := NewSignalFunc(root2, []string{"root"}, nil)
	DevKeepNav(root2, restored.Get, restored.Set)
	if got, want := restored.Get(), []string{"root", "latest", "detail"}; !slices.Equal(got, want) {
		t.Fatalf("restored nav stack = %v, want %v", got, want)
	}
}

func TestDevTwoGraphsKeepSeparateWindowAndNavStateAcrossRestart(t *testing.T) {
	devtools.LoadState(nil)
	devtools.SetStateWriter(func(string, json.RawMessage) {}, func() {})
	t.Cleanup(func() {
		devtools.SetStateWriter(nil, nil)
		devtools.LoadState(nil)
	})

	// Run 1: two live graphs in the same process, each with an unkeyed "Settings" window and a string nav.
	var winA1, winB1 *Window
	var navA1, navB1 *Signal[[]string]
	gA1 := newWindows(t, func(cx *Scope) {
		cx.SetMainView(func(*Scope) Node { return View{} })
		winA1 = cx.OpenWindow(WindowOptions{Title: "Settings", Width: 300, Height: 200}, func(*Scope) Node { return View{} })
		navA1 = NewSignalFunc(cx, []string{"a-home"}, nil)
		DevKeepNav(cx, navA1.Get, navA1.Set)
	})
	gB1 := newWindows(t, func(cx *Scope) {
		cx.SetMainView(func(*Scope) Node { return View{} })
		winB1 = cx.OpenWindow(WindowOptions{Title: "Settings", Width: 300, Height: 200}, func(*Scope) Node { return View{} })
		navB1 = NewSignalFunc(cx, []string{"b-home"}, nil)
		DevKeepNav(cx, navB1.Get, navB1.Set)
	})

	frameA := WindowFrame{X: 111, Y: 122, Width: 410, Height: 310, Move: true}
	frameB := WindowFrame{X: 777, Y: 288, Width: 520, Height: 420, Move: true}
	winA1.t.SetEnvironment(driver.Environment{WindowFrame: frameA})
	winB1.t.SetEnvironment(driver.Environment{WindowFrame: frameB})
	navA1.Set([]string{"a-home", "a-settings"})
	navB1.Set([]string{"b-home", "b-profile", "b-edit"})

	snap := devtools.SnapshotState()
	gA1.root.Dispose()
	gB1.root.Dispose()

	// Simulated restart: two graphs start again and must restore their own state without colliding.
	devtools.LoadState(nil)
	devtools.LoadState(snap)

	var navA2, navB2 *Signal[[]string]
	gA2 := newWindows(t, func(cx *Scope) {
		cx.SetMainView(func(*Scope) Node { return View{} })
		cx.OpenWindow(WindowOptions{Title: "Settings", Width: 300, Height: 200}, func(*Scope) Node { return View{} })
		navA2 = NewSignalFunc(cx, []string{"a-home"}, nil)
		DevKeepNav(cx, navA2.Get, navA2.Set)
	})
	defer gA2.root.Dispose()
	gB2 := newWindows(t, func(cx *Scope) {
		cx.SetMainView(func(*Scope) Node { return View{} })
		cx.OpenWindow(WindowOptions{Title: "Settings", Width: 300, Height: 200}, func(*Scope) Node { return View{} })
		navB2 = NewSignalFunc(cx, []string{"b-home"}, nil)
		DevKeepNav(cx, navB2.Get, navB2.Set)
	})
	defer gB2.root.Dispose()

	cfgA := gA2.take(0, driver.ItemOpenSurface)[1].Surface()
	cfgB := gB2.take(0, driver.ItemOpenSurface)[1].Surface()
	if cfgA.Frame != frameA {
		t.Fatalf("graph A restored frame = %+v, want %+v", cfgA.Frame, frameA)
	}
	if cfgB.Frame != frameB {
		t.Fatalf("graph B restored frame = %+v, want %+v", cfgB.Frame, frameB)
	}
	if got, want := navA2.Get(), []string{"a-home", "a-settings"}; !slices.Equal(got, want) {
		t.Fatalf("graph A restored nav = %v, want %v", got, want)
	}
	if got, want := navB2.Get(), []string{"b-home", "b-profile", "b-edit"}; !slices.Equal(got, want) {
		t.Fatalf("graph B restored nav = %v, want %v", got, want)
	}
}
