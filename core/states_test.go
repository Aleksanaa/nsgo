package core

import (
	"math"
	"slices"
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

func press(PressEvent) {}

func TestFocusWithinFollowsTheFocusIntoOverlaysAndOut(t *testing.T) {
	var gone *Signal[bool]
	h := newHost(t, Size{Width: 390, Height: 844}, func(cx *Scope) Node {
		gone = NewSignal(cx, false)
		return View{Children: []Node{
			View{TestID: "frame", Class: "focus-within:bg-[#3366ff]", Style: Style{Background: RGB(0xcccccc),
				FocusWithin: &Style{Opacity: Alpha(1)}, Opacity: Alpha(0.5)}, Children: []Node{
				View{TestID: "field", OnPress: press},
			}},
			View{TestID: "holder", Class: "group/box focus-within:bg-[#00ff00]", Children: []Node{
				View{TestID: "mark", Class: "group-focus-within/box:bg-[#111111]"},
				Overlay{Children: []Node{View{TestID: "popup", OnPress: press}}},
				Show{When: func() bool { return !gone.Get() }, Then: func(*Scope) Node { return View{TestID: "brief", OnPress: press} }},
			}},
		}}
	})
	h.commit()
	focus := func(id string, on bool) {
		kind := driver.EventBlur
		if on {
			kind = driver.EventFocus
		}
		h.tree.Dispatch(driver.Event{Kind: kind, ID: h.find(id).id})
		h.commit()
	}
	frame, holder, mark := func() *node { return h.find("frame") }, func() *node { return h.find("holder") }, func() *node { return h.find("mark") }

	if !h.find("field").events().Has(driver.EventFocus) {
		t.Fatal("a pressable view with no focus style does not report its focus")
	}
	focus("field", true)
	if frame().style.Background != RGB(0x3366ff) || frame().style.Opacity.Value() != 1 {
		t.Errorf("focused inside: %x, opacity %v", frame().style.Background, frame().style.Opacity.Value())
	}
	// The new view's focus comes before the old one's blur, and the blur
	// changes nothing.
	focus("popup", true)
	focus("field", false)
	if frame().style.Background != RGB(0xcccccc) {
		t.Errorf("the frame keeps the focus: %x", frame().style.Background)
	}
	if holder().style.Background != RGB(0x00ff00) || mark().style.Background != RGB(0x111111) {
		t.Errorf("an overlay's focus is not within its holder: %x, %x", holder().style.Background, mark().style.Background)
	}
	focus("popup", false)
	if holder().style.Background != 0 {
		t.Errorf("the focus left, the holder stays %x", holder().style.Background)
	}
	focus("brief", true)
	if holder().style.Background != RGB(0x00ff00) {
		t.Errorf("focused: %x", holder().style.Background)
	}
	gone.Set(true)
	h.commit()
	if holder().style.Background != 0 || h.tree.focus != nil {
		t.Errorf("the focus went with its view: %x, %v", holder().style.Background, h.tree.focus)
	}
}

func TestBlurHiddenEditorBeforeMountingVisibilityChanges(t *testing.T) {
	var hidden *Signal[bool]
	var next Ref
	h := newHost(t, Size{Width: 100, Height: 100}, func(cx *Scope) Node {
		hidden = NewSignal(cx, false)
		return View{Children: []Node{
			View{StyleFunc: func() Style {
				if hidden.Get() {
					return Style{Display: DisplayNone}
				}
				return Style{}
			}, Children: []Node{Input{TestID: "old"}}},
			Input{TestID: "next", Ref: &next},
		}}
	})
	h.commit()
	old := h.find("old")
	h.tree.Dispatch(driver.Event{Kind: driver.EventFocus, ID: old.id})
	h.commit()

	hidden.Set(true)
	next.Focus()
	batch := h.commit()
	if batch == nil || len(batch.Items) == 0 || batch.Items[0].Kind != driver.ItemBlur || batch.Items[0].ID != old.id {
		t.Fatal("the old editor must receive blur before any visibility or focus changes")
	}
	if item := command(batch, driver.ItemFocus); item == nil || item.ID != next.n.id {
		t.Fatal("the visible editor did not receive its focus request")
	}
	if h.tree.focus != old {
		t.Fatal("the batch cleared focus without a native report")
	}
	h.tree.Dispatch(driver.Event{Kind: driver.EventFocus, ID: next.n.id})
	h.tree.Dispatch(driver.Event{Kind: driver.EventBlur, ID: old.id})
	if h.tree.focus != next.n {
		t.Fatal("the old editor's later blur cleared the next editor's focus")
	}
}

func TestBlurHiddenEditorEmitsOnceWhileBlurIsInFlight(t *testing.T) {
	var hidden *Signal[bool]
	var label *Signal[string]
	h := newHost(t, Size{Width: 100, Height: 100}, func(cx *Scope) Node {
		hidden = NewSignal(cx, false)
		label = NewSignal(cx, "a")
		return View{Children: []Node{
			View{StyleFunc: func() Style {
				if hidden.Get() {
					return Style{Display: DisplayNone}
				}
				return Style{}
			}, Children: []Node{Input{TestID: "old"}}},
			Text{ContentFunc: label.Get},
		}}
	})
	h.commit()
	old := h.find("old")
	h.tree.Dispatch(driver.Event{Kind: driver.EventFocus, ID: old.id})
	h.commit()

	hidden.Set(true)
	batch := h.commit()
	if batch == nil || len(batch.Items) == 0 || batch.Items[0].Kind != driver.ItemBlur || batch.Items[0].ID != old.id {
		t.Fatal("hiding the focused editor did not emit an initial blur")
	}
	// A no-op commit before native EventBlur arrives must not manufacture a batch.
	h.tree.changed = true
	if b := h.tree.Commit(); b != nil {
		t.Fatalf("no-op commit while blur is in flight emitted %+v, want nil", b.Items)
	}
	// An unrelated commit while EventBlur is still in flight must not repeat ItemBlur.
	label.Set("b")
	if b := h.commit(); b == nil || command(b, driver.ItemBlur) != nil {
		t.Fatalf("unrelated commit while blur is in flight emitted blur: %+v", b)
	}
	// Showing and hiding the still-focused editor again sends blur anew.
	hidden.Set(false)
	if b := h.commit(); command(b, driver.ItemBlur) != nil {
		t.Fatalf("showing the editor emitted blur: %+v", b.Items)
	}
	hidden.Set(true)
	if b := h.commit(); b == nil || len(b.Items) == 0 || b.Items[0].Kind != driver.ItemBlur || b.Items[0].ID != old.id {
		t.Fatal("hiding the still-focused editor a second time did not emit blur")
	}
}

func TestDetachedHiddenEditorDoesNotEmitBlur(t *testing.T) {
	var shown, hidden *Signal[bool]
	h := newHost(t, Size{Width: 100, Height: 100}, func(cx *Scope) Node {
		shown = NewSignal(cx, true)
		hidden = NewSignal(cx, false)
		held := NewHolder(cx, func(cx *Scope) Node {
			return View{StyleFunc: func() Style {
				if hidden.Get() {
					return Style{Display: DisplayNone}
				}
				return Style{}
			}, Children: []Node{Input{TestID: "field"}}}
		})
		return Show{When: shown.Get, Then: func(*Scope) Node { return held.Place() }}
	})
	made := map[NodeID]bool{}
	commit := func() *driver.MountBatch {
		b := h.commit()
		if b != nil {
			commandViews(t, made, b)
		}
		return b
	}
	commit()
	field := h.find("field")
	hidden.Set(true)
	commit()
	shown.Set(false)
	commit()

	h.tree.Dispatch(driver.Event{Kind: driver.EventFocus, ID: field.id})
	if b := commit(); b != nil && command(b, driver.ItemBlur) != nil {
		t.Fatalf("detached hidden editor emitted blur: %+v", b.Items)
	}
	// Placing the holder back while the editor is still hidden and focused emits blur once.
	shown.Set(true)
	b := commit()
	if b == nil || len(b.Items) == 0 || b.Items[0].Kind != driver.ItemBlur || b.Items[0].ID != field.id {
		t.Fatal("re-placing the hidden focused editor did not emit blur")
	}
}

func TestBlurRunsOnceAsTheFocusedViewLeaves(t *testing.T) {
	cases := []struct {
		name string
		view func(blur func()) Node
	}{
		{"pressable", func(blur func()) Node { return View{TestID: "field", OnPress: press, OnBlur: blur} }},
		{"focusable", func(blur func()) Node {
			return View{TestID: "field", Focusable: func() bool { return true }, OnBlur: blur}
		}},
		{"input", func(blur func()) Node { return Input{TestID: "field", OnBlur: blur} }},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			var rows *Signal[[]int]
			var log []string
			h := newHost(t, Size{Width: 390, Height: 844}, func(cx *Scope) Node {
				rows = NewSignalFunc(cx, []int{1, 2}, nil)
				return View{TestID: "frame", OnFocusOut: func() { log = append(log, "out") }, Children: []Node{
					// The row's own scope is disposed with it, before its views are discarded.
					Each(rows.Get, func(i int) int { return i }, func(cx *Scope, item func() int, _ func() int) Node {
						if item() == 1 {
							return c.view(func() { log = append(log, "blur") })
						}
						return View{TestID: "other", OnPress: press}
					}),
				}}
			})
			h.commit()
			field := h.find("field")
			h.tree.Dispatch(driver.Event{Kind: driver.EventFocus, ID: field.id})
			h.commit()
			h.drain()
			rows.Set([]int{2})
			h.commit()
			h.drain()
			if field.states&stateFocused != 0 || h.tree.focus != nil {
				t.Errorf("the removed view keeps the focus: states %b, focus %v", field.states, h.tree.focus)
			}
			if !slices.Equal(log, []string{"blur", "out"}) {
				t.Fatalf("removing the focused view ran %q, want its OnBlur once, then the frame's OnFocusOut", log)
			}
			// The platform's blur for the removed view comes late and finds no view.
			h.tree.Dispatch(driver.Event{Kind: driver.EventBlur, ID: field.id})
			h.commit()
			h.drain()
			if len(log) != 2 {
				t.Errorf("a late blur ran %q again", log[2:])
			}
		})
	}
}

