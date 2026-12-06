//go:build darwin

package apple

import (
	"testing"
	"unicode/utf16"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

func sliceUTF16Range(s string, start, end int) string {
	var bStart, bEnd int
	at := 0
	foundStart, foundEnd := false, false
	for i, r := range s {
		if !foundStart && at >= start {
			bStart, foundStart = i, true
		}
		if !foundEnd && at >= end {
			bEnd, foundEnd = i, true
			break
		}
		at += utf16.RuneLen(r)
	}
	if !foundStart {
		bStart = len(s)
	}
	if !foundEnd {
		bEnd = len(s)
	}
	return s[bStart:bEnd]
}

func TestWordRangeAppleTokenizer(t *testing.T) {
	// The dictionary takes a word of several characters, neither one character
	// nor the whole run; which words it finds is the system's.
	zh := "双击一个词会选中周围的一个词"
	s, e := WordRange(zh, 0)
	firstWordEnd := e
	if s != 0 || e < 2 || e >= len([]rune(zh)) {
		t.Errorf("Chinese word at 0 = %q, want a word of several characters", sliceUTF16Range(zh, s, e))
	}

	// Mixed CJK + English isolates English words without spaces.
	mixed := "调试NSGo输入框"
	s, e = WordRange(mixed, 3)
	if got := sliceUTF16Range(mixed, s, e); got != "NSGo" {
		t.Errorf("mixed CJK+English at 3 = %q, want NSGo", got)
	}

	// Domains, filenames, contractions, decimals and inline attachments follow AppKit rules.
	for _, tc := range []struct {
		text string
		off  int
		want string
	}{
		{"https://git.demo.io/org/sample-tool", 12, "demo"},
		{"composer_rich.go", 3, "composer_rich"},
		{"don't stop", 2, "don't"},
		{"pi=3.14", 4, "3.14"},
		{"hello ￼ world", 6, "￼"},
		{"a😀b", 1, "😀"},
	} {
		a, b := WordRange(tc.text, tc.off)
		if got := sliceUTF16Range(tc.text, a, b); got != tc.want {
			t.Errorf("WordRange(%q, %d) = %q, want %q", tc.text, tc.off, got, tc.want)
		}
	}

	end := NextWord(zh, 0, 1)
	if end != firstWordEnd || end <= driver.NextWord(zh, 0, 1) {
		t.Errorf("native forward Chinese boundary = %d, want first dictionary word ending after the fallback boundary", end)
	}
	if got := NextWord(zh, end, -1); got != 0 || got == driver.NextWord(zh, end, -1) {
		t.Errorf("native backward Chinese boundary = %d, want 0 (distinct from fallback)", got)
	}

	// NextWord stops where the script changes, whatever the dictionary splits.
	if got := NextWord(mixed, 0, 1); got < 1 || got > 2 {
		t.Errorf("NextWord(%q, 0, +1) = %d, want 1 or 2", mixed, got)
	}
	if got := NextWord(mixed, 2, 1); got != 6 {
		t.Errorf("NextWord(%q, 2, +1) = %d, want 6", mixed, got)
	}
	if got := NextWord(mixed, 6, -1); got != 2 {
		t.Errorf("NextWord(%q, 6, -1) = %d, want 2", mixed, got)
	}

	// NextWord stops at each emoji, as AppKit does.
	if got := NextWord("a😀b", 1, 1); got != 3 {
		t.Errorf("NextWord(%q, 1, +1) = %d, want 3", "a😀b", got)
	}
	if got := NextWord("hello 😀🎉", 10, -1); got != 8 {
		t.Errorf("NextWord(%q, 10, -1) = %d, want 8", "hello 😀🎉", got)
	}
}
