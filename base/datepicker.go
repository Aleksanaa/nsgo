package base

import (
	"slices"
	"strings"
	"time"

	"github.com/nsgo-dev/nsgo/base/internal/parts"
	"github.com/nsgo-dev/nsgo/base/locales"
	"github.com/nsgo-dev/nsgo/core"
)

// DatePreset is a labelled value a DatePicker offers beside its calendar.
type DatePreset struct {
	Label string
	Value DateValue
}

// DatePicker is a date, a range, or with TimePrecision a date and time
// picked in a popup at its trigger, or a sheet as Presentation says. A
// complete date is the value and closes it unless KeepOpen. With a time
// the popup stays on desktops, each edit reported, until the selected day
// is pressed again; a tap on a touch screen picks the day at its time and
// closes. Return and Alt+Down open it from the focused trigger, Return
// closes it, Delete and Backspace clear. With Parts the app lays it out
// itself, placing DatePickerInputs, a DatePickerTrigger, a
// DatePickerClear and a DatePickerContent among Children, with a Calendar
// of its own, which picks the picker's value, and DatePickerPresets in the
// content.
type DatePicker struct {
	// Ref is its trigger view's, as a core.View's; with Parts, its root
	// view's.
	Ref *core.Ref
	Hooks
	// Invalid is core.View.Invalid, for accessibility and aria-invalid styles.
	Invalid      func() bool
	Value        func() DateValue
	DefaultValue DateValue
	Range        bool
	Open         func() bool
	DefaultOpen  bool
	Disabled     func() bool
	// DateFormat is strftime's, for what assistive technology hears and
	// what a DatePickerInput shows, ISO's by default.
	DateFormat    string
	TimePrecision TimePrecision
	HourCycle     HourCycle
	DefaultTime   TimeOfDay
	Cleanable     bool
	Presets       []DatePreset
	CalendarConfig
	// KeepOpen keeps the popup open as a date or a preset is picked: the
	// trigger, Escape and a press outside close it.
	KeepOpen bool
	// KeepMounted keeps the popup's content, with its state, from its
	// first opening on, rather than making it anew each time.
	KeepMounted bool
	// PopupRef is the popup's view's.
	PopupRef *core.Ref

	// Presentation is a popup at the trigger, or a sheet.
	Presentation Presentation
	Placement    core.Placement
	// Align lines the popup up with its trigger, at its start when 0.
	Align          core.Align
	Offset, Margin core.Points

	// Parts leaves the trigger and the popup out: the app places the
	// picker's parts among Children.
	Parts    bool
	Children []core.Node

	Class     string // the trigger's
	Style     core.Style
	StyleFunc func() core.Style
	// RootClass and RootStyle are the view around the trigger and its
	// clear button.
	RootClass      string
	RootStyle      core.Style
	PopupClass     string
	PopupStyle     core.Style
	PopupStyleFunc func() core.Style
	BackdropClass  string
	BackdropStyle  core.Style
	ContentClass   string
	ContentStyle   core.Style
	PresetsClass   string
	PresetsStyle   core.Style
	PresetClass    string
	PresetStyle    core.Style
	// PresetStyleFunc is each preset's style following what it reads.
	PresetStyleFunc func() core.Style
	CalendarClass   string
	CalendarStyle   core.Style
	TimeClass       string
	TimeStyle       core.Style
	TimeLabel       core.Node
	TimeFieldClass  string
	TimeFieldStyle  core.Style
	// TimeFieldStyleFunc is the time field's style following what it
	// reads.
	TimeFieldStyleFunc func() core.Style
	TimeFieldLabel     string
	SegmentLook
	ClearButtonClass string
	ClearButtonStyle core.Style
	ClearButton      core.Node
	ClearButtonLabel string
	Trigger          core.Node

	OnChange     func(value DateValue)
	OnOpenChange func(open bool, reason Reason)
	OnOpen       func()
	OnClose      func()
	OnCancel     func()
	// OnRangeStart hears a range's first pick, before its end makes the
	// range the value: a picker may keep the popup open until it does.
	OnRangeStart func(start time.Time)
	Label        string
	TestID       string
	// OnLayout and Tooltip are its view's, as a core.View's.
	OnLayout func(core.Bounds)
	Tooltip  core.Node
}

// displayFormat is what assistive technology hears without a DateFormat.
func displayFormat(p TimePrecision, c HourCycle) string {
	if p == TimeNone {
		return "%Y/%m/%d"
	}
	return "%Y/%m/%d " + p.format(c)
}

