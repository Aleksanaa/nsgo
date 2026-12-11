package i18n_test

import (
	"math"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/i18n"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

func TestMatch(t *testing.T) {
	c := i18n.NewCatalog("en", "de", "zh-Hans", "zh-Hant", "en-GB")
	for locale, want := range map[string]string{
		"":           "en",
		"en-US":      "en",
		"de-CH":      "de",
		"zh-CN":      "zh-Hans",
		"zh-TW":      "zh-Hant",
		"zh-HK":      "zh-Hant",
		"en-AU":      "en-GB",
		"ja":         "en",
		"not a tag!": "en",
		"en-XA":      "en-XA",
		"ar-XB":      "ar-XB",
	} {
		if got := c.Match(locale); got != want {
			t.Errorf("Match(%q) = %q, want %q", locale, got, want)
		}
	}
	if got := c.Match("fr-CA"); got != "en" {
		t.Errorf("Match(fr-CA) = %q before fr is added", got)
	}
	c.Add("fr")
	if got := c.Match("fr-CA"); got != "fr" {
		t.Errorf("Match(fr-CA) = %q after fr is added", got)
	}
}

func TestParent(t *testing.T) {
	for lang, want := range map[string]string{
		"en-AU": "en-001", "en-001": "en", "en": "", "zh-TW": "zh-Hant", "zh-Hant": "", "pt-AO": "pt-PT", "de-CH": "de",
	} {
		if got := i18n.Parent(lang); got != want {
			t.Errorf("Parent(%q) = %q, want %q", lang, got, want)
		}
	}
}

func TestPlural(t *testing.T) {
	for _, c := range []struct {
		lang    string
		n       float64
		ordinal bool
		want    i18n.Category
	}{
		{"en", 1, false, i18n.One},
		{"en", 1.0004, false, i18n.One},
		{"en", 1.5, false, i18n.Other},
		{"en", 0, false, i18n.Other},
		{"zh-Hans", 1, false, i18n.Other},
		{"ru", 3, false, i18n.Few},
		{"ru", 5, false, i18n.Many},
		{"ar", 0, false, i18n.Zero},
		{"en", 22, true, i18n.Two},
		{"en", 103, true, i18n.Few},
		{"en", 11, true, i18n.Other},
	} {
		got := i18n.Cardinal(c.lang, c.n)
		if c.ordinal {
			got = i18n.Ordinal(c.lang, c.n)
		}
		if got != c.want {
			t.Errorf("%s %v (ordinal %v) = %v, want %v", c.lang, c.n, c.ordinal, got, c.want)
		}
	}
}

func TestPluralNonFinite(t *testing.T) {
	langs := []string{"en", "fr", "es", "it", "pt", "ca", "ru", "pl", "uk", "be", "lv", "fil", "tl", "ka", "cy", "ar", "zh-Hans"}
	values := []float64{math.NaN(), math.Inf(1), math.Inf(-1)}
	for _, lang := range langs {
		for _, n := range values {
			if got := i18n.Cardinal(lang, n); got != i18n.Other {
				t.Errorf("Cardinal(%q, %v) = %v, want other", lang, n, got)
			}
			if got := i18n.Ordinal(lang, n); got != i18n.Other {
				t.Errorf("Ordinal(%q, %v) = %v, want other", lang, n, got)
			}
		}
	}
}

func TestRegional(t *testing.T) {
	for _, c := range []struct {
		name     string
		locale   string
		settings core.LocaleSettings
		want     i18n.RegionalSettings
	}{
		{
			name:     "preserves script on zh-Hant-TW with US region",
			locale:   "zh-Hant-TW",
			settings: core.LocaleSettings{Region: "US"},
			want:     i18n.RegionalSettings{FirstDayOfWeek: 7, HourCycle: "h12", MeasurementSystem: "us", TemperatureUnit: "fahrenheit"},
		},
		{
			name:     "handles underscore locale en_US with GB region",
			locale:   "en_US",
			settings: core.LocaleSettings{Region: "GB"},
			want:     i18n.RegionalSettings{FirstDayOfWeek: 1, HourCycle: "h23", MeasurementSystem: "uk", TemperatureUnit: "celsius"},
		},
		{
			name:     "preserves unicode extensions when replacing region",
			locale:   "en-US-u-fw-mon-mu-celsius",
			settings: core.LocaleSettings{Region: "US"},
			want:     i18n.RegionalSettings{FirstDayOfWeek: 1, HourCycle: "h12", MeasurementSystem: "us", TemperatureUnit: "celsius"},
		},
		{
			name:     "malformed locale falls back to und with region",
			locale:   "not a tag!",
			settings: core.LocaleSettings{Region: "GB"},
			want:     i18n.RegionalSettings{FirstDayOfWeek: 1, HourCycle: "h23", MeasurementSystem: "uk", TemperatureUnit: "celsius"},
		},
	} {
		t.Run(c.name, func(t *testing.T) {
			var got i18n.RegionalSettings
			nsgotest.Start(t, func(cx *core.Scope) core.Node {
				got = i18n.Regional(cx)
				return core.View{}
			}, nsgotest.Environment(core.Environment{Locale: c.locale, LocaleSettings: c.settings}))
			if got != c.want {
				t.Errorf("Regional(locale=%q, settings=%+v) = %+v, want %+v", c.locale, c.settings, got, c.want)
			}
		})
	}
}

func TestFormat(t *testing.T) {
	day := time.Date(2026, 1, 5, 13, 7, 0, 0, time.UTC)
	for _, c := range []struct{ got, want string }{
		{i18n.FormatNumber("en", 1234.5), "1,234.5"},
		{i18n.FormatNumber("de", 1234.5), "1.234,5"},
		{i18n.FormatNumber("en", 1.0004), "1"},
		{i18n.FormatInteger("en", 1234.4), "1,234"},
		{i18n.FormatPercent("en", 0.25), "25%"},
		{i18n.FormatNumber("fr", 1234567), "1\u202f234\u202f567"},
		{i18n.FormatNumber("ar-EG", 1234.5), "١٬٢٣٤٫٥"},
		{i18n.FormatNumber("ar-EG", -1234.5), "\u061c-١٬٢٣٤٫٥"},
		{i18n.FormatPercent("ar-EG", 0.25), "٢٥٪\u061c"},
		{i18n.FormatNumber("ar", -2), "\u200e-2"},
		{i18n.FormatNumber("fa", 1234.5), "۱٬۲۳۴٫۵"},
		{i18n.FormatNumber("sv", -2), "−2"},
		{i18n.FormatNumber("sv", -0.0001), "0"},
		{i18n.FormatNumber("es", 1234), "1234"},
		{i18n.FormatNumber("es", 12345), "12.345"},
		{i18n.FormatNumber("hi", 12345678), "1,23,45,678"},
		{i18n.FormatNumber("en-IN", 12345678.9), "1,23,45,678.9"},
		{i18n.FormatNumber("bn", 1234), "১,২৩৪"},
		{i18n.FormatPercent("tr", -0.25), "-%25"},
		{i18n.FormatPercent("de", 0.25), "25\u00a0%"},
		{i18n.FormatNumber("de-CH", 1234.5), "1'234.5"},
		{i18n.FormatNumber("en", math.Inf(-1)), "-∞"},
		{i18n.FormatNumber("en", math.NaN()), "NaN"},
		{i18n.FormatNumberSkeleton("en", 1234.5, "group-off"), "1234.5"},
		{i18n.FormatNumberSkeleton("en", 1.5, ".00"), "1.50"},
		{i18n.FormatDate("en", day, i18n.DateOptions{Date: i18n.MediumStyle}), "Jan 5, 2026"},
		{i18n.FormatDate("de", day, i18n.DateOptions{Date: i18n.ShortStyle, Time: i18n.ShortStyle}), "05.01.26, 13:07"},
		{i18n.FormatDate("zh-Hans", day, i18n.DateOptions{Skeleton: "yMMMd"}), "2026年1月5日"},
		{i18n.FormatDate("en", day, i18n.DateOptions{Skeleton: "jm"}), "1:07 PM"},
	} {
		if c.got != c.want {
			t.Errorf("got %q, want %q", c.got, c.want)
		}
	}
}

func TestLanguage(t *testing.T) {
	var lang func() string
	app := func(cx *core.Scope) core.Node {
		lang = func() string { return i18n.Language(cx) }
		return core.Text{TestID: "lang", ContentFunc: lang}
	}
	a := nsgotest.Start(t, app, nsgotest.Environment(core.Environment{Locale: "zh-TW"}))
	if got := lang(); got != "en" {
		t.Errorf("without an app catalog: %q, want en", got)
	}
	i18n.SetApp(i18n.NewCatalog("en", "zh-Hant"))
	defer i18n.SetApp(nil)
	a.SetEnvironment(core.Environment{Locale: "zh-HK"})
	if got := a.Find("id:lang").Text; got != "zh-Hant" {
		t.Errorf("zh-HK shows %q, want zh-Hant", got)
	}
	a.SetEnvironment(core.Environment{Locale: "fr"})
	if got := a.Find("id:lang").Text; got != "en" {
		t.Errorf("fr shows %q, want en", got)
	}
}

// Times take the hour cycle the user set, where they set one.
func TestWithHourCycle(t *testing.T) {
	at := time.Date(2026, 1, 5, 13, 7, 0, 0, time.UTC)
	for _, c := range []struct {
		settings core.LocaleSettings
		want     string
	}{
		{core.LocaleSettings{}, "1:07 PM"},
		{core.LocaleSettings{HourCycle: "h23"}, "13:07"},
	} {
		var got string
		nsgotest.Start(t, func(cx *core.Scope) core.Node {
			got = i18n.FormatDate(i18n.WithHourCycle(cx, "en"), at, i18n.DateOptions{Time: i18n.ShortStyle})
			return core.View{}
		}, nsgotest.Environment(core.Environment{Locale: "en-US", LocaleSettings: c.settings}))
		if got != c.want {
			t.Errorf("with %+v: %q, want %q", c.settings, got, c.want)
		}
	}
	if got := i18n.WithHourCycle(nil, "en-u-hc-h12"); got != "en-u-hc-h12" {
		t.Errorf("a tag with its own extension became %q", got)
	}
}
