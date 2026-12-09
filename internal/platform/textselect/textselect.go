// Package textselect is what the Windows and Linux backends share of a
// selection across the texts of an area (driver.SelectionModel): the
// texts as the model reads them, hit-tested through their layouts.
package textselect

import (
	"slices"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/icu"
)

// Text is one text of an area: its node, its content as ItemText gave it,
// its content box in the coordinates the selection is driven in, and its
// layout.
type Text struct {
	ID      driver.NodeID
	Content string
	Spans   []driver.TextSpan
	Box     driver.Bounds
	Layout  driver.TextHitTester
}

// Selection is the selection of one area: the model over the area's
// texts, listed again before each use, and whether the pointer that
// started it is still down.
type Selection struct {
	Area     driver.NodeID
	Texts    []Text
	Model    driver.SelectionModel
	Dragging bool
	Told     driver.Bounds
	ToldText string
	// ToldRanges are the per-text ranges the area last reported: a
	// selection whose text and extent stay, such as the same words on
	// another text, still reports anew.
	ToldRanges []driver.SelectedRange
	toldFocus  driver.SelectedCaret
}

// Tell returns the event reporting the selection's text, per-text ranges and extent to its area, the extent at origin in the coordinates of its texts' boxes; false when none changed, as the extent stays while the selection moves within one text. A cleared selection reports none.
func (s *Selection) Tell(origin driver.Point, cleared bool) (driver.Event, bool) {
	var b driver.Bounds
	text := ""
	var ranges []driver.SelectedRange
	var focus driver.SelectedCaret
	if !cleared {
		b = s.Model.Extent(s)
		text = s.Model.Text(s)
		ranges = s.Selected()
		focus = s.Model.Focus(s)
	}
	if b.Size.Height > 0 {
		b.Origin.X -= origin.X
		b.Origin.Y -= origin.Y
	}
	if b == s.Told && text == s.ToldText && focus == s.toldFocus && slices.Equal(ranges, s.ToldRanges) {
		return driver.Event{}, false
	}
	s.Told, s.ToldText, s.ToldRanges, s.toldFocus = b, text, ranges, focus
	return driver.Event{Kind: driver.EventSelectionChange, ID: s.Area, Point: b.Origin, Size: b.Size, Text: text, Ranges: ranges, SelectionFocus: focus}, true
}

// Len implements driver.SelectionTexts.
func (s *Selection) Len() int { return len(s.Texts) }

// Content implements driver.SelectionTexts.
func (s *Selection) Content(i int) string { return s.Texts[i].Content }

// Spans implements driver.SelectionSpans.
func (s *Selection) Spans(i int) []driver.TextSpan { return s.Texts[i].Spans }

// Frame implements driver.SelectionTexts.
func (s *Selection) Frame(i int) driver.Bounds { return s.Texts[i].Box }

// Key implements driver.SelectionTexts.
func (s *Selection) Key(i int) uint64 { return uint64(s.Texts[i].ID) }

// OffsetAt implements driver.SelectionTexts.
func (s *Selection) OffsetAt(i int, p driver.Point) int {
	t := s.Texts[i]
	return t.Layout.HitTest(driver.Point{X: p.X - t.Box.Origin.X, Y: p.Y - t.Box.Origin.Y}).Offset
}

// WordRange implements driver.WordBreaker with ICU.
func (*Selection) WordRange(text string, offset int) (int, int) {
	return icu.WordRange(text, offset)
}

// NextWord implements driver.WordBreaker with ICU.
func (*Selection) NextWord(text string, offset int, dir int) int {
	return icu.NextWord(text, offset, dir)
}

// RangeRects implements driver.SelectionCharacters.
func (s *Selection) RangeRects(i, start, end int, out []driver.Bounds) []driver.Bounds {
	return s.Texts[i].Layout.RangeRects(start, end, out)
}

// Ranges returns what each text, by its ID, has selected.
func (s *Selection) Ranges() map[driver.NodeID]driver.SelectionRange {
	out := map[driver.NodeID]driver.SelectionRange{}
	for _, r := range s.Model.Ranges(s) {
		out[s.Texts[r.Text].ID] = r
	}
	return out
}

// Selected returns what each text has selected, by its node, in document order: what EventSelectionChange's Ranges carries.
func (s *Selection) Selected() []driver.SelectedRange {
	model := s.Model.Ranges(s)
	out := make([]driver.SelectedRange, len(model))
	for i, r := range model {
		out[i] = driver.SelectedRange{ID: s.Texts[r.Text].ID, Start: r.Start, End: r.End}
	}
	return out
}

// Taker is what a view under a press is to a selection.
type Taker uint8

const (
	// Passes lets the press go on to the views around.
	Passes Taker = iota
	// Keeps takes the press itself: a field, a page, a pressable view or
	// one that follows pans.
	Keeps
	// Area is a selection area: a view with SelectionArea.
	Area
	// SelectableText is a text with SelectableOn outside any area.
	SelectableText
)

// AreaAt returns the selection area a press goes to among the views under
// it, innermost first, as Taker classifies them: the outermost area
// around the view hit, or the selectable text hit, unless a view inside
// keeps the press. ok is false when none takes it.
func AreaAt[V any](under []V, taker func(V) Taker) (area V, ok bool) {
	taken := false
	for _, v := range under {
		switch taker(v) {
		case Keeps:
			if !ok {
				taken = true
			}
		case Area:
			if ok || !taken {
				area, ok = v, true
			}
		case SelectableText:
			if !taken && !ok {
				area, ok = v, true
			}
		}
	}
	return area, ok
}
