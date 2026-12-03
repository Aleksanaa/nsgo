package base

import (
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/nsgo-dev/nsgo/base/internal/parts"
	"github.com/nsgo-dev/nsgo/base/locales"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/i18n"
)

// TimeSegment is a part of a TimeField or a DateField.
type TimeSegment uint8

const (
	SegmentHour TimeSegment = iota
	SegmentMinute
	SegmentSecond
	// SegmentPeriod is AM or PM, on a 12-hour clock.
	SegmentPeriod
	SegmentYear
	SegmentMonth
	SegmentDay
	// SegmentLiteral is the text between two segments, as "/" or ", ".
	SegmentLiteral
)

const segmentKinds = int(SegmentLiteral) + 1

// TimeFieldSegmentEntry is a segment as it shows.
type TimeFieldSegmentEntry struct {
	Segment TimeSegment
	// Value is the segment's number, the hour as the clock shows it and
	// the period 0 for AM and 1 for PM, -1 while it is empty.
	Value int
	// Label is the segment as it shows, in the locale's digits and words,
	// or a literal's text.
	Label string
	// Placeholder says it is empty, its Label dashes or AM.
	Placeholder bool
}

// SegmentLook is how a field's segments look without Parts.
type SegmentLook struct {
	SegmentClass string
	SegmentStyle core.Style
	// SegmentStyleFunc is each segment's style following what it reads.
	SegmentStyleFunc func() core.Style
	// SeparatorClass and SeparatorStyle are the text between segments'.
	SeparatorClass string
	SeparatorStyle core.Style
	// RenderSegment draws a segment's content, its Label when nil.
	RenderSegment func(TimeFieldSegmentEntry) core.Node
}

// segmentPiece is a segment of a field's layout, or a literal's text.
type segmentPiece struct {
	kind TimeSegment
	text string
}

// segmentSkeleton is the CLDR skeleton of a field's segments.
func segmentSkeleton(date bool, p TimePrecision, c HourCycle) string {
	s := ""
	if date {
		s = "yMd"
	}
	if p == TimeNone {
		return s
	}
	if c == HourCycle12 {
		s += "h"
	} else {
		s += "H"
	}
	if p >= TimeMinute {
		s += "m"
	}
	if p == TimeSecond {
		s += "s"
	}
	return s
}

// segmentLayout is a field's segments in locale's order, with the text
// it writes between them, else ISO's.
func segmentLayout(locale string, date bool, p TimePrecision, c HourCycle) []segmentPiece {
	at := time.Date(2026, time.November, 25, 13, 4, 5, 0, time.UTC)
	var out []segmentPiece
	var has [segmentKinds]bool
	if locale != "" {
		for _, part := range i18n.FormatDateToParts(locale, at, i18n.DateOptions{Skeleton: segmentSkeleton(date, p, c)}) {
			k := SegmentLiteral
			switch part.Field {
			case i18n.YearField:
				k = SegmentYear
			case i18n.MonthField:
				k = SegmentMonth
			case i18n.DayField:
				k = SegmentDay
			case i18n.HourField:
				k = SegmentHour
			case i18n.MinuteField:
				k = SegmentMinute
			case i18n.SecondField:
				k = SegmentSecond
			case i18n.DayPeriodField:
				k = SegmentPeriod
			case i18n.LiteralField:
			default:
				continue
			}
			if k != SegmentLiteral {
				if has[k] {
					return isoLayout(date, p, c)
				}
				has[k] = true
				out = append(out, segmentPiece{kind: k})
				continue
			}
			if n := len(out); n > 0 && out[n-1].kind == SegmentLiteral {
				out[n-1].text += part.Value
			} else {
				out = append(out, segmentPiece{kind: SegmentLiteral, text: part.Value})
			}
		}
	}
	if has != wantedSegments(date, p, c) {
		return isoLayout(date, p, c)
	}
	// Text before the first segment or after the last is the field's own.
	for len(out) > 0 && out[0].kind == SegmentLiteral {
		out = out[1:]
	}
	for len(out) > 0 && out[len(out)-1].kind == SegmentLiteral {
		out = out[:len(out)-1]
	}
	return out
}

