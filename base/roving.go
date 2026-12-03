package base

import (
	"slices"

	"github.com/nsgo-dev/nsgo/core"
)

// Roving focus, as NSH's roving.rs: a group whose items are one stop of
// the keyboard focus, between which the arrow keys move it, as WAI-ARIA's
// tab list and radio group patterns have it. Tabs and RadioGroup provide
// a group; each Tab or Radio inside joins it, and one outside any stays a
// stop of its own.
//
// The stop is the item the focus is on, else the current one (the
// selected tab, the checked radio), else the first enabled one: only that
// item is Focusable, so Tab enters and leaves the group in one step. An
// arrow key makes the item it moves to the stop, focuses it and activates
// it: a tab reports a press and a radio asks to be checked, the patterns'
// automatic activation. Right to left, Left and Right trade places; Up
// and Down keep theirs. Disabled items are skipped.

// Orientation is the way a roving group's items run, which picks the arrow
// keys that move between them.
type Orientation uint8

const (
	// OrientationBoth answers all four arrows: Left and Up go back, Right
	// and Down on.
	OrientationBoth Orientation = iota
	// OrientationHorizontal answers Left and Right, which trade places
	// right to left.
	OrientationHorizontal
	// OrientationVertical answers Up and Down.
	OrientationVertical
)

// orientationOf is the orientation along a.
func orientationOf(a Axis) Orientation {
	if a == Vertical {
		return OrientationVertical
	}
	return OrientationHorizontal
}

// ActivationReason is what activated an item of a roving group.
type ActivationReason uint8

const (
	// ActivationPress is a press: the pointer, a touch, or Return or Space
	// on the focused item, which the press event's Keyboard tells apart.
	ActivationPress ActivationReason = iota
	// ActivationNavigation is an arrow key, Home or End reaching the item.
	ActivationNavigation
)

// RovingStep is where RovingGroup.Move moves the focus.
type RovingStep uint8

const (
	RovingPrevious RovingStep = iota
	RovingNext
	RovingFirst
	RovingLast
)

// step is a RovingStep, which a list's keys move by too.
type step = RovingStep

const (
	stepPrevious = RovingPrevious
	stepNext     = RovingNext
	stepFirst    = RovingFirst
	stepLast     = RovingLast
)

// RovingOptions are how a RovingGroup moves the focus; the zero value is
// RadioGroup's.
type RovingOptions struct {
	// Orientation picks the arrow keys.
	Orientation Orientation
	// HomeEnd binds Home and End to the first and last item.
	HomeEnd bool
	// NoLoop stops the arrows at the ends instead of going around.
	NoLoop bool
	// ManualActivation has the arrows only move the focus: the item
	// reached is activated by Return, Space or a press, as any other.
	ManualActivation bool
	// RememberLast makes the item the focus was on last the Tab stop, else
	// the first one, whichever is current, as a toolbar's is.
	RememberLast bool
	// FocusableWhenDisabled lets the arrows reach disabled items, which
	// they do not activate, and keeps a stop in a group of disabled items.
	// A disabled item takes the focus but no presses; it is styled
	// disabled (PartStates), yet assistive technology does not hear it so.
	FocusableWhenDisabled bool
}

// RovingItem is what a view joining a RovingGroup brings to it.
type RovingItem struct {
	// Current makes it where Tab enters the group, unless the group
	// remembers the last item: the selected tab, the checked radio.
	Current func() bool
	// Disabled disables it in the group, with its view's Disabled.
	Disabled func() bool
	// Activate runs as the arrows, Home or End reach it in a group without
	// ManualActivation, and it is enabled; a press is its view's OnPress.
	Activate func()
	// KeepFocusable leaves the view's own Focusable, and so its own Tab
	// stop, such as a text field among a toolbar's items: it only follows
	// the group's focus and moves.
	KeepFocusable bool
}

// rovingItem is an item of a group.
type rovingItem struct {
	ref               *core.Ref
	current, disabled func() bool
	activate          func()
	keep              bool
	// stop is what the item's view reads: only the items the stop leaves
	// and reaches run again, however many a group has.
	stop *core.Signal[bool]
}

// RovingGroup is a group of views that are one stop of the keyboard
// focus, between which its keys move it (Keys). Tabs, RadioGroup,
// Toolbar and ToggleGroup make one, which a library finds with
// UseRovingGroup to join views of its own to.
type RovingGroup struct {
	cx      *core.Scope
	opts    RovingOptions
	items   []*rovingItem
	changed *core.Signal[int]
	focus   *core.Signal[*rovingItem]
	// last is the item the focus was on last, where a toolbar's Tab comes
	// back to.
	last *core.Signal[*rovingItem]
}

