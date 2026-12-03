package base_test

import (
	"fmt"
	"slices"
	"testing"

	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

func TestResizablePanelsShareTheGroupAndResizeByDragsAndSteps(t *testing.T) {
	var reports [][]core.Points
	var first []core.Points
	var sidebar *core.Signal[bool]
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		sidebar = core.NewSignal(cx, true)
		return base.ResizablePanelGroup{TestID: "group", HandleLabel: "Resize", Style: core.Style{Width: core.Pt(600), Height: core.Pt(100)},
			OnResize:    func(sizes []core.Points) { reports = append(reports, sizes) },
			HandleStyle: core.Style{Background: core.RGB(0x888888)},
			Panels: []base.ResizablePanel{
				{TestID: "a", Size: func() core.Points { return 200 }, MinSize: 150, MaxSize: 300,
					OnResize: func(size core.Points) { first = append(first, size) }},
				{TestID: "b"},
				{TestID: "c", Size: func() core.Points { return 120 }, Visible: sidebar.Get},
			}}
	}, nsgotest.Size(700, 400))
	width := func(id string) core.Points { return app.Find("id:" + id).Frame.Size.Width }
	if a, b, c := width("a"), width("b"), width("c"); a != 200 || b != 280 || c != 120 {
		t.Fatalf("panels %v %v %v, want 200, the rest and 120", a, b, c)
	}
	handle := app.Find("id:group-handle-0")
	if handle.Props.Role != core.RoleAdjustable || handle.Props.Label != "Resize" || handle.Props.Value.Now != 200 {
		t.Errorf("handle props %+v", handle.Props)
	}
	if line := handle.Children[0]; line.Frame.Size.Width != 1 || line.Frame.Size.Height != 100 {
		t.Errorf("the line is %v", line.Frame.Size)
	}
	// The band lies over the boundary within the group, where platforms
	// give it its cursor and track the pointer, and takes no room.
	if f := handle.Frame; f.Origin.X != 199 || f.Size.Width != 3 || handle.Parent.Props.TestID != "group" {
		t.Errorf("the band is at %v in %q, want 3 points over the boundary at 200, in the group", f, handle.Parent.Props.TestID)
	}
	if handle.Style.Cursor != core.CursorColResize {
		t.Errorf("the band's cursor is %v, want the column resize cursor", handle.Style.Cursor)
	}
	if x := handle.Children[0].Frame.Origin.X + handle.Frame.Origin.X; x != 200 {
		t.Errorf("the line is at %v, want on the boundary", x)
	}
	app.Pan("id:group-handle-0", core.Point{X: 30}, core.Point{X: 60})
	if a, b := width("a"), width("b"); a != 260 || b != 220 {
		t.Errorf("after a drag of 60: %v %v", a, b)
	}
	app.Pan("id:group-handle-0", core.Point{X: 200})
	if a := width("a"); a != 300 {
		t.Errorf("past its maximum: %v", a)
	}
	if len(reports) != 2 || !slices.Equal(reports[0], []core.Points{260, 220, 120}) || !slices.Equal(first, []core.Points{260, 300}) {
		t.Errorf("reports %v, first %v", reports, first)
	}
	app.AccessibilityAction("id:group-handle-0", core.ActionDecrement)
	if a := width("a"); a != 290 {
		t.Errorf("a step back: %v", a)
	}
	sidebar.Set(false)
	app.Settle()
	if app.Exists("id:group-handle-1") || width("b") != 310 {
		t.Errorf("hiding the last panel: handle 1 %v, b %v", app.Exists("id:group-handle-1"), width("b"))
	}
	sidebar.Set(true)
	app.Settle()
	if c := width("c"); c != 120 {
		t.Errorf("shown again at %v, want the size it wanted", c)
	}
}

func TestResizeHandleReportsItsDrag(t *testing.T) {
	var log []core.Points
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		return core.View{Style: core.Style{Width: core.Pt(200), Height: core.Pt(100)}, Children: []core.Node{
			base.ResizeHandle{TestID: "edge", Edge: base.HandleTrailing,
				OnDragMove: func(d core.Points) { log = append(log, d) },
				OnDragEnd:  func(d core.Points) { log = append(log, -d) }},
		}}
	})
	if f := app.Find("id:edge"); f.Frame.Origin.X != 197 || f.Frame.Size.Width != 3 || f.Children[0].Frame.Origin.X != 2 {
		t.Errorf("the band at %v, its line at %v, want hugging the trailing edge from inside, the line on it",
			f.Frame, f.Children[0].Frame)
	}
	app.Pan("id:edge", core.Point{X: -10}, core.Point{X: -25})
	if !slices.Equal(log, []core.Points{-10, -25, 25}) {
		t.Errorf("log %v", log)
	}
}