// wantedSegments are the segments a field shows.
func wantedSegments(date bool, p TimePrecision, c HourCycle) [segmentKinds]bool {
	var w [segmentKinds]bool
	w[SegmentYear], w[SegmentMonth], w[SegmentDay] = date, date, date
	w[SegmentHour] = p != TimeNone
	w[SegmentMinute] = p >= TimeMinute
	w[SegmentSecond] = p == TimeSecond
	w[SegmentPeriod] = p != TimeNone && c == HourCycle12
	return w
}

// isoLayout is 2026-11-25 13:04:05, with AM or PM after it.
func isoLayout(date bool, p TimePrecision, c HourCycle) []segmentPiece {
	var out []segmentPiece
	lit := func(s string) segmentPiece { return segmentPiece{kind: SegmentLiteral, text: s} }
	if date {
		out = append(out, segmentPiece{kind: SegmentYear}, lit("-"), segmentPiece{kind: SegmentMonth}, lit("-"), segmentPiece{kind: SegmentDay})
	}
	if p == TimeNone {
		return out
	}
	if date {
		out = append(out, lit(" "))
	}
	out = append(out, segmentPiece{kind: SegmentHour})
	if p >= TimeMinute {
		out = append(out, lit(":"), segmentPiece{kind: SegmentMinute})
	}
	if p == TimeSecond {
		out = append(out, lit(":"), segmentPiece{kind: SegmentSecond})
	}
	if c == HourCycle12 {
		out = append(out, lit(" "), segmentPiece{kind: SegmentPeriod})
	}
	return out
}

// dayPeriodNames are locale's AM and PM.
func dayPeriodNames(locale string) [2]string {
	names := [2]string{"AM", "PM"}
	if locale == "" {
		return names
	}
	for i, h := range []int{1, 13} {
		at := time.Date(2026, time.January, 1, h, 0, 0, 0, time.UTC)
		for _, p := range i18n.FormatDateToParts(locale, at, i18n.DateOptions{Skeleton: "h"}) {
			if p.Field == i18n.DayPeriodField {
				names[i] = p.Value
			}
		}
	}
	return names
}

// refDay is the day a time of day stands on where a field shows no date.
var refDay = time.Date(2000, time.January, 1, 0, 0, 0, 0, time.UTC)

// segmentEditor edits a date and a time a segment at a time, as React
// Aria's date fields do: each segment holds a number or is empty.
type segmentEditor struct {
	has    [segmentKinds]bool
	twelve bool
	// f are the segments' values, -1 empty: the hour as the clock shows
	// it, the period 0 for AM and 1 for PM.
	f [segmentKinds]int
	// typed is the number typedN digits typed into typedKind make.
	typed, typedN int
	typedKind     TimeSegment
}

func newSegmentEditor(pieces []segmentPiece, c HourCycle) segmentEditor {
	e := segmentEditor{twelve: c == HourCycle12}
	for _, p := range pieces {
		if p.kind != SegmentLiteral {
			e.has[p.kind] = true
		}
	}
	e.clear()
	return e
}

func (e *segmentEditor) clear() {
	for i := range e.f {
		e.f[i] = -1
	}
	e.typedN = 0
}

// bounds are the values segment k takes: a day's by the month and the
// year it is in, 31 and February's 29 while they are empty.
func (e segmentEditor) bounds(k TimeSegment) (lo, hi int) {
	switch k {
	case SegmentYear:
		return 1, 9999
	case SegmentMonth:
		return 1, 12
	case SegmentDay:
		y, m := e.f[SegmentYear], e.f[SegmentMonth]
		if m < 1 {
			return 1, 31
		}
		if y < 1 {
			y = 2000
		}
		return 1, daysIn(y, time.Month(m))
	case SegmentHour:
		if e.twelve {
			return 1, 12
		}
		return 0, 23
	case SegmentPeriod:
		return 0, 1
	}
	return 0, 59
}

// largeStep is how far Page Up and Page Down step segment k.
func largeStep(k TimeSegment) int {
	switch k {
	case SegmentYear:
		return 5
	case SegmentMonth, SegmentHour:
		return 2
	case SegmentDay:
		return 7
	case SegmentMinute, SegmentSecond:
		return 15
	}
	return 1
}

// complete reports whether every segment is filled.
func (e segmentEditor) complete() bool {
	for k, has := range e.has {
		if has && e.f[k] < 0 {
			return false
		}
	}
	return true
}

// blank reports whether every segment is empty.
func (e segmentEditor) blank() bool {
	for k, has := range e.has {
		if has && e.f[k] >= 0 {
			return false
		}
	}
	return true
}

