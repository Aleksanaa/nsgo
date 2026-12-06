package driver

import (
	"slices"
	"unicode"
	"unicode/utf16"
	"unicode/utf8"

	"github.com/clipperhouse/uax29/v2/words"
)

// WordBreaker splits text into word ranges at UTF-16 code-unit offsets.
// Platforms with a system dictionary (such as Apple's CFStringTokenizer)
// implement it to provide native CJK and locale-aware word boundaries;
// callers fall back to WordRange and NextWord when no platform breaker is present.
type WordBreaker interface {
	// WordRange returns the UTF-16 range [start, end) of the word at offset.
	WordRange(text string, offset int) (start, end int)
	// NextWord returns the UTF-16 offset of the next word boundary from offset
	// going forward (dir > 0) or backward (dir < 0).
	NextWord(text string, offset int, dir int) int
}

// WordRange returns the UTF-16 range [start, end) of the word at offset in text
// using Unicode UAX #29 word boundaries refined for code/URL punctuation and
// inline attachment boundaries.
func WordRange(text string, offset int) (int, int) {
	return WordRangeWith(text, offset, uax29TokenAt)
}

// NextWord returns the UTF-16 offset of the next word boundary from offset in
// direction dir (< 0 backward, > 0 forward) using Unicode UAX #29 word boundaries.
func NextWord(text string, offset int, dir int) int {
	return NextWordWith(text, offset, dir, uax29EachToken)
}

// WordRangeWith resolves the word at UTF-16 offset in text using tokenAt to
// tokenize a single non-empty segment free of line breaks and attachment runes.
// If tokenAt returns ok == false or an invalid range, it falls back to UAX #29.
func WordRangeWith(text string, offset int, tokenAt func(segment string, localUTF16 int) (start, end int, ok bool)) (int, int) {
	total := utf16Len(text)
	if total == 0 {
		return 0, 0
	}
	offset = snap(text, min(max(offset, 0), total))
	b := byteOffset(text, offset)

	// At a line's or the text's end: probe the character before, unless the line is empty.
	if b >= len(text) || isLineBreak(firstRune(text[b:])) {
		if b == 0 {
			return offset, offset
		}
		prev, sz := utf8.DecodeLastRuneInString(text[:b])
		if isLineBreak(prev) {
			return offset, offset
		}
		b -= sz
		offset -= utf16.RuneLen(prev)
	}

	r, rSz := utf8.DecodeRuneInString(text[b:])
	if r == AttachmentRune {
		return offset, offset + 1
	}

	if isHorizontalSpace(r) {
		startB, startU := b, offset
		for startB > 0 {
			pr, psz := utf8.DecodeLastRuneInString(text[:startB])
			if !isHorizontalSpace(pr) {
				break
			}
			startB -= psz
			startU -= utf16.RuneLen(pr)
		}
		endB, endU := b+rSz, offset+utf16.RuneLen(r)
		for endB < len(text) {
			nr, nsz := utf8.DecodeRuneInString(text[endB:])
			if !isHorizontalSpace(nr) {
				break
			}
			endB += nsz
			endU += utf16.RuneLen(nr)
		}
		return startU, endU
	}

	// Isolate the enclosing segment bounded by line breaks and inline attachments.
	segStartB, segStartU := b, offset
	for segStartB > 0 {
		pr, psz := utf8.DecodeLastRuneInString(text[:segStartB])
		if isHardWordDelimiter(pr) {
			break
		}
		segStartB -= psz
		segStartU -= utf16.RuneLen(pr)
	}
	segEndB := b + rSz
	for segEndB < len(text) {
		nr, nsz := utf8.DecodeRuneInString(text[segEndB:])
		if isHardWordDelimiter(nr) {
			break
		}
		segEndB += nsz
	}

	segment := text[segStartB:segEndB]
	segUTF16 := utf16Len(segment)
	local := offset - segStartU

	var tokStart, tokEnd int
	var ok bool
	if tokenAt != nil {
		tokStart, tokEnd, ok = tokenAt(segment, local)
		if !ok || tokStart < 0 || tokEnd <= tokStart || tokEnd > segUTF16 || local < tokStart || local >= tokEnd {
			ok = false
		}
	}
	if !ok {
		tokStart, tokEnd, ok = uax29TokenAt(segment, local)
	}
	if !ok {
		return offset, offset + utf16.RuneLen(r)
	}

	subStart, subEnd := refineWordToken(segment, tokStart, tokEnd, local)
	return segStartU + subStart, segStartU + subEnd
}