func TestResizeHandleTakesItsThickness(t *testing.T) {
	var moved core.Points
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		return core.View{Style: core.Style{Width: core.Pt(200), Height: core.Pt(100)}, Children: []core.Node{
			base.ResizeHandle{TestID: "edge", Edge: base.HandleLeading, Thickness: 8,
				OnDragMove: func(d core.Points) { moved = d }},
		}}
	})
	if f := app.Find("id:edge"); f.Frame.Origin.X != 0 || f.Frame.Size.Width != 8 || f.Children[0].Frame.Origin.X != 0 {
		t.Errorf("the band at %v, its line at %v, want 8 points hugging the leading edge", f.Frame, f.Children[0].Frame)
	}
	app.Pan("id:edge", core.Point{X: 12})
	if moved != 12 {
		t.Errorf("moved %v, want 12", moved)
	}
}

func TestResizablePanelsFollowTheDragInRightToLeft(t *testing.T) {
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		return base.ResizablePanelGroup{TestID: "group", Style: core.Style{Width: core.Pt(600), Height: core.Pt(100)},
			Panels: []base.ResizablePanel{{TestID: "a", Size: func() core.Points { return 200 }}, {TestID: "b"}}}
	})
	app.SetEnvironment(core.Environment{RTL: true})
	if a := app.Find("id:a").Frame; a.Origin.X != 400 {
		t.Fatalf("the first panel is at %v, want on the right in right-to-left", a)
	}
	app.Pan("id:group-handle-0", core.Point{X: -50})
	if w := app.Find("id:a").Frame.Size.Width; w != 250 {
		t.Errorf("first panel %v wide, want a drag toward it from the right to grow it", w)
	}
}

func TestVerticalPanelsHaveRowResizeHandles(t *testing.T) {
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		return base.ResizablePanelGroup{TestID: "group", Axis: base.Vertical, Style: core.Style{Width: core.Pt(300), Height: core.Pt(400)},
			Panels: []base.ResizablePanel{{TestID: "top"}, {TestID: "bottom"}}}
	})
	h := app.Find("id:group-handle-0")
	if h.Style.Cursor != core.CursorRowResize || h.Frame.Origin.Y != 199 || h.Frame.Size.Height != 3 {
		t.Errorf("handle %v with cursor %v", h.Frame, h.Style.Cursor)
	}
	app.Pan("id:group-handle-0", core.Point{Y: 40})
	if a, b := app.Find("id:top").Frame.Size.Height, app.Find("id:bottom").Frame.Size.Height; a != 240 || b != 160 {
		t.Errorf("after a drag of 40: %v and %v", a, b)
	}
}

func TestHandleThumbsCenterOnTheLineAndKeepTheirTransform(t *testing.T) {
	thumb := core.Style{Width: core.Pt(3), Height: core.Pt(44), Transform: core.Transform{ScaleY: 0.5}}
	for _, axis := range []base.Axis{base.Horizontal, base.Vertical} {
		app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
			return base.ResizablePanelGroup{TestID: "group", Axis: axis, HandleThumbStyle: thumb,
				Style:  core.Style{Width: core.Pt(300), Height: core.Pt(400)},
				Panels: []base.ResizablePanel{{TestID: "a"}, {TestID: "b"}}}
		})
		h := app.Find("id:group-handle-0")
		line, over := h.Children[0].Frame, h.Children[1]
		turn := float32(0)
		if axis == base.Vertical {
			turn = 90
		}
		mid := core.Point{X: line.Origin.X + line.Size.Width/2, Y: line.Origin.Y + line.Size.Height/2}
		at := core.Point{X: over.Frame.Origin.X + 0.5, Y: over.Frame.Origin.Y + 0.5}
		across, along := at.X-mid.X, at.Y-mid.Y
		if axis == base.Vertical {
			across, along = along, across
		}
		if across != 0 || along < -0.5 || along > 0.5 || over.Style.Transform.Rotate != turn {
			t.Errorf("axis %v: the thumb's point at %v turned %v, want the line's middle %v turned %v",
				axis, at, over.Style.Transform.Rotate, mid, turn)
		}
		// Upright, before any turn, the thumb straddles the point exactly.
		f, s := over.Children[0].Frame, over.Children[0].Style
		if f.Origin.X+f.Size.Width/2 != 0.5 || s.Transform.ScaleY != 0.5 {
			t.Errorf("axis %v: the thumb at %v with %+v, want centered on the line keeping the app's transform", axis, f, s.Transform)
		}
	}
}