// inputFormat is what a DatePickerInput shows without a DateFormat.
func inputFormat(p TimePrecision) string {
	switch p {
	case TimeNone:
		return "%Y-%m-%d"
	case TimeSecond:
		return "%Y-%m-%d %H:%M:%S"
	}
	return "%Y-%m-%d %H:%M"
}

// editedTimes are the times the user left at, for the value they were left
// on: they show until it changes.
type editedTimes struct {
	at         DateValue
	start, end TimeOfDay
}

// datePicker is a DatePicker's state, which its parts find through a
// context key.
type datePicker struct {
	d       DatePicker
	cx      *core.Scope
	st      *popup
	own     *core.Signal[DateValue]
	current *core.Memo[DateValue]
	edited  *core.Signal[*editedTimes]
	times   *core.Memo[[2]TimeOfDay]
	date    *core.Memo[DateValue]
	// editsTime says the popup edits a date's time.
	editsTime bool
	anchor    *core.Ref
	// trigger is the view the focus goes back to as the popup closes, the
	// anchor's unless a DatePickerTrigger's.
	trigger  *core.Ref
	width    *core.Signal[core.Points]
	closedBy Reason
}

var datePickerKey = core.NewKey[*datePicker]("base.datepicker", nil)

func newDatePicker(cx *core.Scope, d DatePicker) *datePicker {
	p := &datePicker{d: d, cx: cx, st: newPopup(cx, d.Open, d.DefaultOpen, nil, nil, nil), own: core.NewSignal(cx, d.DefaultValue),
		edited: core.NewSignal[*editedTimes](cx, nil), editsTime: d.TimePrecision != TimeNone && !d.Range,
		anchor: refOr(d.Ref), width: core.NewSignal[core.Points](cx, -1)}
	p.trigger = p.anchor
	p.current = core.NewMemo(cx, func() DateValue {
		if d.Value != nil {
			return d.Value()
		}
		return p.own.Get()
	})
	p.times = core.NewMemo(cx, func() [2]TimeOfDay {
		v := p.current.Get()
		if e := p.edited.Get(); e != nil && e.at == v {
			return [2]TimeOfDay{e.start, e.end}
		}
		start := d.DefaultTime
		if v.IsSet() {
			start = timeOf(v.Start)
		}
		end := start
		if !v.End.IsZero() {
			end = timeOf(v.End)
		}
		return [2]TimeOfDay{start, end}
	})
	p.date = core.NewMemo(cx, func() DateValue { return p.current.Get().dateOnly().shaped(d.Range) })
	return p
}

func (p *datePicker) disabled() bool { return is(p.d.Disabled) }

func (p *datePicker) setTimes(start, end TimeOfDay) {
	p.edited.Set(&editedTimes{at: p.current.GetUntracked(), start: start, end: end})
}

// change opens or closes the popup.
func (p *datePicker) change(next bool, r Reason) {
	if next && core.Untracked(p.cx, p.disabled) || core.Untracked(p.cx, p.st.open) == next {
		return
	}
	if !next {
		p.closedBy = r
	}
	if p.d.OnOpenChange != nil {
		p.d.OnOpenChange(next, r)
	}
	if p.st.own != nil {
		p.st.own.Set(next)
	}
}

func (p *datePicker) report(next DateValue) {
	if p.d.Value == nil {
		p.own.Set(next)
	}
	if p.d.OnChange != nil {
		p.d.OnChange(next)
	}
}

func (p *datePicker) withTimes(v DateValue) DateValue {
	t := p.times.GetUntracked()
	return DateValue{Range: v.Range, Start: t[0].on(v.Start), End: t[1].on(v.End)}
}

func (p *datePicker) clear() {
	p.setTimes(p.d.DefaultTime, p.d.DefaultTime)
	p.report(DateValue{Range: p.d.Range})
	p.change(false, ReasonSelect)
}

func (p *datePicker) toggle() { p.change(!core.Untracked(p.cx, p.st.open), ReasonTriggerPress) }

// selected closes the popup after a pick, unless KeepOpen.
func (p *datePicker) selected() {
	if !p.d.KeepOpen {
		p.change(false, ReasonSelect)
	}
}

