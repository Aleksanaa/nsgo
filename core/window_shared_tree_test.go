package core

import (
	"slices"
	"strconv"
	"testing"

	"github.com/nsgo-dev/nsgo/internal/devtools"
	"github.com/nsgo-dev/nsgo/internal/driver"
)

// TestNewElementTargetsRunningOwnerSurface verifies that an external renderer
// holding a single runtime scope creates elements in whichever surface
// Window.Mount, OpenWindow, Scope.Run or a surface's RenderEffect is running
// in, while sharing signals across every window without glue (#3794).
func TestNewElementTargetsRunningOwnerSurface(t *testing.T) {
	var rtCx *Scope
	var count *Signal[int]
	var secondary *Window
	var secondaryDisposed bool

	w := newWindows(t, func(app *Scope) {
		app.SetShutdownMode(ShutdownOnExplicit)
		count = NewSignal(app, 1)
		app.SetMainView(func(mainCx *Scope) Node {
			rtCx = mainCx
			root := NewElement(rtCx, View{TestID: "main-root"})
			label := NewElement(rtCx, Text{TestID: "main-label"})
			root.Insert(label, nil)
			rtCx.RenderEffect(func() {
				label.Set(Text{TestID: "main-label", Content: "main " + strconv.Itoa(count.Get())})
			})
			return root
		})
	})

	// Open a second window from the main runtime scope and build its entire UI
	// through rtCx (the main window's scope), just as a single JS runtime does.
	secondary = rtCx.OpenWindow(WindowOptions{Key: "inspector", Title: "Inspector", Width: 240, Height: 160}, func(*Scope) Node {
		root := NewElement(rtCx, View{TestID: "sec-root"})
		label := NewElement(rtCx, Text{TestID: "sec-label"})
		root.Insert(label, nil)
		var dynamicChild *Element
		rtCx.RenderEffect(func() {
			n := count.Get()
			label.Set(Text{TestID: "sec-label", Content: "sec " + strconv.Itoa(n)})
			if dynamicChild != nil {
				root.Remove(dynamicChild)
				dynamicChild.Release()
				dynamicChild = nil
			}
			// Dynamically create a new element inside a RenderEffect triggered
			// from another surface: it must still target the secondary tree.
			if n >= 2 {
				dynamicChild = NewElement(rtCx, Text{TestID: "sec-extra", Content: "extra " + strconv.Itoa(n)})
				root.Insert(dynamicChild, nil)
			}
		})
		rtCx.Cleanup(func() { secondaryDisposed = true })
		return root
	})
	w.commit()

	mainID := w.root.MainWindow().t.ID()
	secID := secondary.t.ID()
	if mainID == secID {
		t.Fatalf("main and secondary shared surface ID %d", mainID)
	}
	if got := w.texts(mainID); !slices.Equal(got, []string{"main 1"}) {
		t.Fatalf("main texts = %q, want [main 1]", got)
	}
	if got := w.texts(secID); !slices.Equal(got, []string{"sec 1"}) {
		t.Fatalf("secondary texts = %q, want [sec 1]", got)
	}

	// Mutating the shared signal commits isolated updates to both surfaces,
	// including newly allocated elements in the secondary surface's RenderEffect.
	w.items = map[uint32][]driver.MountItem{}
	count.Set(2)
	w.commit()
	if got := w.texts(mainID); !slices.Equal(got, []string{"main 2"}) {
		t.Fatalf("main texts after update = %q, want [main 2]", got)
	}
	if got := w.texts(secID); !slices.Equal(got, []string{"sec 2", "extra 2"}) {
		t.Fatalf("secondary texts after update = %q, want [sec 2 extra 2]", got)
	}

	// Closing the secondary window disposes its scope and leaves main intact.
	w.items = map[uint32][]driver.MountItem{}
	secondary.Close()
	w.commit()
	if !secondaryDisposed {
		t.Fatal("closing secondary window did not run its content cleanup")
	}
	count.Set(3)
	w.commit()
	if got := w.texts(mainID); !slices.Equal(got, []string{"main 3"}) {
		t.Fatalf("main texts after secondary close = %q, want [main 3]", got)
	}
	if got := w.texts(secID); len(got) != 0 {
		t.Fatalf("closed secondary still emitted texts %q", got)
	}
}