func TestBlurRunsWhenTheNextFocusIsReportedBeforeTheCommit(t *testing.T) {
	var shown *Signal[bool]
	var log []string
	h := newHost(t, Size{Width: 390, Height: 844}, func(cx *Scope) Node {
		shown = NewSignal(cx, true)
		return View{Children: []Node{
			Show{When: shown.Get, Then: func(*Scope) Node {
				return View{TestID: "field", OnPress: press, OnBlur: func() { log = append(log, "blur") }}
			}},
			View{TestID: "next", OnPress: press, OnFocus: func() { log = append(log, "focus") }},
		}}
	})
	h.commit()
	h.tree.Dispatch(driver.Event{Kind: driver.EventFocus, ID: h.find("field").id})
	h.commit()
	h.drain()
	// One pass of the engine's queue: what an event did removes the focused view, and the platform reports the focus on another view before the commit.
	next := h.find("next")
	shown.Set(false)
	h.tree.Dispatch(driver.Event{Kind: driver.EventFocus, ID: next.id})
	h.commit()
	h.drain()
	if h.tree.focus != next {
		t.Fatalf("focus = %v, want the next view", h.tree.focus)
	}
	// The blur comes first, as between two views that stay, so a flag both set ends as the next view left it.
	if !slices.Equal(log, []string{"blur", "focus"}) {
		t.Fatalf("ran %q, want the removed view's OnBlur once, then the next view's OnFocus", log)
	}
}

