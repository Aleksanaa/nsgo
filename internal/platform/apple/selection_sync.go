package apple

import "github.com/nsgo-dev/nsgo/internal/driver"

// SelectionEntry records one text view's last applied selection range and its
// layout and frame in the selection area.
type SelectionEntry[V, L comparable] struct {
	View       V
	Layout     L
	Frame      driver.Bounds
	Start, End int
}

// SelectionSync tracks the currently highlighted views of a selection area in
// its own slice (independent of the backend's reusable texts slice) so updates
// diff against previous ranges and never clear unchanged views.
type SelectionSync[V, L comparable] struct {
	shown []SelectionEntry[V, L]
	next  []SelectionEntry[V, L]
	focus driver.SelectedCaret
}

// Matches reports whether the selection model's ranges, endpoints, focus and
// each selected text's layout and frame match what was last applied. When a
// nonempty selection has an endpoint outside the nonempty ranges (such as
// ending at offset 0 of the next text or starting at the end of the previous
// text), Matches returns false so geometry and handles recompute while Apply
// still diffs without redrawing unchanged highlights.
func (s *SelectionSync[V, L]) Matches(m *driver.SelectionModel, texts driver.SelectionTexts, lookup func(index int) (V, L, driver.Bounds)) bool {
	start, end, ok := m.Bounds()
	return s.matchesRanges(m.Ranges(texts), start, end, ok, m.Focus(texts), lookup)
}

func (s *SelectionSync[V, L]) matchesRanges(ranges []driver.SelectionRange, start, end driver.TextPosition, hasBounds bool, focus driver.SelectedCaret, lookup func(index int) (V, L, driver.Bounds)) bool {
	if focus != s.focus {
		return false
	}
	hasStart, hasEnd := false, false
	n := 0
	for _, r := range ranges {
		if r.End <= r.Start {
			continue
		}
		if r.Text == start.Text {
			hasStart = true
		}
		if r.Text == end.Text {
			hasEnd = true
		}
		if n >= len(s.shown) {
			return false
		}
		v, layout, frame := lookup(r.Text)
		cur := s.shown[n]
		if cur.View != v || cur.Layout != layout || cur.Frame != frame || cur.Start != r.Start || cur.End != r.End {
			return false
		}
		n++
	}
	if hasBounds && start != end && (!hasStart || !hasEnd) {
		return false
	}
	return n == len(s.shown)
}

// Apply diffs ranges against the previously highlighted views, calling set
// with (0, 0) only for views leaving the selection and with (Start, End) only
// for views entering the selection or whose range changed.
func (s *SelectionSync[V, L]) Apply(ranges []driver.SelectionRange, focus driver.SelectedCaret, lookup func(index int) (V, L, driver.Bounds), set func(v V, start, end int)) {
	next := s.next[:0]
	for _, r := range ranges {
		if r.End <= r.Start {
			continue
		}
		v, layout, frame := lookup(r.Text)
		next = append(next, SelectionEntry[V, L]{
			View:   v,
			Layout: layout,
			Frame:  frame,
			Start:  r.Start,
			End:    r.End,
		})
	}
	const mapCutoff = 16
	if len(s.shown) > mapCutoff && len(next) > mapCutoff {
		prevByView := make(map[V]SelectionEntry[V, L], len(s.shown))
		for _, old := range s.shown {
			prevByView[old.View] = old
		}
		nextSet := make(map[V]struct{}, len(next))
		for _, cur := range next {
			nextSet[cur.View] = struct{}{}
		}
		for _, old := range s.shown {
			if _, keep := nextSet[old.View]; !keep {
				set(old.View, 0, 0)
			}
		}
		for _, cur := range next {
			if prev, ok := prevByView[cur.View]; !ok || prev.Start != cur.Start || prev.End != cur.End {
				set(cur.View, cur.Start, cur.End)
			}
		}
	} else {
		for _, old := range s.shown {
			if !hasSelectionView(next, old.View) {
				set(old.View, 0, 0)
			}
		}
		for _, cur := range next {
			if prev, ok := findSelectionView(s.shown, cur.View); !ok || prev.Start != cur.Start || prev.End != cur.End {
				set(cur.View, cur.Start, cur.End)
			}
		}
	}
	clear(s.shown)
	s.next = s.shown[:0]
	s.shown = next
	s.focus = focus
}

// ForEach calls fn for every currently highlighted view.
func (s *SelectionSync[V, L]) ForEach(fn func(v V)) {
	for _, cur := range s.shown {
		fn(cur.View)
	}
}

// Clear clears every currently highlighted view via set(v, 0, 0) and resets state.
func (s *SelectionSync[V, L]) Clear(set func(v V, start, end int)) {
	for _, old := range s.shown {
		set(old.View, 0, 0)
	}
	clear(s.shown)
	s.shown = s.shown[:0]
	clear(s.next)
	s.next = s.next[:0]
	s.focus = driver.SelectedCaret{}
}

func hasSelectionView[V, L comparable](entries []SelectionEntry[V, L], v V) bool {
	for _, e := range entries {
		if e.View == v {
			return true
		}
	}
	return false
}

func findSelectionView[V, L comparable](entries []SelectionEntry[V, L], v V) (SelectionEntry[V, L], bool) {
	for _, e := range entries {
		if e.View == v {
			return e, true
		}
	}
	return SelectionEntry[V, L]{}, false
}