// value is what the complete segments hold, on refDay without a date.
func (e segmentEditor) value() time.Time {
	day := refDay
	if e.has[SegmentYear] {
		day = time.Date(e.f[SegmentYear], time.Month(e.f[SegmentMonth]), e.f[SegmentDay], 0, 0, 0, 0, time.UTC)
	}
	var t TimeOfDay
	if e.has[SegmentHour] {
		t.Hour = max(e.f[SegmentHour], 0)
		if e.twelve {
			t.Hour = t.Hour%12 + 12*max(e.f[SegmentPeriod], 0)
		}
		t.Minute, t.Second = max(e.f[SegmentMinute], 0), max(e.f[SegmentSecond], 0)
	}
	return t.on(day)
}

// set fills the segments with t, or empties them for a zero time.
func (e *segmentEditor) set(t time.Time) {
	e.clear()
	if t.IsZero() {
		return
	}
	if e.has[SegmentYear] {
		e.f[SegmentYear], e.f[SegmentMonth], e.f[SegmentDay] = t.Year(), int(t.Month()), t.Day()
	}
	if e.has[SegmentHour] {
		h := t.Hour()
		if e.twelve {
			e.f[SegmentHour], e.f[SegmentPeriod] = (h+11)%12+1, h/12
		} else {
			e.f[SegmentHour] = h
		}
	}
	if e.has[SegmentMinute] {
		e.f[SegmentMinute] = t.Minute()
	}
	if e.has[SegmentSecond] {
		e.f[SegmentSecond] = t.Second()
	}
}

// put sets segment k to v, keeping the day within its month.
func (e *segmentEditor) put(k TimeSegment, v int) bool {
	was := e.f
	e.f[k] = v
	if k == SegmentYear || k == SegmentMonth {
		if _, hi := e.bounds(SegmentDay); e.f[SegmentDay] > hi {
			e.f[SegmentDay] = hi
		}
	}
	return e.f != was
}

// step moves segment k by delta, wrapping within its bounds, the year
// stopping at its own; an empty segment takes from.
func (e *segmentEditor) step(k TimeSegment, delta, from int) bool {
	e.typedN = 0
	lo, hi := e.bounds(k)
	v := e.f[k]
	switch {
	case v < 0:
		return e.put(k, min(max(from, lo), hi))
	case k == SegmentYear:
		return e.put(k, min(max(v+delta, lo), hi))
	}
	span := hi - lo + 1
	return e.put(k, ((v-lo+delta)%span+span)%span+lo)
}

// setTo sets segment k to v, within its bounds.
func (e *segmentEditor) setTo(k TimeSegment, v int) bool {
	e.typedN = 0
	lo, hi := e.bounds(k)
	return e.put(k, min(max(v, lo), hi))
}

// digit types d into segment k, reporting whether the segment changed
// and whether it is done, as no digit could follow.
func (e *segmentEditor) digit(k TimeSegment, d int) (changed, done bool) {
	if k == SegmentPeriod || k == SegmentLiteral {
		return false, false
	}
	lo, hi := e.bounds(k)
	digits := 2
	if k == SegmentYear {
		digits = 4
	}
	n, count := d, 1
	if e.typedN > 0 && e.typedKind == k {
		n, count = e.typed*10+d, e.typedN+1
		if n > hi {
			n, count = d, 1
		}
	}
	e.typed, e.typedN, e.typedKind = n, count, k
	done = count >= digits || n*10 > hi
	if done {
		e.typedN = 0
	}
	switch {
	case n >= lo:
		changed = e.put(k, n)
	case done:
		changed = e.put(k, lo)
	default:
		// A leading 0 waits for the next digit.
		changed = e.put(k, -1)
	}
	return changed, done
}

// erase empties segment k, reporting whether it held a value.
func (e *segmentEditor) erase(k TimeSegment) bool {
	e.typedN = 0
	return e.put(k, -1)
}

// setPeriod sets AM or PM.
func (e *segmentEditor) setPeriod(pm bool) bool {
	if !e.has[SegmentPeriod] {
		return false
	}
	e.typedN = 0
	v := 0
	if pm {
		v = 1
	}
	return e.put(SegmentPeriod, v)
}

// pending reports a year being typed, which holds no value until its
// fourth digit or the keyboard leaves it.
func (e segmentEditor) pending() bool { return e.typedN > 0 && e.typedKind == SegmentYear }