func TestBlurRunsAsAHoldersFocusedContentIsDiscarded(t *testing.T) {
	var held *Holder
	blurs := 0
	h := newHost(t, Size{Width: 390, Height: 844}, func(cx *Scope) Node {
		held = NewHolder(cx, func(cx *Scope) Node { return Input{TestID: "field", OnBlur: func() { blurs++ }} })
		return View{Children: []Node{held.Place()}}
	})
	h.commit()
	h.tree.Dispatch(driver.Event{Kind: driver.EventFocus, ID: h.find("field").id})
	h.commit()
	h.drain()
	// The content leaves the tree before its views are discarded, so no owner around it is left: the root runs the blur.
	held.Dispose()
	h.commit()
	h.drain()
	if blurs != 1 || h.tree.focus != nil {
		t.Fatalf("OnBlur ran %d times as the holder's focused content went, focus %v; want once, none", blurs, h.tree.focus)
	}
}

func TestFocusVisibleShowsOnlyAKeyboardsFocus(t *testing.T) {
	var cursor *Signal[bool]
	h := newHost(t, Size{Width: 390, Height: 844}, func(cx *Scope) Node {
		cursor = NewSignal(cx, false)
		return View{Children: []Node{
			View{TestID: "button", OnPress: press, Class: "focus:bg-[#111111] focus-visible:bg-[#222222]"},
			View{TestID: "ringed", OnPress: press, Style: Style{FocusVisible: &Style{OutlineWidth: 2}}},
			Input{TestID: "field", Class: "focus-visible:bg-[#333333]"},
			View{TestID: "row", Class: "focus:bg-[#444444] focus-visible:bg-[#555555]",
				PartStates: func() PartStates { return PartStates{Focused: cursor.Get()} }},
		}}
	})
	h.commit()
	modality := func(m uint32) { h.tree.Dispatch(driver.Event{Kind: driver.EventInputModality, Count: m}) }
	focus := func(id string, on bool) {
		kind := driver.EventBlur
		if on {
			kind = driver.EventFocus
		}
		h.tree.Dispatch(driver.Event{Kind: kind, ID: h.find(id).id})
		h.commit()
	}
	bg := func(id string) Color { return h.find(id).style.Background }

	if !h.find("ringed").events().Has(driver.EventFocus) {
		t.Fatal("a view styled for a focus that shows does not report its focus")
	}
	// Before any input the focus shows, as a browser's autofocus.
	focus("button", true)
	if bg("button") != RGB(0x222222) {
		t.Errorf("focused before any input: %x", bg("button"))
	}
	// After a press the focus does not show, but focus: holds.
	modality(driver.ModalityPointer)
	focus("ringed", true)
	focus("ringed", false)
	focus("button", true)
	if bg("button") != RGB(0x111111) || h.find("ringed").style.OutlineWidth != 0 {
		t.Errorf("focused after a press: %x, ring %v", bg("button"), h.find("ringed").style.OutlineWidth)
	}
	// A key typed while it does not show makes it show.
	modality(driver.ModalityKeyboard)
	h.commit()
	if bg("button") != RGB(0x222222) {
		t.Errorf("a key typed after a press: %x", bg("button"))
	}
	// The keyboard moving it shows it where it lands, and the view it left
	// shows it no more.
	focus("ringed", true)
	focus("button", false)
	if h.find("ringed").style.OutlineWidth != 2 || bg("button") != 0 {
		t.Errorf("Tab: ring %v, the left view %x", h.find("ringed").style.OutlineWidth, bg("button"))
	}
	// A pointer leaves a focus that shows as it is.
	modality(driver.ModalityPointer)
	h.commit()
	if h.find("ringed").style.OutlineWidth != 2 {
		t.Error("a press elsewhere hid the focus")
	}
	// An input that edits always shows it.
	focus("field", true)
	focus("ringed", false)
	if bg("field") != RGB(0x333333) {
		t.Errorf("a field focused by a press: %x", bg("field"))
	}
	// A part focused shows focus-visible: while the focus shows.
	cursor.Set(true)
	h.commit()
	if bg("row") != RGB(0x555555) {
		t.Errorf("a cursor while the focus shows: %x", bg("row"))
	}
	focus("button", true)
	focus("field", false)
	if bg("row") != RGB(0x444444) {
		t.Errorf("a cursor after a press: %x", bg("row"))
	}
	focus("button", false)
	h.commit()
	if bg("button") != 0 || bg("row") != RGB(0x444444) {
		t.Errorf("blurred: %x, row %x", bg("button"), bg("row"))
	}
}