func TestElementInsertRejectsCrossSurfaceElement(t *testing.T) {
	var mainEl, secEl *Element
	w := newWindows(t, func(app *Scope) {
		app.SetShutdownMode(ShutdownOnExplicit)
		app.SetMainView(func(cx *Scope) Node {
			mainEl = NewElement(cx, View{TestID: "main"})
			return mainEl
		})
		app.OpenWindow(WindowOptions{Title: "Other"}, func(cx *Scope) Node {
			secEl = NewElement(cx, View{TestID: "other"})
			return secEl
		})
	})
	_ = w

	panicked := false
	func() {
		defer func() {
			if r := recover(); r != nil {
				panicked = true
			}
		}()
		mainEl.Insert(secEl, nil)
	}()
	if !panicked {
		t.Fatal("inserting an element from another surface did not panic")
	}
	// Remove across surfaces is a safe no-op.
	mainEl.Remove(secEl)
	(*Element)(nil).Insert(secEl, nil)
	mainEl.Insert(nil, nil)
	(*Element)(nil).Remove(secEl)
	mainEl.Remove(nil)
}

func TestWindowMountFromAnotherScopeAndReplace(t *testing.T) {
	prevOverlay := devtools.MountOverlay
	overlayMounts := 0
	devtools.MountOverlay = func(s devtools.Surface) (any, func(), func()) {
		return UpdateHighlights{NoUpdates: true, Layout: LayoutAudit{Bounds: true}},
			func() { overlayMounts++ },
			nil
	}
	t.Cleanup(func() { devtools.MountOverlay = prevOverlay })

	var rtCx *Scope
	var secondary *Window
	var cleanups []string

	w := newWindows(t, func(app *Scope) {
		app.SetShutdownMode(ShutdownOnExplicit)
		app.SetMainView(func(cx *Scope) Node {
			rtCx = cx
			return Text{Content: "main"}
		})
		// Open with nil content; content will be mounted later from another scope.
		secondary = app.OpenWindow(WindowOptions{Title: "Deferred", Width: 200, Height: 120}, nil)
	})

	secID := secondary.t.ID()
	if got := w.texts(secID); len(got) != 0 {
		t.Fatalf("empty window emitted texts %q", got)
	}

	// First mount from main window's scope using rtCx with NewElement.
	w.items = map[uint32][]driver.MountItem{}
	secondary.Mount(func(*Scope) Node {
		rtCx.Cleanup(func() { cleanups = append(cleanups, "first") })
		el := NewElement(rtCx, Text{Content: "first"})
		return el
	})
	w.commit()
	if got := w.texts(secID); !slices.Contains(got, "first") {
		t.Fatalf("first mount texts = %q, want to contain first", got)
	}

	// Replace with second mount: old content cleans up and DevTools overlay is
	// mounted only once for this surface (plus once for main).
	w.items = map[uint32][]driver.MountItem{}
	secondary.Mount(func(cx *Scope) Node {
		cx.Cleanup(func() { cleanups = append(cleanups, "second") })
		return Text{Content: "second"}
	})
	w.commit()
	if !slices.Equal(cleanups, []string{"first"}) {
		t.Fatalf("cleanups after replace = %v, want [first]", cleanups)
	}
	if got := w.texts(secID); !slices.Contains(got, "second") || slices.Contains(got, "first") {
		t.Fatalf("second mount texts = %q, want second without first", got)
	}
	if overlayMounts != 2 {
		t.Fatalf("DevTools overlay mounts = %d, want 2 (once per window)", overlayMounts)
	}

	// Unmount with nil keeps window open and disposes second mount.
	secondary.Mount(nil)
	w.commit()
	if secondary.Closed() {
		t.Fatal("Mount(nil) closed the window")
	}
	if !slices.Equal(cleanups, []string{"first", "second"}) {
		t.Fatalf("cleanups after Mount(nil) = %v, want [first second]", cleanups)
	}

	// Mount again after unmount.
	w.items = map[uint32][]driver.MountItem{}
	secondary.Mount(func(*Scope) Node {
		return Text{Content: "third"}
	})
	w.commit()
	if got := w.texts(secID); !slices.Contains(got, "third") {
		t.Fatalf("third mount texts = %q, want to contain third", got)
	}

	// Mount on closed or nil window is a no-op.
	secondary.Close()
	w.commit()
	secondary.Mount(func(*Scope) Node {
		t.Error("Mount ran on closed window")
		return nil
	})
	(*Window)(nil).Mount(func(*Scope) Node {
		t.Error("Mount ran on nil window")
		return nil
	})
}

