package base

import (
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/nsgo-dev/nsgo/base/locales"
	"github.com/nsgo-dev/nsgo/core"
)

const (
	yearsPerPage = 20
	monthsPerRow = 3
	yearsPerRow  = 5
	// calendarWeeks is the weeks every month shows, so that turning the
	// months moves nothing; calendarLit how many signals the keyboard's stop
	// is spread over, more than the days shown.
	calendarWeeks = 6
	calendarLit   = 96
)

// DateValue is a calendar's or a date picker's value: one date, or with
// Range a start and an end. A zero time is unset. A calendar holds days at
// midnight UTC, and a date picker's also hold their time of day.
type DateValue struct {
	Range      bool
	Start, End time.Time
}

// NewDate is the day y-m-d at t, in UTC as date values are.
func NewDate(y int, m time.Month, d int, t TimeOfDay) time.Time {
	return time.Date(y, m, d, t.Hour, t.Minute, t.Second, 0, time.UTC)
}

// IsSet reports whether it holds a date, a range's start.
func (d DateValue) IsSet() bool { return !d.Start.IsZero() }

// Complete reports whether it is a date, or a range with both ends.
func (d DateValue) Complete() bool { return d.IsSet() && (!d.Range || !d.End.IsZero()) }

// Format is the value as format says, strftime's, a range's ends joined by
// " - "; empty until it is complete.
func (d DateValue) Format(format string) string {
	switch {
	case !d.Complete():
		return ""
	case d.Range:
		return strftime(d.Start, format) + " - " + strftime(d.End, format)
	}
	return strftime(d.Start, format)
}

// shaped is d as a single date or a range.
func (d DateValue) shaped(isRange bool) DateValue {
	if !isRange {
		d.End = time.Time{}
	}
	d.Range = isRange
	return d
}

// half reports whether it is a range with a start and no end yet.
func (d DateValue) half() bool { return d.Range && d.IsSet() && d.End.IsZero() }

// rangeRules are what a pick may make.
type rangeRules struct {
	// minDays and maxDays bound a range's days, its ends included, 0 for
	// no bound.
	minDays, maxDays int
	// blocked are the days a range cannot span, nil for none.
	blocked func(day time.Time) bool
	// deselectable clears a date, or a range, pressed again.
	deselectable bool
}

// ends reports whether a range from start may end at day, before or
// after it.
func (r rangeRules) ends(start, day time.Time) bool {
	a, b := earlier(start, day), later(start, day)
	n := int(b.Sub(a).Hours()/24) + 1
	if r.minDays > 0 && n < r.minDays || r.maxDays > 0 && n > r.maxDays {
		return false
	}
	if r.blocked != nil {
		for d := a; !d.After(b); d = d.AddDate(0, 0, 1) {
			if r.blocked(d) {
				return false
			}
		}
	}
	return true
}

// picked is d after day was pressed: the date, or a range's end from its
// start, the ends swapping when day is before it, else a new range's
// start; with deselectable, the date or a range's end again clears it.
func (d DateValue) picked(day time.Time, r rangeRules) DateValue {
	switch {
	case !d.Range:
		if r.deselectable && d.Start == day {
			return DateValue{}
		}
		d.Start = day
	case d.half() && r.ends(d.Start, day):
		d.Start, d.End = earlier(d.Start, day), later(d.Start, day)
	case r.deselectable && d.Complete() && (day == d.Start || day == d.End):
		return DateValue{Range: true}
	default:
		d.Start, d.End = day, time.Time{}
	}
	return d
}

// dateOnly is d's days, at midnight.
func (d DateValue) dateOnly() DateValue {
	return DateValue{Range: d.Range, Start: midnight(d.Start), End: midnight(d.End)}
}

// midnight is t's day; a zero time stays one.
func midnight(t time.Time) time.Time {
	if t.IsZero() {
		return t
	}
	y, m, d := t.Date()
	return time.Date(y, m, d, 0, 0, 0, 0, time.UTC)
}

// ISODate is t as an ISO date, "2026-10-28".
func ISODate(t time.Time) string { return t.Format(time.DateOnly) }

// ParseISODate reads an ISO date.
func ParseISODate(text string) (time.Time, bool) {
	t, err := time.Parse(time.DateOnly, strings.TrimSpace(text))
	return t, err == nil
}

