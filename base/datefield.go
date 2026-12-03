package base

import (
	"time"

	"github.com/nsgo-dev/nsgo/core"
)

// DateField is a date, with TimePrecision a date and a time, edited a
// segment at a time as a TimeField's: the year, the month and the day,
// then the time's, in the order and words of the locale. Page Up and Page
// Down step the year by 5, the month by 2 and the day by 7, a day past
// its month's end follows the month and the year down, and a paste reads
// ISO dates, the locale's digits, month names and two-digit years. The
// value is a zero time until every segment is filled, at midnight UTC
// without a time, and turns zero as one is emptied. A date past Min or
// Max, or Unavailable, is invalid.
type DateField struct {
	// Ref is its root view's, as a core.View's.
	Ref *core.Ref
	Hooks
	// Invalid is core.View.Invalid, for accessibility and aria-invalid
	// styles; a date out of its bounds is invalid too.
	Invalid func() bool
	// Value makes it controlled, a zero time empty; without it the field
	// keeps its own, from DefaultValue.
	Value        func() time.Time
	DefaultValue time.Time
	// Min and Max bound the value, zero for none, by the day without a
	// time; Unavailable rejects values within them. The field shows such a
	// value and is invalid.
	Min, Max      time.Time
	Unavailable   func(time.Time) bool
	TimePrecision TimePrecision
	HourCycle     HourCycle
	Disabled      func() bool
	Label         string
	// Parts leaves the segments out: the app places TimeFieldSegments
	// among Children.
	Parts    bool
	Children []core.Node

	Class     string
	Style     core.Style
	StyleFunc func() core.Style
	SegmentLook

	OnChange func(value time.Time)
	TestID   string
	// OnLayout and Tooltip are its view's, as a core.View's.
	OnLayout func(core.Bounds)
	Tooltip  core.Node
}

// Render implements core.Node.
func (d DateField) Render(cx *core.Scope) core.Node {
	own := core.NewSignal(cx, d.DefaultValue)
	value := func() time.Time {
		if d.Value != nil {
			return d.Value()
		}
		return own.Get()
	}
	changed := func(v time.Time) {
		if d.Value == nil {
			own.Set(v)
		}
		if d.OnChange != nil {
			d.OnChange(v)
		}
	}
	at := func(t time.Time) time.Time {
		if d.TimePrecision == TimeNone {
			return midnight(t)
		}
		return t
	}
	outside := func(v time.Time) bool {
		return !d.Min.IsZero() && v.Before(at(d.Min)) || !d.Max.IsZero() && v.After(at(d.Max)) ||
			d.Unavailable != nil && d.Unavailable(v)
	}
	f := newSegmentField(cx, segmentConfig{date: true, precision: d.TimePrecision, cycle: d.HourCycle.of(cx), disabled: d.Disabled,
		invalid: d.Invalid, outside: outside, label: d.Label}, value, changed)
	return fieldRoot(cx, f, d.Hooks, d.Ref, d.Parts, d.Children, d.SegmentLook, core.View{Class: d.Class, Style: d.Style, StyleFunc: d.StyleFunc,
		TestID: d.TestID, OnLayout: d.OnLayout, Tooltip: d.Tooltip})
}
