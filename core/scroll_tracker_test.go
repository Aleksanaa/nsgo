package core

import (
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

func TestScrollTrackerRemountIgnoresStalePreRemountReports(t *testing.T) {
	ref := &Ref{}
	h := newHost(t, Size{Width: 240, Height: 200}, func(*Scope) Node {
		return Scroll{Ref: ref, Style: Style{Height: Pt(80)}, Children: []Node{View{Style: Style{Height: Pt(800)}}}}
	})
	defer h.root.Dispose()
	h.commit()
	// Issue several scrolls before remount so issued climbs past 1.
	for i := 1; i <= 5; i++ {
		ref.ScrollTo(Point{Y: Points(i * 40)}, false)
		h.commit()
	}
	h.tree.Dispatch(driver.Event{Kind: driver.EventScroll, ID: ref.n.id, Point: Point{Y: 200}, Count: 5})
	if sc := ref.n.scroll; sc.Offset.Y != 200 || !sc.settled() {
		t.Fatalf("pre-remount state: offset=%v settled=%v", sc.Offset, sc.settled())
	}

	// Remount resets counters and issues a single restore ScrollTo (issued=1).
	h.tree.Remount()
	h.commit()
	sc := ref.n.scroll
	if sc.Issued() != 1 || sc.Applied() != 0 || sc.Offset.Y != 200 || sc.settled() {
		t.Fatalf("post-remount state: issued=%d applied=%d offset=%v settled=%v", sc.Issued(), sc.Applied(), sc.Offset, sc.settled())
	}

	// A late report from the discarded native view (Count: 5) must be ignored.
	h.tree.Dispatch(driver.Event{Kind: driver.EventScroll, ID: ref.n.id, Point: Point{Y: 10}, Count: 5})
	if sc.Offset.Y != 200 || sc.Applied() != 0 || sc.settled() {
		t.Fatalf("stale pre-remount report corrupted tracker: offset=%v applied=%d settled=%v", sc.Offset, sc.Applied(), sc.settled())
	}

	// The new native view acknowledges the restore scroll (Count: 1) and settles.
	h.tree.Dispatch(driver.Event{Kind: driver.EventScroll, ID: ref.n.id, Point: Point{Y: 200}, Count: 1})
	if sc.Offset.Y != 200 || sc.Applied() != 1 || !sc.settled() {
		t.Fatalf("post-remount ack failed: offset=%v applied=%d settled=%v", sc.Offset, sc.Applied(), sc.settled())
	}
}
