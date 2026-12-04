package base_test

import (
	"slices"
	"strconv"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

var box20 = core.Style{Width: core.Pt(20), Height: core.Pt(20)}

// startMac starts app on a Mac, whose views take the keyboard focus.
func startMac(t *testing.T, app func(cx *core.Scope) core.Node) *nsgotest.App {
	return nsgotest.Start(t, app, nsgotest.Environment(core.Environment{OS: core.OSMacOS, Idiom: core.IdiomDesktop}))
}

// OnCancel hears why each attempt to close a popup came, and MayClose
// refuses those it likes.
func TestPopupsAskMayCloseAndSayWhy(t *testing.T) {
	var log []string
	allow := false
	app := startDesktop(t, func(cx *core.Scope) core.Node {
		return core.View{Style: core.Style{FlexGrow: 1, AlignItems: core.AlignStart}, Children: []core.Node{
			base.Popover{Trigger: core.Text{Content: "Pop"}, DefaultOpen: true,
				OnCancel:   func(r base.Reason) { log = append(log, r.String()) },
				MayClose:   func(base.Reason) bool { return allow },
				PopupStyle: box20, Children: []core.Node{core.Text{Content: "inside"}}},
			core.View{TestID: "elsewhere", Style: box20, OnPress: func(core.PressEvent) {}},
		}}
	})
	app.Key("escape")
	app.Press("id:elsewhere")
	if !app.Exists("text:inside") {
		t.Fatal("MayClose refused, yet the popover closed")
	}
	if want := []string{"cancel", "pressOutside"}; !slices.Equal(log, want) {
		t.Fatalf("OnCancel heard %q, want %q", log, want)
	}
	allow = true
	app.Key("escape")
	app.Settle()
	if app.Exists("text:inside") {
		t.Fatal("MayClose allowed Escape, yet the popover stayed")
	}
}

// KeepMounted makes a dialog's content once and keeps it while closed.
func TestDialogKeepsItsContentMounted(t *testing.T) {
	for _, keep := range []bool{false, true} {
		var open *core.Signal[bool]
		builds := 0
		app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
			open = core.NewSignal(cx, true)
			return base.Dialog{Open: open.Get, KeepMounted: keep, Animation: core.ModalNone,
				Children: []core.Node{core.Func(func(*core.Scope) core.Node {
					builds++
					return core.Text{Content: "inside"}
				})}}
		})
		app.Settle()
		open.Set(false)
		app.Settle()
		if app.Exists("text:inside") {
			t.Fatalf("keep %v: the closed dialog's content shows", keep)
		}
		open.Set(true)
		app.Settle()
		if want := map[bool]int{false: 2, true: 1}[keep]; builds != want {
			t.Errorf("keep %v: the content was made %d times, want %d", keep, builds, want)
		}
	}
}

// A popup opened in another's content is its child: the stack, the
// parent's count and the states follow, Escape closes the child only, and
// the child closes with its parent.
func TestNestedPopupsShareTheirState(t *testing.T) {
	var outer, inner *base.PopupState
	var stack *base.PopupStack
	app := startDesktop(t, func(cx *core.Scope) core.Node {
		outer, inner, stack = base.NewPopupState(cx), base.NewPopupState(cx), base.PopupStackOf(cx)
		nested := base.Hooks{ClassFunc: func() string { return "data-nested-open:opacity-50" }}
		return core.View{Style: core.Style{FlexGrow: 1, AlignItems: core.AlignStart}, Children: []core.Node{
			base.Popover{Trigger: core.Text{Content: "Outer"}, State: outer, KeepMounted: true, PopupHooks: nested,
				PopupStyle: core.Style{Width: core.Pt(100)}, Children: []core.Node{core.View{TestID: "outer", Children: []core.Node{
					base.Popover{Trigger: core.Text{Content: "Inner"}, State: inner, Placement: core.PlaceRight,
						PopupStyle: box20, Children: []core.Node{core.Text{Content: "deep"}}},
				}}}},
		}}
	})
	if outer.Open() || outer.StackIndex() != -1 || outer.Phase() != base.PhaseClosed {
		t.Fatal("a closed popover's state says it is open")
	}
	app.Press("text:Outer")
	app.Press("text:Inner")
	app.Settle()
	if !inner.Open() || !inner.Nested() || outer.Nested() || outer.NestedOpen() != 1 {
		t.Fatalf("nested: inner open %v nested %v, outer nested %v with %d open", inner.Open(), inner.Nested(), outer.Nested(), outer.NestedOpen())
	}
	if outer.StackIndex() != 0 || inner.StackIndex() != 1 || stack.Top() != inner || len(stack.Active()) != 2 {
		t.Fatalf("stack: outer at %d, inner at %d", outer.StackIndex(), inner.StackIndex())
	}
	if outer.Reason() != base.ReasonTriggerPress || outer.Phase() != base.PhaseOpen {
		t.Errorf("outer: reason %v, phase %v", outer.Reason(), outer.Phase())
	}
	if o := app.Find("id:outer").Parent.Style.Opacity; o != 0.5 {
		t.Errorf("the outer popup's opacity is %v, want its nested-open state's", o)
	}
	app.Key("escape")
	app.Settle()
	if inner.Open() || !outer.Open() || outer.NestedOpen() != 0 {
		t.Fatalf("Escape: inner open %v, outer open %v", inner.Open(), outer.Open())
	}
	app.Press("text:Inner")
	app.Post(func() { outer.Dismiss(base.ReasonCancel) })
	app.Settle()
	if outer.Open() || inner.Open() || inner.Reason() != base.ReasonCancel || stack.Top() != nil {
		t.Fatalf("closing the parent left the child open %v (reason %v)", inner.Open(), inner.Reason())
	}
}