func TestPointerEventsInheritNone(t *testing.T) {
	h := newHost(t, Size{Width: 390, Height: 844}, func(cx *Scope) Node {
		return View{Children: []Node{
			View{TestID: "blocked", Class: "pointer-events-none", Children: []Node{
				View{TestID: "below", Children: []Node{View{TestID: "deep"}}},
			}},
			View{TestID: "around", Class: "pointer-events-none", Children: []Node{
				View{TestID: "off"},
				View{TestID: "on", Class: "pointer-events-auto", Children: []Node{View{TestID: "in"}}},
			}},
			View{TestID: "box", Style: Style{PointerEvents: PointerEventsBoxNone}, Children: []Node{View{TestID: "free"}}},
		}}
	})
	h.commit()
	for id, want := range map[string]PointerEvents{"blocked": PointerEventsNone, "below": PointerEventsAuto,
		"deep": PointerEventsAuto, "around": PointerEventsBoxNone, "off": PointerEventsNone, "on": PointerEventsAuto,
		"in": PointerEventsAuto, "box": PointerEventsBoxNone, "free": PointerEventsAuto} {
		if got := h.find(id).props.PointerEvents; got != want {
			t.Errorf("%s mounts %d, want %d", id, got, want)
		}
	}
}

func TestAriaAndDataVariants(t *testing.T) {
	var on, attr *Signal[bool]
	h := newHost(t, Size{Width: 390, Height: 844}, func(cx *Scope) Node {
		on, attr = NewSignal(cx, false), NewSignal(cx, false)
		data := func() PartStates {
			if attr.Get() {
				return PartStates{Data: []string{"range-start"}}
			}
			return PartStates{}
		}
		return View{Children: []Node{
			View{TestID: "toggle", Class: "group active:bg-[#111111] aria-pressed:bg-[#222222]", Pressed: on.Get,
				Style: Style{Pressed: &Style{BorderWidth: 2}}, Children: []Node{View{TestID: "icon", Class: "group-aria-pressed:bg-[#333333]"}}},
			View{TestID: "busy", Class: "aria-busy:bg-[#444444]", Busy: on.Get},
			View{TestID: "invalid", Class: "group aria-invalid:bg-[#888888]", Invalid: on.Get, AccessibilityDescription: "Too short",
				Children: []Node{View{TestID: "mark", Class: "group-aria-invalid:bg-[#999999]"}}},
			View{TestID: "day", Class: "group data-range-start:bg-[#555555] data-other:bg-[#666666]", PartStates: data,
				Children: []Node{View{TestID: "dot", Class: "group-data-range-start:bg-[#777777]"}}},
		}}
	})
	h.commit()
	bg := func(id string) Color { return h.find(id).style.Background }
	for _, id := range []string{"toggle", "icon", "busy", "invalid", "mark", "day", "dot"} {
		if c := bg(id); c != 0 {
			t.Errorf("%s starts %x", id, c)
		}
	}
	on.Set(true)
	attr.Set(true)
	h.commit()
	want(t, "aria-pressed", bg("toggle"), RGB(0x222222))
	want(t, "pressed style", h.find("toggle").style.BorderWidth, 2)
	want(t, "group-aria-pressed", bg("icon"), RGB(0x333333))
	want(t, "aria-busy", bg("busy"), RGB(0x444444))
	want(t, "aria-invalid", bg("invalid"), RGB(0x888888))
	want(t, "group-aria-invalid", bg("mark"), RGB(0x999999))
	if p := h.find("invalid").sentProps(); !p.Invalid || p.Description != "Too short" {
		t.Errorf("invalid view's props %+v", p)
	}
	want(t, "data-*", bg("day"), RGB(0x555555))
	want(t, "group-data-*", bg("dot"), RGB(0x777777))
	// An on toggle keeps its look under a press, aria-* being after active:.
	h.tree.Dispatch(driver.Event{Kind: driver.EventPressDown, ID: h.find("toggle").id})
	h.commit()
	want(t, "over active:", bg("toggle"), RGB(0x222222))
	if got := unknownOf(defaultTailwind, "data-[state=open]:p-1 aria-current:p-1 data-A:p-1"); len(got) != 3 {
		t.Errorf("unknown %v", got)
	}
}