// picked takes a date or a range the calendar picked. On desktops the
// popup stays for the time, a press on the selected day again confirming
// it. A touch has no double click: a tap picks the day at its time and
// closes the sheet.
func (p *datePicker) picked(v DateValue, onSheet bool) {
	if p.editsTime && !onSheet {
		if v == p.date.GetUntracked() {
			p.change(false, ReasonSelect)
			return
		}
		p.report(p.withTimes(v))
		return
	}
	p.report(p.withTimes(v))
	p.selected()
}

func (p *datePicker) preset(v DateValue) {
	start, end := p.d.DefaultTime, p.d.DefaultTime
	if v.IsSet() {
		start = timeOf(v.Start)
	}
	if !v.End.IsZero() {
		end = timeOf(v.End)
	}
	p.setTimes(start, end)
	p.report(v)
	p.selected()
}

// setEnd sets the value's start, or a range's end, to t, a zero time
// clearing it, as a DatePickerInput reads it; a range's ends swap when
// they are out of order.
func (p *datePicker) setEnd(end bool, t time.Time) {
	v := core.Untracked(p.cx, p.current.Get).shaped(p.d.Range)
	if p.d.TimePrecision == TimeNone {
		t = midnight(t)
	}
	if end && p.d.Range {
		v.End = t
	} else {
		v.Start = t
	}
	if v.Range && !v.Start.IsZero() && !v.End.IsZero() && v.End.Before(v.Start) {
		v.Start, v.End = v.End, v.Start
	}
	if v.Start.IsZero() && !v.End.IsZero() {
		v.Start, v.End = v.End, time.Time{}
	}
	p.report(v)
}

// keys are Return and Alt+Down opening it from what has the focus, and
// with clear Delete and Backspace clearing it while it is closed.
func (p *datePicker) key(ev core.KeyEvent, clear bool) bool {
	m := ev.Modifiers
	if p.disabled() {
		return false
	}
	switch {
	case ev.Key == "down" && m.Alt && !m.Control && !m.Platform && !m.Shift:
		p.change(true, ReasonTriggerPress)
		return true
	case !clear || m.Alt || m.Control || m.Platform || m.Shift:
	case ev.Key == "enter":
		p.toggle()
		return true
	case ev.Key == "delete" || ev.Key == "backspace":
		if !core.Untracked(p.cx, p.st.open) {
			p.clear()
		}
		return true
	}
	return false
}

// popup is the popup, or the sheet, holding content, as the picker and
// look say.
func (p *datePicker) popup(cx *core.Scope, look parts.Part, content func(onSheet bool) []core.Node) core.Node {
	d := p.d
	return dropdown{anchor: p.anchor, onContent: !d.Parts, width: p.width, fit: true, ref: d.PopupRef, keepMounted: d.KeepMounted,
		frame: dropdownFrame{presentation: d.Presentation, placement: d.Placement, align: cmpAlign(d.Align), offset: d.Offset, margin: d.Margin,
			popup: look, backdrop: parts.Part{Class: d.BackdropClass, Style: d.BackdropStyle}},
		open: p.st.open,
		content: func(onSheet bool) []core.Node {
			return []core.Node{core.Func(func(cx *core.Scope) core.Node {
				datePickerKey.Provide(cx, p)
				return core.Group(content(onSheet))
			})}
		},
		dismiss: func(r Reason) {
			if d.OnCancel != nil {
				d.OnCancel()
			}
			p.change(false, r)
		},
		shown: func(shown bool) {
			if shown {
				if d.OnOpen != nil {
					d.OnOpen()
				}
				return
			}
			if d.OnClose != nil {
				d.OnClose()
			}
			if core.Untracked(cx, cx.Env().Desktop) && p.closedBy != ReasonPressOutside {
				p.trigger.Focus()
			}
			p.closedBy = 0
		}}.node(cx)
}

// a11yValue is the value as assistive technology hears it.
func (p *datePicker) a11yValue() core.AccessibilityValue {
	format := p.d.DateFormat
	if format == "" {
		format = displayFormat(p.d.TimePrecision, p.d.HourCycle.of(p.cx))
	}
	v, t := p.date.Get(), p.times.Get()
	return core.AccessibilityValue{Text: DateValue{Range: v.Range, Start: t[0].on(v.Start), End: t[1].on(v.End)}.Format(format)}
}

// measure takes the trigger's width, for the popup.
func (p *datePicker) measure(core.Bounds) {
	if b, ok := p.anchor.ContentBounds(); ok {
		p.width.Set(b.Size.Width)
	}
}

