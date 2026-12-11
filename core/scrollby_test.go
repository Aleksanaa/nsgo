package core

import (
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

// scrollItems are the ItemScrollTo and ItemScrollBy items of b for view id.
func scrollItems(b *driver.MountBatch, id NodeID) []driver.MountItem {
	var items []driver.MountItem
	for _, it := range b.Items {
		if it.ID == id && (it.Kind == driver.ItemScrollTo || it.Kind == driver.ItemScrollBy) {
			items = append(items, it)
		}
	}
	return items
}

// ScrollBy sends one ItemScrollBy for a turn's deltas, counted as a scroll the platform reports applied, and a ScrollTo after it replaces it.
func TestRefScrollBySendsItemScrollBy(t *testing.T) {
	ref := &Ref{}
	h := newHost(t, Size{Width: 200, Height: 300}, func(cx *Scope) Node {
		return Scroll{Ref: ref, Style: Style{Height: Pt(100)}, Children: []Node{View{Style: Style{Height: Pt(1000)}}}}
	})
	h.commit()
	id := ref.n.id

	ref.ScrollBy(Point{Y: 3})
	ref.ScrollBy(Point{Y: 4})
	items := scrollItems(h.commit(), id)
	if len(items) != 1 || items[0].Kind != driver.ItemScrollBy || items[0].Point != (Point{Y: 7}) {
		t.Fatalf("items = %+v, want one ItemScrollBy of 7", items)
	}
	sc := ref.n.scroll
	if sc.Offset.Y != 7 || sc.settled() {
		t.Fatalf("offset %v settled %v, want 7 and pending", sc.Offset, sc.settled())
	}
	// A report from before the scroll keeps it; one counting it settles.
	h.tree.Dispatch(driver.Event{Kind: driver.EventScroll, ID: id, Point: Point{Y: 20}})
	if sc.Offset.Y != 27 {
		t.Fatalf("offset after a stale report %v, want 27", sc.Offset.Y)
	}
	h.tree.Dispatch(driver.Event{Kind: driver.EventScroll, ID: id, Point: Point{Y: 27}, Count: 1})
	if sc.Offset.Y != 27 || !sc.settled() {
		t.Fatalf("offset %v settled %v, want 27 and settled", sc.Offset.Y, sc.settled())
	}

	// No clamping: past the end goes to the platform as is.
	ref.ScrollBy(Point{Y: 5000})
	if items := scrollItems(h.commit(), id); len(items) != 1 || items[0].Point.Y != 5000 {
		t.Fatalf("items = %+v, want ItemScrollBy of 5000", items)
	}

	ref.ScrollBy(Point{Y: 10})
	ref.ScrollTo(Point{Y: 40}, false)
	items = scrollItems(h.commit(), id)
	if len(items) != 1 || items[0].Kind != driver.ItemScrollTo || items[0].Point.Y != 40 {
		t.Fatalf("items = %+v, want only the ItemScrollTo to 40", items)
	}

	ref.ScrollBy(Point{})
	if items := scrollItems(h.commit(), id); len(items) != 0 {
		t.Fatalf("a zero delta sent %+v", items)
	}
}

// ScrollBy on a List moves its scroll view and its window with it.
func TestRefScrollByMovesList(t *testing.T) {
	ref := &Ref{}
	h := newHost(t, Size{Width: 200, Height: 300}, func(cx *Scope) Node {
		return List{Ref: ref, Style: Style{Height: Pt(100)}, Count: func() int { return 100 }, EstimatedSize: 20,
			Row: func(*Scope, ListRow) Node { return View{Style: Style{Height: Pt(20)}} }}
	})
	h.commit()
	ref.ScrollBy(Point{Y: 300})
	items := scrollItems(h.commit(), ref.n.id)
	if len(items) != 1 || items[0].Kind != driver.ItemScrollBy || items[0].Point.Y != 300 {
		t.Fatalf("items = %+v, want ItemScrollBy of 300", items)
	}
	if got := ref.n.list.st.offset; got != 300 {
		t.Fatalf("list offset %v, want 300", got)
	}
	if first, _, _ := ref.n.list.st.position(); first != 15 {
		t.Fatalf("first row %v, want 15", first)
	}
}