// TestTextImageAndScrollTakePartStates checks that a text, an image and
// a scroll view, as parts of a control, follow the states it gives them.
func TestTextImageAndScrollTakePartStates(t *testing.T) {
	var on *Signal[bool]
	h := newHost(t, Size{Width: 390, Height: 844}, func(cx *Scope) Node {
		on = NewSignal(cx, false)
		states := func() PartStates {
			if on.Get() {
				return PartStates{Selected: true, Data: []string{"filled"}}
			}
			return PartStates{}
		}
		return View{Children: []Node{
			Text{TestID: "text", Content: "Text", Class: "data-filled:opacity-50", PartStates: states},
			Image{TestID: "image", Source: Src("a.png"), Class: "data-filled:opacity-50", PartStates: states},
			Scroll{TestID: "scroll", Class: "aria-selected:opacity-50", PartStates: states},
		}}
	})
	h.commit()
	for _, id := range []string{"text", "image", "scroll"} {
		want(t, id+" before", h.find(id).style.Opacity, Opacity{})
	}
	on.Set(true)
	h.commit()
	for _, id := range []string{"text", "image", "scroll"} {
		want(t, id+" in the states", h.find(id).style.Opacity, Alpha(0.5))
	}
}

func TestShowsExpandedReachesTheTrigger(t *testing.T) {
	var open *Signal[bool]
	h := newHost(t, Size{Width: 390, Height: 844}, func(cx *Scope) Node {
		open = NewSignal(cx, false)
		return View{ShowsExpanded: true, Expanded: open.Get, Children: []Node{
			View{TestID: "trigger", Class: "aria-expanded:bg-[#123456]"},
		}}
	})
	h.commit()
	want(t, "closed", h.find("trigger").style.Background, Color(0))
	open.Set(true)
	h.commit()
	want(t, "open", h.find("trigger").style.Background, RGB(0x123456))
	want(t, "the prop", h.find("trigger").props.Expanded, true)
}