// A popover moves the focus to what InitialFocus names as it opens, its
// popup among them, and to what FinalFocus names as it closes.
func TestPopoverMovesTheFocusInAndOut(t *testing.T) {
	var popup, field, after core.Ref
	initial := false
	app := startMac(t, func(cx *core.Scope) core.Node {
		return core.View{Style: core.Style{FlexGrow: 1, AlignItems: core.AlignStart}, Children: []core.Node{
			base.Popover{TestID: "pop", Trigger: core.Text{Content: "Pop"}, PopupRef: &popup,
				InitialFocus: func() *core.Ref {
					if initial {
						return &field
					}
					return &popup
				},
				FinalFocus: func() *core.Ref { return &after },
				PopupStyle: core.Style{Width: core.Pt(100)},
				Children:   []core.Node{core.Input{Ref: &field, TestID: "field"}}},
			core.View{Ref: &after, TestID: "after", Style: box20, OnPress: func(core.PressEvent) {}},
		}}
	})
	app.Press("id:pop")
	app.Settle()
	if !popup.HoldsFocus() {
		t.Fatal("the opened popover's popup has no focus")
	}
	app.Key("escape")
	app.Settle()
	if !app.Find("id:after").Focused {
		t.Fatal("closed, the popover gave the focus to no FinalFocus")
	}
	initial = true
	app.Press("id:pop")
	app.Settle()
	if !app.Find("id:field").Focused {
		t.Fatal("InitialFocus's field has no focus")
	}
}

// The popup's labels and description come from the views they name.
func TestPopupIsLabelledAndDescribedByItsViews(t *testing.T) {
	var title, details core.Ref
	app := startDesktop(t, func(cx *core.Scope) core.Node {
		return base.Popover{Trigger: core.Text{Content: "Pop"}, DefaultOpen: true,
			PopupLabelledBy: []*core.Ref{&title}, PopupDescribedBy: []*core.Ref{&details},
			Children: []core.Node{core.Text{Ref: &title, Content: "Title"}, core.Text{Ref: &details, Content: "More here"}}}
	})
	popup := app.Find("role:dialog")
	if popup.Props.Label != "Title" || popup.Props.Description != "More here" {
		t.Fatalf("popup: label %q, description %q", popup.Props.Label, popup.Props.Description)
	}
}

// A dialog that is not modal leaves the app usable and closes on a press
// outside; one that traps the focus brings it back.
func TestDialogModalities(t *testing.T) {
	var log []string
	presses := 0
	app := startDesktop(t, func(cx *core.Scope) core.Node {
		return core.View{Style: core.Style{FlexGrow: 1}, Children: []core.Node{
			base.Button{TestID: "behind", Label: "Behind", Style: box20, OnPress: func(core.PressEvent) { presses++ }},
			base.Dialog{DefaultOpen: true, Modality: base.DialogNonModal, CloseOnPressOutside: true, TestID: "dialog",
				OnOpenChange: func(_ bool, r base.Reason) { log = append(log, r.String()) },
				PopupStyle:   box20},
		}}
	})
	if !app.Exists("id:dialog") {
		t.Fatal("the dialog is not shown")
	}
	app.Press("id:behind")
	app.Settle()
	if presses != 1 || app.Exists("id:dialog") || !slices.Equal(log, []string{"pressOutside"}) {
		t.Fatalf("pressed behind: %d presses, dialog shown %v, log %q", presses, app.Exists("id:dialog"), log)
	}

	var popup, out core.Ref
	app = startMac(t, func(cx *core.Scope) core.Node {
		return core.View{Style: core.Style{FlexGrow: 1}, Children: []core.Node{
			base.Button{Ref: &out, TestID: "out", Label: "Out", Style: box20},
			base.Dialog{DefaultOpen: true, Modality: base.DialogTrapFocus, PopupRef: &popup,
				Children: []core.Node{base.Button{TestID: "in", Label: "In", Style: box20}}},
		}}
	})
	app.Settle()
	app.Post(func() { out.Focus() })
	app.Settle()
	if !popup.HoldsFocus() {
		t.Fatal("the focus left a dialog that traps it")
	}
}

