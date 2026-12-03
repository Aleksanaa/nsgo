package base

import "github.com/nsgo-dev/nsgo/core"

// ListRowKind is what a row of a List or a ListNav is.
type ListRowKind uint8

const (
	// ListRowOption is a row to choose, the default.
	ListRowOption ListRowKind = iota
	// ListRowGroup is a group's heading, over the options under it.
	ListRowGroup
	// ListRowSeparator is a rule between rows.
	ListRowSeparator
)

// ListNav moves a list's cursor among its rows as List's keys do, for a
// view that drives a list it does not focus too, such as a combobox's
// input whose highlighted row is the list's active descendant: the arrows
// step along the list, and across it between Columns, Home and End go to
// the ends and the page keys by a page, passing over group headings,
// separators and disabled rows. List moves its own cursor with one.
type ListNav struct {
	Count func() int
	// Disabled reports whether row i is disabled: the keys pass over it,
	// unless FocusableWhenDisabled, and nothing chooses it.
	Disabled              func(i int) bool
	FocusableWhenDisabled bool
	// Kind is what row i is, every row an option when nil.
	Kind func(i int) ListRowKind
	// Columns lays rows side by side, 1 when 0: the arrows along the list
	// move by a line, those across it by a row.
	Columns int
	// Horizontal lays the list out left to right, its arrows Left and
	// Right, which trade places in a right-to-left layout.
	Horizontal bool
	// Loop has the arrows go from one end to the other.
	Loop bool
	// PageSize is the rows the page keys move, the rows Shown when 0, or
	// ten lines before the list shows any.
	PageSize int
	// Shown returns the first and last rows the list shows whole, as
	// core.Ref.ListShownRows does.
	Shown func() (first, last int, ok bool)
	// Cursor returns the cursor's row, -1 for none.
	Cursor func() int
	// Move moves the cursor to row to, extending a multiple selection
	// from its anchor with extend, for the keys Bind binds.
	Move func(to int, extend bool)
}

// count returns the rows, 0 without Count.
func (n ListNav) count() int {
	if n.Count == nil {
		return 0
	}
	return n.Count()
}

// option reports whether row i is an option.
func (n ListNav) option(i int) bool { return n.Kind == nil || n.Kind(i) == ListRowOption }

// disabled reports whether row i is disabled.
func (n ListNav) disabled(i int) bool { return n.Disabled != nil && n.Disabled(i) }

// Reachable reports whether the cursor may rest on row i.
func (n ListNav) Reachable(i int) bool {
	return i >= 0 && i < n.count() && n.option(i) && (n.FocusableWhenDisabled || !n.disabled(i))
}

// Selectable reports whether row i may be chosen.
func (n ListNav) Selectable(i int) bool {
	return i >= 0 && i < n.count() && n.option(i) && !n.disabled(i)
}

// First returns the first row the cursor may rest on, -1 for none.
func (n ListNav) First() int { return n.scan(0, 1) }

// Last returns the last row the cursor may rest on, -1 for none.
func (n ListNav) Last() int { return n.scan(n.count()-1, -1) }

// scan returns the first reachable row from i on, by dir, -1 for none.
func (n ListNav) scan(i, dir int) int {
	for c := n.count(); i >= 0 && i < c; i += dir {
		if n.Reachable(i) {
			return i
		}
	}
	return -1
}

// Step returns the row delta rows from row from that the cursor may rest
// on, from the first when from is none: at an end, the other with Loop,
// else the reachable row nearest that end, or from itself. It is -1 for
// a list with no row to rest on.
func (n ListNav) Step(from, delta int) int {
	c := n.count()
	if from < 0 || from >= c || delta == 0 {
		return n.First()
	}
	for j := from + delta; ; j += delta {
		if j < 0 || j >= c {
			end := n.First()
			if delta > 0 {
				end = n.Last()
			}
			switch {
			case n.Loop && delta > 0:
				return n.First()
			case n.Loop:
				return n.Last()
			case end >= 0 && (delta > 0 && end > from || delta < 0 && end < from):
				return end
			}
			return from
		}
		if n.Reachable(j) {
			return j
		}
	}
}

// page is how many rows a page key moves.
func (n ListNav) page() int {
	if n.PageSize > 0 {
		return n.PageSize
	}
	if n.Shown != nil {
		if first, last, ok := n.Shown(); ok {
			return max(last-first, 1)
		}
	}
	return 10 * max(n.Columns, 1)
}

// Page returns the row a page from row from by dir, -1 or 1, the
// reachable row nearest it on from's side, or past it, as the page keys
// move; the first row when from is none.
func (n ListNav) Page(from, dir int) int {
	c := n.count()
	if from < 0 || from >= c {
		return n.First()
	}
	to := min(max(from+dir*n.page(), 0), c-1)
	for j := to; j != from; j -= dir {
		if n.Reachable(j) {
			return j
		}
	}
	if j := n.scan(to+dir, dir); j >= 0 {
		return j
	}
	return from
}

// Bind binds the keys that move the cursor in cx, firing as when says,
// with extend their Shift forms, which extend a multiple selection: the
// arrows, Home and End, Mod+Shift+Home and Mod+Shift+End, and Page Up and
// Page Down.
func (n ListNav) Bind(cx *core.Scope, when core.KeyWhen, extend bool) {
	env := cx.Env()
	columns := max(n.Columns, 1)
	repeat := core.KeyOptions{When: when, Repeat: true}
	once := core.KeyOptions{When: when}
	cursor := func() int {
		if n.Cursor == nil {
			return -1
		}
		return n.Cursor()
	}
	move := func(to int, ext bool) {
		if to >= 0 && n.Move != nil {
			n.Move(to, ext && cursor() >= 0)
		}
	}
	// back and ahead are the arrows along the list, aside and beside
	// those across it.
	back, ahead, aside, beside := "up", "down", "left", "right"
	if n.Horizontal {
		back, ahead, aside, beside = "left", "right", "up", "down"
	}
	// mirrored is delta for key, negated for Left and Right along a
	// horizontal list in a right-to-left layout.
	mirrored := func(key string, delta int) int {
		if n.Horizontal && (key == "left" || key == "right") && core.Untracked(cx, env.RTL) {
			return -delta
		}
		return delta
	}
	arrow := func(key string, delta int) {
		cx.OnKeyWith(key, repeat, func() { move(n.Step(cursor(), mirrored(key, delta)), false) })
		if extend {
			cx.OnKeyWith("shift+"+key, repeat, func() { move(n.Step(cursor(), mirrored(key, delta)), true) })
		}
	}
	arrow(back, -columns)
	arrow(ahead, columns)
	if columns > 1 {
		arrow(aside, -1)
		arrow(beside, 1)
	}
	cx.OnKeyWith("home", once, func() { move(n.First(), false) })
	cx.OnKeyWith("end", once, func() { move(n.Last(), false) })
	cx.OnKeyWith("pageup", repeat, func() { move(n.Page(cursor(), -1), false) })
	cx.OnKeyWith("pagedown", repeat, func() { move(n.Page(cursor(), 1), false) })
	if extend {
		for _, mods := range []string{"shift+", "mod+shift+"} {
			cx.OnKeyWith(mods+"home", once, func() { move(n.First(), true) })
			cx.OnKeyWith(mods+"end", once, func() { move(n.Last(), true) })
		}
		cx.OnKeyWith("shift+pageup", repeat, func() { move(n.Page(cursor(), -1), true) })
		cx.OnKeyWith("shift+pagedown", repeat, func() { move(n.Page(cursor(), 1), true) })
	}
}