func TestPlatformMainWindowMount(t *testing.T) {
	var main *Window
	var cleanups []string
	w := newPlatformMain(t, func(cx *Scope) Node {
		main = cx.MainWindow()
		return Func(func(cx *Scope) Node {
			cx.Cleanup(func() { cleanups = append(cleanups, "initial") })
			return Text{Content: "initial"}
		})
	})
	if got := w.texts(0); !slices.Equal(got, []string{"initial"}) {
		t.Fatalf("initial main texts = %q", got)
	}

	w.items = map[uint32][]driver.MountItem{}
	main.Mount(func(cx *Scope) Node {
		cx.Cleanup(func() { cleanups = append(cleanups, "replaced") })
		return Text{Content: "replaced"}
	})
	w.commit()
	if !slices.Equal(cleanups, []string{"initial"}) {
		t.Fatalf("cleanups after main replace = %v, want [initial]", cleanups)
	}
	if got := w.texts(0); !slices.Equal(got, []string{"replaced"}) {
		t.Fatalf("replaced main texts = %q", got)
	}

	main.Mount(nil)
	w.commit()
	if main.Closed() || !slices.Equal(cleanups, []string{"initial", "replaced"}) {
		t.Fatalf("Mount(nil) on platform main: closed=%v cleanups=%v", main.Closed(), cleanups)
	}
}