// strftime formats t by format's C conversions: %Y %y %m %d %e %H %I %M %S
// %p %a %A %b %B %j and %%.
func strftime(t time.Time, format string) string {
	var b strings.Builder
	for i := 0; i < len(format); i++ {
		if format[i] != '%' || i+1 == len(format) {
			b.WriteByte(format[i])
			continue
		}
		i++
		switch format[i] {
		case 'Y':
			fmt.Fprintf(&b, "%d", t.Year())
		case 'y':
			fmt.Fprintf(&b, "%02d", t.Year()%100)
		case 'm':
			fmt.Fprintf(&b, "%02d", int(t.Month()))
		case 'd':
			fmt.Fprintf(&b, "%02d", t.Day())
		case 'e':
			fmt.Fprintf(&b, "%2d", t.Day())
		case 'H':
			fmt.Fprintf(&b, "%02d", t.Hour())
		case 'I':
			fmt.Fprintf(&b, "%02d", (t.Hour()+11)%12+1)
		case 'M':
			fmt.Fprintf(&b, "%02d", t.Minute())
		case 'S':
			fmt.Fprintf(&b, "%02d", t.Second())
		case 'p':
			b.WriteString(t.Format("PM"))
		case 'a':
			b.WriteString(t.Format("Mon"))
		case 'A':
			b.WriteString(t.Format("Monday"))
		case 'b':
			b.WriteString(t.Format("Jan"))
		case 'B':
			b.WriteString(t.Format("January"))
		case 'j':
			fmt.Fprintf(&b, "%03d", t.YearDay())
		case '%':
			b.WriteByte('%')
		default:
			b.WriteByte('%')
			b.WriteByte(format[i])
		}
	}
	return b.String()
}

// DaysOfWeek is a calendar's DisabledMatcher of those days, Sunday 0.
func DaysOfWeek(days ...int) func(time.Time) bool {
	return func(t time.Time) bool {
		for _, d := range days {
			if int(t.Weekday()) == d {
				return true
			}
		}
		return false
	}
}

// DatesOutside is a DisabledMatcher of the days before before and after
// after, either zero for no limit.
func DatesOutside(before, after time.Time) func(time.Time) bool {
	return func(t time.Time) bool {
		return !before.IsZero() && t.Before(before) || !after.IsZero() && t.After(after)
	}
}

// DatesBetween is a DisabledMatcher of the days from from to to, either
// zero for no limit.
func DatesBetween(from, to time.Time) func(time.Time) bool {
	return func(t time.Time) bool {
		return (from.IsZero() || !t.Before(from)) && (to.IsZero() || !t.After(to))
	}
}

// CalendarItemKind is what an item of a calendar is.
type CalendarItemKind uint8

const (
	CalendarDay CalendarItemKind = iota
	CalendarPrevious
	CalendarMonthToggle
	CalendarYearToggle
	CalendarNext
	CalendarWeekday
	CalendarMonth
	CalendarYear
)

// CalendarEntry is what RenderItem draws: what an item is, never its
// state, which is the item's Selected and Disabled styles and its
// range-start, range-end, range-middle, today, outside, unavailable and
// preview data styles.
type CalendarEntry struct {
	Kind CalendarItemKind
	// Value is a day's number, a month's, a year or a weekday, Sunday 0.
	Value int
	// Date is a day's, as an ISO date.
	Date           string
	Year, Month    int
	Today, Outside bool
}

// CalendarPageBy is how far a calendar's Previous and Next turn the months.
type CalendarPageBy uint8

const (
	// CalendarPageBySingle turns them by one.
	CalendarPageBySingle CalendarPageBy = iota
	// CalendarPageByVisible turns them by as many as it shows.
	CalendarPageByVisible
)

// CalendarReason is why a calendar's value or months changed.
type CalendarReason uint8

const (
	// CalendarReasonPress is a press on a day, on Previous or on Next.
	CalendarReasonPress CalendarReason = iota + 1
	// CalendarReasonKeyboard is Enter or Space on a day, or the keys
	// moving it past the months shown.
	CalendarReasonKeyboard
	// CalendarReasonSelect is a month or a year picked from the header's.
	CalendarReasonSelect
	// CalendarReasonValue is the app's value moving to a month not shown.
	CalendarReasonValue
)

func (r CalendarReason) String() string {
	return [...]string{"", "press", "keyboard", "select", "value"}[r]
}

// CalendarChange is a change of a calendar's value.
type CalendarChange struct {
	// Value is the date or the range, unset when Deselectable cleared it.
	Value DateValue
	// Dates are Multiple's, in order.
	Dates  []time.Time
	Reason CalendarReason
}