func TestRenderHandleFollowsTheHandlesState(t *testing.T) {
	var drawn []string
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		return base.ResizablePanelGroup{TestID: "group", Style: core.Style{Width: core.Pt(600), Height: core.Pt(100)},
			RenderHandle: func(cx *core.Scope, h base.ResizeHandleContext) core.Node {
				drawn = append(drawn, fmt.Sprint(h.Index, " ", h.State))
				return core.View{TestID: fmt.Sprint("grip-", h.Index, "-", h.State), Style: core.Style{Width: core.Pt(1), Height: core.Pt(8)}}
			},
			Panels: []base.ResizablePanel{{TestID: "a"}, {TestID: "b"}, {TestID: "c"}}}
	}, nsgotest.Size(700, 400))
	if !app.Exists("id:grip-0-idle") || !app.Exists("id:grip-1-idle") {
		t.Fatalf("drawn %v, want each handle's content in its line", drawn)
	}
	if grip := app.Find("id:grip-1-idle"); grip.Parent != app.Find("id:group-handle-1").Children[0] {
		t.Errorf("the content is in %+v, want the handle's line", grip.Parent.Props)
	}
	app.Hover("id:group-handle-0")
	app.HoverOut()
	drawn = nil
	app.Drag("id:group-handle-0", core.Point{X: 20}, core.Point{X: 40}, core.Point{X: 60})
	if !slices.Equal(drawn, []string{"0 pressed", "0 dragging", "0 idle"}) {
		t.Errorf("a drag drew %v, want once per state, never per move", drawn)
	}
	if w := app.Find("id:a").Frame.Size.Width; w != 260 {
		t.Errorf("the first panel is %v wide after the drag, want 260", w)
	}
}

func TestResizeHandleReportsItsState(t *testing.T) {
	var states []base.ResizeHandleState
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		return core.View{Style: core.Style{Width: core.Pt(200), Height: core.Pt(100)}, Children: []core.Node{
			base.ResizeHandle{TestID: "edge", Edge: base.HandleTrailing,
				OnStateChange: func(s base.ResizeHandleState) { states = append(states, s) }},
		}}
	})
	app.Hover("id:edge")
	app.HoverOut()
	if !slices.Equal(states, []base.ResizeHandleState{base.HandleHovered, base.HandleIdle}) {
		t.Errorf("states %v, want hovered then idle", states)
	}
}

// TestResizablePanelsAsPartsInPercent lays out panels placed among the
// group's children by their shares of the room a handle taking room
// leaves, and reports shares after a drag.
func TestResizablePanelsAsPartsInPercent(t *testing.T) {
	var shares [][]float32
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		return base.ResizablePanelGroup{TestID: "group", Style: core.Style{Width: core.Pt(608), Height: core.Pt(100)},
			OnResizePercent: func(p []float32) { shares = append(shares, p) },
			Children: []core.Node{
				base.ResizablePanel{TestID: "a", SizePercent: func() float32 { return 25 }, MinPercent: 10},
				base.ResizableHandle{TestID: "handle", TakesRoom: true, Thickness: 8, Label: "Resize"},
				base.ResizablePanel{TestID: "b", SizePercent: func() float32 { return 75 }},
			}}
	}, nsgotest.Size(700, 400))
	width := func(id string) core.Points { return app.Find("id:" + id).Frame.Size.Width }
	if a, h, b := width("a"), width("handle"), width("b"); a != 150 || h != 8 || b != 450 {
		t.Fatalf("panels %v and %v around a handle %v wide, want 150, 8 and 450", a, b, h)
	}
	if x := app.Find("id:b").Frame.Origin.X; x != 158 {
		t.Errorf("the second panel starts at %v, want after the handle's room", x)
	}
	app.Pan("id:handle", core.Point{X: 60})
	if a := width("a"); a != 210 {
		t.Errorf("after a drag of 60 the first panel is %v", a)
	}
	if len(shares) != 1 || shares[0][0] != 35 || shares[0][1] != 65 {
		t.Errorf("shares %v, want 35 and 65", shares)
	}
	if l := app.Find("id:handle").Props.Label; l != "Resize" {
		t.Errorf("the handle is labelled %q", l)
	}
}