// NextWordWith returns the UTF-16 offset of the next word boundary from offset
// going forward (dir > 0) or backward (dir < 0), using eachToken to yield
// nonoverlapping UTF-16 token ranges in order within each text segment.
func NextWordWith(text string, offset int, dir int, eachToken func(segment string, yield func(start, end int) bool) bool) int {
	total := utf16Len(text)
	if total == 0 {
		return 0
	}
	offset = snap(text, min(max(offset, 0), total))
	if dir == 0 {
		return offset
	}

	type chunk struct {
		startB, endB int
		startU, endU int
		atom         bool
	}
	var chunks []chunk
	b, u := 0, 0
	for b < len(text) {
		r, sz := utf8.DecodeRuneInString(text[b:])
		if isLineBreak(r) {
			b += sz
			u += utf16.RuneLen(r)
			continue
		}
		if r == AttachmentRune {
			chunks = append(chunks, chunk{startB: b, endB: b + sz, startU: u, endU: u + 1, atom: true})
			b += sz
			u++
			continue
		}
		sb, su := b, u
		for b < len(text) {
			nr, nsz := utf8.DecodeRuneInString(text[b:])
			if isHardWordDelimiter(nr) {
				break
			}
			b += nsz
			u += utf16.RuneLen(nr)
		}
		chunks = append(chunks, chunk{startB: sb, endB: b, startU: su, endU: u})
	}

	runTokens := func(segment string, yield func(start int, token string) bool) {
		spans := segmentTokens(segment, eachToken)
		b, u := 0, 0
		for _, sp := range spans {
			b += byteOffset(segment[b:], sp[0]-u)
			last := b + byteOffset(segment[b:], sp[1]-sp[0])
			token := segment[b:last]
			b, u = last, sp[1]
			if !yield(sp[0], token) {
				return
			}
		}
	}

	if dir > 0 {
		if offset >= total {
			return total
		}
		for _, c := range chunks {
			if c.endU <= offset {
				continue
			}
			if c.atom {
				return c.endU
			}
			segment := text[c.startB:c.endB]
			found := -1
			runTokens(segment, func(subU int, tok string) bool {
				splitCodePunct(tok, func(sb, se int) bool {
					part := tok[sb:se]
					partU := utf16Len(part)
					endU := c.startU + subU + partU
					subU += partU
					if endU <= offset {
						return true
					}
					if isWordToken(part) {
						found = endU
						return false
					}
					return true
				})
				return found < 0
			})
			if found >= 0 {
				return found
			}
		}
		return total
	}

	if offset <= 0 {
		return 0
	}
	for _, c := range slices.Backward(chunks) {
		if c.startU >= offset {
			continue
		}
		if c.atom {
			return c.startU
		}
		segment := text[c.startB:c.endB]
		best := -1
		runTokens(segment, func(subU int, tok string) bool {
			if c.startU+subU >= offset {
				return false
			}
			splitCodePunct(tok, func(sb, se int) bool {
				startU := c.startU + subU
				part := tok[sb:se]
				subU += utf16Len(part)
				if startU >= offset {
					return false
				}
				if isWordToken(part) {
					best = startU
				}
				return true
			})
			return true
		})
		if best >= 0 {
			return best
		}
	}
	return 0
}

// segmentTokens collects eachToken's ranges in segment, or UAX #29's when
// eachToken is nil, declines, or yields ranges out of order, empty or past the
// segment's end.
func segmentTokens(segment string, eachToken func(segment string, yield func(start, end int) bool) bool) [][2]int {
	n := utf16Len(segment)
	if eachToken != nil {
		var spans [][2]int
		valid := true
		at := 0
		ok := eachToken(segment, func(start, end int) bool {
			if start < at || end <= start || end > n {
				valid = false
				return false
			}
			spans = append(spans, [2]int{start, end})
			at = end
			return true
		})
		if ok && valid {
			return spans
		}
	}
	var spans [][2]int
	uax29EachToken(segment, func(start, end int) bool {
		spans = append(spans, [2]int{start, end})
		return true
	})
	return spans
}