// segmentWords are what a field writes its segments in.
type segmentWords struct {
	periods [2]string
	// zero is the locale's digit zero.
	zero rune
}

func newSegmentWords(locale string) segmentWords {
	w := segmentWords{periods: dayPeriodNames(locale), zero: '0'}
	if locale != "" {
		if z := []rune(i18n.FormatNumberSkeleton(locale, 0, "integer")); len(z) == 1 {
			w.zero = z[0]
		}
	}
	return w
}

// digits writes n with at least width digits, in the locale's.
func (w segmentWords) digits(n, width int) string {
	s := fmt.Sprintf("%0*d", width, n)
	if w.zero == '0' {
		return s
	}
	return strings.Map(func(r rune) rune { return w.zero + r - '0' }, s)
}

// entry is segment k as it shows.
func (e segmentEditor) entry(k TimeSegment, w segmentWords) TimeFieldSegmentEntry {
	v := e.f[k]
	out := TimeFieldSegmentEntry{Segment: k, Value: v}
	switch {
	case v < 0 && k == SegmentPeriod:
		out.Label, out.Placeholder = w.periods[0], true
	case v < 0 && k == SegmentYear:
		out.Label, out.Placeholder = "––––", true
	case v < 0:
		out.Label, out.Placeholder = "––", true
	case k == SegmentPeriod:
		out.Label = w.periods[v]
	case k == SegmentYear && e.pending():
		out.Label = w.digits(v, 1)
	case k == SegmentYear:
		out.Label = w.digits(v, 4)
	default:
		out.Label = w.digits(v, 2)
	}
	return out
}

// segmentConfig is what a TimeField, a DateField and a DatePicker's time
// set a field's segments up with.
type segmentConfig struct {
	date      bool
	precision TimePrecision
	cycle     HourCycle
	disabled  func() bool
	invalid   func() bool
	// outside reports a value past the field's bounds or unavailable.
	outside func(time.Time) bool
	label   string
}

// segmentField is a field's segments and where the keyboard is in them,
// which its parts find through a context key. Each segment is a spin
// button and a Tab stop whose keys edit it on desktops; on touch screens,
// which report no keys to a view, a press on a segment hands the keyboard
// to one transparent native field over them, as an OtpInput's, whose
// edits go to the segment selected.
type segmentField struct {
	cx     *core.Scope
	cfg    segmentConfig
	locale string
	pieces []segmentPiece
	order  []TimeSegment
	words  segmentWords
	ed     *core.Signal[segmentEditor]
	// cur is the segment the keyboard is on; focused says a segment has
	// it, and touch that the native field has.
	cur     *core.Signal[TimeSegment]
	focused *core.Signal[bool]
	touch   *core.Signal[bool]
	refs    [segmentKinds]*core.Ref
	native  *core.Ref
	text    *core.Signal[string]
	bad     *core.Memo[bool]
	// last is the value last reported or set, and echoes those reported
	// and not seen back.
	last    time.Time
	echoes  []time.Time
	changed func(time.Time)
}

var (
	segmentFieldKey = core.NewKey[*segmentField]("base.segments", nil)
	segmentPieceKey = core.NewKey[*segmentPiece]("base.segment", nil)
)

func newSegmentField(cx *core.Scope, cfg segmentConfig, value func() time.Time, changed func(time.Time)) *segmentField {
	locale := core.Untracked(cx, cx.Env().Locale)
	if locale == "" {
		locale = core.Untracked(cx, func() string { return i18n.Language(cx) })
	}
	pieces := segmentLayout(locale, cfg.date, cfg.precision, cfg.cycle)
	f := &segmentField{cx: cx, cfg: cfg, locale: locale, pieces: pieces, words: newSegmentWords(locale), changed: changed, native: new(core.Ref)}
	for _, p := range pieces {
		if p.kind != SegmentLiteral {
			f.order = append(f.order, p.kind)
		}
	}
	for i := range f.refs {
		f.refs[i] = new(core.Ref)
	}
	e := newSegmentEditor(pieces, cfg.cycle)
	f.last = core.Untracked(cx, value)
	e.set(f.last)
	f.ed = core.NewSignal(cx, e)
	f.cur = core.NewSignal(cx, f.order[0])
	f.focused, f.touch = core.NewSignal(cx, false), core.NewSignal(cx, false)
	f.text = core.NewSignal(cx, f.textOf(e))
	f.bad = core.NewMemo(cx, func() bool {
		if is(cfg.invalid) {
			return true
		}
		e := f.ed.Get()
		return cfg.outside != nil && e.complete() && cfg.outside(e.value())
	})
	// A value the app sets shows unless it is the user's own coming back.
	cx.Effect(func() {
		v := value()
		cx.Untrack(func() {
			if at := slices.Index(f.echoes, v); at >= 0 {
				f.echoes = f.echoes[at+1:]
				return
			}
			f.echoes = nil
			if v == f.last {
				return
			}
			f.last = v
			e := f.ed.GetUntracked()
			e.set(v)
			f.ed.Set(e)
		})
	})
	cx.Effect(func() {
		now := f.textOf(f.ed.Get())
		cx.Untrack(func() { f.text.Set(now) })
	})
	return f
}

