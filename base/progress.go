package base

import (
	"math"

	"github.com/nsgo-dev/nsgo/core"
)

// Progress is a linear progress bar: how far a task of a known extent is,
// or that one of an unknown extent is under way. Its parts are a track
// and an indicator inside it, as long as Value's share of the track while
// determinate, then its children, which assistive technology reads. With
// Parts the app places them itself, as ProgressTrack and
// ProgressIndicator among its children.
type Progress struct {
	// Ref is its root view's, as a core.View's.
	Ref *core.Ref
	Hooks
	// Value is from Min to Max, clamped; NaN is none yet.
	Value func() float32
	// Min and Max are Value's range, 0 to 100 when both are 0.
	Min, Max float32
	// Axis is the direction of the track: the indicator fills it from the
	// start, or from the bottom of a vertical one; Inverted fills it from
	// the other end, the end of a horizontal track or the top of a
	// vertical one. Both are read as it is made.
	Axis     Axis
	Inverted bool
	// Indeterminate leaves the indicator's width and motion to the app,
	// and reports no value.
	Indeterminate func() bool
	// Parts leaves the track and the indicator out: the app places a
	// ProgressTrack, with a ProgressIndicator inside it, among Children.
	Parts              bool
	Class              string
	Style              core.Style
	StyleFunc          func() core.Style
	TrackClass         string
	TrackStyle         core.Style
	TrackStyleFunc     func() core.Style
	IndicatorClass     string
	IndicatorStyle     core.Style
	IndicatorStyleFunc func() core.Style
	// ValueText is what assistive technology reads as the value, the
	// number when nil.
	ValueText func(value float32) string
	Children  []core.Node
	Label     string
	LabelFunc func() string
	TestID    string
	// OnLayout and Tooltip are its view's, as a core.View's.
	OnLayout func(core.Bounds)
	Tooltip  core.Node
}

// progressMax is the end of Progress's default range, gpui-base's
// percentage.
const progressMax = 100

// progressCtl is what a Progress's parts find of it.
type progressCtl struct {
	axis          Axis
	inverted      bool
	indeterminate func() bool
	// fraction is how much of the track the indicator fills, 0 to 1.
	fraction func() float32
}

var progressKey = core.NewKey[*progressCtl]("base.progress", nil)

// rangeOf is Min and Max, the default range when both are 0, and Max at
// least Min.
func (p Progress) rangeOf() (lo, hi float32) {
	lo, hi = p.Min, p.Max
	if lo == 0 && hi == 0 {
		hi = progressMax
	}
	return lo, max(hi, lo)
}

// Render implements core.Node.
func (p Progress) Render(cx *core.Scope) core.Node {
	lo, hi := p.rangeOf()
	value := func() float32 {
		if p.Value == nil {
			return lo
		}
		v := p.Value()
		if math.IsNaN(float64(v)) {
			return lo
		}
		return min(max(v, lo), hi)
	}
	c := &progressCtl{axis: p.Axis, inverted: p.Inverted, indeterminate: p.Indeterminate, fraction: func() float32 {
		if hi <= lo {
			return 0
		}
		return (value() - lo) / (hi - lo)
	}}
	progressKey.Provide(cx, c)
	children := p.Children
	if !p.Parts {
		children = append([]core.Node{ProgressTrack{Class: p.TrackClass, Style: p.TrackStyle, StyleFunc: p.TrackStyleFunc,
			Children: []core.Node{ProgressIndicator{Class: p.IndicatorClass, Style: p.IndicatorStyle, StyleFunc: p.IndicatorStyleFunc}}}}, p.Children...)
	}
	return p.apply(p.Ref, core.View{Class: p.Class, Style: p.Style, StyleFunc: p.StyleFunc, Role: core.RoleProgressBar, Label: p.Label, LabelFunc: p.LabelFunc, TestID: p.TestID, OnLayout: p.OnLayout, Tooltip: p.Tooltip,
		Accessible: true,
		AccessibilityValue: func() core.AccessibilityValue {
			if is(p.Indeterminate) {
				return core.AccessibilityValue{Min: lo, Max: hi, NoNow: true}
			}
			v := core.AccessibilityValue{Min: lo, Max: hi, Now: value()}
			if p.ValueText != nil {
				v.Text = p.ValueText(v.Now)
			}
			return v
		},
		Children: children})
}

// ProgressTrack is the track of the Progress around it, which its
// ProgressIndicator fills: laid across on a vertical bar, so the
// indicator can sit at either end and still fill its width.
type ProgressTrack struct {
	// Ref is its root view's, as a core.View's.
	Ref *core.Ref
	Hooks
	Class     string
	Style     core.Style
	StyleFunc func() core.Style
	Children  []core.Node
	TestID    string
}

// Render implements core.Node.
func (t ProgressTrack) Render(cx *core.Scope) core.Node {
	var track core.Style
	if c := progressKey.Use(cx); c != nil && c.axis == Vertical {
		track.Direction = core.Row
	}
	return t.apply(t.Ref, core.View{Class: t.Class, Style: track.Merge(t.Style), StyleFunc: t.StyleFunc, TestID: t.TestID, Children: t.Children})
}

// ProgressIndicator is the part of the track of the Progress around it
// that is done: as long as the value's share of the track, from the end
// it fills from, while determinate; while indeterminate its length is
// the app's.
type ProgressIndicator struct {
	// Ref is its root view's, as a core.View's.
	Ref *core.Ref
	Hooks
	// FillWins makes the value's share win over a length in Style or
	// StyleFunc, which then applies only while indeterminate; without it
	// the app's length wins.
	FillWins  bool
	Class     string
	Style     core.Style
	StyleFunc func() core.Style
	Children  []core.Node
	TestID    string
}

// Render implements core.Node.
func (i ProgressIndicator) Render(cx *core.Scope) core.Node {
	c := progressKey.Use(cx)
	if c == nil {
		c = &progressCtl{fraction: func() float32 { return 0 }}
	}
	var place core.Style
	if c.axis == Vertical {
		place.FlexGrow = 1
	}
	if c.inverted == (c.axis == Vertical) {
		place.AlignSelf = core.AlignStart
	} else {
		place.AlignSelf = core.AlignEnd
	}
	// The app's length wins, as for an indeterminate bar's, unless
	// FillWins.
	return i.apply(i.Ref, core.View{Class: i.Class, TestID: i.TestID, Children: i.Children, StyleFunc: func() core.Style {
		var fill core.Style
		if !is(c.indeterminate) && c.axis == Vertical {
			fill.Height = core.Pct(c.fraction() * 100)
		} else if !is(c.indeterminate) {
			fill.Width = core.Pct(c.fraction() * 100)
		}
		s := place.Merge(fill).Merge(i.Style)
		if i.StyleFunc != nil {
			s = s.Merge(i.StyleFunc())
		}
		if i.FillWins {
			s = s.Merge(fill)
		}
		return s
	}})
}
