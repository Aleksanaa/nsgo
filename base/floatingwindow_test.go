package base_test

import (
	"testing"

	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

func TestFloatingWindowHeaderDragClampAndRememberedPosition(t *testing.T) {
	var open *core.Signal[bool]
	var stack *base.WindowStack
	closedClicks := 0
	var lastDrag core.Point
	dragStarts, dragEnds := 0, 0

	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		open = core.NewSignal(cx, true)
		stack = base.NewWindowStack(cx)
		return core.View{
			Style: core.Style{Width: core.Pt(800), Height: core.Pt(600)},
			Children: []core.Node{
				base.FloatingWindow{
					ID:           "bag",
					TestID:       "bag-layer",
					Stack:        stack,
					Open:         open.Get,
					OnClose:      func() { open.Set(false) },
					DefaultSize:  core.Size{Width: 300, Height: 200},
					Style:        core.Style{Width: core.Pt(300), Height: core.Pt(200)},
					HeaderTestID: "bag-header",
					HeaderStyle:  core.Style{Height: core.Pt(32), Direction: core.Row, JustifyContent: core.JustifySpaceBetween},
					Header: core.View{
						Style: core.Style{FlexGrow: 1, Direction: core.Row, JustifyContent: core.JustifySpaceBetween},
						Children: []core.Node{
							core.Text{Content: "Bag", PointerEvents: core.PointerEventsNone},
							base.Button{
								TestID:  "bag-close",
								OnPress: func(core.PressEvent) { closedClicks++; open.Set(false) },
								Children: []core.Node{
									core.Text{Content: "X"},
								},
							},
						},
					},
					Children: []core.Node{
						core.Text{Content: "Items"},
					},
					OnDragStart: func(core.Point) { dragStarts++ },
					OnDrag:      func(p core.Point) { lastDrag = p },
					OnDragEnd:   func(core.Point) { dragEnds++ },
				},
			},
		}
	}, nsgotest.Size(800, 600))
	app.Settle()

	// Centered initially: (800-300)/2 = 250, (600-200)/2 = 200.
	if !stack.ContainsPoint(core.Point{X: 300, Y: 250}) {
		t.Fatal("expected ContainsPoint true inside centered window")
	}
	if stack.ContainsPoint(core.Point{X: 20, Y: 20}) {
		t.Fatal("expected ContainsPoint false outside centered window")
	}

	// Drag header by (+80, +50) -> 1:1 offset tracking.
	app.DragAt("id:bag-header", core.Point{X: 40, Y: 16}, core.Point{X: 80, Y: 50})
	app.Settle()
	got := stack.Offset("bag")
	if got.X < 75 || got.X > 85 || got.Y < 45 || got.Y > 55 {
		t.Fatalf("expected 1:1 drag offset (+80,+50), got %v", got)
	}
	if dragStarts != 1 || dragEnds != 1 || lastDrag != got {
		t.Fatalf("drag callbacks mismatch: starts=%d ends=%d last=%v got=%v", dragStarts, dragEnds, lastDrag, got)
	}
	if stack.Dragging() {
		t.Fatal("expected Dragging() false after drag ends")
	}

	// Drag far beyond viewport right/bottom edge -> clamped to maxX=250, maxY=200.
	app.DragAt("id:bag-header", core.Point{X: 40, Y: 16}, core.Point{X: 500, Y: 500})
	app.Settle()
	clamped := stack.Offset("bag")
	if clamped.X != 250 || clamped.Y != 200 {
		t.Fatalf("expected clamped offset (250,200), got %v", clamped)
	}

	// Header close button stays pressable even inside the draggable header.
	app.Press("id:bag-close")
	app.Settle()
	if closedClicks != 1 || open.Get() || stack.AnyOpen() {
		t.Fatalf("expected close button press to close window: clicks=%d open=%v anyOpen=%v", closedClicks, open.Get(), stack.AnyOpen())
	}
	if stack.ContainsPoint(core.Point{X: 650, Y: 500}) {
		t.Fatal("expected ContainsPoint false while window is closed")
	}

	// Reopen preserves remembered position; ResetPosition returns to center.
	open.Set(true)
	app.Settle()
	if reopened := stack.Offset("bag"); reopened != clamped {
		t.Fatalf("expected remembered offset %v on reopen, got %v", clamped, reopened)
	}
	stack.ResetPosition("bag")
	app.Settle()
	if reset := stack.Offset("bag"); reset != (core.Point{}) {
		t.Fatalf("expected reset offset (0,0), got %v", reset)
	}
}

