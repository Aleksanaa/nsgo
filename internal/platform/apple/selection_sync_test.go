package apple

import (
	"reflect"
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

type fakeSelView struct {
	id     int
	layout int
	frame  driver.Bounds
}

type selCall struct {
	id         int
	start, end int
}

func TestSelectionSyncDiffsWithoutClearingUnchangedViews(t *testing.T) {
	v1 := &fakeSelView{id: 1, layout: 10, frame: driver.Bounds{Size: driver.Size{Width: 100, Height: 20}}}
	v2 := &fakeSelView{id: 2, layout: 20, frame: driver.Bounds{Origin: driver.Point{Y: 20}, Size: driver.Size{Width: 100, Height: 20}}}
	v3 := &fakeSelView{id: 3, layout: 30, frame: driver.Bounds{Origin: driver.Point{Y: 40}, Size: driver.Size{Width: 100, Height: 20}}}
	texts := []*fakeSelView{v1, v2, v3}
	lookup := func(i int) (*fakeSelView, int, driver.Bounds) {
		v := texts[i]
		return v, v.layout, v.frame
	}

	var calls []selCall
	set := func(v *fakeSelView, start, end int) {
		calls = append(calls, selCall{id: v.id, start: start, end: end})
	}

	var sync SelectionSync[*fakeSelView, int]
	focus1 := driver.SelectedCaret{ID: 2, Caret: driver.Caret{Offset: 5, Affinity: driver.Upstream}}
	r1 := []driver.SelectionRange{
		{Text: 0, Start: 2, End: 10},
		{Text: 1, Start: 0, End: 5},
	}

	if sync.matchesRanges(r1, driver.TextPosition{Text: 0, Offset: 2}, driver.TextPosition{Text: 1, Offset: 5}, true, focus1, lookup) {
		t.Fatal("Matches returned true before first Apply")
	}
	sync.Apply(r1, focus1, lookup, set)
	want := []selCall{{1, 2, 10}, {2, 0, 5}}
	if !reflect.DeepEqual(calls, want) {
		t.Fatalf("first Apply calls = %+v, want %+v", calls, want)
	}

	// Identical refresh matches and produces zero set calls even if Apply runs.
	calls = calls[:0]
	if !sync.matchesRanges(r1, driver.TextPosition{Text: 0, Offset: 2}, driver.TextPosition{Text: 1, Offset: 5}, true, focus1, lookup) {
		t.Fatal("Matches returned false for unchanged selection")
	}
	sync.Apply(r1, focus1, lookup, set)
	if len(calls) != 0 {
		t.Fatalf("unchanged Apply calls = %+v, want none", calls)
	}

	// Extending v2 from (0,5) to (0,9) and adding v3 must NOT touch v1 and must
	// NOT clear v2 to (0,0) before setting (0,9).
	calls = calls[:0]
	focus2 := driver.SelectedCaret{ID: 3, Caret: driver.Caret{Offset: 4, Affinity: driver.Upstream}}
	r2 := []driver.SelectionRange{
		{Text: 0, Start: 2, End: 10},
		{Text: 1, Start: 0, End: 9},
		{Text: 2, Start: 0, End: 4},
	}
	sync.Apply(r2, focus2, lookup, set)
	want = []selCall{{2, 0, 9}, {3, 0, 4}}
	if !reflect.DeepEqual(calls, want) {
		t.Fatalf("extend Apply calls = %+v, want %+v", calls, want)
	}

	// Shrinking back to v1 and v2 clears only v3 and leaves v1/v2 untouched.
	calls = calls[:0]
	r3 := []driver.SelectionRange{
		{Text: 0, Start: 2, End: 10},
		{Text: 1, Start: 0, End: 9},
	}
	sync.Apply(r3, focus1, lookup, set)
	want = []selCall{{3, 0, 0}}
	if !reflect.DeepEqual(calls, want) {
		t.Fatalf("shrink Apply calls = %+v, want %+v", calls, want)
	}
}

func TestSelectionSyncDoesNotAliasReusedTextsSlice(t *testing.T) {
	v1 := &fakeSelView{id: 1, layout: 1}
	v2 := &fakeSelView{id: 2, layout: 2}
	v3 := &fakeSelView{id: 3, layout: 3}
	texts := make([]*fakeSelView, 0, 4)
	texts = append(texts, v1, v2)
	lookup := func(i int) (*fakeSelView, int, driver.Bounds) {
		v := texts[i]
		return v, v.layout, v.frame
	}

	var calls []selCall
	set := func(v *fakeSelView, start, end int) {
		calls = append(calls, selCall{id: v.id, start: start, end: end})
	}

	var sync SelectionSync[*fakeSelView, int]
	sync.Apply([]driver.SelectionRange{{Text: 0, Start: 0, End: 5}, {Text: 1, Start: 0, End: 5}}, driver.SelectedCaret{}, lookup, set)

	// Simulate list() reusing texts[:0] when v2 disappears and v3 takes its slot.
	texts = append(texts[:0], v1, v3)
	calls = calls[:0]
	sync.Apply([]driver.SelectionRange{{Text: 0, Start: 0, End: 5}}, driver.SelectedCaret{}, lookup, set)

	// v2 must still be cleared despite texts's backing array being overwritten.
	want := []selCall{{2, 0, 0}}
	if !reflect.DeepEqual(calls, want) {
		t.Fatalf("reused slice Apply calls = %+v, want %+v", calls, want)
	}
}

func TestSelectionSyncDetectsLayoutFrameAndFocusChanges(t *testing.T) {
	v := &fakeSelView{id: 1, layout: 1, frame: driver.Bounds{Size: driver.Size{Width: 100, Height: 20}}}
	texts := []*fakeSelView{v}
	lookup := func(i int) (*fakeSelView, int, driver.Bounds) {
		return texts[i], texts[i].layout, texts[i].frame
	}

	var calls []selCall
	set := func(v *fakeSelView, start, end int) {
		calls = append(calls, selCall{id: v.id, start: start, end: end})
	}

	var sync SelectionSync[*fakeSelView, int]
	ranges := []driver.SelectionRange{{Text: 0, Start: 1, End: 6}}
	fwd := driver.SelectedCaret{ID: 1, Caret: driver.Caret{Offset: 6, Affinity: driver.Upstream}}
	rev := driver.SelectedCaret{ID: 1, Caret: driver.Caret{Offset: 1, Affinity: driver.Downstream}}
	sync.Apply(ranges, fwd, lookup, set)
	calls = calls[:0]

	// Focus flip invalidates Matches, while Apply still avoids redrawing v.
	if sync.matchesRanges(ranges, driver.TextPosition{Text: 0, Offset: 1}, driver.TextPosition{Text: 0, Offset: 6}, true, rev, lookup) {
		t.Fatal("Matches missed focus reversal")
	}
	sync.Apply(ranges, rev, lookup, set)
	if len(calls) != 0 {
		t.Fatalf("focus-only Apply calls = %+v, want none", calls)
	}

	// Frame move invalidates Matches without redrawing v.
	v.frame.Origin.Y = 50
	if sync.matchesRanges(ranges, driver.TextPosition{Text: 0, Offset: 1}, driver.TextPosition{Text: 0, Offset: 6}, true, rev, lookup) {
		t.Fatal("Matches missed frame change")
	}
	sync.Apply(ranges, rev, lookup, set)
	if len(calls) != 0 {
		t.Fatalf("frame-only Apply calls = %+v, want none", calls)
	}

	// Layout replacement invalidates Matches without changing (Start, End).
	v.layout = 2
	if sync.matchesRanges(ranges, driver.TextPosition{Text: 0, Offset: 1}, driver.TextPosition{Text: 0, Offset: 6}, true, rev, lookup) {
		t.Fatal("Matches missed layout replacement")
	}
	sync.Apply(ranges, rev, lookup, set)
	if len(calls) != 0 {
		t.Fatalf("layout-only Apply calls = %+v, want none", calls)
	}

	// Clear resets highlighted view once.
	sync.Clear(set)
	want := []selCall{{1, 0, 0}}
	if !reflect.DeepEqual(calls, want) {
		t.Fatalf("Clear calls = %+v, want %+v", calls, want)
	}
	if !sync.matchesRanges(nil, driver.TextPosition{}, driver.TextPosition{}, false, driver.SelectedCaret{}, lookup) {
		t.Fatal("Matches false after Clear with empty ranges")
	}
}

func TestSelectionSyncLargeMapPath(t *testing.T) {
	const count = 32
	texts := make([]*fakeSelView, count)
	rangesA := make([]driver.SelectionRange, 0, count)
	rangesB := make([]driver.SelectionRange, 0, count)
	for i := range count {
		texts[i] = &fakeSelView{id: i + 1, layout: i + 1}
		if i < 24 {
			rangesA = append(rangesA, driver.SelectionRange{Text: i, Start: 0, End: 10})
		}
		if i >= 4 {
			end := 10
			if i == 10 {
				end = 6
			}
			rangesB = append(rangesB, driver.SelectionRange{Text: i, Start: 0, End: end})
		}
	}
	lookup := func(i int) (*fakeSelView, int, driver.Bounds) {
		return texts[i], texts[i].layout, texts[i].frame
	}

	var calls []selCall
	set := func(v *fakeSelView, start, end int) {
		calls = append(calls, selCall{id: v.id, start: start, end: end})
	}

	var sync SelectionSync[*fakeSelView, int]
	sync.Apply(rangesA, driver.SelectedCaret{}, lookup, set)
	calls = calls[:0]

	sync.Apply(rangesB, driver.SelectedCaret{}, lookup, set)
	// Views 1..4 cleared (4 calls), view 11 range changed (1 call), views 25..32 added (8 calls).
	// Unchanged views 5..10 and 12..24 must receive zero calls.
	if len(calls) != 4+1+8 {
		t.Fatalf("large diff got %d calls (%+v), want 13", len(calls), calls)
	}
	for _, c := range calls {
		if c.id >= 5 && c.id <= 24 && c.id != 11 {
			t.Fatalf("unchanged view %d received set call %+v", c.id, c)
		}
	}
}

type fakeSelectionText struct {
	view    *fakeSelView
	content string
}

type fakeSelectionTexts []fakeSelectionText

func (t fakeSelectionTexts) Len() int                  { return len(t) }
func (t fakeSelectionTexts) Content(i int) string      { return t[i].content }
func (t fakeSelectionTexts) Frame(i int) driver.Bounds { return t[i].view.frame }
func (t fakeSelectionTexts) Key(i int) uint64          { return uint64(t[i].view.id) }
func (t fakeSelectionTexts) OffsetAt(i int, p driver.Point) int {
	n := len(t[i].content)
	if p.X <= t[i].view.frame.Origin.X {
		return 0
	}
	if p.X >= t[i].view.frame.Origin.X+t[i].view.frame.Size.Width {
		return n
	}
	off := int((p.X - t[i].view.frame.Origin.X) / 10)
	return min(max(off, 0), n)
}

func TestSelectionSyncRecomputesWhenCrossTextEndpointHasEmptyRange(t *testing.T) {
	v1 := &fakeSelView{id: 1, layout: 1, frame: driver.Bounds{Origin: driver.Point{Y: 0}, Size: driver.Size{Width: 50, Height: 20}}}
	v2 := &fakeSelView{id: 2, layout: 2, frame: driver.Bounds{Origin: driver.Point{Y: 50}, Size: driver.Size{Width: 50, Height: 20}}}
	texts := fakeSelectionTexts{
		{view: v1, content: "hello"},
		{view: v2, content: "world"},
	}
	lookup := func(i int) (*fakeSelView, int, driver.Bounds) {
		v := texts[i].view
		return v, v.layout, v.frame
	}

	var calls []selCall
	set := func(v *fakeSelView, start, end int) {
		calls = append(calls, selCall{id: v.id, start: start, end: end})
	}

	// Drag from start of paragraph 1 into the gap / start of paragraph 2 (offset 0):
	// Ranges only contains paragraph 1, while Bounds().end and Focus sit at paragraph 2 offset 0.
	var model driver.SelectionModel
	model.Press(texts, driver.Point{X: 0, Y: 10}, 1, false)
	model.Drag(texts, driver.Point{X: 0, Y: 60})
	if start, end, ok := model.Bounds(); !ok || start != (driver.TextPosition{Text: 0, Offset: 0}) || end != (driver.TextPosition{Text: 1, Offset: 0}) {
		t.Fatalf("unexpected bounds: start=%+v end=%+v ok=%v", start, end, ok)
	}
	if got := model.Ranges(texts); len(got) != 1 || got[0] != (driver.SelectionRange{Text: 0, Start: 0, End: 5}) {
		t.Fatalf("unexpected ranges: %+v", got)
	}

	var sync SelectionSync[*fakeSelView, int]
	sync.Apply(model.Ranges(texts), model.Focus(texts), lookup, set)
	calls = calls[:0]

	// An image between paragraphs pushes paragraph 2 down from y=50 to y=90.
	// TextsChanged stays false, yet Matches must return false so focus geometry
	// and handles recompute while Apply still skips redrawing unchanged paragraph 1.
	v2.frame.Origin.Y = 90
	if model.TextsChanged(texts) {
		t.Fatal("expected TextsChanged to stay false when only frame moved")
	}
	if sync.Matches(&model, texts, lookup) {
		t.Fatal("Matches returned true even though end endpoint lies outside nonempty ranges")
	}
	sync.Apply(model.Ranges(texts), model.Focus(texts), lookup, set)
	if len(calls) != 0 {
		t.Fatalf("Apply redrew unchanged highlight on endpoint reflow: %+v", calls)
	}

	// Symmetric case: selection starts at the end of paragraph 1 (offset 5) and
	// ends inside paragraph 2 (offset 3), so the start endpoint has no range in Ranges.
	var revModel driver.SelectionModel
	revModel.Press(texts, driver.Point{X: 50, Y: 10}, 1, false)
	revModel.Drag(texts, driver.Point{X: 30, Y: 100})
	if start, end, ok := revModel.Bounds(); !ok || start != (driver.TextPosition{Text: 0, Offset: 5}) || end != (driver.TextPosition{Text: 1, Offset: 3}) {
		t.Fatalf("unexpected reverse bounds: start=%+v end=%+v ok=%v", start, end, ok)
	}
	if got := revModel.Ranges(texts); len(got) != 1 || got[0] != (driver.SelectionRange{Text: 1, Start: 0, End: 3}) {
		t.Fatalf("unexpected reverse ranges: %+v", got)
	}
	var revSync SelectionSync[*fakeSelView, int]
	revSync.Apply(revModel.Ranges(texts), revModel.Focus(texts), lookup, set)
	v1.frame.Origin.Y = 10
	if revSync.Matches(&revModel, texts, lookup) {
		t.Fatal("Matches returned true even though start endpoint lies outside nonempty ranges")
	}
}

func TestSelectionSyncForEach(t *testing.T) {
	v1 := &fakeSelView{id: 1, layout: 1}
	v2 := &fakeSelView{id: 2, layout: 2}
	texts := []*fakeSelView{v1, v2}
	lookup := func(i int) (*fakeSelView, int, driver.Bounds) {
		return texts[i], texts[i].layout, texts[i].frame
	}
	var sync SelectionSync[*fakeSelView, int]
	sync.Apply([]driver.SelectionRange{
		{Text: 0, Start: 0, End: 3},
		{Text: 1, Start: 1, End: 4},
	}, driver.SelectedCaret{}, lookup, func(*fakeSelView, int, int) {})

	var ids []int
	sync.ForEach(func(v *fakeSelView) { ids = append(ids, v.id) })
	if !reflect.DeepEqual(ids, []int{1, 2}) {
		t.Fatalf("ForEach ids = %v, want [1 2]", ids)
	}
	sync.Clear(func(*fakeSelView, int, int) {})
	ids = ids[:0]
	sync.ForEach(func(v *fakeSelView) { ids = append(ids, v.id) })
	if len(ids) != 0 {
		t.Fatalf("ForEach after Clear = %v, want empty", ids)
	}
}
