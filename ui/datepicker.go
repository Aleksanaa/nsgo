package ui

import (
	"time"

	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/base/locales"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/icons/lucide"
)

// DatePicker is a date, a range or with TimePrecision a date and time in a
// field that opens a Calendar: a popup at it, or a sheet in the touch form
// (SetAdapt). The field shows the value in DateFormat, strftime's, or
// Placeholder while there is none.
type DatePicker struct {
	Value        func() base.DateValue
	DefaultValue base.DateValue
	Range        bool
	// TimePrecision edits a date's time too, HourCycle its clock.
	TimePrecision base.TimePrecision
	HourCycle     base.HourCycle
	// DefaultTime is a new date's time.
	DefaultTime base.TimeOfDay
	// TimeLabel says what the time field is, in the popup.
	TimeLabel string
	// Presets are values offered beside the calendar.
	Presets        []base.DatePreset
	NumberOfMonths int
	// FirstDayOfWeek starts the weeks: 1 for Monday to 7 for Sunday, the
	// user's when 0.
	FirstDayOfWeek int
	// DisabledMatcher says which days take no press.
	DisabledMatcher func(day time.Time) bool
	DateFormat      string
	Placeholder     string
	// Cleanable shows a button in the field while a date is chosen.
	Cleanable    bool
	Disabled     func() bool
	OnChange     func(value base.DateValue)
	Open         func() bool
	OnOpenChange func(open bool, reason base.Reason)
	// Label names the field for assistive technology.
	Label  string
	TestID string
	// Style merges over the field's, 200 pt wide: its height, padding and
	// type reach the field, as Select's do.
	Style core.Style
}

// Render implements core.Node.
func (d DatePicker) Render(cx *core.Scope) core.Node { return compactForms(cx, d.render) }

// render is the date picker in a small window's forms (Adapt.Compact) or not.
func (d DatePicker) render(cx *core.Scope, compact bool) core.Node {
	colors := ColorsOf(cx)
	own := core.NewSignal(cx, d.DefaultValue)
	value := func() base.DateValue {
		if d.Value != nil {
			return d.Value()
		}
		return own.Get()
	}
	ownOpen := core.NewSignal(cx, false)
	open := d.Open
	if open == nil {
		open = ownOpen.Get
	}
	format := d.DateFormat
	if format == "" {
		format = "%Y-%m-%d"
		if d.TimePrecision == base.TimeSecond {
			format += " %H:%M:%S"
		} else if d.TimePrecision != base.TimeNone {
			format += " %H:%M"
		}
	}
	text := func() string { return value().Format(format) }
	box, look, segment, segmentLook := timeBox(cx)
	present := presentation(compact)
	popup, backdrop := pickerSurface(cx, present)
	var start, end core.Style
	if present != base.PresentSheet {
		start, end = popupStarting, popupEnding
	}
	label := d.Label
	if label == "" {
		label = d.Placeholder
	}
	root, field := pickerStyle(d.Style)
	b := base.DatePicker{Value: value, Range: d.Range, Open: open, Disabled: d.Disabled, Presentation: present, TimePrecision: d.TimePrecision, HourCycle: d.HourCycle,
		DefaultTime: d.DefaultTime, Presets: d.Presets, Cleanable: d.Cleanable,
		CalendarConfig: calendarConfig(cx, d.NumberOfMonths, d.FirstDayOfWeek, d.DisabledMatcher),
		CalendarStyle:  calendarStyle(d.NumberOfMonths),
		OnOpenChange: func(v bool, r base.Reason) {
			ownOpen.Set(v)
			if d.OnOpenChange != nil {
				d.OnOpenChange(v, r)
			}
		},
		OnChange: func(v base.DateValue) {
			own.Set(v)
			if d.OnChange != nil {
				d.OnChange(v)
			}
		},
		Offset: 4, Margin: 8, Label: label, TestID: d.TestID, RootStyle: root,
		Style: core.Style{Group: "button", CornerRadius: RadiusControl}, StyleFunc: func() core.Style { return core.Style{FocusVisible: FocusRing(cx, 2)} },
		Trigger:        pickerField(cx, field, nil, pickerText(cx, field, text, d.Placeholder, nil), lucide.Calendar, open),
		PopupStyle:     core.Style{Padding: core.All(12), Gap: 8},
		PopupStyleFunc: popup, BackdropStyle: backdrop, StartingStyle: start, EndingStyle: end, ContentStyle: core.Style{Direction: core.Row, Gap: 12},
		PresetsStyle: core.Style{Gap: 2, MinWidth: core.Pt(96)},
		PresetStyle:  TypeBody.Merge(core.Style{Padding: core.Symmetric(6, 8), CornerRadius: RadiusControl - 2}),
		PresetStyleFunc: func() core.Style {
			return core.Style{Color: colors.Text(), Hover: &core.Style{Background: colors.Hover()}, Active: &core.Style{Background: colors.Pressed()}}
		},
		TimeStyle: core.Style{Margin: core.Edges{Top: 8}}, TimeFieldStyle: box, TimeFieldStyleFunc: look,
		SegmentStyle: segment, SegmentStyleFunc: segmentLook, SeparatorStyle: TypeBody, TimeFieldLabel: d.TimeLabel}
	if d.TimeLabel != "" {
		b.TimeLabel = core.Text{Content: d.TimeLabel, Style: TypeBody, StyleFunc: Colored(colors.Muted)}
	}
	if d.Cleanable {
		b.ClearButton, b.ClearButtonStyle, b.ClearButtonLabel = clearMark(cx), clearStyle, locales.ListClear(cx)
	}
	return b
}