func TestWindowScopeKeysSetFrameAndOnClose(t *testing.T) {
	var rtCx *Scope
	var secondary, panel, docked *Window
	var keyFired, backFired int

	w := newWindows(t, func(app *Scope) {
		app.SetShutdownMode(ShutdownOnExplicit)
		app.SetMainView(func(cx *Scope) Node {
			rtCx = cx
			return View{}
		})
		secondary = app.OpenWindow(WindowOptions{Key: "tools", Title: "Tools", Width: 300, Height: 200}, func(cx *Scope) Node {
			return View{TestID: "tools-root"}
		})
		panel = app.OpenPanel(PanelOptions{Width: 200, Height: 100}, func(cx *Scope) Node {
			return View{TestID: "panel-root"}
		})
		docked = app.OpenPanel(PanelOptions{Width: 200, Height: 60, Dock: PanelDock{Edge: PlaceBottom}}, func(cx *Scope) Node {
			return View{TestID: "docked-root"}
		})
	})

	if secondary.Scope() == nil || secondary.Scope().CurrentWindow() != secondary {
		t.Fatal("Window.Scope did not return the window's surface scope")
	}
	if (*Window)(nil).Scope() != nil {
		t.Fatal("nil Window.Scope was non-nil")
	}

	// Registering OnKey and OnBackPress through rtCx inside secondary.Scope().Run
	// binds them to secondary's surface, not main's.
	secondary.Scope().Run(func() {
		rtCx.OnKey("mod+k", func() { keyFired++ })
		rtCx.OnBackPress(func() bool { backFired++; return true })
	})
	w.commit()

	mainID := w.root.MainWindow().t.ID()
	secID := secondary.t.ID()
	lastKeymap := func(id uint32) []driver.KeyBinding {
		items := w.take(id, driver.ItemKeymap)
		if len(items) == 0 {
			return nil
		}
		return items[len(items)-1].Keys()
	}
	if mainKey, _ := driver.FindKey(lastKeymap(mainID), []string{"mod+k"}, 0, false); mainKey != 0 {
		t.Fatalf("mod+k leaked into main surface keymap with ID %d", mainKey)
	}
	secKey, _ := driver.FindKey(lastKeymap(secID), []string{"mod+k"}, 0, false)
	if secKey == 0 {
		t.Fatal("mod+k was not registered on secondary surface")
	}
	w.dispatch(mainID, driver.Event{Kind: driver.EventBack})
	if keyFired != 0 || backFired != 0 {
		t.Fatalf("bindings leaked to main surface: key=%d back=%d", keyFired, backFired)
	}
	w.dispatch(secID, driver.Event{Kind: driver.EventKey, Count: secKey})
	w.dispatch(secID, driver.Event{Kind: driver.EventBack})
	if keyFired != 1 || backFired != 1 {
		t.Fatalf("bindings did not fire on secondary surface: key=%d back=%d", keyFired, backFired)
	}

	// SetFrame works from any scope for windows, panels and docked panels.
	w.take(secID, driver.ItemWindow)
	w.take(panel.t.ID(), driver.ItemWindow)
	w.take(docked.t.ID(), driver.ItemWindow)
	wantFrame := WindowFrame{X: 50, Y: 60, Width: 360, Height: 240, Move: true}
	secondary.SetFrame(wantFrame)
	panel.SetFrame(wantFrame)
	docked.SetFrame(WindowFrame{X: 10, Y: 20, Width: 250, Height: 80, Move: true})
	(*Window)(nil).SetFrame(wantFrame)
	w.commit()

	if cmds := w.take(secID, driver.ItemWindow); len(cmds) != 1 || cmds[0].Window().Action != driver.WindowSetFrame || cmds[0].Window().Frame != wantFrame {
		t.Fatalf("secondary SetFrame commands = %+v", cmds)
	}
	if cmds := w.take(panel.t.ID(), driver.ItemWindow); len(cmds) != 1 || cmds[0].Window().Action != driver.WindowSetFrame || cmds[0].Window().Frame != wantFrame {
		t.Fatalf("panel SetFrame commands = %+v", cmds)
	}
	if cmds := w.take(docked.t.ID(), driver.ItemWindow); len(cmds) != 1 || cmds[0].Window().Action != driver.WindowFitSize || cmds[0].Window().Frame != (WindowFrame{Width: 250, Height: 80}) {
		t.Fatalf("docked panel SetFrame commands = %+v", cmds)
	}

	// OnClose runs in registration order, skips disposed owners, and allows
	// re-opening with the same Key inside the handler.
	var log []string
	var reopened *Window
	ephemeral := w.root.Child()
	secondary.OnClose(w.root, func() {
		log = append(log, "first")
		if !secondary.Closed() || secondary.Visible() || secondary.Scope() != nil {
			t.Error("window still reported open inside OnClose")
		}
		reopened = w.root.OpenWindow(WindowOptions{Key: "tools", Title: "Tools 2"}, nil)
	})
	secondary.OnClose(ephemeral, func() { log = append(log, "ephemeral") })
	secondary.OnClose(w.root, func() { log = append(log, "second") })
	ephemeral.Dispose()

	secondary.Close()
	secondary.Close() // idempotent
	w.commit()
	if !slices.Equal(log, []string{"first", "second"}) {
		t.Fatalf("OnClose log = %v, want [first second]", log)
	}
	if reopened == nil || reopened == secondary || reopened.Closed() {
		t.Fatal("re-opening with the same Key inside OnClose did not open a new window")
	}

	// Closing via owner disposal also triggers OnClose.
	var ownerClosed bool
	branch := w.root.Child()
	owned := branch.OpenWindow(WindowOptions{Title: "Owned"}, nil)
	owned.OnClose(w.root, func() { ownerClosed = true })
	branch.Dispose()
	w.commit()
	if !ownerClosed || !owned.Closed() {
		t.Fatal("disposing owner scope did not close window and fire OnClose")
	}
}