func firstRune(s string) rune {
	r, _ := utf8.DecodeRuneInString(s)
	return r
}

func isLineBreak(r rune) bool {
	return r == '\n' || r == '\r' || r == '\u2028' || r == '\u2029'
}

func isHardWordDelimiter(r rune) bool {
	return isLineBreak(r) || r == AttachmentRune
}

func isHorizontalSpace(r rune) bool {
	return unicode.IsSpace(r) && !isLineBreak(r)
}

// isWordToken reports whether a word move stops at s: letters, digits,
// underscores, attachments and emoji, as AppKit stops at each emoji.
func isWordToken(s string) bool {
	for _, r := range s {
		if r == AttachmentRune || r == '_' || unicode.IsLetter(r) || unicode.IsNumber(r) || isEmoji(r) {
			return true
		}
	}
	return false
}

// isEmoji reports whether r is a pictographic symbol: the Miscellaneous
// Symbols and Dingbats blocks and the supplementary planes' symbols, which
// hold emoji, regional indicators and skin-tone modifiers.
func isEmoji(r rune) bool {
	return (r >= 0x2600 && r <= 0x27BF || r >= 0x1F000 && r <= 0x1FAFF) &&
		(unicode.Is(unicode.So, r) || unicode.Is(unicode.Sk, r))
}

func uax29TokenAt(segment string, localUTF16 int) (int, int, bool) {
	it := words.FromString(segment)
	u := 0
	for it.Next() {
		n := utf16Len(it.Value())
		if localUTF16 < u+n {
			return u, u + n, true
		}
		u += n
	}
	return 0, 0, false
}

func uax29EachToken(segment string, yield func(start, end int) bool) bool {
	it := words.FromString(segment)
	u := 0
	for it.Next() {
		n := utf16Len(it.Value())
		if !yield(u, u+n) {
			break
		}
		u += n
	}
	return true
}

// refineWordToken splits a UAX #29 / ICU token at '.' outside digit pairs and
// at ':', so host names, file names and URLs select part by part, as code
// editors do, though AppKit selects them whole, while decimals like 3.14 stay
// whole, and returns the sub-token covering localUTF16.
func refineWordToken(segment string, tokStart, tokEnd, localUTF16 int) (int, int) {
	tbStart := byteOffset(segment, tokStart)
	tbEnd := byteOffset(segment, tokEnd)
	if tbStart >= tbEnd {
		return tokStart, tokEnd
	}
	tok := segment[tbStart:tbEnd]
	subU := tokStart
	resStart, resEnd := tokStart, tokEnd
	splitCodePunct(tok, func(sb, se int) bool {
		partU := utf16Len(tok[sb:se])
		if localUTF16 < subU+partU {
			resStart, resEnd = subU, subU+partU
			return false
		}
		subU += partU
		return true
	})
	return resStart, resEnd
}

// splitCodePunct splits tok at ASCII ':' and at ASCII '.' unless both
// immediately adjacent runes are digits.
func splitCodePunct(tok string, yield func(byteStart, byteEnd int) bool) {
	start := 0
	for i := 0; i < len(tok); i++ {
		if tok[i] != '.' && tok[i] != ':' {
			continue
		}
		if tok[i] == '.' && i > 0 && i+1 < len(tok) {
			prev, _ := utf8.DecodeLastRuneInString(tok[:i])
			next, _ := utf8.DecodeRuneInString(tok[i+1:])
			if unicode.IsDigit(prev) && unicode.IsDigit(next) {
				continue
			}
		}
		if i > start {
			if !yield(start, i) {
				return
			}
		}
		if !yield(i, i+1) {
			return
		}
		start = i + 1
	}
	if start < len(tok) {
		yield(start, len(tok))
	}
}