func TestStyleKeysOverTextAndImageProps(t *testing.T) {
	var lines *Signal[int]
	h := newHost(t, Size{Width: 390, Height: 844}, func(cx *Scope) Node {
		lines = NewSignal(cx, 2)
		return View{Children: []Node{
			Text{TestID: "t", Content: "x", MaxLines: 5, EllipsizeMode: EllipsizeHead,
				StyleFunc: func() Style { return Style{NumberOfLines: lines.Get()} }},
			Text{TestID: "open", Content: "x", Class: "line-clamp-2 line-clamp-none"},
			Image{TestID: "img", ResizeMode: Contain, Style: Style{ObjectFit: Center}},
		}}
	})
	h.commit()
	limits := func() (int, EllipsizeMode) { return h.find("t").textLimits() }
	if l, m := limits(); l != 2 || m != EllipsizeHead {
		t.Errorf("lines %d, mode %d", l, m)
	}
	lines.Set(NoLineLimit)
	h.commit()
	if l, _ := limits(); l != 0 {
		t.Errorf("no limit: lines %d", l)
	}
	if l, _ := h.find("open").textLimits(); l != 0 {
		t.Errorf("line-clamp-none: lines %d", l)
	}
	want(t, "object fit", h.find("img").image.sent.ResizeMode, Center)
}