// Render implements core.Node.
func (d DatePicker) Render(cx *core.Scope) core.Node {
	p := newDatePicker(cx, d)
	if d.Parts {
		datePickerKey.Provide(cx, p)
		return d.apply(p.anchor, core.View{Ref: p.anchor, Class: d.RootClass, Style: d.RootStyle, Invalid: d.Invalid, TestID: d.TestID,
			OnLayout: func(b core.Bounds) {
				p.measure(b)
				if d.OnLayout != nil {
					d.OnLayout(b)
				}
			},
			Tooltip: d.Tooltip, Children: slices.Clip(d.Children)})
	}
	focused := core.NewSignal(cx, false)
	trigger := d.apply(p.anchor, core.View{Ref: p.anchor, Class: d.Class, Style: d.Style, StyleFunc: d.StyleFunc, Label: d.Label, TestID: d.TestID, Role: core.RoleCombobox, Invalid: d.Invalid,
		Disabled: d.Disabled, Focusable: func() bool { return !p.disabled() }, Expanded: p.st.open, ShowsExpanded: true,
		AccessibilityValue: p.a11yValue, OnLayout: p.measure,
		OnFocus: func() { focused.Set(true) }, OnBlur: func() { focused.Set(false) },
		OnPress:  func(core.PressEvent) { p.toggle() },
		Children: []core.Node{d.Trigger}})
	keys := bindWhile(func() bool { return focused.Get() && !p.disabled() }, core.KeyNotEditing, false,
		controlKey{key: "enter", run: p.toggle},
		controlKey{key: "alt+down", run: func() { p.change(true, ReasonTriggerPress) }},
		controlKey{key: "delete", run: func() { p.key(core.KeyEvent{Key: "delete"}, true) }},
		controlKey{key: "backspace", run: func() { p.key(core.KeyEvent{Key: "backspace"}, true) }})
	clearButton := core.Show{When: func() bool { return d.Cleanable && p.date.Get().IsSet() }, Then: func(*core.Scope) core.Node {
		return core.View{Role: core.RoleButton, Label: d.ClearButtonLabel, NoFocus: true, Disabled: d.Disabled,
			Class: d.ClearButtonClass, Style: d.ClearButtonStyle,
			OnPress:  func(core.PressEvent) { p.clear() },
			Children: []core.Node{d.ClearButton}}
	}}
	popup := p.popup(cx, parts.Of(d.PopupClass, d.PopupStyle, d.PopupStyleFunc), func(onSheet bool) []core.Node {
		return []core.Node{core.Func(func(cx *core.Scope) core.Node { return d.content(cx, onSheet, p) })}
	})
	return core.View{Class: d.RootClass, Style: d.RootStyle, Invalid: d.Invalid, OnLayout: d.OnLayout, Tooltip: d.Tooltip,
		Children: []core.Node{trigger, clearButton, keys, popup}}
}

// content is the presets, the calendar and the time.
func (d DatePicker) content(cx *core.Scope, onSheet bool, p *datePicker) core.Node {
	g := newCalendarGrid(cx, d.CalendarConfig, p.date.Get, calendarOptions{onRangeStart: d.OnRangeStart})
	if !onSheet {
		g.focusDays()
	}
	var children []core.Node
	if len(d.Presets) > 0 {
		buttons := make([]core.Node, len(d.Presets))
		for i, preset := range d.Presets {
			buttons[i] = core.View{Role: core.RoleButton, Label: preset.Label, NoFocus: true, Class: d.PresetClass, Style: d.PresetStyle, StyleFunc: d.PresetStyleFunc,
				OnPress:  func(core.PressEvent) { p.preset(preset.Value) },
				Children: []core.Node{core.Text{Content: preset.Label}}}
		}
		children = append(children, core.View{Class: d.PresetsClass, Style: d.PresetsStyle, Children: buttons})
	}
	column := []core.Node{core.View{Class: d.CalendarClass, Style: d.CalendarStyle, Children: g.nodes(func(c CalendarChange) { p.picked(c.Value, onSheet) })}}
	if p.editsTime {
		changed := func(v time.Time) {
			if v.IsZero() {
				return
			}
			p.setTimes(timeOf(v), p.times.GetUntracked()[1])
			if v := p.date.GetUntracked(); v.Complete() {
				p.report(p.withTimes(v))
			}
		}
		f := newSegmentField(cx, segmentConfig{precision: d.TimePrecision, cycle: d.HourCycle.of(cx), disabled: d.Disabled, invalid: d.Invalid,
			label: d.TimeFieldLabel}, func() time.Time { return p.times.Get()[0].on(refDay) }, changed)
		var row []core.Node
		if d.TimeLabel != nil {
			row = append(row, d.TimeLabel)
		}
		row = append(row, core.View{Role: core.RoleGroup, Label: d.TimeFieldLabel, Class: d.TimeFieldClass, Style: segmentRow.Merge(d.TimeFieldStyle),
			StyleFunc: d.TimeFieldStyleFunc, Disabled: d.Disabled, Children: f.nodes(cx, d.SegmentLook)})
		column = append(column, core.View{Class: d.TimeClass, Children: row,
			Style: core.Style{Direction: core.Row, AlignItems: core.AlignCenter, JustifyContent: core.JustifySpaceBetween}.Merge(d.TimeStyle)})
	}
	children = append(children, core.View{Children: column})
	return core.View{Class: d.ContentClass, Style: d.ContentStyle, Children: children}
}