// TestResizablePanelsCollapseAndSaveTheirLayout collapses a panel past
// half its minimum, expands it again, and starts from the saved layout.
func TestResizablePanelsCollapseAndSaveTheirLayout(t *testing.T) {
	var collapses []bool
	group := func(cx *core.Scope) core.Node {
		return base.ResizablePanelGroup{TestID: "group", AutoSave: "split", Style: core.Style{Width: core.Pt(600), Height: core.Pt(100)},
			Panels: []base.ResizablePanel{
				{TestID: "side", Size: func() core.Points { return 200 }, MinSize: 120, Collapsible: true, CollapsedSize: 40,
					OnCollapse: func(c bool) { collapses = append(collapses, c) }},
				{TestID: "main"},
			}}
	}
	app := nsgotest.Start(t, group, nsgotest.Size(700, 400))
	width := func(id string) core.Points { return app.Find("id:" + id).Frame.Size.Width }
	app.Pan("id:group-handle-0", core.Point{X: -50})
	if w := width("side"); w != 150 {
		t.Fatalf("short of its minimum's half the panel is %v, want 150", w)
	}
	app.Pan("id:group-handle-0", core.Point{X: -40})
	if w, m := width("side"), width("main"); w != 120 || m != 480 {
		t.Errorf("past its minimum, short of half, the panel is %v and the other %v", w, m)
	}
	app.Pan("id:group-handle-0", core.Point{X: -50})
	if w, m := width("side"), width("main"); w != 40 || m != 560 {
		t.Fatalf("past half its minimum the panel is %v and the other %v, want collapsed to 40", w, m)
	}
	if len(collapses) != 1 || !collapses[0] {
		t.Errorf("collapses %v", collapses)
	}
	saved, ok := app.Storage().GetItem("nsgo.resizable.split")
	if !ok || saved == "" {
		t.Fatal("the layout is not saved")
	}
	again := nsgotest.Start(t, group, nsgotest.Size(700, 400), nsgotest.Storage(map[string]string{"nsgo.resizable.split": saved}))
	if w := again.Find("id:side").Frame.Size.Width; w != 40 {
		t.Errorf("restored at %v, want collapsed", w)
	}
	app.Pan("id:group-handle-0", core.Point{X: 50})
	if w := width("side"); w != 120 {
		t.Errorf("dragged back past half its minimum the panel is %v, want expanded to 120", w)
	}
	if len(collapses) != 2 || collapses[1] {
		t.Errorf("collapses %v", collapses)
	}
}

func TestResizableHandlesTakeKeysAndTheAppCancelsChanges(t *testing.T) {
	var reasons []string
	var resized [][]core.Points
	allow := true
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		return base.ResizablePanelGroup{TestID: "group", Keyboard: true, Style: core.Style{Width: core.Pt(600), Height: core.Pt(100)},
			OnResizing: func(c base.ResizeChange) bool {
				reasons = append(reasons, c.Reason.String())
				return allow
			},
			OnResize: func(sizes []core.Points) { resized = append(resized, sizes) },
			Panels: []base.ResizablePanel{
				{TestID: "side", Size: func() core.Points { return 200 }, MinSize: 120, Collapsible: true, CollapsedSize: 40},
				{TestID: "main"},
			}}
	}, nsgotest.Size(700, 400), nsgotest.Environment(core.Environment{OS: core.OSMacOS, Idiom: core.IdiomDesktop}))
	width := func() core.Points { return app.Find("id:side").Frame.Size.Width }
	app.Focus("id:group-handle-0")
	for _, step := range []struct {
		key  string
		want core.Points
	}{
		{"right", 210}, {"shift+right", 250}, {"pagedown", 210}, {"left", 200},
		{"home", 40}, {"enter", 200}, {"end", 500}, {"enter", 40}, {"right", 120},
	} {
		app.Key(step.key)
		if w := width(); w != step.want {
			t.Fatalf("after %s the panel is %v, want %v", step.key, w, step.want)
		}
	}
	for range 3 {
		app.Key("left")
	}
	if w := width(); w != 120 {
		t.Errorf("arrows took the panel to %v, want its minimum 120 without collapsing", w)
	}
	allow = false
	app.Key("right")
	if w := width(); w != 120 {
		t.Errorf("a canceled key moved the panel to %v", w)
	}
	allow = true
	n := len(resized)
	f := app.Touch("id:group-handle-0", core.Point{X: 1, Y: 50})
	f.Move(core.Point{X: 31, Y: 50})
	f.Move(core.Point{X: 101, Y: 50})
	if w := width(); w <= 150 {
		t.Fatalf("the drag left the panel at %v", w)
	}
	app.Key("escape")
	if w := width(); w != 120 {
		t.Errorf("Escape left the panel at %v, want 120 as the drag started", w)
	}
	f.Move(core.Point{X: 201, Y: 50})
	f.Lift()
	if w := width(); w != 120 || len(resized) != n {
		t.Errorf("after Escape the drag went on to %v, or reported %v", w, resized[n:])
	}
	if last := reasons[len(reasons)-1]; last != "cancel" || !slices.Contains(reasons, "drag") || reasons[0] != "key" {
		t.Errorf("reasons %v", reasons)
	}
}