var rovingKey = core.NewKey[*RovingGroup]("base.roving", nil)

// NewRovingGroup makes a group and provides it to what cx renders, whose
// views join it with Join. Put its Keys among them.
func NewRovingGroup(cx *core.Scope, opts RovingOptions) *RovingGroup {
	g := makeRoving(cx, opts)
	rovingKey.Provide(cx, g)
	return g
}

// UseRovingGroup is the group around cx: a Tabs', RadioGroup's, Toolbar's
// or ToggleGroup's, or one NewRovingGroup provides; nil outside any, and
// in a popup a toolbar's trigger opens.
func UseRovingGroup(cx *core.Scope) *RovingGroup { return rovingKey.Use(cx) }

// makeRoving is NewRovingGroup's group, provided to nothing.
func makeRoving(cx *core.Scope, opts RovingOptions) *RovingGroup {
	g := &RovingGroup{cx: cx, opts: opts, changed: core.NewSignal(cx, 0), focus: core.NewSignal[*rovingItem](cx, nil),
		last: core.NewSignal[*rovingItem](cx, nil)}
	var shown *rovingItem
	cx.Effect(func() {
		next := g.stop()
		if next == shown {
			return
		}
		if shown != nil {
			shown.stop.Set(false)
		}
		if next != nil {
			next.stop.Set(true)
		}
		shown = next
	})
	return g
}

// sorted puts the items in tree order: an Each may mount one between
// others, and order among those not mounted yet is the order they came.
func (g *RovingGroup) sorted() {
	slices.SortStableFunc(g.items, func(a, b *rovingItem) int {
		switch {
		case a.ref.Before(b.ref):
			return -1
		case b.ref.Before(a.ref):
			return 1
		}
		return 0
	})
}

// reachable reports whether the arrows reach i.
func (g *RovingGroup) reachable(i *rovingItem) bool {
	return g.opts.FocusableWhenDisabled || !i.disabled()
}

// stop is the item that is the group's Tab stop, among those that keep no
// stop of their own.
func (g *RovingGroup) stop() *rovingItem {
	g.changed.Get()
	g.sorted()
	ok := func(i *rovingItem) bool { return i != nil && !i.keep && slices.Contains(g.items, i) && g.reachable(i) }
	if i := g.focus.Get(); ok(i) {
		return i
	}
	if g.opts.RememberLast {
		if i := g.last.Get(); ok(i) {
			return i
		}
	}
	var first *rovingItem
	for _, i := range g.items {
		if !ok(i) {
			continue
		}
		if !g.opts.RememberLast && i.current() {
			return i
		}
		if first == nil {
			first = i
		}
	}
	return first
}

// Stop is the view that is the group's Tab stop, nil with none; it is
// tracked.
func (g *RovingGroup) Stop() *core.Ref {
	if i := g.stop(); i != nil {
		return i.ref
	}
	return nil
}

// Current is the first current item's view, read in a computation that
// runs again as items come and go or become current.
func (g *RovingGroup) Current() *core.Ref {
	g.changed.Get()
	g.sorted()
	for _, i := range g.items {
		if i.current() {
			return i.ref
		}
	}
	return nil
}

// Focused is the view of the item the focus is on, nil while it is on
// none; it is tracked.
func (g *RovingGroup) Focused() *core.Ref {
	if i := g.focus.Get(); i != nil {
		return i.ref
	}
	return nil
}

// add adds an item, which the group forgets when the scope ends.
func (g *RovingGroup) add(cx *core.Scope, ref *core.Ref, it RovingItem) *rovingItem {
	current, disabled := it.Current, it.Disabled
	if current == nil {
		current = func() bool { return false }
	}
	if disabled == nil {
		disabled = func() bool { return false }
	}
	item := &rovingItem{ref: ref, current: current, disabled: disabled, activate: it.Activate, keep: it.KeepFocusable, stop: core.NewSignal(cx, false)}
	g.items = append(g.items, item)
	cx.Untrack(func() { g.changed.Update(func(n int) int { return n + 1 }) })
	cx.Cleanup(func() {
		g.items = slices.DeleteFunc(g.items, func(i *rovingItem) bool { return i == item })
		cx.Untrack(func() {
			if g.focus.GetUntracked() == item {
				g.focus.Set(nil)
			}
			if g.last.GetUntracked() == item {
				g.last.Set(nil)
			}
			g.changed.Update(func(n int) int { return n + 1 })
		})
	})
	return item
}

