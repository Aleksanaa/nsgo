package base

import (
	"strings"
	"testing"
	"time"
)

// layoutText writes a layout as [kind] and its literals' text.
func layoutText(pieces []segmentPiece) string {
	names := [...]string{"h", "m", "s", "a", "y", "M", "d"}
	var b strings.Builder
	for _, p := range pieces {
		if p.kind == SegmentLiteral {
			b.WriteString(p.text)
		} else {
			b.WriteString("[" + names[p.kind] + "]")
		}
	}
	return b.String()
}

func TestSegmentsFollowTheLocale(t *testing.T) {
	for _, c := range []struct {
		locale string
		date   bool
		p      TimePrecision
		cycle  HourCycle
		want   string
	}{
		{"en-US", true, TimeNone, HourCycle23, "[M]/[d]/[y]"},
		{"de-DE", true, TimeNone, HourCycle23, "[d].[M].[y]"},
		{"zh-CN", true, TimeNone, HourCycle23, "[y]/[M]/[d]"},
		{"en-US", false, TimeMinute, HourCycle12, "[h]:[m] [a]"},
		{"en-US", false, TimeSecond, HourCycle23, "[h]:[m]:[s]"},
		{"en-US", false, TimeHour, HourCycle23, "[h]"},
		{"", true, TimeMinute, HourCycle12, "[y]-[M]-[d] [h]:[m] [a]"},
	} {
		if got := layoutText(segmentLayout(c.locale, c.date, c.p, c.cycle)); got != c.want {
			t.Errorf("%s %v %d %d: %q, want %q", c.locale, c.date, c.p, c.cycle, got, c.want)
		}
	}
	// Chinese says the period before the hour.
	if got := layoutText(segmentLayout("zh-CN", false, TimeMinute, HourCycle12)); !strings.HasPrefix(got, "[a]") {
		t.Errorf("zh-CN's 12-hour time is %q", got)
	}
	if got := dayPeriodNames("zh-CN"); got != [2]string{"上午", "下午"} {
		t.Errorf("zh-CN's periods are %q", got)
	}
}

func timeEditor(c HourCycle, p TimePrecision) segmentEditor {
	return newSegmentEditor(segmentLayout("", false, p, c), c)
}

func TestSegmentsEditATime(t *testing.T) {
	e := timeEditor(HourCycle12, TimeMinute)
	e.set(NewDate(2000, 1, 1, TimeOfDay{Hour: 9, Minute: 30}))
	// A 2 fits no second digit of an hour: it is done.
	if _, done := e.digit(SegmentHour, 2); !done || e.f[SegmentHour] != 2 {
		t.Fatalf("after 2: %+v", e)
	}
	// 1 waits for a second digit; 2 makes 12.
	if _, done := e.digit(SegmentHour, 1); done {
		t.Fatal("1 is done")
	}
	if _, done := e.digit(SegmentHour, 2); !done || e.f[SegmentHour] != 12 {
		t.Fatalf("after 12: %+v", e)
	}
	// 12 AM is midnight and 12 PM noon.
	if got := timeOf(e.value()); got.Hour != 0 {
		t.Fatalf("12 AM is %+v", got)
	}
	e.setPeriod(true)
	if got := timeOf(e.value()); got.Hour != 12 || got.Minute != 30 {
		t.Fatalf("12 PM is %+v", got)
	}
	// Steps go around; Page keys take larger ones.
	m := timeEditor(HourCycle23, TimeMinute)
	m.set(NewDate(2000, 1, 1, TimeOfDay{Minute: 59}))
	m.step(SegmentMinute, 1, 0)
	if m.f[SegmentMinute] != 0 {
		t.Fatalf("step past 59: %+v", m)
	}
	m.step(SegmentMinute, -largeStep(SegmentMinute), 0)
	if m.f[SegmentMinute] != 45 {
		t.Fatalf("page down from 0: %+v", m)
	}
	// An empty segment leaves the time incomplete, and an empty one steps
	// from where it is told.
	m.erase(SegmentHour)
	if m.complete() || m.blank() {
		t.Fatalf("one empty segment: %+v", m)
	}
	m.step(SegmentHour, -1, 23)
	if m.f[SegmentHour] != 23 || !m.complete() {
		t.Fatalf("an empty hour stepped down: %+v", m)
	}
}

