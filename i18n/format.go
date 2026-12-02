package i18n

import (
	"strings"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/internal/cldr"
)

// Category is a number's plural category in a language, by CLDR's
// rules: one and other in English, other alone in Chinese, six in Arabic.
type Category uint8

const (
	Other Category = iota
	Zero
	One
	Two
	Few
	Many
)

// String returns the category's name in a message: "one", "other", ...
func (c Category) String() string {
	return [...]string{"other", "zero", "one", "two", "few", "many"}[c]
}

// Cardinal returns the plural category of n in lang, as FormatNumber
// writes it: 1.0004 is written 1, whose category in English is one.
func Cardinal(lang string, n float64) Category { return cardinalCategory(lang, n) }

// Ordinal returns the ordinal category of n in lang: one, two, few and
// other in English (1st, 2nd, 3rd, 4th).
func Ordinal(lang string, n float64) Category { return ordinalCategory(lang, n) }

func formatDecimal(lang string, n float64, minFrac, maxFrac int, group, percent bool) string {
	return cldr.FormatNumber(lang, n, cldr.NumberOptions{MinFraction: minFrac, MaxFraction: maxFrac, NoGroup: !group, Percent: percent})
}

// FormatNumber writes n in lang's way, with up to three fraction digits
// and grouped, in the digits, symbols and grouping of its default
// numbering system by CLDR: 1,234.5 in English, 1.234,5 in German,
// ١٬٢٣٤٫٥ in Egyptian Arabic, −2 in Swedish.
func FormatNumber(lang string, n float64) string { return formatDecimal(lang, n, 0, 3, true, false) }

// FormatInteger writes n rounded to an integer in lang's way.
func FormatInteger(lang string, n float64) string { return formatDecimal(lang, n, 0, 0, true, false) }

// FormatPercent writes n, a fraction, as a percentage in lang's way: 25%
// in English for 0.25, 25 % in German.
func FormatPercent(lang string, n float64) string { return formatDecimal(lang, n, 0, 0, true, true) }

// FormatNumberSkeleton writes n in lang's way by an ICU number skeleton,
// as a message's {n, number, ::.00} does: of its stems percent, integer,
// the fraction digits (.00 two, .0# one or two) and group-off.
func FormatNumberSkeleton(lang string, n float64, skeleton string) string {
	percent := false
	group := true
	minFrac, maxFrac := 0, 3
	setFrac := false
	for _, stem := range strings.Fields(skeleton) {
		switch {
		case stem == "percent":
			percent = true
			if !setFrac {
				maxFrac = 0
			}
		case stem == "integer", stem == "precision-integer":
			minFrac, maxFrac, setFrac = 0, 0, true
		case stem == "group-off":
			group = false
		case strings.HasPrefix(stem, "."):
			minFrac = strings.Count(stem, "0")
			maxFrac = len(stem) - 1
			setFrac = true
		}
	}
	return formatDecimal(lang, n, minFrac, maxFrac, group, percent)
}

// Style is the length of a date or a time as CLDR's patterns write it.
type Style = cldr.Style

const (
	// NoStyle leaves the date, or the time, out.
	NoStyle = cldr.NoStyle
	// ShortStyle is numeric: "1/5/26", "1:07 PM".
	ShortStyle = cldr.ShortStyle
	// MediumStyle abbreviates: "Jan 5, 2026", "1:07:09 PM".
	MediumStyle = cldr.MediumStyle
	// LongStyle writes the month out: "January 5, 2026".
	LongStyle = cldr.LongStyle
	// FullStyle writes everything: "Monday, January 5, 2026".
	FullStyle = cldr.FullStyle
)

// DateOptions are how FormatDate writes a time: its date, its time or
// both by style, or else the fields of a skeleton of CLDR's letters
// ("yMMMd", "jm") in the order and form the language writes them.
type DateOptions = cldr.DateOptions

// FormatDate writes t, in its location, in lang's way, in the Gregorian
// calendar, by CLDR's patterns and names: "Jan 5, 2026", "2026年1月5日".
// Time zones are written as offsets from GMT.
func FormatDate(lang string, t time.Time, o DateOptions) string { return cldr.FormatDate(lang, t, o) }

// RegionalSettings are how weeks, times and measures read, in Intl's
// names: FirstDayOfWeek 1 for Monday to 7 for Sunday, HourCycle "h11",
// "h12", "h23" or "h24", MeasurementSystem "metric", "us" or "uk",
// TemperatureUnit "celsius" or "fahrenheit".
type RegionalSettings = cldr.Regional

// Regional returns how the user reads weeks, times and measures under
// cx: what they set on the platform (core.Env.LocaleSettings), else what
// the region of the locale the app runs in does, by CLDR's data. Read in
// a binding, it follows them as they change.
func Regional(cx *core.Scope) RegionalSettings {
	env := cx.Env()
	locale, s := env.Locale(), env.LocaleSettings()
	if s.Region != "" {
		// The language's, in the region whose formats the user chose.
		lang, _, _ := strings.Cut(locale, "-")
		if lang == "" {
			lang = "und"
		}
		locale = lang + "-" + s.Region
	}
	r := cldr.RegionalOf(locale)
	if s.FirstDayOfWeek >= 1 && s.FirstDayOfWeek <= 7 {
		r.FirstDayOfWeek = s.FirstDayOfWeek
	}
	if s.HourCycle != "" {
		r.HourCycle = s.HourCycle
	}
	if s.MeasurementSystem != "" {
		r.MeasurementSystem = s.MeasurementSystem
	}
	if s.TemperatureUnit != "" {
		r.TemperatureUnit = s.TemperatureUnit
	}
	return r
}

// WithHourCycle is lang with the hour cycle the user set under cx as its
// Unicode extension (-u-hc-), which FormatDate writes times in; lang as
// it is where they set none.
func WithHourCycle(cx *core.Scope, lang string) string {
	if strings.Contains(lang, "-u-") {
		return lang
	}
	hc := cx.Env().LocaleSettings().HourCycle
	if hc == "" {
		return lang
	}
	return lang + "-u-hc-" + hc
}
