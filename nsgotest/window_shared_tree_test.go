package nsgotest

import (
	"fmt"
	"slices"
	"testing"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/desktop"
)

// TestSharedTreeMultiWindowExternalRenderer exercises the multi-window
// Window.open workflow end to end: one shared runtime scope creates core.Element
// subtrees in both the main window and a secondary window, shares signals
// directly, deduplicates by Key, updates bounds via Window.SetFrame, remounts
// content via Window.Mount, and observes lifecycle via Visible and OnClose
// (#3794).
func TestSharedTreeMultiWindowExternalRenderer(t *testing.T) {
	if Target() != "" {
		t.Skip("headless multi-window shared-tree model")
	}
	var (
		rtCx         *core.Scope
		appScope     *core.Scope
		count        *core.Signal[int]
		inspector    *desktop.Window
		visHistory   []bool
		closeEvents  int
		mountCleaned int
	)

	openInspector := func() *desktop.Window {
		return desktop.OpenWindow(appScope, desktop.WindowOptions{
			Key:    "inspector",
			Title:  "Inspector",
			Width:  260,
			Height: 180,
		}, func(*core.Scope) core.Node {
			// Build every element through rtCx (the main window's scope), as an
			// external TSX runtime does.
			root := core.NewElement(rtCx, core.View{TestID: "inspector-root", Style: core.Style{FlexGrow: 1, Gap: 4}})
			label := core.NewElement(rtCx, core.Text{TestID: "inspector-count", Style: core.Style{Height: core.Pt(20)}})
			btn := core.NewElement(rtCx, core.View{
				TestID:  "inspector-inc",
				Role:    core.RoleButton,
				Label:   "Increment",
				Style:   core.Style{Height: core.Pt(28)},
				OnPress: func(core.PressEvent) { count.Update(func(n int) int { return n + 1 }) },
			})
			root.Insert(label, nil)
			root.Insert(btn, nil)
			rtCx.RenderEffect(func() {
				label.Set(core.Text{
					TestID:  "inspector-count",
					Content: fmt.Sprintf("Inspector: %d", count.Get()),
					Style:   core.Style{Height: core.Pt(20)},
				})
			})
			rtCx.Cleanup(func() { mountCleaned++ })
			return root
		})
	}

	app := StartApp(t, func(cx *core.Scope) {
		appScope = cx
		desktop.SetShutdownMode(cx, desktop.ShutdownOnExplicit)
		count = core.NewSignal(cx, 0)
		cx.SetMainView(func(mainCx *core.Scope) core.Node {
			rtCx = mainCx
			root := core.NewElement(rtCx, core.View{TestID: "main-root", Style: core.Style{FlexGrow: 1, Gap: 4}})
			label := core.NewElement(rtCx, core.Text{TestID: "main-count", Style: core.Style{Height: core.Pt(20)}})
			incBtn := core.NewElement(rtCx, core.View{
				TestID:  "main-inc",
				Role:    core.RoleButton,
				Label:   "Add",
				Style:   core.Style{Height: core.Pt(28)},
				OnPress: func(core.PressEvent) { count.Update(func(n int) int { return n + 1 }) },
			})
			openBtn := core.NewElement(rtCx, core.View{
				TestID: "open-inspector",
				Role:   core.RoleButton,
				Label:  "Open",
				Style:  core.Style{Height: core.Pt(28)},
				OnPress: func(core.PressEvent) {
					w := openInspector()
					if inspector == nil {
						inspector = w
						appScope.Effect(func() { visHistory = append(visHistory, w.Visible()) })
						w.OnClose(appScope, func() { closeEvents++ })
					}
				},
			})
			root.Insert(label, nil)
			root.Insert(incBtn, nil)
			root.Insert(openBtn, nil)
			rtCx.RenderEffect(func() {
				label.Set(core.Text{
					TestID:  "main-count",
					Content: fmt.Sprintf("Main: %d", count.Get()),
					Style:   core.Style{Height: core.Pt(20)},
				})
			})
			return root
		})
	}, Environment(core.Environment{OS: core.OSMacOS, Idiom: core.IdiomDesktop}))

	if app.Find("id:main-count").Text != "Main: 0" {
		t.Fatalf("main text = %q", app.Find("id:main-count").Text)
	}
	if len(app.Surfaces()) != 1 {
		t.Fatalf("initial surfaces = %d, want 1", len(app.Surfaces()))
	}

	// Opening from main window mounts secondary window on the same reactive graph.
	app.Press("id:open-inspector")
	if len(app.Surfaces()) != 2 {
		t.Fatalf("surfaces after open = %d, want 2", len(app.Surfaces()))
	}
	sec := app.Surface("title:Inspector")
	if sec.Find("id:inspector-count").Text != "Inspector: 0" {
		t.Fatalf("inspector text = %q", sec.Find("id:inspector-count").Text)
	}

	// Updating shared state from either window commits cleanly to both surfaces.
	app.Press("id:main-inc")
	if app.Find("id:main-count").Text != "Main: 1" || sec.Find("id:inspector-count").Text != "Inspector: 1" {
		t.Fatalf("after main press: main=%q inspector=%q", app.Find("id:main-count").Text, sec.Find("id:inspector-count").Text)
	}
	sec.Press("id:inspector-inc")
	if app.Find("id:main-count").Text != "Main: 2" || sec.Find("id:inspector-count").Text != "Inspector: 2" {
		t.Fatalf("after inspector press: main=%q inspector=%q", app.Find("id:main-count").Text, sec.Find("id:inspector-count").Text)
	}

	// Pressing open again with the same Key focuses the existing window without
	// opening a duplicate.
	app.Press("id:open-inspector")
	if len(app.Surfaces()) != 2 {
		t.Fatalf("duplicate key opened another surface: %d", len(app.Surfaces()))
	}
	if cmds := sec.Window(); len(cmds) == 0 || cmds[len(cmds)-1].Action != WindowOrderFront {
		t.Fatalf("re-open commands = %+v, want trailing WindowOrderFront", cmds)
	}

	// SetFrame, Hide, Show and Mount work from outside the secondary window.
	bounds := core.WindowFrame{X: 100, Y: 120, Width: 320, Height: 220, Move: true}
	app.Post(func() {
		inspector.SetFrame(bounds)
		inspector.Hide()
		inspector.Show()
		inspector.Mount(func(*core.Scope) core.Node {
			root := core.NewElement(rtCx, core.View{TestID: "remounted", Style: core.Style{FlexGrow: 1}})
			txt := core.NewElement(rtCx, core.Text{TestID: "remounted-text", Style: core.Style{Height: core.Pt(20)}})
			root.Insert(txt, nil)
			rtCx.RenderEffect(func() {
				txt.Set(core.Text{
					TestID:  "remounted-text",
					Content: fmt.Sprintf("Remounted: %d", count.Get()),
					Style:   core.Style{Height: core.Pt(20)},
				})
			})
			return root
		})
	})
	app.Settle()

	if mountCleaned != 1 {
		t.Fatalf("previous mount cleanups = %d, want 1", mountCleaned)
	}
	if sec.Find("id:remounted-text").Text != "Remounted: 2" {
		t.Fatalf("remounted text = %q", sec.Find("id:remounted-text").Text)
	}
	if !slices.ContainsFunc(sec.Window(), func(r WindowRequest) bool {
		return r.Action == WindowSetFrame && r.Frame == bounds
	}) {
		t.Fatalf("inspector commands %+v did not record SetFrame", sec.Window())
	}
	if len(app.Window) != 0 {
		t.Fatalf("main window commands = %+v, want none", app.Window)
	}

	// Closing the secondary window fires OnClose, updates Visible(), removes it
	// from Surfaces, and leaves main window and shared signals intact.
	if !sec.Close() {
		t.Fatal("inspector did not close")
	}
	if len(app.Surfaces()) != 1 || closeEvents != 1 {
		t.Fatalf("after close: surfaces=%d closeEvents=%d", len(app.Surfaces()), closeEvents)
	}
	if want := []bool{true, false, true, false}; !slices.Equal(visHistory, want) {
		t.Fatalf("Visible() transitions = %v, want %v", visHistory, want)
	}

	app.Press("id:main-inc")
	if app.Find("id:main-count").Text != "Main: 3" {
		t.Fatalf("main window stopped updating after secondary close: %q", app.Find("id:main-count").Text)
	}
}

