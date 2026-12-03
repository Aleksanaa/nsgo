package base

import (
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/base/locales"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

var box = core.Style{Width: core.Pt(20), Height: core.Pt(20)}

// pickerParts is a range picker laid out with Parts: two fields, a
// trigger, a clear button and its own calendar in the content.
func pickerParts(d DatePicker) DatePicker {
	d.Parts = true
	d.Children = []core.Node{
		DatePickerInput{TestID: "start", Label: "Start"},
		DatePickerInput{TestID: "end", Label: "End", End: true},
		DatePickerTrigger{TestID: "trigger", Style: box},
		DatePickerClear{TestID: "clear", Style: box},
		DatePickerContent{Children: []core.Node{
			DatePickerPreset{Label: "New Year", Value: DateValue{Range: d.Range, Start: date(2027, 1, 1), End: date(2027, 1, 2)}},
			Calendar{Parts: true, Children: []core.Node{CalendarGrid{}}},
		}},
	}
	return d
}

// Typed text reads on Return or as the field is left; text that does not
// read keeps the value and marks the field invalid.
func TestDatePickerReadsTypedText(t *testing.T) {
	var got []DateValue
	app := nsgotest.Start(t, func(*core.Scope) core.Node {
		return pickerParts(DatePicker{Range: true, DefaultValue: DateValue{Range: true, Start: date(2026, 11, 3), End: date(2026, 11, 9)},
			OnChange: func(v DateValue) { got = append(got, v) }})
	}, usDesktop)
	if s := app.Find("id:start").Text; s != "2026-11-03" {
		t.Fatalf("the start shows %q", s)
	}
	app.Clear("id:end")
	app.Type("id:end", "Nov 20, 2026")
	app.Submit("id:end")
	want := DateValue{Range: true, Start: date(2026, 11, 3), End: date(2026, 11, 20)}
	if len(got) != 1 || got[0] != want {
		t.Fatalf("typed the end: %+v", got)
	}
	if s := app.Find("id:end").Text; s != "2026-11-20" {
		t.Fatalf("the end shows %q", s)
	}
	app.Clear("id:start")
	app.Type("id:start", "someday")
	app.Focus("id:end")
	if len(got) != 1 || !app.Find("id:start").Props.Invalid {
		t.Fatalf("text that does not read: %+v, invalid %v", got, app.Find("id:start").Props.Invalid)
	}
	// An end before the start swaps them.
	app.Clear("id:start")
	app.Type("id:start", "12/1/2026")
	app.Submit("id:start")
	if v := got[len(got)-1]; v.Start != date(2026, 11, 20) || v.End != date(2026, 12, 1) || app.Find("id:start").Props.Invalid {
		t.Fatalf("swapped: %+v", v)
	}
	app.Press("id:clear")
	if v := got[len(got)-1]; v.IsSet() || app.Exists("id:clear") {
		t.Fatalf("cleared: %+v", v)
	}
}

// Alt+Down opens it from a field; a range's first pick is reported, its
// end makes the value, and KeepOpen keeps the popup.
func TestDatePickerPartsPick(t *testing.T) {
	var got DateValue
	var started time.Time
	var open bool
	popup := new(core.Ref)
	var tr locales.Messages
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		tr = locales.For(cx)
		return pickerParts(DatePicker{Range: true, KeepOpen: true, PopupRef: popup, DefaultValue: DateValue{Range: true, Start: date(2026, 11, 3), End: date(2026, 11, 4)},
			OnChange: func(v DateValue) { got = v }, OnRangeStart: func(t time.Time) { started = t },
			OnOpenChange: func(v bool, _ Reason) { open = v }})
	}, usDesktop)
	day := func(d int) string { return "label:" + tr.CalendarDay(date(2026, 11, d)) }
	app.Focus("id:start")
	app.Key("alt+down")
	if !open || !app.Exists(day(10)) {
		t.Fatal("Alt+Down does not open it")
	}
	if _, ok := popup.Bounds(); !ok {
		t.Fatal("PopupRef holds no view")
	}
	app.Press(day(10))
	if started != date(2026, 11, 10) || got.IsSet() {
		t.Fatalf("first pick: started %v, value %+v", started, got)
	}
	app.Press(day(12))
	if got != (DateValue{Range: true, Start: date(2026, 11, 10), End: date(2026, 11, 12)}) || !open {
		t.Fatalf("second pick: %+v, open %v", got, open)
	}
	app.Press("text:New Year")
	if got.Start != date(2027, 1, 1) || !open {
		t.Fatalf("preset: %+v, open %v", got, open)
	}
	app.Press("id:trigger")
	if open {
		t.Fatal("the trigger does not close it")
	}
}

// Without KeepOpen a pick closes it; Alt+Down opens it from its trigger.
func TestDatePickerClosesOnSelect(t *testing.T) {
	var got DateValue
	var tr locales.Messages
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		tr = locales.For(cx)
		return DatePicker{TestID: "picker", Label: "Date", Style: box, DefaultValue: DateValue{Start: date(2026, 11, 3)}, OnChange: func(v DateValue) { got = v }}
	}, usDesktop)
	day := "label:" + tr.CalendarDay(date(2026, 11, 10))
	app.Focus("id:picker")
	app.Key("alt+down")
	app.Press(day)
	if got.Start != date(2026, 11, 10) || app.Exists(day) {
		t.Fatalf("picked %+v, still open %v", got, app.Exists(day))
	}
}

// A picker kept mounted makes its popup's content once.
func TestDatePickerKeepsItsContentMounted(t *testing.T) {
	makes := 0
	app := nsgotest.Start(t, func(*core.Scope) core.Node {
		return DatePicker{Parts: true, KeepMounted: true, Children: []core.Node{
			DatePickerTrigger{TestID: "trigger", Children: []core.Node{core.Text{Content: "Open"}}},
			DatePickerContent{Children: []core.Node{core.Func(func(*core.Scope) core.Node {
				makes++
				return core.Text{Content: "Inside"}
			})}},
		}}
	}, nsgotest.Environment(core.Environment{Idiom: core.IdiomDesktop, OS: core.OSMacOS}))
	app.Press("id:trigger")
	if !app.Exists("text:Inside") {
		t.Fatal("the content did not show")
	}
	app.Key("escape")
	app.Press("id:trigger")
	if makes != 1 || !app.Exists("text:Inside") {
		t.Fatalf("the content was made %d times", makes)
	}
}