// DatePickerInput is a text field of the DatePicker around it, which the
// app places with Parts: the value's date, or with End a range's end, in
// DateFormat, that it reads again on Return or as the field is left, in
// ISO's, the locale's digits, month names or two-digit years. Text that
// does not read keeps the value and makes the field invalid until it
// reads; an empty field clears its date. Alt+Down opens the picker.
type DatePickerInput struct {
	// Ref is its field's, as a core.Input's.
	Ref *core.Ref
	Hooks
	// End is a range's end, else its start.
	End         bool
	Placeholder string
	// Label is what assistive technology says, the picker's when "".
	Label     string
	Class     string
	Style     core.Style
	StyleFunc func() core.Style
	TestID    string
}

// Render implements core.Node.
func (a DatePickerInput) Render(cx *core.Scope) core.Node {
	p := datePickerKey.Use(cx)
	if p == nil {
		return nil
	}
	d := p.d
	format := d.DateFormat
	if format == "" {
		format = inputFormat(d.TimePrecision)
	}
	shown := func() string {
		v, t := p.date.Get(), p.times.Get()
		day, at := v.Start, t[0]
		if a.End && d.Range {
			day, at = v.End, t[1]
		}
		if day.IsZero() {
			return ""
		}
		return strftime(at.on(day), format)
	}
	text := core.NewSignal(cx, core.Untracked(cx, shown))
	bad := core.NewSignal(cx, false)
	cx.Effect(func() {
		s := shown()
		cx.Untrack(func() {
			text.Set(s)
			bad.Set(false)
		})
	})
	locale := core.Untracked(cx, cx.Env().Locale)
	read := func() {
		typed := strings.TrimSpace(text.GetUntracked())
		if typed == core.Untracked(cx, shown) {
			bad.Set(false)
			return
		}
		if typed == "" {
			bad.Set(false)
			p.setEnd(a.End, time.Time{})
			return
		}
		t, ok := parseDateText(locale, typed, true, d.TimePrecision != TimeNone, calendarToday(cx, d.CalendarConfig))
		if !ok {
			bad.Set(true)
			return
		}
		bad.Set(false)
		p.setEnd(a.End, t)
		// The value as it shows, though the value read is the same.
		text.Set(core.Untracked(cx, shown))
	}
	label := a.Label
	if label == "" {
		label = d.Label
	}
	input := core.Input{Ref: refOr(a.Ref), Class: a.Class, Style: a.Style, StyleFunc: a.StyleFunc, TestID: a.TestID, Label: label, Placeholder: a.Placeholder,
		Disabled: d.Disabled, Invalid: func() bool { return bad.Get() || is(d.Invalid) }, NoAutoCorrect: true, AutoCapitalize: core.AutoCapitalizeNone,
		ClassFunc: a.ClassFunc, PartStates: a.PartStates,
		Value: text.Get, OnChange: text.Set, OnSubmit: func(string) { read() },
		OnFocus: a.OnFocus,
		OnBlur: func() {
			read()
			if a.OnBlur != nil {
				a.OnBlur()
			}
		},
		OnKeyDown: func(ev core.KeyEvent) bool {
			if a.OnKeyDown != nil && a.OnKeyDown(ev) {
				return true
			}
			return p.key(ev, false)
		}}
	return input
}