// CalendarDayState is a day as a CalendarGrid's Cell shows it.
type CalendarDayState struct {
	Date time.Time
	// Outside is a day of the month before or after the grid's.
	Selected, Today, Outside bool
	// RangeStart, RangeMiddle and RangeEnd are a complete range's days.
	RangeStart, RangeMiddle, RangeEnd bool
	// Disabled takes no focus and no press; Unavailable takes the focus
	// and no press.
	Disabled, Unavailable bool
	// Preview is a day of the range half a range would make with the day
	// hovered or focused.
	Preview bool
}

// CalendarConfig is what a Calendar and a DatePicker's calendar take.
type CalendarConfig struct {
	// NumberOfMonths shown side by side, one when 0.
	NumberOfMonths int
	// FirstDayOfWeek starts the weeks: 1 for Monday to 7 for Sunday, as
	// ISO 8601 numbers them, or the user's when 0, the day they set, else
	// their region's (i18n.Regional).
	FirstDayOfWeek int
	// DisabledMatcher says which days take no focus and no press,
	// following what it reads.
	DisabledMatcher func(day time.Time) bool
	// UnavailableMatcher says which days take the focus but no press,
	// following what it reads: a range spans none of them unless
	// AllowUnavailable.
	UnavailableMatcher func(day time.Time) bool
	// Min and Max are the first and the last day, zero for no bound: the
	// days past them are disabled, and the keyboard and the months stop
	// at them.
	Min, Max time.Time
	// MinDays and MaxDays bound a range's days, its ends included, 0 for
	// no bound: a day that would end it outside them starts a new range.
	MinDays, MaxDays int
	AllowUnavailable bool
	PageBy           CalendarPageBy
	// FitWeeks shows only the weeks a month spans, rather than six for
	// every month.
	FitWeeks bool
	// HideOutsideDays leaves the days of the months around a month blank.
	HideOutsideDays bool
	// Today is the day marked today, else the wall time's day in
	// TimeZone, its own when nil.
	Today    time.Time
	TimeZone *time.Location
	// YearRange is the years to pick from, the end excluded, 50 years
	// each way from today when zero.
	YearRange [2]int
	// PreviousLabel and NextLabel name the buttons that turn the months,
	// and are their content without RenderItem, else ‹ and ›.
	PreviousLabel, NextLabel string

	HeaderClass string
	HeaderStyle core.Style
	BodyClass   string
	BodyStyle   core.Style
	MonthClass  string
	MonthStyle  core.Style
	RowClass    string
	RowStyle    core.Style
	ItemClass   string
	ItemStyle   core.Style
	// ItemStyleOf is the style of a kind of item, following what it
	// reads.
	ItemStyleOf func(CalendarItemKind) core.Style
	RenderItem  func(CalendarEntry) core.Node
}

// Calendar is months of days to pick a date, a range or with Multiple
// several dates from, as React Aria's. Value makes the value controlled,
// with its own from DefaultValue otherwise; a range reports once both
// ends are picked, and Escape drops half a one, whose days up to the one
// hovered or focused show as a preview. The toggles turn the header into
// months and years to jump to, and the days are one Tab stop, a selected
// day, else today, else the first that can be picked, whose arrows, Home,
// End and Page keys move the cursor, turning the months; the screen
// reader says the months they turn to. It has no look: the app styles each
// part or draws the items. With Parts the app lays it out itself, placing
// CalendarControls, CalendarHeadings and CalendarGrids among Children.
type Calendar struct {
	// Ref is its root view's, as a core.View's.
	Ref *core.Ref
	Hooks
	// Invalid is core.View.Invalid, for accessibility and aria-invalid styles.
	Invalid      func() bool
	Value        func() DateValue
	DefaultValue DateValue
	// Range picks a start and an end.
	Range bool
	// Multiple picks any dates, Dates' or DefaultDates', a press adding
	// or taking out one, and reports them with OnValueChange only.
	Multiple     bool
	Dates        func() []time.Time
	DefaultDates []time.Time
	// Deselectable clears the date, or the range, when it, or an end of
	// it, is pressed again.
	Deselectable bool
	// ReadOnly keeps the value as it is, its days still taking the focus.
	ReadOnly func() bool
	// Month is the first month shown, controlled with OnMonthChange;
	// DefaultMonth starts it otherwise, else the value's, else today's.
	Month         func() time.Time
	DefaultMonth  time.Time
	OnMonthChange func(month time.Time, reason CalendarReason)
	CalendarConfig
	OnChange func(value DateValue)
	// OnValueChange hears each change with its reason, Multiple's too.
	OnValueChange func(change CalendarChange)
	// OnRangeStart hears a range's first pick, which the value takes only
	// with its end.
	OnRangeStart func(start time.Time)
	// Parts leaves the header and the months out: the app places parts
	// among Children.
	Parts    bool
	Children []core.Node
	Class    string
	Style    core.Style
	TestID   string
	// OnLayout and Tooltip are its view's, as a core.View's.
	OnLayout func(core.Bounds)
	Tooltip  core.Node
}