// ModalWhen makes a dialog modal only while it holds, its backdrop hidden
// otherwise, and keeps its content between the two.
func TestDialogIsModalWhenAsked(t *testing.T) {
	var modal *core.Signal[bool]
	builds, opens := 0, 0
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		modal = core.NewSignal(cx, true)
		return base.Dialog{DefaultOpen: true, ModalWhen: modal.Get, Animation: core.ModalNone, OnOpen: func() { opens++ },
			BackdropStyle: core.Style{Background: core.RGBA(0, 0.3)}, BackdropTestID: "backdrop",
			Children: []core.Node{core.Func(func(*core.Scope) core.Node {
				builds++
				return core.Text{Content: "inside"}
			})}}
	})
	app.Settle()
	if !app.Exists("id:backdrop") {
		t.Fatal("a modal dialog shows no backdrop")
	}
	modal.Set(false)
	app.Settle()
	if app.Exists("id:backdrop") || !app.Exists("text:inside") {
		t.Fatalf("not modal: backdrop %v, content %v", app.Exists("id:backdrop"), app.Exists("text:inside"))
	}
	modal.Set(true)
	app.Settle()
	if builds != 1 || opens != 1 {
		t.Errorf("between modal and not: %d builds, %d opens, want 1 each", builds, opens)
	}
}

// A popover without a trigger goes against the anchor the app gives,
// which may change, says where it went and where its arrow points, and
// closes as the anchor goes.
func TestPopoverFollowsAnAnchorOfTheApp(t *testing.T) {
	var a, b, arrow core.Ref
	var anchor *core.Signal[*core.Ref]
	var shown *core.Signal[bool]
	var at base.PopupPosition
	var log []string
	app := startDesktop(t, func(cx *core.Scope) core.Node {
		anchor, shown = core.NewSignal(cx, &a), core.NewSignal(cx, true)
		return core.View{Style: core.Style{FlexGrow: 1, AlignItems: core.AlignStart}, Children: []core.Node{
			core.View{Ref: &a, Style: core.Style{Width: core.Pt(40), Height: core.Pt(20), Margin: core.Edges{Left: 100}}},
			core.Show{When: shown.Get, Then: func(*core.Scope) core.Node {
				return core.View{Ref: &b, Style: core.Style{Width: core.Pt(40), Height: core.Pt(20), Margin: core.Edges{Left: 200}}}
			}},
			base.Popover{Anchor: anchor.Get, DefaultOpen: true, Align: core.AlignStart, ArrowRef: &arrow,
				OnPosition: func(p base.PopupPosition) { at = p },
				OnCancel:   func(r base.Reason) { log = append(log, r.String()) },
				PopupStyle: core.Style{Width: core.Pt(100), Height: core.Pt(30)}, TestID: "pop",
				Children: []core.Node{core.View{Ref: &arrow, Style: core.Style{Width: core.Pt(10), Height: core.Pt(5)}}}},
		}}
	})
	app.Settle()
	if app.Exists("id:pop") {
		t.Error("a popover without a trigger rendered one")
	}
	if at.Side != core.PlaceBottom || at.Align != core.AlignStart || at.Bounds.Origin.X != 100 || at.ArrowOffset != 15 || at.ArrowClamped {
		t.Fatalf("against a: %+v", at)
	}
	anchor.Set(&b)
	app.Settle()
	if at.Bounds.Origin.X != 200 {
		t.Fatalf("against b the popup is at %v", at.Bounds.Origin.X)
	}
	shown.Set(false)
	app.Settle()
	if !slices.Equal(log, []string{"anchorHidden"}) {
		t.Fatalf("its anchor gone, the popover heard %q", log)
	}
}