func TestTransformListsAndProperties(t *testing.T) {
	size := Size{Width: 40, Height: 80}
	close := func(t *testing.T, got, want driver.Matrix3D) {
		t.Helper()
		for i := range got {
			if math.Abs(got[i]-want[i]) > 1e-6 {
				t.Fatalf("got %v, want %v", got, want)
			}
		}
	}
	steps, err := ParseTransform("translate(10%, 20px) rotate(90deg)")
	if err != nil {
		t.Fatal(err)
	}
	// In the fields' order, it stays in the fields.
	s := Style{Transforms: steps}
	f := s.frameTransform(size)
	if f.TranslateX != 4 || f.TranslateY != 20 || f.Rotate != 90 || f.Then != (driver.Matrix3D{}) {
		t.Errorf("fields %+v", f)
	}
	// In another order, a matrix keeps it.
	steps, _ = ParseTransform("rotate(90deg) translateX(10px)")
	s = Style{Transforms: steps}
	f = s.frameTransform(size)
	if f.Then == (driver.Matrix3D{}) {
		t.Fatalf("no matrix: %+v", f)
	}
	close(t, f.Matrix(Point{}), driver.Matrix3D{0, 1, 0, 0, -1, 0, 0, 0, 0, 0, 1, 0, 0, 10, 0, 1})
	if p := f.InPlane(); math.Abs(float64(p.Rotate)-90) > 1e-3 || math.Abs(float64(p.TranslateY)-10) > 1e-3 {
		t.Errorf("in plane %+v", p)
	}
	for _, bad := range []string{"rotate", "wobble(1)", "scale(1, 2, 3)"} {
		if _, err := ParseTransform(bad); err == nil {
			t.Errorf("%q read", bad)
		}
	}
	if l, err := ParseTransform("none"); err != nil || l == nil || len(l) != 0 {
		t.Errorf("none: %v, %v", l, err)
	}
	// Each CSS property replaces its own.
	base := Style{Transform: Transform{TranslateX: 8, Rotate: 12, Scale: 0.9, RotateX: 45}}
	if m := base.Merge(Style{Transform: Transform{Scale: 2}}); m.Transform != (Transform{TranslateX: 8, Rotate: 12, Scale: 2, RotateX: 45}) {
		t.Errorf("scale over: %+v", m.Transform)
	}
	list := []TransformStep{{Kind: TransformRotate, Value: 5}}
	m := base.Merge(Style{Transforms: list})
	if m.Transform != (Transform{TranslateX: 8, Rotate: 12, Scale: 0.9}) || len(m.Transforms) != 1 {
		t.Errorf("list over: %+v %+v", m.Transform, m.Transforms)
	}
}

func TestPhysicalBordersKeepTheirSides(t *testing.T) {
	s := Style{Borders: Edges{Left: 1, Right: 2}, BorderColors: EdgeColors{Left: RGB(0x111111)},
		CornerRadii: Corners{TopLeft: 6}, PhysicalBorders: PhysicalBorders{Widths: SideLeft | SideRight,
			Colors: SideLeft, Corners: SideLeft}}
	v := s.viewStyle(Size{Width: 10, Height: 10}, RGB(0), true)
	if v.Borders.Left != 1 || v.Borders.Right != 2 || v.BorderColors.Left != RGB(0x111111) || v.Corners.TopLeft != 6 {
		t.Errorf("physical: %+v %+v %+v", v.Borders, v.BorderColors, v.Corners)
	}
	s.PhysicalBorders = PhysicalBorders{}
	v = s.viewStyle(Size{Width: 10, Height: 10}, RGB(0), true)
	if v.Borders.Left != 2 || v.Borders.Right != 1 || v.Corners.TopRight != 6 {
		t.Errorf("logical: %+v %+v", v.Borders, v.Corners)
	}
	// The left of a physical side wins over an end that lands there.
	if l, r := mirrored[Points](1, 2, SideLeft); l != 1 || r != 0 {
		t.Errorf("mirrored %v %v", l, r)
	}
}

