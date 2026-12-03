package base_test

import (
	"testing"

	"github.com/nsgo-dev/nsgo/base"
)

// navRows are a grouped list: a heading, two options, a separator, a
// heading and three options, the second disabled.
var navRows = []struct {
	label    string
	kind     base.ListRowKind
	disabled bool
}{
	{"Fruits", base.ListRowGroup, false},
	{"Apple", base.ListRowOption, false},
	{"Apricot", base.ListRowOption, false},
	{"", base.ListRowSeparator, false},
	{"Berries", base.ListRowGroup, false},
	{"Blackberry", base.ListRowOption, false},
	{"Blueberry", base.ListRowOption, true},
	{"Boysenberry", base.ListRowOption, false},
}

func navOf() base.ListNav {
	return base.ListNav{Count: func() int { return len(navRows) },
		Kind:     func(i int) base.ListRowKind { return navRows[i].kind },
		Disabled: func(i int) bool { return navRows[i].disabled }}
}

// TestListNavSkips passes over headings, separators and disabled rows,
// rests at the ends or loops, and keeps disabled rows a place for the
// cursor with FocusableWhenDisabled.
func TestListNavSkips(t *testing.T) {
	n := navOf()
	for _, c := range []struct {
		name           string
		got, want      int
		loop, focusDis bool
	}{
		{name: "first", got: n.First(), want: 1},
		{name: "last", got: n.Last(), want: 7},
		{name: "from none", got: n.Step(-1, 1), want: 1},
		{name: "over a separator and a heading", got: n.Step(2, 1), want: 5},
		{name: "back over them", got: n.Step(5, -1), want: 2},
		{name: "over a disabled row", got: n.Step(5, 1), want: 7},
		{name: "at the end", got: n.Step(7, 1), want: 7},
		{name: "at the start", got: n.Step(1, -1), want: 1},
	} {
		if c.got != c.want {
			t.Errorf("%s: %d, want %d", c.name, c.got, c.want)
		}
	}
	n.Loop = true
	if got := n.Step(7, 1); got != 1 {
		t.Errorf("looping past the end reached %d, want 1", got)
	}
	if got := n.Step(1, -1); got != 7 {
		t.Errorf("looping past the start reached %d, want 7", got)
	}
	n.Loop, n.FocusableWhenDisabled = false, true
	if got := n.Step(5, 1); got != 6 || !n.Reachable(6) || n.Selectable(6) {
		t.Errorf("focusable when disabled, the step reached %d, reachable %v, selectable %v", got, n.Reachable(6), n.Selectable(6))
	}
	if n.Selectable(0) || n.Reachable(3) {
		t.Error("a heading is selectable or a separator reachable")
	}
}

// TestListNavPages moves PageSize rows, or the rows shown, landing on the
// nearest row the cursor may rest on.
func TestListNavPages(t *testing.T) {
	n := navOf()
	n.PageSize = 3
	if got := n.Page(1, 1); got != 2 {
		t.Errorf("a page down from 1 reached %d, want 2, before the separator at 4", got)
	}
	if got := n.Page(5, 1); got != 7 {
		t.Errorf("a page down from 5 reached %d, want the end", got)
	}
	if got := n.Page(7, -1); got != 5 {
		t.Errorf("a page up from 7 reached %d, want 5", got)
	}
	n.PageSize = 0
	n.Shown = func() (int, int, bool) { return 0, 6, true }
	if got := n.Page(1, 1); got != 7 {
		t.Errorf("a page of the rows shown from 1 reached %d, want 7", got)
	}
}

// TestTypeaheadFinds finds the next label starting with what was typed,
// cycling through a repeated letter's rows and passing over skipped rows.
func TestTypeaheadFinds(t *testing.T) {
	n := navOf()
	ta := base.Typeahead{Count: n.Count, Label: func(i int) string { return navRows[i].label },
		Skip: func(i int) bool { return !n.Reachable(i) }}
	for _, c := range []struct {
		prefix    string
		from, row int
	}{
		{"b", -1, 5},
		{"b", 5, 7},
		{"bb", 7, 5},
		{"bl", 5, 5},
		{"blu", 5, -1},
		{"f", 1, -1},
		{"ap", 2, 2},
		{"apr", 1, 2},
	} {
		if got := ta.Find(c.prefix, c.from); got != c.row {
			t.Errorf("%q from %d found %d, want %d", c.prefix, c.from, got, c.row)
		}
	}
}