// TestResizablePanelsShareTheRoomInsideThePadding sizes shares and
// reports them from the group's length less its padding.
func TestResizablePanelsShareTheRoomInsideThePadding(t *testing.T) {
	var percents [][]float32
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		return base.ResizablePanelGroup{TestID: "group", Style: core.Style{Width: core.Pt(600), Height: core.Pt(100), Padding: core.Edges{Left: 20, Right: 20}},
			OnResizePercent: func(p []float32) { percents = append(percents, p) },
			Panels: []base.ResizablePanel{
				{TestID: "a", SizePercent: func() float32 { return 25 }, MinPercent: 10},
				{TestID: "b", SizePercent: func() float32 { return 75 }},
			}}
	}, nsgotest.Size(700, 400))
	width := func(id string) core.Points { return app.Find("id:" + id).Frame.Size.Width }
	if a, b := width("a"), width("b"); a != 140 || b != 420 {
		t.Fatalf("panels %v %v, want 140 and 420 of the 560 inside the padding", a, b)
	}
	app.Pan("id:group-handle-0", core.Point{X: 140})
	if a := width("a"); a != 280 || len(percents) != 1 || percents[0][0] != 50 || percents[0][1] != 50 {
		t.Errorf("after a drag of 140 the first is %v, reporting %v, want 280 and [50 50]", a, percents)
	}
	app.Pan("id:group-handle-0", core.Point{X: -400})
	if a := width("a"); a != 56 {
		t.Errorf("at its minimum the first is %v, want 10%% of 560", a)
	}
}

// TestResizableHandleValueInPercentAndText reports a handle's value as a
// share with the app's text, keeping its range while the panel is
// collapsed.
func TestResizableHandleValueInPercentAndText(t *testing.T) {
	var collapsed *core.Signal[bool]
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		collapsed = core.NewSignal(cx, false)
		return base.ResizablePanelGroup{TestID: "group", Keyboard: true, HandleValuePercent: true, Style: core.Style{Width: core.Pt(600), Height: core.Pt(100)},
			HandleValueText: func(v base.ResizeHandleValue) string {
				return fmt.Sprintf("%d: %.0f%% %v", v.Index, v.Percent, v.Collapsed)
			},
			Panels: []base.ResizablePanel{
				{TestID: "side", Size: func() core.Points { return 300 }, MinSize: 120, Collapsible: true, CollapsedPercent: 10,
					Collapsed: collapsed.Get, OnCollapse: collapsed.Set},
				{TestID: "main"},
			}}
	}, nsgotest.Size(700, 400), nsgotest.Environment(core.Environment{OS: core.OSMacOS, Idiom: core.IdiomDesktop}))
	value := func() core.AccessibilityValue { return app.Find("id:group-handle-0").Props.Value }
	// The main panel keeps its minimum of 100 of the 600.
	max := float32(500) * 100 / 600
	if v := value(); v.Now != 50 || v.Min != 10 || v.Max != max || v.Text != "0: 50% false" {
		t.Errorf("value %+v, want 50 in 10 to %v with the app's text", v, max)
	}
	// The app collapses it itself; Enter brings it back to its size.
	collapsed.Set(true)
	app.Advance(0)
	if w := app.Find("id:side").Frame.Size.Width; w != 60 {
		t.Errorf("collapsed to %v, want 10%% of 600", w)
	}
	if v := value(); v.Now != 10 || v.Min != 10 || v.Max != max || v.Text != "0: 10% true" {
		t.Errorf("collapsed value %+v, want 10 in 10 to %v", v, max)
	}
	app.Focus("id:group-handle-0")
	app.Key("enter")
	if w := app.Find("id:side").Frame.Size.Width; w != 300 || collapsed.GetUntracked() {
		t.Errorf("Enter brought it back to %v, want 300", w)
	}
}