// textOf is the segments as they show, joined.
func (f *segmentField) textOf(e segmentEditor) string {
	var b strings.Builder
	for _, p := range f.pieces {
		if p.kind == SegmentLiteral {
			b.WriteString(p.text)
		} else {
			b.WriteString(e.entry(p.kind, f.words).Label)
		}
	}
	return b.String()
}

func (f *segmentField) disabled() bool { return is(f.cfg.disabled) }

// commit reports what the segments hold: the value once they are all
// filled, else none, unless a year is still being typed.
func (f *segmentField) commit() {
	e := f.ed.GetUntracked()
	if e.pending() {
		return
	}
	var v time.Time
	if e.complete() {
		v = e.value()
	}
	if v == f.last {
		return
	}
	f.last = v
	if len(f.echoes) == otpEchoes {
		f.echoes = f.echoes[1:]
	}
	f.echoes = append(f.echoes, v)
	f.changed(v)
}

// edit changes the segments, reporting the value when they changed.
func (f *segmentField) edit(fn func(e *segmentEditor) bool) {
	e := f.ed.GetUntracked()
	did := fn(&e)
	f.ed.Set(e)
	if did {
		f.commit()
	}
}

// endTyping takes a year being typed as it is.
func (f *segmentField) endTyping() {
	f.edit(func(e *segmentEditor) bool {
		e.typedN = 0
		return true
	})
}

// from is the value an empty segment k steps to: today's date, else its
// lowest going up and its highest going down.
func (f *segmentField) from(k TimeSegment, delta int) int {
	today := calendarToday(f.cx, CalendarConfig{})
	switch k {
	case SegmentYear:
		return today.Year()
	case SegmentMonth:
		return int(today.Month())
	case SegmentDay:
		return today.Day()
	}
	lo, hi := f.ed.GetUntracked().bounds(k)
	if delta < 0 {
		return hi
	}
	return lo
}

func (f *segmentField) step(k TimeSegment, delta int) {
	from := f.from(k, delta)
	f.edit(func(e *segmentEditor) bool { return e.step(k, delta, from) })
}

// selectSegment moves the keyboard to segment k.
func (f *segmentField) selectSegment(k TimeSegment) {
	if k == core.Untracked(f.cx, f.cur.Get) && (f.focused.GetUntracked() || f.touch.GetUntracked()) {
		return
	}
	f.endTyping()
	f.cur.Set(k)
	if !f.touch.GetUntracked() {
		f.refs[k].Focus()
	}
}

// move moves the keyboard by segments, reporting whether there was one.
func (f *segmentField) move(by int) bool {
	at := slices.Index(f.order, f.cur.GetUntracked()) + by
	if at < 0 || at >= len(f.order) {
		return false
	}
	f.selectSegment(f.order[at])
	return true
}

// typeDigit types d into the segment the keyboard is on, moving on once
// it is done.
func (f *segmentField) typeDigit(d int) {
	k := f.cur.GetUntracked()
	done := false
	f.edit(func(e *segmentEditor) bool {
		changed, finished := e.digit(k, d)
		done = finished
		return changed || finished
	})
	if done {
		f.move(1)
	}
}

// backspace empties the segment the keyboard is on, or moves back from an
// empty one.
func (f *segmentField) backspace() {
	k := f.cur.GetUntracked()
	if f.ed.GetUntracked().f[k] < 0 {
		f.move(-1)
		return
	}
	f.edit(func(e *segmentEditor) bool { return e.erase(k) })
}