// calendarCtl is what a Calendar's parts find of it.
type calendarCtl struct {
	g       *calendarGrid
	changed func(CalendarChange)
}

var calendarKey = core.NewKey[*calendarCtl]("base.calendar", nil)

// Render implements core.Node.
func (c Calendar) Render(cx *core.Scope) core.Node {
	// In a DatePicker's content, it picks the picker's value.
	if p := datePickerKey.Use(cx); p != nil && c.Value == nil && !c.Multiple {
		onSheet, own, start := onSheetKey.Use(cx), c.OnChange, c.OnRangeStart
		c.Range, c.Value = p.d.Range, p.date.Get
		c.OnChange = func(v DateValue) {
			p.picked(v, onSheet)
			if own != nil {
				own(v)
			}
		}
		c.OnRangeStart = func(t time.Time) {
			if p.d.OnRangeStart != nil {
				p.d.OnRangeStart(t)
			}
			if start != nil {
				start(t)
			}
		}
	}
	own := core.NewSignal(cx, c.DefaultValue.shaped(c.Range))
	ownDates := core.NewSignalFunc(cx, sortedDays(c.DefaultDates), sameDays)
	value := func() DateValue {
		if c.Value != nil {
			return c.Value().shaped(c.Range)
		}
		return own.Get()
	}
	dates := core.NewMemoFunc(cx, func() []time.Time {
		if c.Dates != nil {
			return sortedDays(c.Dates())
		}
		return ownDates.Get()
	}, sameDays)
	g := newCalendarGrid(cx, c.CalendarConfig, value, calendarOptions{multiple: c.Multiple, dates: dates.Get, deselectable: c.Deselectable,
		readOnly: c.ReadOnly, month: c.Month, defaultMonth: c.DefaultMonth, onMonth: c.OnMonthChange, onRangeStart: c.OnRangeStart})
	changed := func(ch CalendarChange) {
		switch {
		case c.Multiple:
			if c.Dates == nil {
				ownDates.Set(ch.Dates)
			}
		default:
			if c.Value == nil {
				own.Set(ch.Value)
			}
			if c.OnChange != nil {
				c.OnChange(ch.Value)
			}
		}
		if c.OnValueChange != nil {
			c.OnValueChange(ch)
		}
	}
	var children []core.Node
	if c.Parts {
		calendarKey.Provide(cx, &calendarCtl{g: g, changed: changed})
		children = append(slices.Clip(c.Children), g.keys(changed))
	} else {
		children = g.nodes(changed)
	}
	return c.apply(c.Ref, core.View{Class: c.Class, Style: c.Style, TestID: c.TestID, Invalid: c.Invalid, OnLayout: c.OnLayout, Tooltip: c.Tooltip,
		MultiSelectable: c.Multiple, Children: children})
}

// CalendarControl is Previous or Next of the Calendar around it, which
// the app places with Parts: it turns the months as PageBy says, and is
// disabled where Min or Max stops them. Its children are its content, ‹
// or › when none, and Label what assistive technology says, the
// calendar's PreviousLabel or NextLabel when "", else base's own words.
type CalendarControl struct {
	// Ref is its root view's, as a core.View's.
	Ref *core.Ref
	Hooks
	// Kind is CalendarPrevious or CalendarNext.
	Kind      CalendarItemKind
	Label     string
	Class     string
	Style     core.Style
	StyleFunc func() core.Style
	Children  []core.Node
	TestID    string
}

// Render implements core.Node.
func (a CalendarControl) Render(cx *core.Scope) core.Node {
	c := calendarKey.Use(cx)
	if c == nil || a.Kind != CalendarPrevious && a.Kind != CalendarNext {
		return nil
	}
	v := c.g.nav(a.Kind, calendarLook{class: a.Class, style: a.Style, styleFunc: a.StyleFunc, children: a.Children, label: a.Label, testID: a.TestID})
	v.Ref = a.Ref
	return a.apply(a.Ref, v)
}

// CalendarHeading names the month at Offset from the first one the
// Calendar around it shows, which the app places with Parts, in the
// user's language: "November 2026".
type CalendarHeading struct {
	// Ref is its root view's, as a core.View's.
	Ref *core.Ref
	Hooks
	Offset    int
	Class     string
	Style     core.Style
	StyleFunc func() core.Style
	TestID    string
}