// TestResizableHandleDoublePressAndDisabled hears a handle's double
// press, and keeps a disabled handle still while the others move.
func TestResizableHandleDoublePressAndDisabled(t *testing.T) {
	doubles := 0
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		return base.ResizablePanelGroup{TestID: "group", Style: core.Style{Width: core.Pt(600), Height: core.Pt(100)}, Children: []core.Node{
			base.ResizablePanel{TestID: "a", Size: func() core.Points { return 200 }},
			base.ResizableHandle{TestID: "first", OnDoublePress: func() { doubles++ }},
			base.ResizablePanel{TestID: "b", Size: func() core.Points { return 200 }},
			base.ResizableHandle{TestID: "second", Disabled: func() bool { return true }},
			base.ResizablePanel{TestID: "c"},
		}}
	}, nsgotest.Size(700, 400))
	width := func(id string) core.Points { return app.Find("id:" + id).Frame.Size.Width }
	app.DoublePress("id:first")
	if doubles != 1 {
		t.Errorf("heard %d double presses, want 1", doubles)
	}
	if !app.Find("id:second").Props.Disabled || app.Find("id:first").Props.Disabled {
		t.Error("the handles' disabled states are off")
	}
	app.Pan("id:second", core.Point{X: 50})
	if b := width("b"); b != 200 {
		t.Errorf("a disabled handle resized its panel to %v", b)
	}
	app.Pan("id:first", core.Point{X: 50})
	if a := width("a"); a != 250 {
		t.Errorf("the enabled handle resized its panel to %v, want 250", a)
	}
}

// TestResizableGroupReportsItsDrags hears each drag of a handle start and
// end once, after its OnResize, a press and Escape included.
func TestResizableGroupReportsItsDrags(t *testing.T) {
	var log []string
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		return base.ResizablePanelGroup{TestID: "group", Style: core.Style{Width: core.Pt(600), Height: core.Pt(100)},
			OnDragStart: func(h int) { log = append(log, fmt.Sprint("start ", h)) },
			OnDragEnd:   func(h int) { log = append(log, fmt.Sprint("end ", h)) },
			OnResize:    func([]core.Points) { log = append(log, "resize") },
			Panels:      []base.ResizablePanel{{TestID: "a"}, {TestID: "b"}, {TestID: "c"}}}
	}, nsgotest.Size(700, 400), nsgotest.Environment(core.Environment{OS: core.OSMacOS, Idiom: core.IdiomDesktop}))
	app.Pan("id:group-handle-1", core.Point{X: 20}, core.Point{X: 40})
	app.Press("id:group-handle-0")
	f := app.Touch("id:group-handle-0", core.Point{X: 1, Y: 50})
	f.Move(core.Point{X: 31, Y: 50})
	app.Key("escape")
	f.Move(core.Point{X: 61, Y: 50})
	f.Lift()
	want := []string{"start 1", "resize", "end 1", "start 0", "end 0", "start 0", "end 0"}
	if !slices.Equal(log, want) {
		t.Errorf("heard %v, want %v", log, want)
	}
}