// paste fills the segments with a whole value read from text.
func (f *segmentField) paste(text string) bool {
	v, ok := parseDateText(f.locale, text, f.cfg.date, f.cfg.precision != TimeNone, calendarToday(f.cx, CalendarConfig{}))
	if !ok {
		return false
	}
	f.edit(func(e *segmentEditor) bool {
		e.set(v)
		return true
	})
	return true
}

// key is a hardware key on segment k, reporting whether it took it.
func (f *segmentField) key(k TimeSegment, ev core.KeyEvent) bool {
	if f.disabled() {
		return false
	}
	m := ev.Modifiers
	env := f.cx.Env()
	mod := m.Control && !m.Platform
	if core.Untracked(f.cx, env.AppleKeys) {
		mod = m.Platform && !m.Control
	}
	if mod && !m.Alt && !m.Shift && ev.Key == "v" {
		f.cx.ReadClipboard(func(text string) { f.paste(text) })
		return true
	}
	if m.Control || m.Alt || m.Platform {
		return false
	}
	f.cur.Set(k)
	lo, hi := f.ed.GetUntracked().bounds(k)
	switch key := ev.Key; key {
	case "left", "right":
		by := 1
		if (key == "left") != core.Untracked(f.cx, env.RTL) {
			by = -1
		}
		f.move(by)
	case "up", "down", "pageup", "pagedown":
		delta := 1
		if strings.HasPrefix(key, "page") {
			delta = largeStep(k)
		}
		if key == "down" || key == "pagedown" {
			delta = -delta
		}
		f.step(k, delta)
	case "home":
		f.edit(func(e *segmentEditor) bool { return e.setTo(k, lo) })
	case "end":
		f.edit(func(e *segmentEditor) bool { return e.setTo(k, hi) })
	case "backspace":
		f.backspace()
	case "delete":
		f.edit(func(e *segmentEditor) bool { return e.erase(k) })
	case "a", "p":
		f.edit(func(e *segmentEditor) bool { return e.setPeriod(key == "p") })
	default:
		if len(key) == 1 && key[0] >= '0' && key[0] <= '9' && !m.Shift {
			f.typeDigit(int(key[0] - '0'))
			return true
		}
		return false
	}
	return true
}

// typed is an edit of the native field: what it gained goes to the
// selected segment, a whole value at once, and what it lost empties it;
// then it holds the segments' text again.
func (f *segmentField) typed(typed string) {
	deleted, inserted := otpDiff(f.text.GetUntracked(), typed)
	if inserted == "" && deleted > 0 {
		f.backspace()
	}
	if len([]rune(inserted)) <= 2 || !f.paste(inserted) {
		for _, r := range inserted {
			if d, ok := asciiDigit(r); ok {
				f.typeDigit(int(d - '0'))
			} else if r == 'a' || r == 'A' || r == 'p' || r == 'P' {
				pm := r == 'p' || r == 'P'
				f.edit(func(e *segmentEditor) bool { return e.setPeriod(pm) })
			}
		}
	}
	// Back to the segments' text through the typed text first, so the
	// field hears it even when the text is the same.
	now := f.textOf(f.ed.GetUntracked())
	f.text.Set(typed)
	f.cx.Post(func() {
		f.text.Set(now)
		f.native.SetSelection(utf16Len(now), utf16Len(now))
	})
}

// nativeField is the transparent field a touch screen's keyboard types
// into, and the keys a hardware keyboard sends it.
func (f *segmentField) nativeField(cx *core.Scope) core.Node {
	return core.Show{When: func() bool { return !cx.Env().Desktop() }, Then: func(cx *core.Scope) core.Node {
		while := func() bool { return f.touch.Get() && !f.disabled() }
		step := func(delta int, large bool) func() {
			return func() {
				k := f.cur.GetUntracked()
				if large {
					delta *= largeStep(k)
				}
				f.step(k, delta)
			}
		}
		keys := bindWhile(while, core.KeyAlways, true,
			controlKey{"up", true, step(1, false)}, controlKey{"down", true, step(-1, false)},
			controlKey{"pageup", true, step(1, true)}, controlKey{"pagedown", true, step(-1, true)},
			controlKey{"left", true, func() { f.move(-1) }}, controlKey{"right", true, func() { f.move(1) }})
		input := core.Input{Ref: f.native, Label: f.cfg.label, Disabled: f.cfg.disabled, Invalid: f.bad.Get, KeyboardType: core.KeyboardNumber, NoAutoCorrect: true,
			AutoCapitalize: core.AutoCapitalizeNone, HideCaret: true,
			Style: core.Style{Position: core.Absolute, Top: core.Pt(0), Right: core.Pt(0), Bottom: core.Pt(0), Left: core.Pt(0),
				Padding: core.All(0), BorderWidth: 0, Background: core.Transparent, Color: core.Transparent,
				SelectionColor: core.Transparent},
			Value: f.text.Get, OnChange: f.typed,
			OnSelectionChange: func(r core.TextRange) {
				if end := utf16Len(f.text.GetUntracked()); r.Start != end || r.End != end {
					f.native.SetSelection(end, end)
				}
			},
			OnFocus: func() { f.touch.Set(true) },
			OnBlur: func() {
				f.touch.Set(false)
				f.endTyping()
			}}
		return core.Group{input, keys}
	}}
}

