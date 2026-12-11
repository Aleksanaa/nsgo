package icu

import (
	"testing"
	"unicode/utf16"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

func utf16Slice(s string, start, end int) string {
	u := utf16.Encode([]rune(s))
	return string(utf16.Decode(u[start:end]))
}

func TestWordRangeDictionary(t *testing.T) {
	if !loaded() {
		t.Skip("no ICU on this system")
	}
	zh := "我们明天去北京大学吃饭"
	for _, tc := range []struct {
		off  int
		want string
	}{
		{0, "我们"},
		{2, "明天"},
		{5, "北京"},
	} {
		s, e := WordRange(zh, tc.off)
		if got := utf16Slice(zh, s, e); got != tc.want {
			t.Errorf("WordRange(%q, %d) = %q, want %q", zh, tc.off, got, tc.want)
		}
	}

	mixed := "调试NSGo输入框"
	s, e := WordRange(mixed, 3)
	if got := utf16Slice(mixed, s, e); got != "NSGo" {
		t.Errorf("WordRange(%q, 3) = %q, want NSGo", mixed, got)
	}

	// The hard boundaries and code splits of driver.WordRange stay.
	for _, tc := range []struct {
		text string
		off  int
		want string
	}{
		{"https://git.demo.io/org/sample-tool", 12, "demo"},
		{"don't stop", 2, "don't"},
		{"pi=3.14", 4, "3.14"},
		{"hello ￼ world", 6, "￼"},
	} {
		a, b := WordRange(tc.text, tc.off)
		if got := utf16Slice(tc.text, a, b); got != tc.want {
			t.Errorf("WordRange(%q, %d) = %q, want %q", tc.text, tc.off, got, tc.want)
		}
	}

	if got, fallback := NextWord(zh, 0, 1), driver.NextWord(zh, 0, 1); got != 2 || got == fallback {
		t.Errorf("NextWord(%q, 0, +1) = %d (fallback %d), want 2", zh, got, fallback)
	}
	if got := NextWord(zh, 4, -1); got != 2 {
		t.Errorf("NextWord(%q, 4, -1) = %d, want 2", zh, got)
	}
}

func TestWordRangeAndNextWordFallbackAndBounds(t *testing.T) {
	for _, tc := range []struct {
		text string
		off  int
		want string
	}{
		{"hello world", 1, "hello"},
		{"https://git.demo.io/org/sample-tool", 12, "demo"},
		{"don't stop", 2, "don't"},
		{"pi=3.14", 4, "3.14"},
		{"hello \ufffc world", 6, "\ufffc"},
	} {
		s, e := WordRange(tc.text, tc.off)
		if got := utf16Slice(tc.text, s, e); got != tc.want {
			t.Errorf("WordRange(%q, %d) = %q, want %q", tc.text, tc.off, got, tc.want)
		}
	}
	if s, e := WordRange("", 0); s != 0 || e != 0 {
		t.Errorf("WordRange empty = (%d, %d), want (0, 0)", s, e)
	}
	if got := NextWord("one two", 0, 1); got != 3 {
		t.Errorf("NextWord(\"one two\", 0, +1) = %d, want 3", got)
	}
	if got := NextWord("one two", 7, -1); got != 4 {
		t.Errorf("NextWord(\"one two\", 7, -1) = %d, want 4", got)
	}
}
