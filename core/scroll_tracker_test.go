package core

import (
	"math"
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

func TestScrollTrackerLostAcknowledgementsBoundedAndCompacted(t *testing.T) {
	var st scrollTracker
	// Issue a long burst of unacknowledged ScrollBy and ScrollTo commands.
	for i := range 500 {
		switch i % 5 {
		case 0:
			st.issue(true, false, Point{Y: Points(i * 10)})
		case 1:
			st.issue(false, false, Point{Y: 5})
		case 2:
			st.issue(true, true, Point{Y: Points(i*10 + 100)})
		case 3:
			st.issue(false, false, Point{Y: 3})
		case 4:
			st.issue(false, false, Point{X: 2, Y: -1})
		}
		if len(st.pending) > maxPendingScrolls {
			t.Fatalf("step %d: pending len = %d, exceeds cap %d", i, len(st.pending), maxPendingScrolls)
		}
		if cap(st.pending) > maxPendingScrolls*2 {
			t.Fatalf("step %d: pending cap = %d grew unboundedly", i, cap(st.pending))
		}
	}
	if st.settled() {
		t.Fatal("unacknowledged backlog reported settled")
	}
	// Last 5 commands (495..499):
	// 495: ToInstant Y=4950
	// 496: By Y=+5 -> 4955
	// 497: ToAnim (replay no-op)
	// 498: By Y=+3 -> 4958
	// 499: By X=+2, Y=-1 -> (2, 4957)
	want := Point{X: 2, Y: 4957}
	if st.offset != want {
		t.Fatalf("predicted offset after coalescing = %v, want %v", st.offset, want)
	}

	// A lagging platform report (applied=0) replays the coalesced backlog identically.
	if !st.report(Point{X: 99, Y: 123}, 0) {
		t.Fatal("report at applied=0 was unexpectedly rejected")
	}
	if st.offset != want {
		t.Fatalf("replayed offset with applied=0 = %v, want %v", st.offset, want)
	}

	// Partial acknowledgement shrinks the oversized backing slice when only a few remain.
	if !st.report(Point{X: 0, Y: 4955}, 498) {
		t.Fatal("partial report at applied=498 rejected")
	}
	if len(st.pending) != 2 {
		t.Fatalf("pending len after partial ack = %d, want 2", len(st.pending))
	}
	if cap(st.pending) > scrollPendingCompactCap {
		t.Fatalf("pending cap after partial shrink = %d, want <= %d", cap(st.pending), scrollPendingCompactCap)
	}

	// Final acknowledgement drains and settles cleanly.
	if !st.report(want, 500) {
		t.Fatal("final report at applied=500 rejected")
	}
	if !st.settled() || st.offset != want {
		t.Fatalf("settled=%v offset=%v, want true %v", st.settled(), st.offset, want)
	}
}

func TestScrollTrackerSteadyStateCompactsInPlace(t *testing.T) {
	var st scrollTracker
	for i := uint32(1); i <= 1000; i++ {
		st.issue(true, false, Point{Y: Points(i)})
		if !st.report(Point{Y: Points(i)}, i) {
			t.Fatalf("report %d rejected", i)
		}
		if cap(st.pending) > scrollPendingCompactCap {
			t.Fatalf("iter %d: steady-state cap = %d, want <= %d", i, cap(st.pending), scrollPendingCompactCap)
		}
	}
	if !st.settled() || st.offset.Y != 1000 {
		t.Fatalf("settled=%v offset=%v, want true Y=1000", st.settled(), st.offset)
	}
}

func TestScrollTrackerUint32Wraparound(t *testing.T) {
	st := scrollTracker{
		issued:  math.MaxUint32 - 2,
		applied: math.MaxUint32 - 2,
		offset:  Point{Y: 10},
	}
	// Issue across MaxUint32 -> 0 -> 1 -> 2.
	st.issue(true, false, Point{Y: 100}) // MaxUint32 - 1
	st.issue(false, false, Point{Y: 20}) // MaxUint32
	st.issue(false, false, Point{Y: 30}) // 0 (wrapped!)
	st.issue(true, false, Point{Y: 250}) // 1
	st.issue(false, false, Point{Y: 15}) // 2

	if st.issued != 2 || len(st.pending) != 5 || st.offset.Y != 265 {
		t.Fatalf("post-wrap issue: issued=%d pending=%d offset=%v", st.issued, len(st.pending), st.offset)
	}

	// Report at applied=MaxUint32 acknowledges first two, replays remaining three (0, 1, 2).
	if !st.report(Point{Y: 120}, math.MaxUint32) {
		t.Fatal("report at MaxUint32 rejected")
	}
	if len(st.pending) != 3 || st.applied != math.MaxUint32 || st.offset.Y != 265 {
		t.Fatalf("after MaxUint32 ack: pending=%d applied=%d offset=%v", len(st.pending), st.applied, st.offset)
	}

	// Report at applied=0 crosses wraparound cleanly; pending 1 (To 250) + 2 (By +15) remain.
	if !st.report(Point{Y: 150}, 0) {
		t.Fatal("report at wrapped 0 rejected")
	}
	if len(st.pending) != 2 || st.applied != 0 || st.offset.Y != 265 {
		t.Fatalf("after wrapped 0 ack: pending=%d applied=%d offset=%v", len(st.pending), st.applied, st.offset)
	}

	// Out-of-order report from before wraparound (MaxUint32) must be ignored.
	if st.report(Point{Y: 120}, math.MaxUint32) {
		t.Fatal("out-of-order pre-wrap report was accepted")
	}
	if st.applied != 0 || st.offset.Y != 265 {
		t.Fatalf("out-of-order report mutated state: applied=%d offset=%v", st.applied, st.offset)
	}

	// Report at applied=2 settles completely.
	if !st.report(Point{Y: 265}, 2) {
		t.Fatal("report at 2 rejected")
	}
	if !st.settled() || st.applied != 2 || st.offset.Y != 265 {
		t.Fatalf("after final wrap ack: settled=%v applied=%d offset=%v", st.settled(), st.applied, st.offset)
	}
}

func TestScrollTrackerOutOfOrderAndStaleReports(t *testing.T) {
	var st scrollTracker
	st.issue(true, false, Point{Y: 100}) // 1
	st.issue(true, false, Point{Y: 200}) // 2
	if !st.report(Point{Y: 200}, 2) {
		t.Fatal("report at 2 rejected")
	}
	// Out-of-order report (1 < 2) must not move offset backwards.
	if st.report(Point{Y: 100}, 1) {
		t.Fatal("out-of-order report at 1 accepted")
	}
	if st.offset.Y != 200 || st.applied != 2 {
		t.Fatalf("out-of-order report changed state: offset=%v applied=%d", st.offset, st.applied)
	}
	// Future/stale report exceeding issued (5 > 2) must be ignored.
	if st.report(Point{Y: 500}, 5) {
		t.Fatal("stale future report at 5 accepted")
	}
	if st.offset.Y != 200 || st.applied != 2 {
		t.Fatalf("stale future report changed state: offset=%v applied=%d", st.offset, st.applied)
	}
	// Normal user scroll at same applied serial (2 == 2) updates offset.
	if !st.report(Point{Y: 240}, 2) {
		t.Fatal("user scroll report at current applied serial rejected")
	}
	if st.offset.Y != 240 {
		t.Fatalf("user scroll offset = %v, want 240", st.offset)
	}
}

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
	if sc := ref.n.scroll; sc.offset.Y != 200 || !sc.settled() {
		t.Fatalf("pre-remount state: offset=%v settled=%v", sc.offset, sc.settled())
	}

	// Remount resets counters and issues a single restore ScrollTo (issued=1).
	h.tree.Remount()
	h.commit()
	sc := ref.n.scroll
	if sc.issued != 1 || sc.applied != 0 || sc.offset.Y != 200 || sc.settled() {
		t.Fatalf("post-remount state: issued=%d applied=%d offset=%v settled=%v", sc.issued, sc.applied, sc.offset, sc.settled())
	}

	// A late report from the discarded native view (Count: 5) must be ignored.
	h.tree.Dispatch(driver.Event{Kind: driver.EventScroll, ID: ref.n.id, Point: Point{Y: 10}, Count: 5})
	if sc.offset.Y != 200 || sc.applied != 0 || sc.settled() {
		t.Fatalf("stale pre-remount report corrupted tracker: offset=%v applied=%d settled=%v", sc.offset, sc.applied, sc.settled())
	}

	// The new native view acknowledges the restore scroll (Count: 1) and settles.
	h.tree.Dispatch(driver.Event{Kind: driver.EventScroll, ID: ref.n.id, Point: Point{Y: 200}, Count: 1})
	if sc.offset.Y != 200 || sc.applied != 1 || !sc.settled() {
		t.Fatalf("post-remount ack failed: offset=%v applied=%d settled=%v", sc.offset, sc.applied, sc.settled())
	}
}
