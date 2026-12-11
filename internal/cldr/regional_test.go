package cldr

import (
	"testing"
	"time"
)

func TestRegionalOf(t *testing.T) {
	for _, c := range []struct {
		locale string
		want   Regional
	}{
		{"en-US", Regional{7, "h12", "us", "fahrenheit"}},
		{"en-GB", Regional{1, "h23", "uk", "celsius"}},
		{"de-DE", Regional{1, "h23", "metric", "celsius"}},
		{"ar-EG", Regional{6, "h12", "metric", "celsius"}},
		{"en-US-u-fw-mon-hc-h23-ms-metric-mu-celsius", Regional{1, "h23", "metric", "celsius"}},
		{"de-DE-u-mu-fahrenhe", Regional{1, "h23", "metric", "fahrenheit"}},
		{"zh", Regional{1, "h23", "metric", "celsius"}},
		{"zh-TW", Regional{7, "h12", "metric", "celsius"}},
		{"is", Regional{7, "h23", "metric", "celsius"}},
		{"ar-AE", Regional{1, "h12", "metric", "celsius"}},
		{"dv", Regional{5, "h12", "metric", "celsius"}},
	} {
		if got := RegionalOf(c.locale); got != c.want {
			t.Errorf("RegionalOf(%q) = %+v, want %+v", c.locale, got, c.want)
		}
	}
}

// Likely scripts and regions come from CLDR's likelySubtags, for
// languages without data of their own too.
func TestLikely(t *testing.T) {
	for _, c := range []struct{ lang, sub, script, region string }{
		{"zh", "", "Hans", "CN"},
		{"zh", "HK", "Hant", "HK"},
		{"zh", "Hant", "Hant", "TW"},
		{"sr", "ME", "Latn", "ME"},
		{"sr", "Latn", "Cyrl", "RS"},
		{"lb", "", "Latn", "LU"},
		{"xx", "", "Latn", ""},
	} {
		if got := LikelyScript(c.lang, c.sub); got != c.script {
			t.Errorf("LikelyScript(%q, %q) = %q, want %q", c.lang, c.sub, got, c.script)
		}
		if got := LikelyRegion(c.lang, c.sub); got != c.region {
			t.Errorf("LikelyRegion(%q, %q) = %q, want %q", c.lang, c.sub, got, c.region)
		}
	}
}

// A -u-hc- in the locale sets the hours of styles and skeletons.
func TestFormatDateTakesTheHourCycle(t *testing.T) {
	at := time.Date(2026, 1, 5, 13, 7, 0, 0, time.UTC)
	for _, c := range []struct {
		locale string
		o      DateOptions
		want   string
	}{
		{"en-US", DateOptions{Time: ShortStyle}, "1:07 PM"},
		{"en-US-u-hc-h23", DateOptions{Time: ShortStyle}, "13:07"},
		{"en-US-u-hc-h23", DateOptions{Skeleton: "jm"}, "13:07"},
		{"de-DE-u-hc-h12", DateOptions{Time: ShortStyle}, "1:07 PM"},
		{"de-DE-u-hc-h12", DateOptions{Skeleton: "jm"}, "1:07 PM"},
	} {
		if got := FormatDate(c.locale, at, c.o); got != c.want {
			t.Errorf("FormatDate(%q, %+v) = %q, want %q", c.locale, c.o, got, c.want)
		}
	}
}

// The day period goes where the language writes it: before the hours in
// Chinese and Korean, after them elsewhere, and leaves with its spaces.
func TestHourCyclesAcrossLanguages(t *testing.T) {
	at := time.Date(2026, 1, 5, 9, 7, 0, 0, time.UTC)
	for _, c := range []struct {
		locale string
		o      DateOptions
		want   string
	}{
		{"zh-CN-u-hc-h12", DateOptions{Skeleton: "jm"}, "上午9:07"},
		{"ko-KR-u-hc-h23", DateOptions{Time: ShortStyle}, "09:07"},
		{"ja-JP-u-hc-h12", DateOptions{Skeleton: "jm"}, "午前9:07"},
		{"en-US-u-hc-h23", DateOptions{Date: ShortStyle, Time: ShortStyle}, "1/5/26, 09:07"},
	} {
		if got := FormatDate(c.locale, at, c.o); got != c.want {
			t.Errorf("FormatDate(%q, %+v) = %q, want %q", c.locale, c.o, got, c.want)
		}
	}
	// A cycle the language already reads changes nothing.
	if a, b := FormatDate("zh-CN-u-hc-h23", at, DateOptions{Skeleton: "jm"}), FormatDate("zh-CN", at, DateOptions{Skeleton: "jm"}); a != b {
		t.Errorf("zh-CN in its own cycle wrote %q, not %q", a, b)
	}
}

func TestHourOf(t *testing.T) {
	for _, c := range []struct {
		locale string
		want   byte
	}{
		{"en-US-u-ca-gregory-x-hc-h23", 0},
		{"en-US-x-hc-h23", 0},
		{"en-US-x-u-hc-h23", 0},
		{"en-US-u-hc-h23", 'H'},
		{"en_US_u_hc_h23", 'H'},
		{"en-US-u-ca-gregory-hc-h12-x-hc-h23", 'h'},
		{"en-US-u-hc-h11", 'K'},
		{"en-US-u-hc-h24", 'k'},
		{"en-US", 0},
		{"", 0},
	} {
		if got := hourOf(c.locale); got != c.want {
			t.Errorf("hourOf(%q) = %q, want %q", c.locale, got, c.want)
		}
	}
	at := time.Date(2026, 1, 5, 13, 7, 0, 0, time.UTC)
	if got := FormatDate("en-US-u-ca-gregory-x-hc-h23", at, DateOptions{Time: ShortStyle}); got != "1:07 PM" {
		t.Errorf("FormatDate with private-use -x-hc-h23 = %q, want %q", got, "1:07 PM")
	}
}

func TestTagString(t *testing.T) {
	for _, c := range []struct {
		in, region, want string
	}{
		{"zh-Hant-TW", "US", "zh-Hant-US"},
		{"en_US", "GB", "en-GB"},
		{"en-US-u-fw-mon-mu-celsius", "GB", "en-GB-u-fw-mon-mu-celsius"},
		{"zh_Hant_TW_u_hc_h23", "US", "zh-Hant-US-u-hc-h23"},
	} {
		tag, ok := ParseTag(c.in)
		if !ok {
			t.Fatalf("ParseTag(%q) failed", c.in)
		}
		tag.Region = c.region
		if got := tag.String(); got != c.want {
			t.Errorf("Tag(%q with Region=%q).String() = %q, want %q", c.in, c.region, got, c.want)
		}
	}
}