func TestSegmentsEditADate(t *testing.T) {
	e := newSegmentEditor(segmentLayout("", true, TimeNone, HourCycle23), HourCycle23)
	if !e.blank() {
		t.Fatal("a new editor is not blank")
	}
	// A year holds no value until its fourth digit.
	for i, d := range []int{2, 0, 2} {
		if _, done := e.digit(SegmentYear, d); done || !e.pending() {
			t.Fatalf("digit %d of the year: %+v", i, e)
		}
	}
	if _, done := e.digit(SegmentYear, 4); !done || e.pending() || e.f[SegmentYear] != 2024 {
		t.Fatalf("2024: %+v", e)
	}
	// A leading 0 waits; 0 then 2 is February.
	e.digit(SegmentMonth, 0)
	if _, done := e.digit(SegmentMonth, 2); !done || e.f[SegmentMonth] != 2 {
		t.Fatalf("02: %+v", e)
	}
	e.digit(SegmentDay, 3)
	e.digit(SegmentDay, 1)
	// 31 is past February's end: 3 then 1 make a 3 and then a 1.
	if e.f[SegmentDay] != 1 {
		t.Fatalf("31 in February: %+v", e)
	}
	e.setTo(SegmentDay, 29)
	if got := e.value(); got != date(2024, 2, 29) {
		t.Fatalf("value: %v", got)
	}
	// A day past its month's end follows the year down.
	e.step(SegmentYear, 1, 0)
	if e.f[SegmentDay] != 28 {
		t.Fatalf("2025-02-29: %+v", e)
	}
	if _, hi := e.bounds(SegmentDay); hi != 28 {
		t.Fatalf("February 2025 has %d days", hi)
	}
	w := newSegmentWords("ar-EG")
	if got := w.digits(7, 2); got != "٠٧" {
		t.Errorf("Arabic digits: %q", got)
	}
}

func TestDateTextReads(t *testing.T) {
	today := date(2026, 11, 25)
	at := func(y int, m time.Month, d, h, min int) time.Time {
		return NewDate(y, m, d, TimeOfDay{Hour: h, Minute: min})
	}
	for _, c := range []struct {
		locale, text string
		date, clock  bool
		want         time.Time
	}{
		{"en-US", "2026-11-03", true, false, date(2026, 11, 3)},
		{"en-US", "11/3/2026", true, false, date(2026, 11, 3)},
		{"de-DE", "3.11.26", true, false, date(2026, 11, 3)},
		{"en-GB", "3/11/2026", true, false, date(2026, 11, 3)},
		{"en-US", "Nov 3, 2026", true, false, date(2026, 11, 3)},
		{"fr-FR", "3 novembre 2026", true, false, date(2026, 11, 3)},
		{"zh-CN", "2026年11月3日", true, false, date(2026, 11, 3)},
		{"ar-EG", "٣/١١/٢٠٢٦", true, false, date(2026, 11, 3)},
		{"en-US", "1/2/99", true, false, date(1999, 1, 2)},
		{"en-US", "13:04", false, true, at(2026, 11, 25, 13, 4)},
		{"en-US", "1:04 pm", false, true, at(2026, 11, 25, 13, 4)},
		{"en-US", "12 am", false, true, at(2026, 11, 25, 0, 0)},
		{"zh-CN", "下午1:04", false, true, at(2026, 11, 25, 13, 4)},
		{"en-US", "2026-11-03T09:30", true, true, at(2026, 11, 3, 9, 30)},
		{"en-US", "2026-11-03", true, true, date(2026, 11, 3)},
	} {
		got, ok := parseDateText(c.locale, c.text, c.date, c.clock, today)
		if !ok || !got.Equal(c.want) {
			t.Errorf("%s %q: %v %v, want %v", c.locale, c.text, got, ok, c.want)
		}
	}
	for _, text := range []string{"", "soon", "2/30/2026", "25:00", "2026-13-01"} {
		if got, ok := parseDateText("en-US", text, true, true, today); ok {
			t.Errorf("%q reads as %v", text, got)
		}
	}
}
