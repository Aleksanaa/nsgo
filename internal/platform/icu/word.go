// Package icu breaks words with the system's ICU, whose dictionary segments
// Chinese and Japanese into words, for the backends with no tokenizer of
// their own: Windows' icu.dll and Linux's libicuuc. Without ICU, words follow
// Unicode word boundaries.
package icu

import (
	"math"
	"runtime"
	"sync"
	"unicode/utf16"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

// UBRK_WORD in ICU's ubrk.h.
const ubrkWord = 1

// ICU's word break iterator, set by load when the system has ICU.
var (
	ubrkOpen      func(kind int32, locale *byte, text *uint16, length int32, status *int32) uintptr
	ubrkClose     func(bi uintptr)
	ubrkFirst     func(bi uintptr) int32
	ubrkNext      func(bi uintptr) int32
	ubrkFollowing func(bi uintptr, offset int32) int32
	ubrkPreceding func(bi uintptr, offset int32) int32
)

var loaded = sync.OnceValue(load)

// WordRange returns the UTF-16 range [start, end) of the word at offset in
// text by ICU's word break iterator, keeping the hard boundaries and the
// code punctuation splits of driver.WordRange.
func WordRange(text string, offset int) (int, int) {
	return driver.WordRangeWith(text, offset, tokenAt)
}

// NextWord returns the UTF-16 offset of the next word boundary from offset in
// direction dir (< 0 backward, > 0 forward) by ICU's word break iterator.
func NextWord(text string, offset int, dir int) int {
	return driver.NextWordWith(text, offset, dir, eachToken)
}

func tokenAt(segment string, localUTF16 int) (int, int, bool) {
	start, end, ok := 0, 0, false
	withIterator(segment, func(bi uintptr, n int32) {
		if localUTF16 < 0 || int32(localUTF16) >= n {
			return
		}
		end = int(ubrkFollowing(bi, int32(localUTF16)))
		if end <= localUTF16 || end > int(n) {
			return
		}
		start = int(ubrkPreceding(bi, int32(end)))
		ok = start >= 0 && start <= localUTF16
	})
	return start, end, ok
}

func eachToken(segment string, yield func(start, end int) bool) bool {
	seen := false
	withIterator(segment, func(bi uintptr, n int32) {
		at := ubrkFirst(bi)
		for at >= 0 {
			next := ubrkNext(bi)
			if next <= at || next > n {
				return
			}
			seen = true
			if !yield(int(at), int(next)) {
				return
			}
			at = next
		}
	})
	return seen
}

// withIterator runs f with a word break iterator over segment and its length
// in UTF-16 code units, unless ICU is missing or refuses the text.
func withIterator(segment string, f func(bi uintptr, n int32)) {
	if segment == "" || !loaded() {
		return
	}
	text := utf16.Encode([]rune(segment))
	if len(text) == 0 || len(text) > math.MaxInt32 {
		return
	}
	// The iterator keeps a pointer to the text until it is closed.
	var pin runtime.Pinner
	pin.Pin(&text[0])
	defer pin.Unpin()
	locale := []byte{0}
	var status int32
	bi := ubrkOpen(ubrkWord, &locale[0], &text[0], int32(len(text)), &status)
	if bi == 0 {
		return
	}
	defer ubrkClose(bi)
	// U_FAILURE: errors are positive, warnings negative.
	if status > 0 {
		return
	}
	f(bi, int32(len(text)))
}