// Render implements core.Node.
func (a CalendarHeading) Render(cx *core.Scope) core.Node {
	c := calendarKey.Use(cx)
	if c == nil {
		return nil
	}
	g := c.g
	text := func() string { return locales.CalendarMonth(g.cx, g.monthAt(a.Offset)) }
	return a.apply(a.Ref, core.View{Role: core.RoleHeader, LabelFunc: text, Class: a.Class, Style: a.Style, StyleFunc: a.StyleFunc, TestID: a.TestID,
		Children: []core.Node{core.Text{ContentFunc: text}}})
}

// CalendarGrid is the month at Offset from the first one the Calendar
// around it shows, which the app places with Parts: a row of
// HeaderCell's, CalendarHeaderCells by default, and six weeks of Cell's,
// CalendarCells by default, made once, a turn of the months changing the
// days they show. FitWeeks hides the weeks past the month's.
type CalendarGrid struct {
	// Ref is its root view's, as a core.View's.
	Ref *core.Ref
	Hooks
	Offset int
	// HeaderCell is the heading of a weekday's column, and Cell a day,
	// whose state follows the months and the value.
	HeaderCell func(weekday time.Weekday) core.Node
	Cell       func(day func() CalendarDayState) core.Node
	Class      string
	Style      core.Style
	StyleFunc  func() core.Style
	// RowClass and RowStyle are the weekdays' row's and each week's.
	RowClass string
	RowStyle core.Style
	TestID   string
}

// Render implements core.Node.
func (a CalendarGrid) Render(cx *core.Scope) core.Node {
	c := calendarKey.Use(cx)
	if c == nil {
		return nil
	}
	look := calendarGridLook{class: a.Class, style: a.Style, styleFunc: a.StyleFunc, rowClass: a.RowClass, rowStyle: a.RowStyle, testID: a.TestID,
		headerCell: a.HeaderCell, cell: a.Cell}
	if look.headerCell == nil {
		look.headerCell = func(time.Weekday) core.Node { return CalendarHeaderCell{} }
	}
	if look.cell == nil {
		look.cell = func(func() CalendarDayState) core.Node { return CalendarCell{} }
	}
	return a.apply(a.Ref, c.g.grid(cx, a.Offset, look, c.changed))
}

// CalendarHeaderCell heads a weekday's column of the CalendarGrid around
// it: its children, else the weekday's narrow name, with its full name
// for assistive technology.
type CalendarHeaderCell struct {
	// Ref is its root view's, as a core.View's.
	Ref *core.Ref
	Hooks
	Class     string
	Style     core.Style
	StyleFunc func() core.Style
	Children  []core.Node
	TestID    string
	// configured takes the look of the calendar's config, for a Calendar
	// without parts.
	configured bool
}

// Render implements core.Node.
func (a CalendarHeaderCell) Render(cx *core.Scope) core.Node {
	w := calendarWeekdayKey.Use(cx)
	if w == nil {
		return nil
	}
	l := calendarLook{class: a.Class, style: a.Style, styleFunc: a.StyleFunc, children: a.Children, testID: a.TestID}
	if a.configured {
		l = w.g.configLook(CalendarWeekday, func() CalendarEntry { return CalendarEntry{Kind: CalendarWeekday, Value: int(w.weekday)} })
	}
	v := w.g.weekdayView(w.weekday, l)
	v.Ref = a.Ref
	return a.apply(a.Ref, v)
}

// CalendarCell is a day of the CalendarGrid around it, a button that
// picks it: its children, else the day's number, with its date for
// assistive technology. It is selected and disabled as its day is, and
// shows its states in the data styles range-start, range-middle,
// range-end, today, outside, unavailable and preview. The day the
// keyboard is on is its grid's Tab stop.
type CalendarCell struct {
	// Ref is its root view's, as a core.View's.
	Ref *core.Ref
	Hooks
	Class     string
	Style     core.Style
	StyleFunc func() core.Style
	Children  []core.Node
	TestID    string
	// configured takes the look of the calendar's config, for a Calendar
	// without parts.
	configured bool
}

// Render implements core.Node.
func (a CalendarCell) Render(cx *core.Scope) core.Node {
	d := calendarDayKey.Use(cx)
	if d == nil {
		return nil
	}
	l := calendarLook{class: a.Class, style: a.Style, styleFunc: a.StyleFunc, children: a.Children, testID: a.TestID}
	if a.configured {
		l = d.g.configLook(CalendarDay, d.entry.Get)
	}
	return a.apply(a.Ref, d.view(cx, l, refOr(a.Ref)))
}
