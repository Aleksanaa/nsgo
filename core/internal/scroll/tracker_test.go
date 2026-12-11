package scroll

import (
	"math"
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

func TestTrackerLostAcknowledgementsBoundedAndCompacted(t *testing.T) {
	var st Tracker
	for i := range 500 {
		switch i % 5 {
		case 0:
			st.Issue(true, false, driver.Point{Y: driver.Points(i * 10)})
		case 1:
			st.Issue(false, false, driver.Point{Y: 5})
		case 2:
			st.Issue(true, true, driver.Point{Y: driver.Points(i*10 + 100)})
		case 3:
			st.Issue(false, false, driver.Point{Y: 3})
		case 4:
			st.Issue(false, false, driver.Point{X: 2, Y: -1})
		}
		if len(st.pending) > MaxPending {
			t.Fatalf("step %d: pending len = %d, exceeds cap %d", i, len(st.pending), MaxPending)
		}
		if cap(st.pending) > MaxPending*2 {
			t.Fatalf("step %d: pending cap = %d grew unboundedly", i, cap(st.pending))
		}
	}
	if st.Settled() {
		t.Fatal("unacknowledged backlog reported settled")
	}
	want := driver.Point{X: 2, Y: 4957}
	if st.Offset != want {
		t.Fatalf("predicted offset after coalescing = %v, want %v", st.Offset, want)
	}
	if !st.Report(driver.Point{X: 99, Y: 123}, 0) {
		t.Fatal("report at applied=0 was unexpectedly rejected")
	}
	if st.Offset != want {
		t.Fatalf("replayed offset with applied=0 = %v, want %v", st.Offset, want)
	}
	if !st.Report(driver.Point{X: 0, Y: 4955}, 498) {
		t.Fatal("partial report at applied=498 rejected")
	}
	if st.PendingLen() != 2 {
		t.Fatalf("pending len after partial ack = %d, want 2", st.PendingLen())
	}
	if cap(st.pending) > CompactCap {
		t.Fatalf("pending cap after partial shrink = %d, want <= %d", cap(st.pending), CompactCap)
	}
	if !st.Report(want, 500) {
		t.Fatal("final report at applied=500 rejected")
	}
	if !st.Settled() || st.Offset != want {
		t.Fatalf("settled=%v offset=%v, want true %v", st.Settled(), st.Offset, want)
	}
}

func TestTrackerSteadyStateCompactsInPlace(t *testing.T) {
	var st Tracker
	for i := uint32(1); i <= 1000; i++ {
		st.Issue(true, false, driver.Point{Y: driver.Points(i)})
		if !st.Report(driver.Point{Y: driver.Points(i)}, i) {
			t.Fatalf("report %d rejected", i)
		}
		if cap(st.pending) > CompactCap {
			t.Fatalf("iter %d: steady-state cap = %d, want <= %d", i, cap(st.pending), CompactCap)
		}
	}
	if !st.Settled() || st.Offset.Y != 1000 {
		t.Fatalf("settled=%v offset=%v, want true Y=1000", st.Settled(), st.Offset)
	}
}

func TestTrackerUint32Wraparound(t *testing.T) {
	st := Tracker{
		issued:  math.MaxUint32 - 2,
		applied: math.MaxUint32 - 2,
		Offset:  driver.Point{Y: 10},
	}
	st.Issue(true, false, driver.Point{Y: 100}) // MaxUint32 - 1
	st.Issue(false, false, driver.Point{Y: 20}) // MaxUint32
	st.Issue(false, false, driver.Point{Y: 30}) // 0
	st.Issue(true, false, driver.Point{Y: 250}) // 1
	st.Issue(false, false, driver.Point{Y: 15}) // 2

	if st.Issued() != 2 || st.PendingLen() != 5 || st.Offset.Y != 265 {
		t.Fatalf("post-wrap issue: issued=%d pending=%d offset=%v", st.Issued(), st.PendingLen(), st.Offset)
	}
	if !st.Report(driver.Point{Y: 120}, math.MaxUint32) {
		t.Fatal("report at MaxUint32 rejected")
	}
	if st.PendingLen() != 3 || st.Applied() != math.MaxUint32 || st.Offset.Y != 265 {
		t.Fatalf("after MaxUint32 ack: pending=%d applied=%d offset=%v", st.PendingLen(), st.Applied(), st.Offset)
	}
	if !st.Report(driver.Point{Y: 150}, 0) {
		t.Fatal("report at wrapped 0 rejected")
	}
	if st.PendingLen() != 2 || st.Applied() != 0 || st.Offset.Y != 265 {
		t.Fatalf("after wrapped 0 ack: pending=%d applied=%d offset=%v", st.PendingLen(), st.Applied(), st.Offset)
	}
	if st.Report(driver.Point{Y: 120}, math.MaxUint32) {
		t.Fatal("out-of-order pre-wrap report was accepted")
	}
	if !st.Report(driver.Point{Y: 265}, 2) {
		t.Fatal("report at 2 rejected")
	}
	if !st.Settled() || st.Applied() != 2 || st.Offset.Y != 265 {
		t.Fatalf("after final wrap ack: settled=%v applied=%d offset=%v", st.Settled(), st.Applied(), st.Offset)
	}
}

func TestTrackerOutOfOrderAndStaleReports(t *testing.T) {
	var st Tracker
	st.Issue(true, false, driver.Point{Y: 100})
	st.Issue(true, false, driver.Point{Y: 200})
	if !st.Report(driver.Point{Y: 200}, 2) {
		t.Fatal("report at 2 rejected")
	}
	if st.Report(driver.Point{Y: 100}, 1) {
		t.Fatal("out-of-order report at 1 accepted")
	}
	if st.Report(driver.Point{Y: 500}, 5) {
		t.Fatal("stale future report at 5 accepted")
	}
	if !st.Report(driver.Point{Y: 240}, 2) || st.Offset.Y != 240 {
		t.Fatalf("user scroll at current applied serial failed: offset=%v", st.Offset)
	}
}

func TestTrackerCancelResetUpdateAndReplayVisible(t *testing.T) {
	var st Tracker
	st.Offset = driver.Point{Y: 10}
	st.Issue(true, false, driver.Point{Y: 500})
	st.Issue(false, false, driver.Point{Y: 20})

	// ReplayVisible clamps instant ScrollTo targets, then applies ScrollBy.
	vis := st.ReplayVisible(func(cur, target driver.Point) driver.Point {
		cur.Y = min(target.Y, 100)
		return cur
	})
	if vis.Y != 120 {
		t.Fatalf("ReplayVisible = %v, want Y=120", vis)
	}

	// UpdateLastTo updates the pending ScrollTo target.
	if !st.UpdateLastTo(driver.Point{Y: 300}) {
		t.Fatal("UpdateLastTo returned false")
	}
	vis = st.ReplayVisible(func(cur, target driver.Point) driver.Point {
		cur.Y = target.Y
		return cur
	})
	if vis.Y != 320 {
		t.Fatalf("ReplayVisible after UpdateLastTo = %v, want Y=320", vis)
	}

	// CancelLast restores the offset before the last command.
	st.CancelLast()
	if st.Issued() != 1 || st.PendingLen() != 1 || st.Offset.Y != 500 {
		t.Fatalf("after CancelLast: issued=%d pending=%d offset=%v", st.Issued(), st.PendingLen(), st.Offset)
	}

	// Reset clears pending commands and sequence counters while keeping Offset.
	st.Reset()
	if !st.Settled() || st.Issued() != 0 || st.Applied() != 0 || st.Offset.Y != 500 {
		t.Fatalf("after Reset: settled=%v issued=%d applied=%d offset=%v", st.Settled(), st.Issued(), st.Applied(), st.Offset)
	}
}
