package base

import (
	"slices"

	"github.com/nsgo-dev/nsgo/core"
)

// Toggle is a button that is on or off (bold, a favorite, a view option),
// alone or in a ToggleGroup. It holds no value: a press reports the next
// one with OnChange and it shows what Pressed returns. Style.Pressed and
// GroupStyle.Pressed style it and its content while it is on.
type Toggle struct {
	// Ref is its root view's, as a core.View's.
	Ref *core.Ref
	Hooks
	// Invalid is core.View.Invalid, for accessibility and aria-invalid styles.
	Invalid  func() bool
	Pressed  func() bool
	Disabled func() bool
	// OnChange receives the value a press asks for, the opposite of
	// Pressed's; in a ToggleGroup with Single, true only, as the arrows
	// reach it too.
	OnChange func(pressed bool)
	// OnChangeEvent, when set, replaces OnChange, with the press, whose
	// Keyboard says Return or Space made it, and its reason: a press, or
	// the arrows reaching it in a ToggleGroup with Single.
	OnChangeEvent func(pressed bool, press core.PressEvent, reason ActivationReason)
	Class         string
	Style         core.Style
	StyleFunc     func() core.Style
	Children      []core.Node
	Label         string
	Hint          string
	TestID        string
	// HitSlop and HitSlopFunc are how far outside it presses count.
	HitSlop     core.Edges
	HitSlopFunc func() core.Edges
	// OnLayout and Tooltip are its view's, as a core.View's.
	OnLayout func(core.Bounds)
	Tooltip  core.Node
}

// Render implements core.Node.
func (t Toggle) Render(cx *core.Scope) core.Node {
	pressed := func() bool { return is(t.Pressed) }
	single := false
	if b := barKey.Use(cx); b != nil {
		single = b.single
	}
	change := func(e core.PressEvent, reason ActivationReason) {
		next := !core.Untracked(cx, pressed)
		switch {
		case single && !next:
			// A radio cannot turn itself off.
		case t.OnChangeEvent != nil:
			t.OnChangeEvent(next, e, reason)
		case t.OnChange != nil:
			t.OnChange(next)
		}
	}
	v := core.View{Class: t.Class, Style: t.Style, StyleFunc: t.StyleFunc, Role: core.RoleButton, Label: t.Label, Hint: t.Hint, TestID: t.TestID, OnLayout: t.OnLayout, Tooltip: t.Tooltip,
		HitSlop: t.HitSlop, HitSlopFunc: t.HitSlopFunc, Disabled: t.Disabled, Invalid: t.Invalid, Pressed: pressed,
		OnPress:  func(e core.PressEvent) { change(e, ActivationPress) },
		Children: t.Children}
	var activate func()
	if single {
		// Checked and selected both, as a Radio's.
		v.Role, v.Pressed, v.Checked, v.Selected = core.RoleRadio, nil, pressed, pressed
		activate = func() { change(core.PressEvent{Keyboard: true}, ActivationNavigation) }
	}
	return barItem(cx, t.apply(t.Ref, v), pressed, activate)
}

// ToggleGroup is the toolbar around a set of Toggles: assistive technology
// hears one toolbar, the keyboard focus one Tab stop, at the first pressed
// toggle, else the first enabled one. The arrows move the focus around the
// ends unless NoLoop, Home and End to the first and last, without
// pressing, and Space and Return press. It holds no value; the app keeps
// which are pressed, any number of them or exactly one. With Single it is
// a radio group of toggles, as a segmented control is: its toggles are
// radios, checked while pressed, and the arrows press the one they reach
// unless ManualActivation. Inside a Toolbar it is one of the toolbar's
// groups, whose stop and keys it shares.
type ToggleGroup struct {
	// Ref is its root view's, as a core.View's.
	Ref *core.Ref
	Hooks
	// Invalid is core.View.Invalid, for accessibility and aria-invalid styles.
	Invalid  func() bool
	Disabled func() bool
	// Orientation keeps the arrows to Left and Right, or Up and Down.
	Orientation Orientation
	// NoLoop stops the arrows at the first and last toggle.
	NoLoop bool
	// FocusableWhenDisabled lets the arrows reach disabled toggles.
	FocusableWhenDisabled bool
	// Single makes it a radio group: exactly one toggle is on, which a
	// press of it leaves on.
	Single bool
	// ManualActivation has the arrows of a Single group only move the
	// focus: Return, Space or a press presses.
	ManualActivation bool
	// Label names it for assistive technology.
	Label     string
	Class     string
	Style     core.Style
	StyleFunc func() core.Style
	Children  []core.Node
	TestID    string
	// OnLayout and Tooltip are its view's, as a core.View's.
	OnLayout func(core.Bounds)
	Tooltip  core.Node
}

// Render implements core.Node.
func (t ToggleGroup) Render(cx *core.Scope) core.Node {
	role, children := core.RoleGroup, t.Children
	if outer := barKey.Use(cx); outer != nil {
		nested := nestedBar(outer, t.Disabled)
		nested.single = t.Single
		barKey.Provide(cx, nested)
	} else {
		role = core.RoleToolbar
		group := NewRovingGroup(cx, RovingOptions{Orientation: t.Orientation, HomeEnd: true, NoLoop: t.NoLoop,
			ManualActivation: !t.Single || t.ManualActivation, FocusableWhenDisabled: t.FocusableWhenDisabled})
		barKey.Provide(cx, &bar{roving: group, disabled: t.Disabled, single: t.Single})
		children = append(slices.Clip(children), group.Keys())
	}
	if t.Single {
		role = core.RoleRadioGroup
	}
	return t.apply(t.Ref, core.View{Class: t.Class, Style: t.Style, StyleFunc: t.StyleFunc, Role: role, Label: t.Label, Invalid: t.Invalid, TestID: t.TestID, OnLayout: t.OnLayout, Tooltip: t.Tooltip,
		Children: children})
}