// Move moves the focus by s, around the ends unless NoLoop, past the
// items the arrows do not reach, and activates the item it reaches unless
// ManualActivation.
func (g *RovingGroup) Move(s RovingStep) {
	g.sorted()
	reach := slices.DeleteFunc(slices.Clone(g.items), func(i *rovingItem) bool {
		return !core.Untracked(g.cx, func() bool { return g.reachable(i) })
	})
	if len(reach) == 0 {
		return
	}
	from := slices.Index(reach, g.focus.GetUntracked())
	to := 0
	switch {
	case s == RovingFirst || s == RovingNext && from < 0:
	case s == RovingLast || s == RovingPrevious && from < 0:
		to = len(reach) - 1
	case s == RovingNext && from == len(reach)-1 && g.opts.NoLoop,
		s == RovingPrevious && from == 0 && g.opts.NoLoop:
		return
	case s == RovingNext:
		to = (from + 1) % len(reach)
	default:
		to = (from + len(reach) - 1) % len(reach)
	}
	if to == from {
		return
	}
	item := reach[to]
	g.focusItem(item)
	if item.activate != nil && !g.opts.ManualActivation && !core.Untracked(g.cx, item.disabled) {
		item.activate()
	}
}

// Focus moves the focus to the item whose view is ref, without
// activating it; nothing when ref is no item of the group.
func (g *RovingGroup) Focus(ref *core.Ref) {
	if i := slices.IndexFunc(g.items, func(i *rovingItem) bool { return i.ref == ref }); i >= 0 {
		g.focusItem(g.items[i])
	}
}

func (g *RovingGroup) focusItem(item *rovingItem) {
	// The stop first, so the focus finds the item focusable.
	g.focus.Set(item)
	g.last.Set(item)
	item.ref.Focus()
}

// Keys binds the group's keys; a Show holds them while the focus is on an
// item, so they take no key from the rest of the app.
func (g *RovingGroup) Keys() core.Node {
	return core.Show{When: func() bool { return g.focus.Get() != nil }, Then: func(cx *core.Scope) core.Node {
		opts := core.KeyOptions{When: core.KeyNotEditing, Repeat: true}
		env := cx.Env()
		sided := func(key string, s, mirrored RovingStep) {
			cx.OnKeyWith(key, opts, func() {
				if core.Untracked(cx, env.RTL) {
					s = mirrored
				}
				g.Move(s)
			})
		}
		if o := g.opts.Orientation; o != OrientationVertical {
			sided("left", RovingPrevious, RovingNext)
			sided("right", RovingNext, RovingPrevious)
		}
		if o := g.opts.Orientation; o != OrientationHorizontal {
			sided("up", RovingPrevious, RovingPrevious)
			sided("down", RovingNext, RovingNext)
		}
		if g.opts.HomeEnd {
			sided("home", RovingFirst, RovingFirst)
			sided("end", RovingLast, RovingLast)
		}
		return nil
	}}
}

// Join puts v in the group: a stop only while it is the item the focus is
// on or would enter at, unless it keeps its own, reporting the focus to
// the group. In a Toolbar's or ToggleGroup's group it is disabled with
// the bar too.
func (g *RovingGroup) Join(cx *core.Scope, v core.View, it RovingItem) core.View {
	var in *bar
	if b := barKey.Use(cx); b != nil && b.roving == g {
		in = b
	}
	return joinRoving(cx, g, in, v, it)
}

// rovingView puts view in the group around cx, if any.
func rovingView(cx *core.Scope, v core.View, it RovingItem) core.View {
	if g := rovingKey.Use(cx); g != nil {
		return g.Join(cx, v, it)
	}
	return v
}

// joinRoving is Join in group g, none when it is nil, disabled with bar b
// when there is one.
func joinRoving(cx *core.Scope, g *RovingGroup, b *bar, v core.View, it RovingItem) core.View {
	if g == nil {
		return v
	}
	if b != nil {
		own := v.Disabled
		v.Disabled = func() bool { return is(own) || is(b.disabled) }
	}
	if v.Ref == nil {
		v.Ref = new(core.Ref)
	}
	if own, view := it.Disabled, v.Disabled; own == nil {
		it.Disabled = view
	} else if view != nil {
		it.Disabled = func() bool { return own() || view() }
	}
	item := g.add(cx, v.Ref, it)
	if g.opts.FocusableWhenDisabled {
		v = focusableDisabled(v, item.disabled)
	}
	if !it.KeepFocusable {
		v.Focusable = item.stop.Get
	}
	onFocus, onBlur := v.OnFocus, v.OnBlur
	v.OnFocus = func() {
		g.focus.Set(item)
		g.last.Set(item)
		if onFocus != nil {
			onFocus()
		}
	}
	v.OnBlur = func() {
		if g.focus.GetUntracked() == item {
			g.focus.Set(nil)
		}
		if onBlur != nil {
			onBlur()
		}
	}
	return v
}

