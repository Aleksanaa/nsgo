//go:build nsgodev

package core

import (
	"encoding/json"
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
	if _, ok := snap["nsgo:win:main"]; !ok {
		t.Fatalf("missing primary window snapshot nsgo:win:main in %v", snap)
	}
	if _, ok := snap["nsgo:win:key:inspector"]; !ok {
		t.Fatalf("missing keyed secondary window snapshot in %v", snap)
	}
	if _, ok := snap["nsgo:win:title:Preview#0"]; !ok {
		t.Fatalf("missing titled secondary window snapshot in %v", snap)
	}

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
