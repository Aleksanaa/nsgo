// Package editsink shares the hidden-input sink kernel used by base editors
// that draw their own text behind an invisible native core.Input (such as
// base/richeditor and base.TokenInput).
package editsink

import (
	"strings"
	"unicode/utf8"

	"github.com/nsgo-dev/nsgo/core"
)

// Break and Atom are the single UTF-16 placeholders substituted into single-line
// hidden sinks for line breaks and inline object replacement characters.
const (
	Break = "\u2029"
	Atom  = "\u2063"
)

var (
	defaultReplacer = strings.NewReplacer("\n", Break, "\r", Break, "\ufffc", Atom)
	windowsReplacer = strings.NewReplacer("\n", " ", "\r", " ", "\u2028", " ", "\u2029", " ", "\v", " ", "\ufffc", Atom)
)

// Replacer returns the paragraph separator and sanitizer for os. Single-line
// Windows RichEdit truncates at paragraph and line separators, so Windows uses
// a plain space of equal UTF-16 width.
func Replacer(os core.OS) (separator string, replacer *strings.Replacer) {
	if os == core.OSWindows {
		return " ", windowsReplacer
	}
	return Break, defaultReplacer
}

// Sanitize converts s into a single-line sink string preserving UTF-16 offsets
// 1:1 with s.
func Sanitize(s string, os core.OS) string {
	_, r := Replacer(os)
	return r.Replace(s)
}

// NormalizeRange returns r with Start <= End.
func NormalizeRange(r core.TextRange) core.TextRange {
	return core.TextRange{Start: min(r.Start, r.End), End: max(r.Start, r.End)}
}

// ShouldForwardBackspace reports whether a software keyboard Backspace press on
// the hidden sink deletes nothing inside the sink and should be forwarded to
// the document instead: no active composition and an empty selection at the
// sink's start.
func ShouldForwardBackspace(key, composing string, sel core.TextRange) bool {
	return key == "Backspace" && composing == "" && sel == (core.TextRange{})
}

// Edit describes the minimal rune-aligned diff from held to text anchored at
// the prior native caret position.
type Edit struct {
	// Start is the byte offset in held and text where the changed span begins.
	Start int
	// End is the number of unchanged trailing bytes shared by held and text.
	End int
	// Removed is held[Start : len(held)-End].
	Removed string
	// Added is text[Start : len(text)-End].
	Added string
	// Caret is the resulting UTF-16 caret offset in text (at len(text)-End).
	Caret int
}

// Diff computes the minimal rune-aligned change turning held into text, capping
// the shared prefix at caretUTF16 so repeated characters anchor at the native
// caret.
func Diff(held, text string, caretUTF16 int) Edit {
	limit := min(len(held), len(text), core.UTF16Offset(held, caretUTF16))
	start := 0
	for start < limit && held[start] == text[start] {
		start++
	}
	for start > 0 && ((start < len(held) && !utf8.RuneStart(held[start])) || (start < len(text) && !utf8.RuneStart(text[start]))) {
		start--
	}
	end := 0
	for end < min(len(held), len(text))-start && held[len(held)-1-end] == text[len(text)-1-end] {
		end++
	}
	for end > 0 && (!utf8.RuneStart(held[len(held)-end]) || !utf8.RuneStart(text[len(text)-end])) {
		end--
	}
	return Edit{
		Start:   start,
		End:     end,
		Removed: held[start : len(held)-end],
		Added:   text[start : len(text)-end],
		Caret:   core.UTF16Len(text[:len(text)-end]),
	}
}
