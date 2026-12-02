package i18n_test

import (
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/i18n"
)

func TestRegionalOf(t *testing.T) {
	for locale, want := range map[string]int{
		"en-US": 7, "zh": 1, "zh-CN": 1, "zh-TW": 7, "de": 1, "ar-EG": 6, "is": 7, "dv": 5,
		"en-US-u-fw-mon": 1,
	} {
		if got := i18n.RegionalOf(locale).FirstDayOfWeek; got != want {
			t.Errorf("RegionalOf(%q).FirstDayOfWeek = %d, want %d", locale, got, want)
		}
	}
	if got := i18n.RegionalOf("en-US-u-hc-h23").HourCycle; got != "h23" {
		t.Errorf("RegionalOf(en-US-u-hc-h23).HourCycle = %q", got)
	}
}

func TestDatePattern(t *testing.T) {
	for _, c := range []struct {
		lang string
		o    i18n.DateOptions
		want string
	}{
		{"en-US", i18n.DateOptions{}, "M/d/y"},
		{"de", i18n.DateOptions{Date: i18n.ShortStyle}, "dd.MM.yy"},
		{"en-US-u-hc-h23", i18n.DateOptions{Time: i18n.ShortStyle}, "HH:mm"},
	} {
		if got := i18n.DatePattern(c.lang, c.o); got != c.want {
			t.Errorf("DatePattern(%q, %+v) = %q, want %q", c.lang, c.o, got, c.want)
		}
	}
}

func TestFormatDateToParts(t *testing.T) {
	at := time.Date(2026, 1, 5, 13, 7, 9, 0, time.UTC)
	type part = i18n.DatePart
	p := func(f i18n.DateField, v string) part { return part{Field: f, Value: v} }
	for _, c := range []struct {
		lang string
		o    i18n.DateOptions
		want []part
	}{
		{"en-US", i18n.DateOptions{Date: i18n.MediumStyle, Time: i18n.ShortStyle}, []part{
			p(i18n.MonthField, "Jan"), p(i18n.LiteralField, " "), p(i18n.DayField, "5"), p(i18n.LiteralField, ", "),
			p(i18n.YearField, "2026"), p(i18n.LiteralField, ", "), p(i18n.HourField, "1"), p(i18n.LiteralField, ":"),
			p(i18n.MinuteField, "07"), p(i18n.LiteralField, " "), p(i18n.DayPeriodField, "PM"),
		}},
		{"zh-CN", i18n.DateOptions{Date: i18n.FullStyle}, []part{
			p(i18n.YearField, "2026"), p(i18n.LiteralField, "年"), p(i18n.MonthField, "1"), p(i18n.LiteralField, "月"),
			p(i18n.DayField, "5"), p(i18n.LiteralField, "日"), p(i18n.WeekdayField, "星期一"),
		}},
	} {
		got := i18n.FormatDateToParts(c.lang, at, c.o)
		if !slices.Equal(got, c.want) {
			t.Errorf("FormatDateToParts(%q, %+v) = %v, want %v", c.lang, c.o, got, c.want)
		}
	}
	// Joined, the parts are FormatDate's text, in every style.
	for _, lang := range []string{"en", "de", "ru", "ar-EG", "zh-Hant", "ja", "es"} {
		for _, o := range []i18n.DateOptions{
			{Date: i18n.FullStyle, Time: i18n.FullStyle}, {Date: i18n.ShortStyle}, {Skeleton: "yMMMEdBhms"}, {Skeleton: "GyMMMMd"},
		} {
			var b strings.Builder
			for _, p := range i18n.FormatDateToParts(lang, at, o) {
				b.WriteString(p.Value)
			}
			if want := i18n.FormatDate(lang, at, o); b.String() != want {
				t.Errorf("%s %+v: parts join to %q, FormatDate writes %q", lang, o, b.String(), want)
			}
		}
	}
	if got := i18n.DayPeriodField.String(); got != "dayPeriod" {
		t.Errorf("DayPeriodField is %q", got)
	}
}

func TestNames(t *testing.T) {
	for _, c := range []struct {
		got  []string
		at   int
		want string
	}{
		{i18n.MonthNames("en", i18n.WideName, i18n.FormatContext), 0, "January"},
		{i18n.MonthNames("en", i18n.AbbreviatedName, i18n.StandAloneContext), 8, "Sep"},
		{i18n.MonthNames("en", i18n.NarrowName, i18n.StandAloneContext), 11, "D"},
		{i18n.MonthNames("en", i18n.ShortName, i18n.FormatContext), 0, "Jan"},
		{i18n.MonthNames("ru", i18n.WideName, i18n.FormatContext), 10, "ноября"},
		{i18n.MonthNames("ru", i18n.WideName, i18n.StandAloneContext), 10, "ноябрь"},
		{i18n.WeekdayNames("en", i18n.WideName, i18n.FormatContext), int(time.Monday), "Monday"},
		{i18n.WeekdayNames("en", i18n.ShortName, i18n.StandAloneContext), int(time.Sunday), "Su"},
		{i18n.WeekdayNames("zh", i18n.NarrowName, i18n.StandAloneContext), int(time.Saturday), "六"},
		{i18n.WeekdayNames("de", i18n.AbbreviatedName, i18n.FormatContext), int(time.Tuesday), "Di."},
	} {
		if c.got[c.at] != c.want {
			t.Errorf("name %d is %q, want %q (%q)", c.at, c.got[c.at], c.want, c.got)
		}
	}
	if n := len(i18n.MonthNames("ja", i18n.WideName, i18n.FormatContext)); n != 12 {
		t.Errorf("%d months", n)
	}
	if n := len(i18n.WeekdayNames("ja", i18n.WideName, i18n.FormatContext)); n != 7 {
		t.Errorf("%d weekdays", n)
	}
}

func TestDayPeriods(t *testing.T) {
	names := func(ps []i18n.DayPeriod) []string {
		var out []string
		for _, p := range ps {
			out = append(out, p.Type+"="+p.Name)
		}
		return out
	}
	got := names(i18n.DayPeriods("zh-Hant", i18n.WideName))
	want := []string{"am=上午", "pm=下午", "midnight=午夜", "night1=凌晨", "morning1=清晨", "morning2=上午", "afternoon1=中午", "afternoon2=下午", "evening1=晚上"}
	if !slices.Equal(got, want) {
		t.Errorf("DayPeriods(zh-Hant) = %q, want %q", got, want)
	}
	en := i18n.DayPeriods("en", i18n.AbbreviatedName)
	if en[0] != (i18n.DayPeriod{Type: "am", Name: "AM", From: 0, Before: 720}) {
		t.Errorf("en's first day period is %+v", en[0])
	}
	if i := slices.IndexFunc(en, func(p i18n.DayPeriod) bool { return p.Type == "noon" }); i < 0 || en[i].From != 720 || en[i].Before != 720 {
		t.Errorf("en's day periods have no noon at 12:00: %+v", en)
	}
}
