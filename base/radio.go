package base

import (
	"slices"

	"github.com/nsgo-dev/nsgo/core"
)

// Radio is one option of a set the user picks exactly one of, in a
// RadioGroup with the others. Its children are the app's indicator and
// label; a GroupStyle under Style.Group follows the radio's Checked.
type Radio struct {
	Hooks
	// Ref and LabelledBy are the control view's, as a core.View's.
	Ref        *core.Ref
	LabelledBy []*core.Ref
	// Invalid is core.View.Invalid, for accessibility and aria-invalid styles.
	Invalid  func() bool
	Checked  func() bool
	Disabled func() bool
	// OnChange receives true when an unchecked radio is pressed: the app
	// checks it and unchecks the others. A checked radio reports nothing,
	// as a radio cannot uncheck itself.
	OnChange func(checked bool)
	// OnChangeEvent, when set, replaces OnChange, and tells a press, whose
	// event it takes, from the arrows reaching the radio, whose event's
	// Keyboard is set.
	OnChangeEvent func(checked bool, press core.PressEvent, reason ActivationReason)
	Class         string
	Style         core.Style
	StyleFunc     func() core.Style
	Children      []core.Node
	Label         string
	LabelFunc     func() string
	Hint          string
	HintFunc      func() string
	TestID        string
	// HitSlop is how far outside the radio presses count.
	HitSlop core.Edges
	// OnLayout and Tooltip are its view's, as a core.View's.
	OnLayout func(core.Bounds)
	Tooltip  core.Node
}

// Render implements core.Node.
func (r Radio) Render(cx *core.Scope) core.Node {
	check := func(e core.PressEvent, reason ActivationReason) {
		switch {
		case is(r.Checked):
		case r.OnChangeEvent != nil:
			r.OnChangeEvent(true, e, reason)
		case r.OnChange != nil:
			r.OnChange(true)
		}
	}
	return rovingView(cx, r.apply(r.Ref, core.View{Class: r.Class, Style: r.Style, StyleFunc: r.StyleFunc, Ref: r.Ref, LabelledBy: r.LabelledBy, Role: core.RoleRadio, Label: r.Label, LabelFunc: r.LabelFunc, Hint: r.Hint, HintFunc: r.HintFunc, TestID: r.TestID, OnLayout: r.OnLayout, Tooltip: r.Tooltip, HitSlop: r.HitSlop,
		// Checked and selected both: some screen readers read one, some
		// the other, as gpui-base's Radio states toggled and selected.
		Disabled: r.Disabled, Invalid: r.Invalid, Checked: r.Checked, Selected: r.Checked,
		OnPress:  func(e core.PressEvent) { check(e, ActivationPress) },
		Children: r.Children}), RovingItem{Current: r.Checked, Activate: func() { check(core.PressEvent{Keyboard: true}, ActivationNavigation) }})
}

// RadioGroup holds a set of Radios, which assistive technology hears as
// one set and the keyboard focus as one Tab stop: the checked radio, else
// the first enabled one. Up and Left, Down and Right move to the previous
// and next enabled radio, around the ends, and check it. It holds no
// value: each radio is told whether it is checked.
type RadioGroup struct {
	// Ref is its root view's, as a core.View's.
	Ref *core.Ref
	Hooks
	// Invalid is core.View.Invalid, for accessibility and aria-invalid styles.
	Invalid   func() bool
	Class     string
	Style     core.Style
	StyleFunc func() core.Style
	// NoLoop stops the arrows at the first and last radio.
	NoLoop bool
	// FocusableWhenDisabled lets the arrows reach disabled radios, which
	// they do not check.
	FocusableWhenDisabled bool
	Children              []core.Node
	Label                 string
	TestID                string
	// OnLayout and Tooltip are its view's, as a core.View's.
	OnLayout func(core.Bounds)
	Tooltip  core.Node
}

// Render implements core.Node.
func (g RadioGroup) Render(cx *core.Scope) core.Node {
	group := NewRovingGroup(cx, RovingOptions{NoLoop: g.NoLoop, FocusableWhenDisabled: g.FocusableWhenDisabled})
	return g.apply(g.Ref, core.View{Class: g.Class, Style: g.Style, StyleFunc: g.StyleFunc, Role: core.RoleRadioGroup, Invalid: g.Invalid, Label: g.Label, TestID: g.TestID, OnLayout: g.OnLayout, Tooltip: g.Tooltip,
		Children: append(slices.Clip(g.Children), group.Keys())})
}