func TestWindowStackZOrderBringToFrontAndCloseTop(t *testing.T) {
	var openA, openB *core.Signal[bool]
	var stack *base.WindowStack

	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		openA = core.NewSignal(cx, true)
		openB = core.NewSignal(cx, true)
		stack = base.NewWindowStack(cx)
		return core.View{
			Style: core.Style{Width: core.Pt(800), Height: core.Pt(600)},
			Children: []core.Node{
				base.FloatingWindow{
					ID:            "win-a",
					TestID:        "layer-a",
					Stack:         stack,
					Open:          openA.Get,
					OnClose:       func() { openA.Set(false) },
					InitialOffset: core.Point{X: -80, Y: 0},
					DefaultSize:   core.Size{Width: 260, Height: 200},
					Style:         core.Style{Width: core.Pt(260), Height: core.Pt(200)},
					Content: func(h base.FloatingWindowHandle) core.Node {
						return core.View{
							TestID:        "handle-a",
							PanActivation: h.PanActivation,
							OnPan:         h.OnPan,
							Style:         core.Style{Width: core.Pt(260), Height: core.Pt(40)},
							Children:      []core.Node{core.Text{Content: "A", PointerEvents: core.PointerEventsNone}},
						}
					},
				},
				base.FloatingWindow{
					ID:            "win-b",
					TestID:        "layer-b",
					Stack:         stack,
					Open:          openB.Get,
					OnClose:       func() { openB.Set(false) },
					InitialOffset: core.Point{X: 80, Y: 0},
					DefaultSize:   core.Size{Width: 260, Height: 200},
					Style:         core.Style{Width: core.Pt(260), Height: core.Pt(200)},
					HeaderTestID:  "handle-b",
					Header:        core.Text{Content: "B", PointerEvents: core.PointerEventsNone},
				},
			},
		}
	}, nsgotest.Size(800, 600))
	app.Settle()

	// B mounted after A so B starts on top.
	if top := stack.TopID(); top != "win-b" {
		t.Fatalf("expected win-b on top initially, got %q", top)
	}
	zA := stack.ZIndex("win-a")
	zB := stack.ZIndex("win-b")
	if zB <= zA {
		t.Fatalf("expected win-b ZIndex (%d) > win-a ZIndex (%d)", zB, zA)
	}

	// Dragging win-a via custom Content handle raises win-a above win-b and moves it.
	app.DragAt("id:handle-a", core.Point{X: 30, Y: 15}, core.Point{X: 25, Y: 15})
	app.Settle()
	if top := stack.TopID(); top != "win-a" {
		t.Fatalf("expected dragging win-a to bring it to front, got %q", top)
	}
	zA2 := stack.ZIndex("win-a")
	zB2 := stack.ZIndex("win-b")
	if zA2 <= zB2 {
		t.Fatalf("expected win-a ZIndex (%d) > win-b ZIndex (%d) after drag", zA2, zB2)
	}
	if off := stack.Offset("win-a"); off.X < -60 || off.X > -50 || off.Y < 10 || off.Y > 20 {
		t.Fatalf("expected win-a offset near (-55, 15), got %v", off)
	}

	// CloseTop dismisses the topmost window (win-a) first, leaving win-b open.
	if !stack.CloseTop() {
		t.Fatal("expected CloseTop to close win-a")
	}
	app.Settle()
	if openA.Get() || !openB.Get() {
		t.Fatalf("expected win-a closed and win-b still open: a=%v b=%v", openA.Get(), openB.Get())
	}
	if top := stack.TopID(); top != "win-b" {
		t.Fatalf("expected win-b now on top, got %q", top)
	}

	// Second CloseTop closes win-b; third returns false.
	if !stack.CloseTop() {
		t.Fatal("expected second CloseTop to close win-b")
	}
	app.Settle()
	if openB.Get() || stack.AnyOpen() {
		t.Fatal("expected all windows closed")
	}
	if stack.CloseTop() {
		t.Fatal("expected CloseTop false when no windows are open")
	}
}

func TestFloatingWindowStandaloneWithoutStack(t *testing.T) {
	var moved core.Point
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		return core.View{
			Style: core.Style{Width: core.Pt(600), Height: core.Pt(400)},
			Children: []core.Node{
				base.FloatingWindow{
					TestID:       "solo-layer",
					DefaultSize:  core.Size{Width: 200, Height: 120},
					Style:        core.Style{Width: core.Pt(200), Height: core.Pt(120)},
					HeaderTestID: "solo-header",
					HeaderStyle:  core.Style{Height: core.Pt(28)},
					Header:       core.Text{Content: "Solo", PointerEvents: core.PointerEventsNone},
					OnDrag:       func(p core.Point) { moved = p },
				},
			},
		}
	}, nsgotest.Size(600, 400))
	app.Settle()

	app.DragAt("id:solo-header", core.Point{X: 30, Y: 14}, core.Point{X: 40, Y: -20})
	app.Settle()
	if moved.X < 35 || moved.X > 45 || moved.Y > -15 || moved.Y < -25 {
		t.Fatalf("expected standalone drag offset near (40,-20), got %v", moved)
	}
}
