package base

import (
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

var usDesktop = nsgotest.Environment(core.Environment{Locale: "en-US", OS: core.OSMacOS, Idiom: core.IdiomDesktop})

// Each segment is a Tab stop whose keys edit it: digits move on once no
// digit could follow, Page keys take larger steps, Home and End go to the
// bounds, and Backspace empties a segment, then moves back.
func TestTimeFieldKeys(t *testing.T) {
	var got []*TimeOfDay
	app := nsgotest.Start(t, func(*core.Scope) core.Node {
		return TimeField{Label: "Alarm", HourCycle: HourCycle23, DefaultValue: &TimeOfDay{Hour: 9, Minute: 30},
			OnChange: func(v *TimeOfDay) { got = append(got, v) }}
	}, usDesktop)
	last := func() *TimeOfDay {
		t.Helper()
		if len(got) == 0 {
			t.Fatal("nothing reported")
		}
		return got[len(got)-1]
	}
	app.Press("role:spinbutton Hour")
	app.Key("2")
	if v := last(); v == nil || *v != (TimeOfDay{Hour: 2, Minute: 30}) {
		t.Fatalf("after 2: %+v", v)
	}
	// 2 waits for a second digit; 1 makes 21 and moves on to the minute.
	app.Key("1")
	app.Key("4")
	app.Key("5")
	if v := last(); *v != (TimeOfDay{Hour: 21, Minute: 45}) {
		t.Fatalf("after 45: %+v", v)
	}
	app.Press("role:spinbutton Minute")
	app.Key("pageup")
	if v := last(); v.Minute != 0 {
		t.Fatalf("page up from 45: %+v", v)
	}
	app.Key("end")
	if v := last(); v.Minute != 59 {
		t.Fatalf("end: %+v", v)
	}
	app.Key("home")
	app.Key("down")
	if v := last(); v.Minute != 59 {
		t.Fatalf("down from 0: %+v", v)
	}
	// Backspace empties the minute, and the time with it; again, it moves
	// back to the hour, which it then empties.
	app.Key("backspace")
	if v := last(); v != nil {
		t.Fatalf("an empty minute reports %+v", v)
	}
	if !app.Exists("text:––") {
		t.Fatalf("the empty minute shows no placeholder: %q", app.Texts())
	}
	app.Key("backspace")
	app.Key("delete")
	if v := app.Find("role:spinbutton Hour").Props.Value; v.Text != "Empty" {
		t.Fatalf("the hour is %+v", v)
	}
	// The left arrow moves back too; a partly filled time reports none.
	app.Key("1")
	if v := last(); v != nil {
		t.Fatalf("a partly filled time reports %+v", v)
	}
	app.Key("0")
	app.Key("0")
	app.Key("5")
	if v := last(); v == nil || *v != (TimeOfDay{Hour: 10, Minute: 5}) {
		t.Fatalf("filled again: %+v", v)
	}
}

// A paste fills every segment; a time past the bounds shows and is
// invalid.
func TestTimeFieldPastesAndBounds(t *testing.T) {
	var got *TimeOfDay
	app := nsgotest.Start(t, func(*core.Scope) core.Node {
		return TimeField{TestID: "field", Label: "Alarm", HourCycle: HourCycle12, Min: TimeOfDay{Hour: 9}, Max: TimeOfDay{Hour: 17},
			Unavailable: func(t TimeOfDay) bool { return t.Hour == 12 }, OnChange: func(v *TimeOfDay) { got = v }}
	}, usDesktop)
	if app.Find("id:field").Props.Invalid {
		t.Fatal("an empty field is invalid")
	}
	app.Clipboard = "1:15 pm"
	app.Press("role:spinbutton Hour")
	app.Key("mod+v")
	if got == nil || *got != (TimeOfDay{Hour: 13, Minute: 15}) {
		t.Fatalf("pasted %+v", got)
	}
	if !app.Exists("text:PM") || app.Find("id:field").Props.Invalid {
		t.Fatalf("pasted %q", app.Texts())
	}
	app.Clipboard = "8:00 pm"
	app.Key("mod+v")
	if !app.Find("id:field").Props.Invalid || !app.Find("role:spinbutton Hour").Props.Invalid {
		t.Fatal("a time past Max is valid")
	}
	app.Clipboard = "12:30 pm"
	app.Key("mod+v")
	if !app.Find("id:field").Props.Invalid {
		t.Fatal("an unavailable time is valid")
	}
	// A and P set the period.
	app.Press("role:spinbutton AM/PM")
	app.Key("a")
	if got == nil || got.Hour != 0 || !app.Find("id:field").Props.Invalid {
		t.Fatalf("12:30 AM: %+v", got)
	}
}

// An hour alone is one segment; with Parts the app lays the segments out,
// each a spin button assistive technology steps.
func TestTimeFieldPartsAndHours(t *testing.T) {
	var got *TimeOfDay
	app := nsgotest.Start(t, func(*core.Scope) core.Node {
		return core.View{Children: []core.Node{
			TimeField{TestID: "hours", Label: "Hour", Precision: TimeHour, HourCycle: HourCycle23, DefaultValue: &TimeOfDay{Hour: 8}},
			TimeField{TestID: "parts", Label: "Alarm", Parts: true, HourCycle: HourCycle23, DefaultValue: &TimeOfDay{Hour: 22, Minute: 15},
				OnChange: func(v *TimeOfDay) { got = v },
				Children: []core.Node{TimeFieldSegments{TestID: "row", Segment: func(entry func() TimeFieldSegmentEntry) core.Node {
					if entry().Segment == SegmentLiteral {
						return TimeFieldSegment{TestID: "colon"}
					}
					return TimeFieldSegment{TestID: "segment", Children: []core.Node{core.Text{ContentFunc: func() string { return "<" + entry().Label + ">" }}}}
				}}}},
		}}
	}, usDesktop)
	if n := len(app.Find("id:hours").Children); n != 1 {
		t.Fatalf("an hour field has %d segments\n%s", n, app.Dump())
	}
	if !app.Exists("text:<22>") || !app.Exists("text:<15>") || app.Find("id:colon").Children[0].Text != ":" {
		t.Fatalf("the parts show %q", app.Texts())
	}
	hour := app.Find("id:parts").Children[0].Children[0]
	if hour.Props.Role != core.RoleSpinButton || hour.Props.Value.Now != 22 || hour.Props.Value.Max != 23 {
		t.Fatalf("the hour is %+v", hour.Props)
	}
	app.AccessibilityAction("role:spinbutton Hour >> nth=1", core.ActionIncrement)
	if got == nil || got.Hour != 23 {
		t.Fatalf("increment: %+v", got)
	}
}

// A date field's segments follow the locale; an empty day steps from
// today's, and the day follows a shorter month.
func TestDateFieldEdits(t *testing.T) {
	var got time.Time
	app := nsgotest.Start(t, func(*core.Scope) core.Node {
		return DateField{TestID: "field", Label: "Birthday", Max: date(2026, 12, 31), OnChange: func(v time.Time) { got = v }}
	}, usDesktop)
	segments := app.Find("id:field").Children
	var roles []string
	for _, s := range segments {
		roles = append(roles, s.Props.Label)
	}
	if len(roles) != 5 || roles[0] != "Month" || roles[2] != "Day" || roles[4] != "Year" {
		t.Fatalf("segments: %q", roles)
	}
	app.Press("role:spinbutton Month")
	for _, k := range []string{"1", "2", "3", "1", "2", "0", "2", "6"} {
		app.Key(k)
	}
	if got != date(2026, 12, 31) {
		t.Fatalf("typed %v", got)
	}
	app.Press("role:spinbutton Month")
	app.Key("pagedown")
	if got != date(2026, 10, 31) {
		t.Fatalf("page down: %v", got)
	}
	app.Key("down")
	if got != date(2026, 9, 30) {
		t.Fatalf("September 31st: %v", got)
	}
	app.Press("role:spinbutton Year")
	app.Key("up")
	if !app.Find("id:field").Props.Invalid {
		t.Fatal("a date past Max is valid")
	}
}