// segmentName is what assistive technology calls segment k.
func segmentName(cx *core.Scope, k TimeSegment) string {
	switch k {
	case SegmentYear:
		return locales.SegmentYear(cx)
	case SegmentMonth:
		return locales.SegmentMonth(cx)
	case SegmentDay:
		return locales.SegmentDay(cx)
	case SegmentHour:
		return locales.SegmentHour(cx)
	case SegmentMinute:
		return locales.SegmentMinute(cx)
	case SegmentSecond:
		return locales.SegmentSecond(cx)
	}
	return locales.SegmentPeriod(cx)
}

// segmentPartLook is how a segment part looks.
type segmentPartLook struct {
	class     string
	style     core.Style
	styleFunc func() core.Style
	children  []core.Node
	testID    string
	render    func(TimeFieldSegmentEntry) core.Node
}

// segmentView is piece p, a spin button the keyboard edits, or a
// literal's text.
func (f *segmentField) segmentView(cx *core.Scope, p segmentPiece, l segmentPartLook, ref *core.Ref) core.View {
	if p.kind == SegmentLiteral {
		children := l.children
		if len(children) == 0 {
			children = []core.Node{core.Text{Content: p.text}}
		}
		return core.View{Ref: ref, AccessibilityElementsHidden: func() bool { return true }, NoFocus: true,
			PartStates: func() core.PartStates { return core.PartStates{Disabled: f.disabled(), Invalid: f.bad.Get()} },
			Class:      l.class, Style: l.style, StyleFunc: l.styleFunc, TestID: l.testID, Children: children}
	}
	k := p.kind
	if ref != nil {
		f.refs[k] = ref
	}
	ref = f.refs[k]
	entry := core.NewMemo(cx, func() TimeFieldSegmentEntry { return f.ed.Get().entry(k, f.words) })
	selected := core.NewMemo(cx, func() bool { return (f.focused.Get() || f.touch.Get()) && f.cur.Get() == k })
	children := l.children
	switch {
	case len(children) > 0:
	case l.render != nil:
		children = []core.Node{core.Dynamic(func(*core.Scope) core.Node { return l.render(entry.Get()) })}
	default:
		children = []core.Node{core.Text{ContentFunc: func() string { return entry.Get().Label }}}
	}
	name := segmentName(cx, k)
	return core.View{Ref: ref, Role: core.RoleSpinButton, Label: name, Disabled: f.cfg.disabled, Invalid: f.bad.Get,
		Focusable: func() bool { return !f.disabled() },
		PartStates: func() core.PartStates {
			s := core.PartStates{Disabled: f.disabled(), Invalid: f.bad.Get(), Focused: selected.Get()}
			if entry.Get().Placeholder {
				s.Data = []string{"placeholder"}
			}
			return s
		},
		AccessibilityValue: func() core.AccessibilityValue {
			e := f.ed.Get()
			lo, hi := e.bounds(k)
			en := entry.Get()
			if en.Placeholder {
				return core.AccessibilityValue{Min: float32(lo), Max: float32(hi), NoNow: true, Text: locales.SegmentEmpty(cx)}
			}
			return core.AccessibilityValue{Min: float32(lo), Max: float32(hi), Now: float32(en.Value), Text: en.Label}
		},
		AccessibilityActions: []core.AccessibilityAction{{Name: core.ActionIncrement}, {Name: core.ActionDecrement}},
		OnAccessibilityAction: func(action string) {
			if f.disabled() {
				return
			}
			switch action {
			case core.ActionIncrement:
				f.step(k, 1)
			case core.ActionDecrement:
				f.step(k, -1)
			}
		},
		Class: l.class, Style: l.style, StyleFunc: l.styleFunc, TestID: l.testID,
		OnFocus: func() {
			f.cur.Set(k)
			f.focused.Set(true)
		},
		OnBlur: func() {
			f.focused.Set(false)
			f.endTyping()
		},
		OnKeyDown: func(ev core.KeyEvent) bool { return f.key(k, ev) },
		OnPress: func(core.PressEvent) {
			if f.disabled() {
				return
			}
			if k == SegmentPeriod && selected.GetUntracked() {
				f.edit(func(e *segmentEditor) bool { return e.setPeriod(e.f[SegmentPeriod] != 1) })
			}
			if core.Untracked(cx, cx.Env().Desktop) {
				f.cur.Set(k)
				ref.Focus()
				return
			}
			f.endTyping()
			f.cur.Set(k)
			f.native.Focus()
		},
		Children: children}
}

