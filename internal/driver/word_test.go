package driver

import (
	"slices"
	"testing"
)

func sliceUTF16(s string, start, end int) string {
	return s[byteOffset(s, start):byteOffset(s, end)]
}

func TestWordRangeFallbackCases(t *testing.T) {
	tests := []struct {
		name   string
		text   string
		offset int
		want   string
	}{
		{"english middle", "hello world", 1, "hello"},
		{"english space", "hello world", 5, " "},
		{"multi horizontal space", "a \t b", 1, " \t "},
		{"mixed cjk english on latin", "调试NSGo输入框", 3, "NSGo"},
		{"mixed cjk english on han", "调试NSGo输入框", 0, "调"},
		{"contraction", "don't stop", 2, "don't"},
		{"curly contraction", "it’s fine", 1, "it’s"},
		{"decimal", "pi=3.14!", 4, "3.14"},
		{"version", "v0.4.0", 2, "v0.4.0"},
		{"time splits colon", "at 12:30pm", 4, "12"},
		{"thousands", "1,000 items", 2, "1,000"},
		{"underscore identifier", "foo_bar_1 baz", 4, "foo_bar_1"},
		{"domain splits dot", "git.demo.io", 5, "demo"},
		{"domain dot itself", "git.demo.io", 3, "."},
		{"filename splits dot", "composer_rich.go", 3, "composer_rich"},
		{"filename ext", "composer_rich.go", 14, "go"},
		{"url host part", "https://git.demo.io/org/sample-tool", 12, "demo"},
		{"url scheme", "https://git.demo.io/org/sample-tool", 1, "https"},
		{"url colon", "https://git.demo.io/org/sample-tool", 5, ":"},
		{"colon between letters", "foo:bar", 1, "foo"},
		{"colon between letters right", "foo:bar", 5, "bar"},
		{"skill scheme", "skill://github", 0, "skill"},
		{"skill name", "skill://github", 10, "github"},
		{"hyphen splits", "hello-world", 2, "hello"},
		{"emoji surrogate", "a😀b", 1, "😀"},
		{"emoji mid surrogate snaps", "a😀b", 2, "😀"},
		{"zwj emoji cluster", "x👨‍👩‍👧‍👦y", 1, "👨‍👩‍👧‍👦"},
		{"attachment alone", "hello ￼ world", 6, "￼"},
		{"word before attachment", "hello￼world", 3, "hello"},
		{"word after attachment", "hello￼world", 7, "world"},
		{"line end selects last word", "abc\ndef", 3, "abc"},
		{"empty line returns empty", "abc\n\ndef", 4, ""},
		{"trailing punct at end", "hello.", 6, "."},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			s, e := WordRange(tc.text, tc.offset)
			if got := sliceUTF16(tc.text, s, e); got != tc.want {
				t.Errorf("WordRange(%q, %d) = [%d,%d) %q, want %q", tc.text, tc.offset, s, e, got, tc.want)
			}
		})
	}
}

func TestNextWordFallbackCases(t *testing.T) {
	t.Run("standalone underscores", func(t *testing.T) {
		if got := NextWord("a ___ b", 1, 1); got != 5 {
			t.Fatalf("forward = %d, want 5", got)
		}
		if got := NextWord("a ___ b", 6, -1); got != 2 {
			t.Fatalf("backward = %d, want 2", got)
		}
	})

	t.Run("stops at each emoji", func(t *testing.T) {
		text := "a😀b x👨‍👩‍👧‍👦y 🇨🇳测试👍🏽赞"
		var fwd []int
		for off := 0; off < utf16Len(text); {
			next := NextWord(text, off, 1)
			if next <= off {
				t.Fatalf("stuck forward at %d", off)
			}
			fwd = append(fwd, next)
			off = next
		}
		want := []int{1, 3, 4, 6, 17, 18, 23, 24, 25, 29, 30}
		if !slices.Equal(fwd, want) {
			t.Fatalf("forward = %v, want %v", fwd, want)
		}
		if got := NextWord("hello 😀🎉", 10, -1); got != 8 {
			t.Fatalf("backward = %d, want 8", got)
		}
	})

	t.Run("invalid tokens fall back", func(t *testing.T) {
		bad := func(segment string, yield func(start, end int) bool) bool {
			yield(2, 1)
			return true
		}
		if got := NextWordWith("one two", 0, 1, bad); got != 3 {
			t.Fatalf("forward = %d, want 3", got)
		}
	})

	t.Run("forward and backward across code and url", func(t *testing.T) {
		text := "git.demo.io 3.14"
		var fwd []int
		for off := 0; off < utf16Len(text); {
			next := NextWord(text, off, 1)
			if next <= off {
				t.Fatalf("stuck forward at %d", off)
			}
			fwd = append(fwd, next)
			off = next
		}
		// "git" (3), "demo" (8), "do" (11), "3.14" (16)
		if want := []int{3, 8, 11, 16}; !slices.Equal(fwd, want) {
			t.Fatalf("forward stops = %v, want %v", fwd, want)
		}

		var back []int
		for off := utf16Len(text); off > 0; {
			prev := NextWord(text, off, -1)
			if prev >= off {
				t.Fatalf("stuck backward at %d", off)
			}
			back = append(back, prev)
			off = prev
		}
		// "3.14" (12), "do" (9), "demo" (4), "git" (0)
		if want := []int{12, 9, 4, 0}; !slices.Equal(back, want) {
			t.Fatalf("backward stops = %v, want %v", back, want)
		}
	})

	t.Run("attachment is an atomic word", func(t *testing.T) {
		text := "hello ￼ world"
		if got := NextWord(text, 5, 1); got != 7 {
			t.Fatalf("forward over atom = %d, want 7", got)
		}
		if got := NextWord(text, 8, -1); got != 6 {
			t.Fatalf("backward onto atom = %d, want 6", got)
		}
		if got := NextWord(text, 6, -1); got != 0 {
			t.Fatalf("backward before atom = %d, want 0", got)
		}
	})
}