// A popover that opens on hover waits for the pointer to rest, stays while
// it is on the trigger or the popup, and stays when a press opened it.
func TestPopoverOpensOnHover(t *testing.T) {
	var st *base.PopupState
	app := startDesktop(t, func(cx *core.Scope) core.Node {
		st = base.NewPopupState(cx)
		return core.View{Style: core.Style{FlexGrow: 1, AlignItems: core.AlignStart}, Children: []core.Node{
			base.Popover{TestID: "pop", Trigger: core.Text{Content: "Pop"}, State: st, OpenOnHover: true,
				PopupStyle: box20, Children: []core.Node{core.Text{Content: "inside"}}},
			core.View{TestID: "elsewhere", Style: core.Style{Width: core.Pt(20), Height: core.Pt(20), Margin: core.Edges{Top: 100}}},
		}}
	})
	app.Hover("id:pop")
	app.Advance(700 * time.Millisecond)
	if !st.Open() || st.Reason() != base.ReasonHover {
		t.Fatalf("after resting: open %v, reason %v", st.Open(), st.Reason())
	}
	app.Hover("text:inside")
	app.Advance(400 * time.Millisecond)
	if !st.Open() {
		t.Fatal("the pointer on the popup, it closed")
	}
	app.Hover("id:elsewhere")
	app.Advance(400 * time.Millisecond)
	if st.Open() {
		t.Fatal("the pointer gone, it stayed")
	}
	app.Press("id:pop")
	app.Hover("id:elsewhere")
	app.Advance(400 * time.Millisecond)
	if !st.Open() {
		t.Fatal("opened by a press, it closed as the pointer left")
	}
}

// A disabled popover's trigger opens it neither on a press nor as the pointer rests, and still shows its tooltip.
func TestDisabledPopoverStaysClosed(t *testing.T) {
	var st *base.PopupState
	app := startDesktop(t, func(cx *core.Scope) core.Node {
		st = base.NewPopupState(cx)
		return core.View{Style: core.Style{FlexGrow: 1, AlignItems: core.AlignStart, Padding: core.All(40)}, Children: []core.Node{
			base.Popover{TestID: "pop", Trigger: core.Text{Content: "Pop"}, State: st, OpenOnHover: true, Disabled: func() bool { return true },
				Tooltip: core.Text{Content: "Not yet"}, PopupStyle: box20, Children: []core.Node{core.Text{Content: "inside"}}},
		}}
	})
	if app.Enabled("id:pop") {
		t.Fatal("the disabled trigger takes input")
	}
	app.Hover("id:pop")
	app.Advance(700 * time.Millisecond)
	if st.Open() {
		t.Fatal("resting on the disabled trigger opened it")
	}
	app.Find("text:Not yet")
}

// Tooltips in a group show one at a time, the next at once.
func TestTooltipGroupShowsOneAtATime(t *testing.T) {
	var first, second *base.PopupState
	app := startDesktop(t, func(cx *core.Scope) core.Node {
		first, second = base.NewPopupState(cx), base.NewPopupState(cx)
		return base.TooltipGroup{Children: []core.Node{core.View{Style: core.Style{Direction: core.Row}, Children: []core.Node{
			base.Tooltip{TestID: "a", State: first, Trigger: core.View{Style: box20}, Children: []core.Node{core.Text{Content: "A"}}},
			base.Tooltip{TestID: "b", State: second, Trigger: core.View{Style: box20}, Children: []core.Node{core.Text{Content: "B"}}},
		}}}}
	})
	app.Hover("id:a")
	app.Advance(600 * time.Millisecond)
	if !first.Open() {
		t.Fatal("the first tooltip did not open")
	}
	app.Hover("id:b")
	app.Settle()
	if first.Open() || !second.Open() {
		t.Fatalf("moving on: first open %v, second open %v", first.Open(), second.Open())
	}
}