func TestPanelCloseOnBlurAndKeyInNSGoTest(t *testing.T) {
	if Target() != "" {
		t.Skip("headless panel CloseOnBlur and Key model")
	}
	var (
		appScope  *core.Scope
		panel     *desktop.Window
		closed    int
		visStates []bool
	)

	app := StartApp(t, func(cx *core.Scope) {
		appScope = cx
		desktop.SetShutdownMode(cx, desktop.ShutdownOnExplicit)
		cx.SetMainView(func(*core.Scope) core.Node { return core.View{TestID: "main"} })
		panel = desktop.OpenPanel(cx, desktop.PanelOptions{
			Key:         "quick-popup",
			Width:       240,
			Height:      120,
			CloseOnBlur: true,
		}, func(*core.Scope) core.Node {
			return core.Text{TestID: "popup-text", Content: "Quick"}
		})
		dup := desktop.OpenPanel(cx, desktop.PanelOptions{Key: "quick-popup"}, func(*core.Scope) core.Node {
			t.Error("duplicate keyed OpenPanel ran content")
			return nil
		})
		if dup != panel {
			t.Fatal("duplicate keyed OpenPanel returned a different window")
		}
		cx.Effect(func() { visStates = append(visStates, panel.Visible()) })
		panel.OnClose(cx, func() { closed++ })
	}, Environment(core.Environment{OS: core.OSMacOS, Idiom: core.IdiomDesktop}))

	if len(app.Surfaces()) != 2 {
		t.Fatalf("surfaces = %d, want 2", len(app.Surfaces()))
	}
	popup := app.Surface("index:1")
	app.Post(panel.Show)
	app.Settle()

	// Blurring a visible CloseOnBlur panel closes it cleanly.
	popup.BlurWindow()
	if len(app.Surfaces()) != 1 || closed != 1 || !panel.Closed() {
		t.Fatalf("after blur: surfaces=%d closed=%d panel.Closed=%v", len(app.Surfaces()), closed, panel.Closed())
	}
	if want := []bool{false, true, false}; !slices.Equal(visStates, want) {
		t.Fatalf("panel Visible() = %v, want %v", visStates, want)
	}

	// Re-opening with the same Key opens a new panel, and disposing its owner
	// scope closes it cleanly.
	var branch *core.Scope
	var reopened *desktop.Window
	var branchClosed bool
	app.Post(func() {
		branch = appScope.Child()
		reopened = desktop.OpenPanel(branch, desktop.PanelOptions{Key: "quick-popup", Width: 200, Height: 100}, func(*core.Scope) core.Node {
			return core.Text{Content: "Reopened"}
		})
		reopened.OnClose(appScope, func() { branchClosed = true })
	})
	app.Settle()
	if len(app.Surfaces()) != 2 || reopened == nil || reopened == panel {
		t.Fatalf("reopened panel failed: surfaces=%d", len(app.Surfaces()))
	}
	app.Post(branch.Dispose)
	app.Settle()
	if len(app.Surfaces()) != 1 || !branchClosed || !reopened.Closed() {
		t.Fatalf("owner disposal did not close panel: surfaces=%d branchClosed=%v closed=%v", len(app.Surfaces()), branchClosed, reopened.Closed())
	}
}
