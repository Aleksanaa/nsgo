//go:build darwin

package apple

import (
	"github.com/ebitengine/purego"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

const cfStringTokenizerUnitWordBoundary = 4

var (
	cfStringGetLength             func(str uintptr) int
	cfStringTokenizerCreate       func(alloc, str uintptr, loc, length int, options, locale uintptr) uintptr
	cfStringTokenizerGoToIndex    func(tok uintptr, index int) uintptr
	cfStringTokenizerAdvance      func(tok uintptr) uintptr
	cfStringTokenizerCurrentRange func(tok uintptr) cfRange
)

func loadWord(cf uintptr) {
	reg := purego.RegisterLibFunc
	reg(&cfStringGetLength, cf, "CFStringGetLength")
	reg(&cfStringTokenizerCreate, cf, "CFStringTokenizerCreate")
	reg(&cfStringTokenizerGoToIndex, cf, "CFStringTokenizerGoToTokenAtIndex")
	reg(&cfStringTokenizerAdvance, cf, "CFStringTokenizerAdvanceToNextToken")
	reg(&cfStringTokenizerCurrentRange, cf, "CFStringTokenizerGetCurrentTokenRange")
}

// WordRange returns the UTF-16 word range at offset in text using Apple's
// CoreFoundation CFStringTokenizer (system CJK/locale word dictionary),
// preserving hard boundaries on line breaks and inline attachments and
// AppKit-style splitting of '.' and ':' outside digit pairs.
func WordRange(text string, offset int) (int, int) {
	return driver.WordRangeWith(text, offset, cfTokenAt)
}

// NextWord returns the UTF-16 offset of the next word boundary from offset in
// direction dir (< 0 backward, > 0 forward) using CFStringTokenizer.
func NextWord(text string, offset int, dir int) int {
	return driver.NextWordWith(text, offset, dir, cfEachToken)
}

// WordRange implements driver.WordBreaker.
func (TextEngine) WordRange(text string, offset int) (int, int) {
	return WordRange(text, offset)
}

// NextWord implements driver.WordBreaker.
func (TextEngine) NextWord(text string, offset int, dir int) int {
	return NextWord(text, offset, dir)
}

// cfTokenAt and cfEachToken report no tokens for a segment CoreFoundation
// cannot hold (invalid UTF-8 makes no CFString), which WordRangeWith and
// NextWordWith then split by UAX #29.
func cfTokenAt(segment string, localUTF16 int) (int, int, bool) {
	if segment == "" {
		return 0, 0, false
	}
	str := CFString(segment)
	if str == 0 {
		return 0, 0, false
	}
	defer Release(str)
	n := cfStringGetLength(str)
	if localUTF16 < 0 || localUTF16 >= n {
		return 0, 0, false
	}
	tok := cfStringTokenizerCreate(0, str, 0, n, cfStringTokenizerUnitWordBoundary, 0)
	if tok == 0 {
		return 0, 0, false
	}
	defer Release(tok)
	cfStringTokenizerGoToIndex(tok, localUTF16)
	r := cfStringTokenizerCurrentRange(tok)
	if r.Location < 0 || r.Length <= 0 || r.Location+r.Length > n {
		return 0, 0, false
	}
	return r.Location, r.Location + r.Length, true
}

func cfEachToken(segment string, yield func(start, end int) bool) bool {
	if segment == "" {
		return false
	}
	str := CFString(segment)
	if str == 0 {
		return false
	}
	defer Release(str)
	n := cfStringGetLength(str)
	if n <= 0 {
		return false
	}
	tok := cfStringTokenizerCreate(0, str, 0, n, cfStringTokenizerUnitWordBoundary, 0)
	if tok == 0 {
		return false
	}
	defer Release(tok)
	seen := false
	for cfStringTokenizerAdvance(tok) != 0 {
		r := cfStringTokenizerCurrentRange(tok)
		if r.Location < 0 || r.Length <= 0 || r.Location+r.Length > n {
			break
		}
		seen = true
		if !yield(r.Location, r.Location+r.Length) {
			break
		}
	}
	return seen
}
