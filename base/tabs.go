package base

import (
	"reflect"
	"slices"
	"time"

	"github.com/nsgo-dev/nsgo/core"
)

// Tab is one tab of a tab list, in Tabs with the others. The app keeps
// which is selected and shows its content beside the list.
type Tab struct {
	// Ref is its root view's, as a core.View's.
	Ref *core.Ref
	Hooks
	// Invalid is core.View.Invalid, for accessibility and aria-invalid styles.
	Invalid  func() bool
	Selected func() bool
	Disabled func() bool
	// OnPress runs on every press, the selected tab's included, and as
	// the arrows reach the tab, with a zero event.
	OnPress func(core.PressEvent)
	// OnActivate, when set, replaces OnPress, and tells a press, whose
	// event it takes, from the arrows reaching the tab, whose event's
	// Keyboard is set.
	OnActivate func(press core.PressEvent, reason ActivationReason)
	Class      string
	Style      core.Style
	StyleFunc  func() core.Style
	Children   []core.Node
	Label      string
	// LabelFunc keeps the accessible label bound while the tab stays mounted.
	LabelFunc          func() string
	AccessibilityValue func() core.AccessibilityValue
	Hint               string
	HintFunc           func() string
	TestID             string
	// OnLayout and Tooltip are its view's, as a core.View's.
	OnLayout func(core.Bounds)
	Tooltip  core.Node
}

// Render implements core.Node.
func (t Tab) Render(cx *core.Scope) core.Node {
	press := func(core.PressEvent) {}
	navigate := func() {}
	switch {
	case t.OnActivate != nil:
		press = func(e core.PressEvent) { t.OnActivate(e, ActivationPress) }
		navigate = func() { t.OnActivate(core.PressEvent{Keyboard: true}, ActivationNavigation) }
	case t.OnPress != nil:
		press = t.OnPress
		navigate = func() { t.OnPress(core.PressEvent{}) }
	}
	return rovingView(cx, t.apply(t.Ref, core.View{Class: t.Class, Style: t.Style, StyleFunc: t.StyleFunc, Role: core.RoleTab, Label: t.Label, LabelFunc: t.LabelFunc, Hint: t.Hint, HintFunc: t.HintFunc, TestID: t.TestID, OnLayout: t.OnLayout, Tooltip: t.Tooltip,
		AccessibilityValue: t.AccessibilityValue, Disabled: t.Disabled, Invalid: t.Invalid, Selected: t.Selected, OnPress: press, Children: t.Children}), RovingItem{Current: t.Selected, Activate: navigate})
}

// tabsIndicator is how a tab list's indicator moves to another tab:
// gpui-component's tab bar's, a little springy.
var tabsIndicator = core.LayoutTransition{Curve: core.LayoutSpring, Response: 280 * time.Millisecond, DampingRatio: 0.85}

// Tabs is the tab list around a set of Tabs, which assistive technology
// hears as one list and the keyboard focus as one Tab stop: the selected
// tab, else the first enabled one. Left and Up, Right and Down move to the
// previous and next enabled tab, around the ends, Home and End to the
// first and last, and the tab reached reports a press unless
// ManualActivation. It holds no value and no content.
type Tabs struct {
	// Ref is its root view's, as a core.View's.
	Ref *core.Ref
	Hooks
	// Invalid is core.View.Invalid, for accessibility and aria-invalid styles.
	Invalid   func() bool
	Class     string
	Style     core.Style
	StyleFunc func() core.Style
	// IndicatorClass and IndicatorStyle draw the list's indicator, a view
	// behind the tabs and absolutely positioned among them, with neither
	// no indicator. Along the list's main axis it spans the selected tab,
	// inside its own margins on that axis, and across it they place it;
	// a change of tab moves it there natively. It is hidden while no tab
	// is selected and takes no presses or focus.
	IndicatorClass string
	IndicatorStyle core.Style
	// Orientation keeps the arrows to Left and Right, or Up and Down.
	Orientation Orientation
	// ManualActivation has the arrows only move the focus: Return, Space
	// or a press selects.
	ManualActivation bool
	// FocusableWhenDisabled lets the arrows reach disabled tabs, which they
	// do not select.
	FocusableWhenDisabled bool
	Children              []core.Node
	Label                 string
	LabelFunc             func() string
	TestID                string
	// OnLayout and Tooltip are its view's, as a core.View's.
	OnLayout func(core.Bounds)
	Tooltip  core.Node
}

// Render implements core.Node.
func (t Tabs) Render(cx *core.Scope) core.Node {
	group := NewRovingGroup(cx, RovingOptions{Orientation: t.Orientation, HomeEnd: true, ManualActivation: t.ManualActivation, FocusableWhenDisabled: t.FocusableWhenDisabled})
	children := append(slices.Clip(t.Children), group.Keys())
	if t.IndicatorClass != "" || !reflect.ValueOf(t.IndicatorStyle).IsZero() {
		children = append([]core.Node{t.indicator(group)}, children...)
	}
	return t.apply(t.Ref, core.View{Class: t.Class, Style: t.Style, StyleFunc: t.StyleFunc, Role: core.RoleTabList, Invalid: t.Invalid, Label: t.Label, LabelFunc: t.LabelFunc, TestID: t.TestID, OnLayout: t.OnLayout, Tooltip: t.Tooltip,
		Children: children})
}

// indicator is the view on the selected tab.
func (t Tabs) indicator(group *RovingGroup) core.Node {
	style := core.Style{Position: core.Absolute}.Merge(t.IndicatorStyle)
	return core.View{Class: t.IndicatorClass, Style: style, PointerEvents: core.PointerEventsNone,
		AccessibilityElementsHidden: func() bool { return true },
		StyleFunc: func() core.Style {
			if group.Current() == nil {
				return core.Style{Display: core.DisplayNone}
			}
			return core.Style{}
		},
		Follow: group.Current, FollowTransition: &tabsIndicator}
}