type mockCJKBreaker struct{}

func (mockCJKBreaker) tokens(seg string) [][2]int {
	if seg == "调试NSGo输入框" {
		return [][2]int{{0, 2}, {2, 6}, {6, 9}}
	}
	if seg == "调试git.demo.io框" {
		// Simulates CFStringTokenizer returning git.demo.io as one UAX #29 token;
		// WordRangeWith / NextWordWith must still split '.' between letters.
		return [][2]int{{0, 2}, {2, 13}, {13, 14}}
	}
	return nil
}

func (b mockCJKBreaker) WordRange(text string, offset int) (int, int) {
	return WordRangeWith(text, offset, func(seg string, local int) (int, int, bool) {
		for _, tok := range b.tokens(seg) {
			if local >= tok[0] && local < tok[1] {
				return tok[0], tok[1], true
			}
		}
		return 0, 0, false
	})
}

func (b mockCJKBreaker) NextWord(text string, offset int, dir int) int {
	return NextWordWith(text, offset, dir, func(seg string, yield func(int, int) bool) bool {
		toks := b.tokens(seg)
		if len(toks) == 0 {
			return false
		}
		for _, tok := range toks {
			if !yield(tok[0], tok[1]) {
				break
			}
		}
		return true
	})
}

type fakeTextsWithBreaker struct {
	*fakeTexts
	mockCJKBreaker
}

func TestWordBreakerIntegration(t *testing.T) {
	var b mockCJKBreaker
	text := "调试NSGo输入框"
	for _, tc := range []struct {
		off  int
		want string
	}{
		{0, "调试"},
		{1, "调试"},
		{2, "NSGo"},
		{5, "NSGo"},
		{6, "输入框"},
		{8, "输入框"},
	} {
		s, e := b.WordRange(text, tc.off)
		if got := sliceUTF16(text, s, e); got != tc.want {
			t.Errorf("breaker WordRange(%d) = %q, want %q", tc.off, got, tc.want)
		}
	}

	// Code/domain refinement applies on top of platform tokens too.
	s, e := b.WordRange("调试git.demo.io框", 7)
	if got := sliceUTF16("调试git.demo.io框", s, e); got != "demo" {
		t.Errorf("refined platform domain token = %q, want demo", got)
	}

	// NextWord respects dictionary tokens.
	if got := b.NextWord(text, 0, 1); got != 2 {
		t.Fatalf("NextWord(0, +1) = %d, want 2", got)
	}
	if got := b.NextWord(text, 2, 1); got != 6 {
		t.Fatalf("NextWord(2, +1) = %d, want 6", got)
	}
	if got := b.NextWord(text, 9, -1); got != 6 {
		t.Fatalf("NextWord(9, -1) = %d, want 6", got)
	}

	// SelectionModel delegates double-click word selection to SelectionTexts.(WordBreaker).
	texts := fakeTextsWithBreaker{fakeTexts: newFake("调试NSGo输入框", frame{0, 0, 200, 20})}
	var m SelectionModel
	m.Press(texts, at(1, 5), 2, false)
	wantText(t, &m, texts, "调试")
	m.Press(texts, at(55, 5), 2, false)
	wantText(t, &m, texts, "输入框")
}
