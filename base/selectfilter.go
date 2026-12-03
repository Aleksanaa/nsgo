package base

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

// SelectFilter is how a Combobox's typed text matches an item's title,
// letter case aside.
type SelectFilter uint8

const (
	// FilterContains matches a title holding the text anywhere.
	FilterContains SelectFilter = iota
	// FilterWordStart matches a title with a word starting with the text.
	FilterWordStart
	// FilterPrefix matches a title starting with the text.
	FilterPrefix
	// FilterFuzzy matches a title holding the text's characters in order.
	FilterFuzzy
	// FilterNone shows every item: the app filters them itself.
	FilterNone
)

// SelectMatch is a part of an item's title its query matched, in bytes
// from Start up to End.
type SelectMatch struct{ Start, End int }

// listFilter is how a list matches its query: mode, or fn when set, which
// hears the query as typed.
type listFilter struct {
	mode SelectFilter
	fn   func(item SelectItem, query string) bool
}

// hit reports whether item i matches query, folded, or raw.
func (f listFilter) hit(x *listIndex, i int, query, raw string) bool {
	if f.fn != nil {
		return f.fn(x.items[i], raw)
	}
	switch f.mode {
	case FilterNone:
		return true
	case FilterPrefix:
		return strings.HasPrefix(x.folded[i], query)
	case FilterWordStart, FilterFuzzy:
		return f.ranges(x.folded[i], query) != nil
	}
	return strings.Contains(x.folded[i], query)
}

// narrows reports whether every match of next is a match of last, so a
// search for next looks only among last's matches.
func (f listFilter) narrows(last, next string) bool {
	switch {
	case f.fn != nil || f.mode == FilterNone || last == "":
		return false
	case f.mode == FilterContains:
		return strings.Contains(next, last)
	}
	return strings.HasPrefix(next, last)
}

// ranges are the parts of title query, folded, matches, nil for none or
// for an app's own filter.
func (f listFilter) ranges(title, query string) []SelectMatch {
	if query == "" || f.fn != nil || f.mode == FilterNone {
		return nil
	}
	if f.mode == FilterFuzzy {
		return fuzzyRanges(title, query)
	}
	var prev rune = -1
	for i, r := range title {
		if f.mode == FilterPrefix && i > 0 {
			break
		}
		start := f.mode != FilterWordStart || prev < 0 || !isWordRune(prev) && isWordRune(r)
		prev = r
		if !start {
			continue
		}
		if n, ok := foldedPrefix(title[i:], query); ok {
			return []SelectMatch{{i, i + n}}
		}
	}
	return nil
}

func isWordRune(r rune) bool { return unicode.IsLetter(r) || unicode.IsDigit(r) }

// foldedPrefix reports whether s starts with query, folded, and how many
// bytes of s that is.
func foldedPrefix(s, query string) (int, bool) {
	n := 0
	for _, q := range query {
		r, size := utf8.DecodeRuneInString(s[n:])
		if size == 0 || unicode.ToLower(r) != q {
			return 0, false
		}
		n += size
	}
	return n, true
}

// fuzzyRanges are the runs of title holding query's characters in order,
// each as early as it can be, nil when they are not all there.
func fuzzyRanges(title, query string) []SelectMatch {
	var out []SelectMatch
	at := 0
	for _, q := range query {
		found := false
		for at < len(title) {
			r, size := utf8.DecodeRuneInString(title[at:])
			at += size
			if unicode.ToLower(r) != q {
				continue
			}
			if last := len(out) - 1; last >= 0 && out[last].End == at-size {
				out[last].End = at
			} else {
				out = append(out, SelectMatch{at - size, at})
			}
			found = true
			break
		}
		if !found {
			return nil
		}
	}
	return out
}