// DatePickerTrigger is the button of the DatePicker around it that opens
// and closes the popup, which the app places with Parts: its children
// are its content, and Label what assistive technology says, base's own
// words when "". The popup lines up with the picker's root view.
type DatePickerTrigger struct {
	// Ref is its root view's, as a core.View's.
	Ref *core.Ref
	Hooks
	Label     string
	Class     string
	Style     core.Style
	StyleFunc func() core.Style
	Children  []core.Node
	TestID    string
}

// Render implements core.Node.
func (a DatePickerTrigger) Render(cx *core.Scope) core.Node {
	p := datePickerKey.Use(cx)
	if p == nil {
		return nil
	}
	label := a.Label
	if label == "" {
		label = locales.DatePickerShow(cx)
	}
	ref := refOr(a.Ref)
	p.trigger = ref
	return a.apply(ref, core.View{Ref: ref, Role: core.RoleButton, Label: label, Class: a.Class, Style: a.Style, StyleFunc: a.StyleFunc, TestID: a.TestID,
		Disabled: p.d.Disabled, Expanded: p.st.open, ShowsExpanded: true, AccessibilityValue: p.a11yValue,
		OnKeyDown: func(ev core.KeyEvent) bool { return p.key(ev, false) },
		OnPress:   func(core.PressEvent) { p.toggle() },
		Children:  a.Children})
}

// DatePickerClear is the button of the DatePicker around it that clears
// its value, which the app places with Parts: shown while there is one,
// its children its content and Label what assistive technology says,
// base's own words when "".
type DatePickerClear struct {
	// Ref is its root view's, as a core.View's.
	Ref *core.Ref
	Hooks
	Label     string
	Class     string
	Style     core.Style
	StyleFunc func() core.Style
	Children  []core.Node
	TestID    string
}

// Render implements core.Node.
func (a DatePickerClear) Render(cx *core.Scope) core.Node {
	p := datePickerKey.Use(cx)
	if p == nil {
		return nil
	}
	label := a.Label
	if label == "" {
		label = locales.ListClear(cx)
	}
	return core.Show{When: func() bool { return p.date.Get().IsSet() }, Then: func(*core.Scope) core.Node {
		return a.apply(a.Ref, core.View{Ref: a.Ref, Role: core.RoleButton, Label: label, NoFocus: true, Disabled: p.d.Disabled,
			Class: a.Class, Style: a.Style, StyleFunc: a.StyleFunc, TestID: a.TestID,
			OnPress:  func(core.PressEvent) { p.clear() },
			Children: a.Children})
	}}
}

// DatePickerContent is the popup, or the sheet, of the DatePicker around
// it, which the app places with Parts: it holds its children while the
// picker is open, as KeepMounted says, and a Calendar among them with no
// Value picks the picker's value, closing it as a pick does. Its look is
// the popup's, the picker's PopupRef its ref.
type DatePickerContent struct {
	Class     string
	Style     core.Style
	StyleFunc func() core.Style
	Children  []core.Node
}

// Render implements core.Node.
func (a DatePickerContent) Render(cx *core.Scope) core.Node {
	p := datePickerKey.Use(cx)
	if p == nil {
		return nil
	}
	children := slices.Clip(a.Children)
	return p.popup(cx, parts.Of(a.Class, a.Style, a.StyleFunc), func(bool) []core.Node { return children })
}

// DatePickerPreset is a button of the DatePicker around it that picks
// Value, which the app places in its DatePickerContent: its children are
// its content, and Label what assistive technology says.
type DatePickerPreset struct {
	// Ref is its root view's, as a core.View's.
	Ref *core.Ref
	Hooks
	Value     DateValue
	Label     string
	Class     string
	Style     core.Style
	StyleFunc func() core.Style
	Children  []core.Node
	TestID    string
}

// Render implements core.Node.
func (a DatePickerPreset) Render(cx *core.Scope) core.Node {
	p := datePickerKey.Use(cx)
	if p == nil {
		return nil
	}
	children := a.Children
	if len(children) == 0 {
		children = []core.Node{core.Text{Content: a.Label}}
	}
	return a.apply(a.Ref, core.View{Ref: a.Ref, Role: core.RoleButton, Label: a.Label, NoFocus: true, Disabled: p.d.Disabled,
		Class: a.Class, Style: a.Style, StyleFunc: a.StyleFunc, TestID: a.TestID,
		OnPress:  func(core.PressEvent) { p.preset(a.Value) },
		Children: children})
}
