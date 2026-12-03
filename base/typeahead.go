package base

import (
	"strings"

	"github.com/nsgo-dev/nsgo/core"
)

// Typeahead finds a list's row by what the user types, as List's letters
// do: the next row whose label starts with it, for a view that drives a
// list it does not focus too. List finds its rows with one.
type Typeahead struct {
	Count func() int
	// Label is what row i is found by.
	Label func(i int) string
	// Skip reports whether typing passes over row i, as over a ListNav's
	// rows the cursor may not rest on.
	Skip func(i int) bool
}

// Find returns the row prefix, typed lately in lower case, finds from
// the cursor's row, from, -1 for none: the cursor's row or the next to
// start with it, or, while one character repeats, the next to start with
// that character, so repeats cycle through its rows. It is -1 when no
// row matches.
func (t Typeahead) Find(prefix string, from int) int {
	if t.Count == nil || t.Label == nil || prefix == "" {
		return -1
	}
	n := t.Count()
	chars := []rune(prefix)
	repeated := true
	for _, c := range chars {
		repeated = repeated && c == chars[0]
	}
	if repeated {
		prefix = string(chars[0])
	}
	start := max(from, 0)
	if repeated && from >= 0 {
		start++
	}
	for i := range n {
		row := (start + i) % n
		if t.Skip != nil && t.Skip(row) {
			continue
		}
		if strings.HasPrefix(strings.ToLower(t.Label(row)), prefix) {
			return row
		}
	}
	return -1
}

// Keys binds letters and digits while active, unless the keyboard focus
// is editing text, and moves to the row they find from cursor's row
// through move; what was typed starts over after a pause.
func (t Typeahead) Keys(cx *core.Scope, active func() bool, cursor func() int, move func(i int)) core.Node {
	return typedPrefix(cx, active, func(prefix string) {
		if i := t.Find(prefix, cursor()); i >= 0 {
			move(i)
		}
	})
}