// focusableDisabled is v disabled by disabled yet focusable: the core
// does not focus a disabled view, so v takes no presses and is styled
// disabled while disabled holds, instead of being disabled.
func focusableDisabled(v core.View, disabled func() bool) core.View {
	v.Disabled = nil
	if press := v.OnPress; press != nil {
		v.OnPress = func(e core.PressEvent) {
			if !disabled() {
				press(e)
			}
		}
	}
	for _, press := range []*func(core.PressEvent){&v.OnLongPress, &v.OnPressDown, &v.OnPressUp} {
		if own := *press; own != nil {
			*press = func(e core.PressEvent) {
				if !disabled() {
					own(e)
				}
			}
		}
	}
	own := v.PartStates
	v.PartStates = func() core.PartStates {
		var s core.PartStates
		if own != nil {
			s = own()
		}
		s.Disabled = s.Disabled || disabled()
		return s
	}
	return v
}

// A bar is a Toolbar's or a ToggleGroup's group of the focus: the Toggles,
// Buttons and Links inside it join it, in a ToolbarGroup or a ToggleGroup
// inside a toolbar too, and an arrow key only moves the focus among them.
type bar struct {
	roving   *RovingGroup
	disabled func() bool
	// single is a ToggleGroup's that has exactly one toggle on: a radio
	// group of them.
	single bool
	// axis is a toolbar's, which its groups lay out along.
	axis    Axis
	toolbar bool
	// menu is the bar's menu that is open, if any: with one open, the
	// pointer over another menu's trigger opens that one instead, as a
	// menu bar does.
	menu **popup
}

var barKey = core.NewKey[*bar]("base.bar", nil)

// nestedBar is the bar for a part of outer that holds items: the same
// group of the focus, disabled with outer too.
func nestedBar(outer *bar, disabled func() bool) *bar {
	nested := *outer
	nested.disabled = func() bool { return is(disabled) || is(outer.disabled) }
	return &nested
}

// barItem puts v, a Toggle's, Button's or Link's view, in the bar around
// cx, if any: one of its stops, disabled with the bar too. current makes
// it where Tab enters a toggle group on its own, and activate is what the
// arrows reaching it do.
func barItem(cx *core.Scope, v core.View, current func() bool, activate func()) core.View {
	b := barKey.Use(cx)
	if b == nil {
		return v
	}
	rovingKey.Provide(cx, b.roving)
	return joinRoving(cx, b.roving, b, v, RovingItem{Current: current, Activate: activate})
}

// popupBar is the bar around a popup being made, which its trigger joins
// (barTrigger), left for what the popup makes from now on: a component
// the app puts in the trigger (a Button) is that one item, not another of
// its own, and the popup's content is no part of the bar.
func popupBar(cx *core.Scope) *bar {
	around := barKey.Use(cx)
	leaveBar(cx)
	return around
}

// leaveBar leaves the bar around cx, if any, for what it makes from now
// on.
func leaveBar(cx *core.Scope) {
	if barKey.Use(cx) != nil {
		barKey.Provide(cx, nil)
		rovingKey.Provide(cx, nil)
	}
}

// barTrigger puts v, a popup's trigger, in b when there is one: one of its
// stops, disabled with the bar too.
func barTrigger(cx *core.Scope, b *bar, v core.View) core.View {
	if b == nil {
		return v
	}
	return joinRoving(cx, b.roving, b, v, RovingItem{})
}

// barMenu makes st the bar's open menu while it is open, and returns what
// the pointer over its trigger does: with another of the bar's menus
// open, it moves there.
func barMenu(cx *core.Scope, b *bar, st *popup) func(core.MouseEvent) {
	if b == nil || b.menu == nil {
		return nil
	}
	cx.Effect(func() {
		switch {
		case st.open():
			*b.menu = st
		case *b.menu == st:
			*b.menu = nil
		}
	})
	return func(core.MouseEvent) {
		if shown := *b.menu; shown != nil && shown != st {
			shown.set(false, ReasonHover)
			st.set(true, ReasonHover)
		}
	}
}