func TestSidedAlignFollowsTheDirection(t *testing.T) {
	want(t, "left ltr", sidedAlign(TextAlignLeft, false), TextAlignStart)
	want(t, "left rtl", sidedAlign(TextAlignLeft, true), TextAlignEnd)
	want(t, "right ltr", sidedAlign(TextAlignRight, false), TextAlignEnd)
	want(t, "right rtl", sidedAlign(TextAlignRight, true), TextAlignStart)
	want(t, "center", sidedAlign(TextAlignCenter, true), TextAlignCenter)
}

func TestCurrentColorInAStyle(t *testing.T) {
	mix, err := ParseColor("color-mix(in srgb, currentColor 50%, #0000ff)")
	if err != nil {
		t.Fatal(err)
	}
	g, _ := ParseGradients("linear-gradient(currentColor, #0000ff)")
	s := Style{Background: mix, Gradients: g, Filters: []Filter{DropShadow(Point{}, 1, CurrentColor)}}
	v := s.viewStyle(Size{Width: 10, Height: 10}, RGB(0x00ff00), false)
	want(t, "mix", v.Background, RGB(0x008080))
	if c := v.Effects.Gradients[0].Stops[0].Color; c != RGB(0x00ff00) {
		t.Errorf("stop %x", c)
	}
	want(t, "drop shadow", v.Effects.Filters[0].Shadow.Color, RGB(0x00ff00))
	sh, _ := ParseBoxShadows("1px 2px")
	want(t, "a shadow without a color", sh[0].Color, Color(CurrentColor))
}

// TestInputTakesClassFuncAndPartStates checks that a text field, single
// line or multiline, mounted or an element, follows its ClassFunc and the
// part states it gives itself, a data-slot among them (#2992).
func TestInputTakesClassFuncAndPartStates(t *testing.T) {
	var on *Signal[bool]
	var element *Element
	states := func() PartStates {
		if on.Get() {
			return PartStates{Data: []string{"slot=input", "filled"}}
		}
		return PartStates{Data: []string{"slot=input"}}
	}
	classes := func() string {
		if on.Get() {
			return "border-2"
		}
		return ""
	}
	class := "data-filled:bg-[#123456]"
	h := newHost(t, Size{Width: 390, Height: 844}, func(cx *Scope) Node {
		on = NewSignal(cx, false)
		element = NewElement(cx, Input{TestID: "element", Class: class, ClassFunc: classes, PartStates: states})
		return View{Class: "[&_[data-slot=input]]:opacity-50", Children: []Node{
			Input{TestID: "line", Class: class, ClassFunc: classes, PartStates: states},
			Input{TestID: "lines", Multiline: true, Class: class, ClassFunc: classes, PartStates: states},
			element,
		}}
	})
	h.commit()
	ids := []string{"line", "lines", "element"}
	for _, id := range ids {
		s := h.find(id).style
		want(t, id+"'s slot", s.Opacity, Alpha(0.5))
		want(t, id+" empty", s.Background, Color(0))
		want(t, id+"'s border before", s.BorderWidth, Points(0))
	}
	on.Set(true)
	element.Set(Input{TestID: "element", Class: class, ClassFunc: classes, PartStates: states})
	h.commit()
	for _, id := range ids {
		s := h.find(id).style
		want(t, id+" filled", s.Background, RGB(0x123456))
		want(t, id+"'s ClassFunc", s.BorderWidth, Points(2))
	}
}