// A Toggleable tooltip opens and closes with presses; a Hoverable one
// stays while the pointer is on it; a disabled one shows only once
// Disabled turns false.
func TestTooltipToggleHoverAndDisable(t *testing.T) {
	var st *base.PopupState
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		st = base.NewPopupState(cx)
		return base.Tooltip{TestID: "tip", State: st, Toggleable: true, Trigger: core.View{Style: box20},
			Children: []core.Node{core.Text{Content: "Hint"}}}
	}, nsgotest.Environment(core.Environment{OS: core.OSIOS, Idiom: core.IdiomPhone}))
	app.Press("id:tip")
	app.Settle()
	if !st.Open() {
		t.Fatal("a press did not open the tooltip")
	}
	app.Press("id:tip")
	app.Settle()
	if st.Open() {
		t.Fatal("a second press did not close it")
	}

	var disabled *core.Signal[bool]
	app = startDesktop(t, func(cx *core.Scope) core.Node {
		st, disabled = base.NewPopupState(cx), core.NewSignal(cx, true)
		return core.View{Style: core.Style{FlexGrow: 1, AlignItems: core.AlignStart}, Children: []core.Node{
			base.Tooltip{TestID: "tip", State: st, Hoverable: true, Disabled: disabled.Get, Placement: core.PlaceBottom, Offset: -1,
				Trigger: core.View{Style: box20}, Children: []core.Node{core.Text{Content: "Hint", TestID: "hint"}}},
			core.View{TestID: "elsewhere", Style: core.Style{Width: core.Pt(20), Height: core.Pt(20), Margin: core.Edges{Top: 100}}},
		}}
	})
	app.Hover("id:tip")
	app.Advance(600 * time.Millisecond)
	if st.Open() {
		t.Fatal("a disabled tooltip opened")
	}
	disabled.Set(false)
	app.HoverOut()
	app.Hover("id:tip")
	app.Advance(600 * time.Millisecond)
	if !st.Open() {
		t.Fatal("enabled, the tooltip did not open")
	}
	app.Hover("id:hint")
	app.Advance(300 * time.Millisecond)
	if !st.Open() {
		t.Fatal("the pointer moved into a hoverable tooltip, which closed")
	}
	app.Hover("id:elsewhere")
	app.Advance(300 * time.Millisecond)
	if st.Open() {
		t.Fatal("the pointer left both, and the tooltip stayed")
	}
}

// A sheet on the left closes on a swipe left, reporting its progress, and
// opens from a drag in from the window's edge.
func TestSheetSwipesOnItsSideAndFromTheEdge(t *testing.T) {
	var open *core.Signal[bool]
	var progress []float64
	var reasons []string
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		open = core.NewSignal(cx, true)
		return core.View{TestID: "page", Style: core.Style{FlexGrow: 1}, Children: []core.Node{
			base.Sheet{Open: open.Get, Side: core.PlaceLeft, CloseOnSwipe: true, EdgeSwipe: 20, TestID: "sheet",
				OnOpenChange: func(o bool, r base.Reason) { reasons = append(reasons, r.String()); open.Set(o) },
				OnProgress:   func(p float64) { progress = append(progress, p) },
				PopupStyle:   core.Style{Width: core.Pt(200)},
				Children:     []core.Node{core.Text{Content: "inside"}}},
		}}
	}, nsgotest.Environment(core.Environment{OS: core.OSIOS, Idiom: core.IdiomPhone}))
	app.Advance(300 * time.Millisecond)
	app.Pan("id:sheet", core.Point{X: -20}, core.Point{X: -100})
	app.Advance(300 * time.Millisecond)
	if open.Get() || !slices.Equal(reasons, []string{"swipe"}) {
		t.Fatalf("swiped left: open %v, reasons %q", open.Get(), reasons)
	}
	if len(progress) < 2 || progress[0] >= 1 || progress[len(progress)-1] != 0 {
		t.Fatalf("progress while swiping: %v", progress)
	}
	if app.Exists("text:inside") {
		t.Fatal("the sheet stayed after its motion out")
	}
	edge := findView(app.Find("id:page"), func(v *nsgotest.View) bool {
		return v.Frame.Size.Width == 20 && v.Events.Has(nsgotest.EventPan)
	})
	if edge == nil {
		t.Fatal("no edge to drag the closed sheet in from")
	}
	progress = nil
	app.Pan("view:"+strconv.FormatUint(uint64(edge.ID), 10), core.Point{X: 40}, core.Point{X: 150})
	app.Advance(300 * time.Millisecond)
	if !open.Get() || reasons[len(reasons)-1] != "swipe" || !app.Exists("text:inside") {
		t.Fatalf("dragged in from the edge: open %v, reasons %q", open.Get(), reasons)
	}
	if len(progress) < 2 || progress[0] <= 0 || progress[len(progress)-1] != 1 {
		t.Fatalf("progress while dragging in: %v", progress)
	}
}

// findView is the first view in the tree around v that ok accepts.
func findView(v *nsgotest.View, ok func(*nsgotest.View) bool) *nsgotest.View {
	for v.Parent != nil {
		v = v.Parent
	}
	var walk func(*nsgotest.View) *nsgotest.View
	walk = func(v *nsgotest.View) *nsgotest.View {
		if ok(v) {
			return v
		}
		for _, c := range v.Children {
			if found := walk(c); found != nil {
				return found
			}
		}
		return nil
	}
	return walk(v)
}