// nodes are the segments in order with the native field, as SegmentLook
// says they look.
func (f *segmentField) nodes(cx *core.Scope, look SegmentLook) []core.Node {
	nodes := []core.Node{f.nativeField(cx)}
	segment := parts.Of(look.SegmentClass, look.SegmentStyle, look.SegmentStyleFunc)
	for _, p := range f.pieces {
		l := segmentPartLook{class: segment.Class, style: segment.Style, styleFunc: segment.Fn, render: look.RenderSegment}
		if p.kind == SegmentLiteral {
			l = segmentPartLook{class: look.SeparatorClass, style: look.SeparatorStyle}
		}
		nodes = append(nodes, core.Func(func(cx *core.Scope) core.Node { return f.segmentView(cx, p, l, nil) }))
	}
	return nodes
}

// segmentRow is the row segments lay out in, over which the native field
// lies.
var segmentRow = core.Style{Position: core.Relative, Direction: core.Row, AlignItems: core.AlignCenter}

// TimeFieldSegments lays out the segments of the TimeField or DateField
// around it, which the app places with Parts, in the order and words of
// the locale: a Segment for each, a TimeFieldSegment by default, and one
// for each run of text between them, whose entry's Segment is
// SegmentLiteral.
type TimeFieldSegments struct {
	// Ref is its root view's, as a core.View's.
	Ref *core.Ref
	Hooks
	// Segment draws a segment, its entry following what it shows.
	Segment   func(entry func() TimeFieldSegmentEntry) core.Node
	Class     string
	Style     core.Style
	StyleFunc func() core.Style
	TestID    string
}

// Render implements core.Node.
func (a TimeFieldSegments) Render(cx *core.Scope) core.Node {
	f := segmentFieldKey.Use(cx)
	if f == nil {
		return nil
	}
	children := []core.Node{f.nativeField(cx)}
	for _, p := range f.pieces {
		children = append(children, core.Func(func(cx *core.Scope) core.Node {
			segmentPieceKey.Provide(cx, &p)
			if a.Segment == nil {
				return TimeFieldSegment{}
			}
			if p.kind == SegmentLiteral {
				return a.Segment(func() TimeFieldSegmentEntry {
					return TimeFieldSegmentEntry{Segment: SegmentLiteral, Value: -1, Label: p.text}
				})
			}
			return a.Segment(func() TimeFieldSegmentEntry { return f.ed.Get().entry(p.kind, f.words) })
		}))
	}
	return a.apply(a.Ref, core.View{Class: a.Class, Style: segmentRow.Merge(a.Style), StyleFunc: a.StyleFunc, TestID: a.TestID, Children: children})
}

// TimeFieldSegment is a segment of the TimeFieldSegments around it: a
// spin button and a Tab stop whose keys edit it, its children, else its
// label, showing it, or the text between two segments, hidden from
// assistive technology. It is focused while the keyboard is on it, and
// shows the data style placeholder while it is empty.
type TimeFieldSegment struct {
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
func (a TimeFieldSegment) Render(cx *core.Scope) core.Node {
	f, p := segmentFieldKey.Use(cx), segmentPieceKey.Use(cx)
	if f == nil || p == nil {
		return nil
	}
	l := segmentPartLook{class: a.Class, style: a.Style, styleFunc: a.StyleFunc, children: a.Children, testID: a.TestID}
	return a.apply(a.Ref, f.segmentView(cx, *p, l, a.Ref))
}
