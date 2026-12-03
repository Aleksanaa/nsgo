package base

import (
	"fmt"
	"slices"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/i18n"
)

// TimeOfDay is a time of day.
type TimeOfDay struct{ Hour, Minute, Second int }

// timeOf is t's time of day.
func timeOf(t time.Time) TimeOfDay { return TimeOfDay{t.Hour(), t.Minute(), t.Second()} }

// on is day at t.
func (t TimeOfDay) on(day time.Time) time.Time {
	if day.IsZero() {
		return day
	}
	return NewDate(day.Year(), day.Month(), day.Day(), t)
}

// ParseTimeOfDay reads "09:30" or "09:30:15".
func ParseTimeOfDay(text string) (TimeOfDay, bool) {
	for _, layout := range []string{time.TimeOnly, "15:04"} {
		if t, err := time.Parse(layout, text); err == nil {
			return timeOf(t), true
		}
	}
	return TimeOfDay{}, false
}

// String is "09:30", or "09:30:15" with seconds.
func (t TimeOfDay) String() string {
	if t.Second == 0 {
		return t.Format(TimeMinute)
	}
	return t.Format(TimeSecond)
}

// Format is the time at p: "09:00" at TimeHour, "09:30" at TimeMinute
// and "09:30:15" at TimeSecond.
func (t TimeOfDay) Format(p TimePrecision) string {
	switch p {
	case TimeSecond:
		return fmt.Sprintf("%02d:%02d:%02d", t.Hour, t.Minute, t.Second)
	case TimeHour:
		return fmt.Sprintf("%02d:00", t.Hour)
	}
	return fmt.Sprintf("%02d:%02d", t.Hour, t.Minute)
}

// TimePrecision is how fine a time is: a DatePicker's and a DateField's
// zero holds none, and a TimeField's is TimeMinute.
type TimePrecision uint8

const (
	TimeNone TimePrecision = iota
	TimeHour
	TimeMinute
	TimeSecond
)

// HourCycle is a clock's hours.
type HourCycle uint8

const (
	// HourCycleUser is the hours the user reads: the 12- or 24-hour time
	// they set, else their region's (i18n.Regional).
	HourCycleUser HourCycle = iota
	HourCycle23
	HourCycle12
)

// of is c, the user's under cx when it is HourCycleUser.
func (c HourCycle) of(cx *core.Scope) HourCycle {
	if c != HourCycleUser {
		return c
	}
	switch core.Untracked(cx, func() string { return i18n.Regional(cx).HourCycle }) {
	case "h11", "h12":
		return HourCycle12
	}
	return HourCycle23
}

// format is a strftime format of the time.
func (p TimePrecision) format(c HourCycle) string {
	switch {
	case p == TimeSecond && c == HourCycle12:
		return "%I:%M:%S %p"
	case p == TimeSecond:
		return "%H:%M:%S"
	case p == TimeHour && c == HourCycle12:
		return "%I %p"
	case p == TimeHour:
		return "%H:00"
	case c == HourCycle12:
		return "%I:%M %p"
	}
	return "%H:%M"
}

// TimeField is a time of day edited a segment at a time, as React Aria's:
// the hour, with TimeMinute or TimeSecond the minute and the second, and
// with HourCycle12 AM or PM, in the order and words of the locale. Each
// segment is a spin button and a Tab stop: digits fill it and move on
// once no digit could follow, Up and Down step it, wrapping, Page Up and
// Page Down by 2 hours or 15 minutes or seconds, Home and End go to its
// bounds, Left and Right move between segments, Backspace and Delete
// empty it, Backspace on an empty one moving back, A and P set AM and PM,
// and a paste fills them all. The value is nil until every segment is
// filled, and turns nil as one is emptied. A time past Min or Max, or
// Unavailable, is invalid. The app styles the segments, or with Parts
// places TimeFieldSegments among Children.
type TimeField struct {
	// Ref is its root view's, as a core.View's.
	Ref *core.Ref
	Hooks
	// Invalid is core.View.Invalid, for accessibility and aria-invalid
	// styles; a time out of its bounds is invalid too.
	Invalid func() bool
	// Value makes it controlled, nil empty; without it the field keeps its
	// own, from DefaultValue.
	Value        func() *TimeOfDay
	DefaultValue *TimeOfDay
	// Min and Max bound the time, zero for none, and Unavailable rejects
	// times within them: the field shows such a time and is invalid.
	Min, Max    TimeOfDay
	Unavailable func(TimeOfDay) bool
	Precision   TimePrecision
	HourCycle   HourCycle
	Disabled    func() bool
	Label       string
	// Parts leaves the segments out: the app places TimeFieldSegments
	// among Children.
	Parts    bool
	Children []core.Node

	Class     string
	Style     core.Style
	StyleFunc func() core.Style
	SegmentLook

	OnChange func(value *TimeOfDay)
	TestID   string
	// OnLayout and Tooltip are its view's, as a core.View's.
	OnLayout func(core.Bounds)
	Tooltip  core.Node
}

// seconds is t in seconds from midnight.
func (t TimeOfDay) seconds() int { return t.Hour*3600 + t.Minute*60 + t.Second }

// Render implements core.Node.
func (t TimeField) Render(cx *core.Scope) core.Node {
	own := core.NewSignal(cx, t.DefaultValue)
	value := func() time.Time {
		v := own.Get()
		if t.Value != nil {
			v = t.Value()
		}
		if v == nil {
			return time.Time{}
		}
		return v.on(refDay)
	}
	changed := func(v time.Time) {
		var next *TimeOfDay
		if !v.IsZero() {
			next = new(timeOf(v))
		}
		if t.Value == nil {
			own.Set(next)
		}
		if t.OnChange != nil {
			t.OnChange(next)
		}
	}
	precision := t.Precision
	if precision == TimeNone {
		precision = TimeMinute
	}
	outside := func(v time.Time) bool {
		at := timeOf(v)
		return at.seconds() < t.Min.seconds() || t.Max != (TimeOfDay{}) && at.seconds() > t.Max.seconds() ||
			t.Unavailable != nil && t.Unavailable(at)
	}
	f := newSegmentField(cx, segmentConfig{precision: precision, cycle: t.HourCycle.of(cx), disabled: t.Disabled, invalid: t.Invalid,
		outside: outside, label: t.Label}, value, changed)
	return fieldRoot(cx, f, t.Hooks, t.Ref, t.Parts, t.Children, t.SegmentLook, core.View{Class: t.Class, Style: t.Style, StyleFunc: t.StyleFunc,
		TestID: t.TestID, OnLayout: t.OnLayout, Tooltip: t.Tooltip})
}

// fieldRoot is a TimeField's or a DateField's root view v, a group named
// as the field, around its segments or, with parts, children.
func fieldRoot(cx *core.Scope, f *segmentField, h Hooks, ref *core.Ref, withParts bool, children []core.Node, look SegmentLook, v core.View) core.Node {
	v.Role, v.Label, v.Disabled, v.Invalid = core.RoleGroup, f.cfg.label, f.cfg.disabled, f.bad.Get
	if withParts {
		segmentFieldKey.Provide(cx, f)
		v.Children = slices.Clip(children)
	} else {
		v.Style = segmentRow.Merge(v.Style)
		v.Children = f.nodes(cx, look)
	}
	return h.apply(ref, v)
}
