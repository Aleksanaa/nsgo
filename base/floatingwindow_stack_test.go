package base

import (
	"testing"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

func TestFloatingWindowAutoIDEntryRemovedOnUnmount(t *testing.T) {
	var showAnon, showNamed *core.Signal[bool]
	var stack *WindowStack
	anonClosed := 0

	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		showAnon = core.NewSignal(cx, false)
		showNamed = core.NewSignal(cx, true)
		stack = NewWindowStack(cx)
		return core.View{
			Style: core.Style{Width: core.Pt(800), Height: core.Pt(600)},
			Children: []core.Node{
				core.Show{
					When: showNamed.Get,
					Then: func(*core.Scope) core.Node {
						return FloatingWindow{
							ID:           "inspector",
							Stack:        stack,
							DefaultSize:  core.Size{Width: 200, Height: 120},
							Style:        core.Style{Width: core.Pt(200), Height: core.Pt(120)},
							HeaderTestID: "named-header",
							HeaderStyle:  core.Style{Height: core.Pt(28)},
							Header:       core.Text{Content: "Inspector", PointerEvents: core.PointerEventsNone},
							Children:     []core.Node{core.Text{Content: "Body"}},
						}
					},
				},
				core.Show{
					When: showAnon.Get,
					Then: func(*core.Scope) core.Node {
						return FloatingWindow{
							Stack:       stack,
							OnClose:     func() { anonClosed++; showAnon.Set(false) },
							DefaultSize: core.Size{Width: 180, Height: 100},
							Style:       core.Style{Width: core.Pt(180), Height: core.Pt(100)},
							Children:    []core.Node{core.Text{Content: "Ephemeral"}},
						}
					},
				},
			},
		}
	}, nsgotest.Size(800, 600))
	app.Settle()

	// Drag the named window and unmount it so we verify it keeps its position.
	app.DragAt("id:named-header", core.Point{X: 30, Y: 14}, core.Point{X: 70, Y: 40})
	app.Settle()
	dragged := stack.Offset("inspector")
	if dragged.X < 60 || dragged.Y < 30 {
		t.Fatalf("named window offset = %v, want roughly (70, 40)", dragged)
	}
	app.Post(func() { showNamed.Set(false) })
	app.Settle()

	// Mount and unmount an anonymous FloatingWindow (no ID or TestID) 100 times.
	for i := range 100 {
		app.Post(func() { showAnon.Set(true) })
		app.Settle()
		if got := len(stack.entries); got != 2 {
			t.Fatalf("iteration %d mounted: len(entries) = %d, want 2 (named + active anon)", i, got)
		}
		if stack.TopID() == "" {
			t.Fatalf("iteration %d mounted: TopID() empty", i)
		}
		if !stack.ContainsPoint(core.Point{X: 400, Y: 300}) {
			t.Fatalf("iteration %d mounted: ContainsPoint(center) = false", i)
		}
		app.Post(func() { showAnon.Set(false) })
		app.Settle()
		if got := len(stack.entries); got != 1 {
			t.Fatalf("iteration %d unmounted: len(entries) = %d, want 1 (only named)", i, got)
		}
	}

	// After the auto-ID window unmounts, only the closed named entry remains.
	if stack.ContainsPoint(core.Point{X: 400, Y: 300}) {
		t.Fatal("ContainsPoint reported true after all windows unmounted")
	}
	if top := stack.TopID(); top != "" {
		t.Fatalf("TopID() = %q after unmount, want empty", top)
	}
	if stack.CloseTop() || anonClosed != 0 {
		t.Fatalf("CloseTop closed an unmounted auto-ID window (anonClosed=%d)", anonClosed)
	}

	// Remounting the named window restores its dragged position.
	app.Post(func() { showNamed.Set(true) })
	app.Settle()
	if reopened := stack.Offset("inspector"); reopened != dragged {
		t.Fatalf("named window reopened at %v, want remembered offset %v", reopened, dragged)
	}
}
