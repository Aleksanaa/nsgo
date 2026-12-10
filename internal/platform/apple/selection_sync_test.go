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

	if sync.Matches(r1, focus1, lookup) {
		t.Fatal("Matches returned true before first Apply")
	}
	sync.Apply(r1, focus1, lookup, set)
	want := []selCall{{1, 2, 10}, {2, 0, 5}}
	if !reflect.DeepEqual(calls, want) {
		t.Fatalf("first Apply calls = %+v, want %+v", calls, want)
	}

	// Identical refresh matches and produces zero set calls even if Apply runs.
	calls = calls[:0]
	if !sync.Matches(r1, focus1, lookup) {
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
	if sync.Matches(ranges, rev, lookup) {
		t.Fatal("Matches missed focus reversal")
	}
	sync.Apply(ranges, rev, lookup, set)
	if len(calls) != 0 {
		t.Fatalf("focus-only Apply calls = %+v, want none", calls)
	}

	// Frame move invalidates Matches without redrawing v.
	v.frame.Origin.Y = 50
	if sync.Matches(ranges, rev, lookup) {
		t.Fatal("Matches missed frame change")
	}
	sync.Apply(ranges, rev, lookup, set)
	if len(calls) != 0 {
		t.Fatalf("frame-only Apply calls = %+v, want none", calls)
	}

	// Layout replacement invalidates Matches without changing (Start, End).
	v.layout = 2
	if sync.Matches(ranges, rev, lookup) {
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
	if !sync.Matches(nil, driver.SelectedCaret{}, lookup) {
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
