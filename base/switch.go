package base

import "github.com/nsgo-dev/nsgo/core"

// Switch is on or off and takes effect at once, as a setting. Its parts
// are a track and a thumb inside it, then its children, the label. Each
// part takes a ref and hooks, and NoTrack and NoThumb leave one out, the
// track with the thumb inside it.
type Switch struct {
	Hooks
	// Ref and LabelledBy are the control view's, as a core.View's.
	Ref        *core.Ref
	LabelledBy []*core.Ref
	// Invalid is core.View.Invalid, for accessibility and aria-invalid styles.
	Invalid  func() bool
	Checked  func() bool
	Disabled func() bool
	// OnChange receives the value a press asks for, the opposite of
	// Checked's.
	OnChange func(checked bool)
	// OnChangeEvent receives the requested value and the press that asked
	// for it, with its modifier keys and whether a key made it. When set,
	// it replaces OnChange.
	OnChangeEvent func(checked bool, press core.PressEvent)

	Class          string
	Style          core.Style
	StyleFunc      func() core.Style
	TrackClass     string
	TrackStyle     core.Style
	TrackStyleFunc func() core.Style
	ThumbClass     string
	ThumbStyle     core.Style
	ThumbStyleFunc func() core.Style
	TrackRef       *core.Ref
	TrackHooks     Hooks
	ThumbRef       *core.Ref
	ThumbHooks     Hooks
	NoTrack        bool
	NoThumb        bool
	Children       []core.Node
	Label          string
	LabelFunc      func() string
	Hint           string
	TestID         string
	// HitSlop is how far outside the switch presses count.
	HitSlop core.Edges
	// OnLayout and Tooltip are its view's, as a core.View's.
	OnLayout func(core.Bounds)
	Tooltip  core.Node
}

// Render implements core.Node.
func (s Switch) Render(*core.Scope) core.Node {
	shows := func() core.PartStates {
		return core.PartStates{Checked: is(s.Checked), Disabled: is(s.Disabled), Invalid: is(s.Invalid)}
	}
	thumb := optionalPart(s.NoThumb, s.ThumbHooks, s.ThumbRef, core.View{Class: s.ThumbClass, Style: s.ThumbStyle, StyleFunc: s.ThumbStyleFunc, PartStates: shows})
	track := optionalPart(s.NoTrack, s.TrackHooks, s.TrackRef, core.View{Class: s.TrackClass, Style: s.TrackStyle, StyleFunc: s.TrackStyleFunc, PartStates: shows,
		Children: thumb})
	return s.apply(s.Ref, core.View{Class: s.Class, Style: s.Style, StyleFunc: s.StyleFunc, Ref: s.Ref, LabelledBy: s.LabelledBy, Role: core.RoleSwitch, Label: s.Label, LabelFunc: s.LabelFunc, Hint: s.Hint, TestID: s.TestID, OnLayout: s.OnLayout, Tooltip: s.Tooltip, HitSlop: s.HitSlop,
		Disabled: s.Disabled, Invalid: s.Invalid, Checked: s.Checked,
		OnPress: func(e core.PressEvent) {
			if s.OnChangeEvent != nil {
				s.OnChangeEvent(!is(s.Checked), e)
			} else if s.OnChange != nil {
				s.OnChange(!is(s.Checked))
			}
		},
		Children: append(track, s.Children...)})
}