func TestWindowVisibleReactsOnSecondaryClose(t *testing.T) {
	var win, panel *Window
	var winVis, panelVis []bool

	w := newWindows(t, func(app *Scope) {
		app.SetShutdownMode(ShutdownOnExplicit)
		win = app.OpenWindow(WindowOptions{Title: "Secondary"}, nil)
		app.Effect(func() { winVis = append(winVis, win.Visible()) })
		panel = app.OpenPanel(PanelOptions{HideOnBlur: true}, nil)
		app.Effect(func() { panelVis = append(panelVis, panel.Visible()) })
	})

	win.Hide()
	win.Show()
	win.Close()
	w.commit()
	if want := []bool{true, false, true, false}; !slices.Equal(winVis, want) {
		t.Fatalf("window Visible() transitions = %v, want %v", winVis, want)
	}

	panel.Show()
	w.dispatch(panel.t.ID(), driver.Event{Kind: driver.EventWindowHidden})
	panel.Focus()
	panel.Close()
	w.commit()
	if want := []bool{false, true, false, true, false}; !slices.Equal(panelVis, want) {
		t.Fatalf("panel Visible() transitions = %v, want %v", panelVis, want)
	}
}

func TestPanelKeyDeduplicationAndCloseOnBlur(t *testing.T) {
	var p1, p2, p3 *Window
	var closedCount int
	var vis []bool

	w := newWindows(t, func(app *Scope) {
		app.SetShutdownMode(ShutdownOnExplicit)
		p1 = app.OpenPanel(PanelOptions{Key: "mini", Width: 220, Height: 80, CloseOnBlur: true}, func(*Scope) Node {
			return Text{Content: "mini"}
		})
		p2 = app.OpenPanel(PanelOptions{Key: "mini", Width: 220, Height: 80, CloseOnBlur: true}, func(*Scope) Node {
			t.Error("duplicate keyed OpenPanel ran content")
			return nil
		})
		app.Effect(func() { vis = append(vis, p1.Visible()) })
		p1.OnClose(app, func() { closedCount++ })
	})

	if p1 != p2 {
		t.Fatal("OpenPanel with duplicate Key opened a second panel")
	}
	opened := w.take(0, driver.ItemOpenSurface)
	if len(opened) != 1 || !opened[0].Surface().HideOnBlur {
		t.Fatalf("opened surfaces = %+v, want one HideOnBlur panel", opened)
	}

	// OpenWindow with the same Key focuses the existing panel instead of
	// opening a duplicate.
	if got := w.root.OpenWindow(WindowOptions{Key: "mini"}, nil); got != p1 || !p1.Visible() {
		t.Fatalf("OpenWindow with panel Key returned %v (visible=%v), want p1 visible", got, p1.Visible())
	}
	w.commit()
	if focusCmds := w.take(p1.t.ID(), driver.ItemWindow); len(focusCmds) != 1 || focusCmds[0].Window().Action != driver.WindowOrderFront {
		t.Fatalf("focus commands = %+v, want WindowOrderFront", focusCmds)
	}

	// Blurring a CloseOnBlur panel closes it, fires OnClose, updates Visible(),
	// and releases its Key for a future OpenPanel.
	w.dispatch(p1.t.ID(), driver.Event{Kind: driver.EventWindowHidden})
	if !p1.Closed() || p1.Visible() || closedCount != 1 {
		t.Fatalf("after blur: closed=%v visible=%v closedCount=%d", p1.Closed(), p1.Visible(), closedCount)
	}
	if want := []bool{false, true, false}; !slices.Equal(vis, want) {
		t.Fatalf("CloseOnBlur panel Visible() = %v, want %v", vis, want)
	}
	if destroyed := w.take(p1.t.ID(), driver.ItemWindow); len(destroyed) != 1 || destroyed[0].Window().Action != driver.WindowDestroy {
		t.Fatalf("CloseOnBlur destroy commands = %+v", destroyed)
	}

	p3 = w.root.OpenPanel(PanelOptions{Key: "mini", Width: 220, Height: 80}, nil)
	w.commit()
	if p3 == nil || p3 == p1 || p3.Closed() {
		t.Fatal("OpenPanel after CloseOnBlur did not open a fresh panel")
	}
}