// TestResizableHandleValueRangesOverWhatTheLayoutReaches ranges a
// handle's value over the sizes Home and End take its panel to, the other
// panels' minimums and a collapsible one's collapse included.
func TestResizableHandleValueRangesOverWhatTheLayoutReaches(t *testing.T) {
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		return base.ResizablePanelGroup{TestID: "group", Keyboard: true, HandleValuePercent: true, Style: core.Style{Width: core.Pt(600), Height: core.Pt(100)},
			Panels: []base.ResizablePanel{
				{TestID: "a", Size: func() core.Points { return 120 }, MinSize: 60},
				{TestID: "b", Size: func() core.Points { return 180 }, MinSize: 120, Collapsible: true, CollapsedSize: 30},
				{TestID: "c", MinSize: 150},
			}}
	}, nsgotest.Size(700, 400), nsgotest.Environment(core.Environment{OS: core.OSMacOS, Idiom: core.IdiomDesktop}))
	value := func() core.AccessibilityValue { return app.Find("id:group-handle-0").Props.Value }
	// The first panel reaches 600 less the second collapsed and the third
	// at its minimum: 420, 70%.
	if v := value(); v.Min != 10 || v.Max != 70 || v.Now != 20 {
		t.Fatalf("value %+v, want 20 in 10 to 70", v)
	}
	app.Focus("id:group-handle-0")
	app.Key("end")
	if v, w := value(), app.Find("id:a").Frame.Size.Width; v.Now != v.Max || v.Max != 70 || w != 420 {
		t.Errorf("after End the value is %+v and the panel %v, want at its maximum 70, 420", v, w)
	}
	app.Key("home")
	if v := value(); v.Now != v.Min || v.Min != 10 {
		t.Errorf("after Home the value is %+v, want at its minimum 10", v)
	}
}

// TestResizablePanelsShareTheRoomTheGapsLeave takes the group's gaps out
// of the room its panels share, however the app sets them.
func TestResizablePanelsShareTheRoomTheGapsLeave(t *testing.T) {
	for _, gap := range []struct {
		name  string
		class string
		style core.Style
	}{{"style", "", core.Style{Gap: 20}}, {"class", "gap-5", core.Style{}}} {
		t.Run(gap.name, func(t *testing.T) {
			var percents [][]float32
			app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
				return base.ResizablePanelGroup{TestID: "group", Class: gap.class,
					Style:           core.Style{Width: core.Pt(600), Height: core.Pt(100)}.Merge(gap.style),
					OnResizePercent: func(p []float32) { percents = append(percents, p) },
					Panels: []base.ResizablePanel{
						{TestID: "a", SizePercent: func() float32 { return 25 }, MinPercent: 10},
						{TestID: "b", SizePercent: func() float32 { return 75 }},
					}}
			}, nsgotest.Size(700, 400))
			width := func(id string) core.Points { return app.Find("id:" + id).Frame.Size.Width }
			// The handle between the panels makes two gaps, 40 of the 600.
			if a, b := width("a"), width("b"); a != 140 || b != 420 {
				t.Fatalf("panels %v %v, want 140 and 420 of the 560 the gaps leave", a, b)
			}
			app.Pan("id:group-handle-0", core.Point{X: 140})
			if len(percents) != 1 || percents[0][0] != 50 || percents[0][1] != 50 {
				t.Errorf("after a drag of 140 the shares are %v, want [50 50]", percents)
			}
			app.Pan("id:group-handle-0", core.Point{X: -400})
			if a := width("a"); a != 56 {
				t.Errorf("at its minimum the first is %v, want 10%% of 560", a)
			}
		})
	}
}

// TestResizableStepCollapses collapses a panel at its minimum with a
// further arrow, on either side of the handle.
func TestResizableStepCollapses(t *testing.T) {
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		return base.ResizablePanelGroup{TestID: "group", Keyboard: true, StepCollapses: true, Step: 20,
			Style: core.Style{Width: core.Pt(600), Height: core.Pt(100)},
			Panels: []base.ResizablePanel{
				{TestID: "side", Size: func() core.Points { return 140 }, MinSize: 120, Collapsible: true, CollapsedSize: 40},
				{TestID: "main", MinSize: 200},
				{TestID: "last", Size: func() core.Points { return 140 }, MinSize: 120, Collapsible: true, CollapsedSize: 20},
			}}
	}, nsgotest.Size(700, 400), nsgotest.Environment(core.Environment{OS: core.OSMacOS, Idiom: core.IdiomDesktop}))
	width := func(id string) core.Points { return app.Find("id:" + id).Frame.Size.Width }
	app.Focus("id:group-handle-0")
	for _, step := range []struct {
		key  string
		want core.Points
	}{{"left", 120}, {"left", 40}, {"right", 120}} {
		app.Key(step.key)
		if w := width("side"); w != step.want {
			t.Fatalf("after %s the panel is %v, want %v", step.key, w, step.want)
		}
	}
	app.Focus("id:group-handle-1")
	app.Key("right")
	if w := width("last"); w != 120 {
		t.Fatalf("a step toward the last panel left it at %v, want its minimum", w)
	}
	app.Key("right")
	if w := width("last"); w != 20 {
		t.Errorf("a step past its minimum left the last panel at %v, want collapsed", w)
	}
}
