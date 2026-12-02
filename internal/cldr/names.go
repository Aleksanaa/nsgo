package cldr

import (
	"slices"
	"strconv"
	"strings"
)

// NameWidth is how long a name of a month, a weekday or a day period is.
type NameWidth uint8

const (
	// WideName is a name in full: "January", "Monday".
	WideName NameWidth = iota
	// AbbreviatedName is "Jan", "Mon".
	AbbreviatedName
	// NarrowName is a letter or so: "J", "M".
	NarrowName
	// ShortName is between abbreviated and narrow, for weekdays: "Mo";
	// months and day periods take their abbreviated names.
	ShortName
)

// key is the width's digit in the tables' keys.
func (w NameWidth) key() string {
	switch w {
	case AbbreviatedName:
		return "3"
	case NarrowName:
		return "5"
	case ShortName:
		return "6"
	}
	return "4"
}

// NameContext is where a name stands: in a date, or alone, as a
// calendar's heading. Russian writes November "ноября" in a date and
// "ноябрь" alone.
type NameContext uint8

const (
	FormatContext NameContext = iota
	StandAloneContext
)

// namesOf returns the n names under prefix ("M", "E") from first, of the
// width and context asked for, else the other context's, else the
// abbreviated format names.
func namesOf(locale, prefix string, first, n int, w NameWidth, c NameContext) []string {
	d := dataAt(find(locale))
	ctx, other := "f", "s"
	if c == StandAloneContext {
		ctx, other = "s", "f"
	}
	out := make([]string, n)
	for i := range out {
		at := "." + strconv.Itoa(first+i)
		for _, k := range []string{prefix + ctx + w.key() + at, prefix + other + w.key() + at, prefix + "f3" + at} {
			if v, ok := d[k]; ok {
				out[i] = spaces.Replace(v)
				break
			}
		}
	}
	return out
}

// MonthNames returns locale's names of the twelve months, January first.
func MonthNames(locale string, w NameWidth, c NameContext) []string {
	return namesOf(locale, "M", 1, 12, w, c)
}

// WeekdayNames returns locale's names of the seven weekdays, Sunday
// first, in time.Weekday's order.
func WeekdayNames(locale string, w NameWidth, c NameContext) []string {
	return namesOf(locale, "E", 0, 7, w, c)
}

// DayPeriod is a part of the day as a language names it: AM and PM, and
// the flexible periods its times may write, such as noon or evening.
// From and Before are minutes after midnight; a period of an instant,
// midnight or noon, has them equal, and one past midnight has Before
// less than From.
type DayPeriod struct {
	// Type is CLDR's name of the period: "am", "pm", "midnight", "noon",
	// "morning1", "evening2", ...
	Type         string
	Name         string
	From, Before int
}

// DayPeriods returns locale's day periods: AM and PM, then the flexible
// periods of its language that it names, by when they start, an
// instant first.
func DayPeriods(locale string, w NameWidth) []DayPeriod {
	i := find(locale)
	d := dataAt(i)
	name := func(t string) (string, bool) {
		for _, k := range []string{"a" + w.key() + "." + t, "a3." + t} {
			if v, ok := d[k]; ok {
				return spaces.Replace(v), true
			}
		}
		return "", false
	}
	am, _ := name("am")
	pm, _ := name("pm")
	out := []DayPeriod{{"am", am, 0, 720}, {"pm", pm, 720, 1440}}
	var flexible []DayPeriod
	lang, _, _ := strings.Cut(tables().names[i], "-")
	for _, r := range periodRulesOf(lang) {
		if v, ok := name(r.name); ok {
			flexible = append(flexible, DayPeriod{r.name, v, r.from, r.before})
		}
	}
	// By start, an instant before the period it starts.
	slices.SortStableFunc(flexible, func(a, b DayPeriod) int {
		if a.From != b.From {
			return a.From - b.From
		}
		return instant(b) - instant(a)
	})
	return append(out, flexible...)
}

func instant(p DayPeriod) int {
	if p.From == p.Before {
		return 1
	}
	return 0
}
