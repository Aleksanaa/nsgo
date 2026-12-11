package scheduler

import "testing"

func TestQueueFIFOAndSlotClearing(t *testing.T) {
	var q Queue[*int]
	a, b, c := 1, 2, 3
	q.Push(&a)
	q.Push(&b)
	q.Push(&c)
	if !q.HasPending() {
		t.Fatal("HasPending = false, want true")
	}
	for i, want := range []*int{&a, &b, &c} {
		got, ok := q.Pop()
		if !ok || got != want {
			t.Fatalf("Pop %d = (%v, %v), want (%v, true)", i, got, ok, want)
		}
		if q.items[i] != nil {
			t.Fatalf("slot %d was not cleared after Pop", i)
		}
	}
	if q.HasPending() {
		t.Fatal("HasPending = true after draining")
	}
	if _, ok := q.Pop(); ok {
		t.Fatal("Pop on empty queue returned ok=true")
	}
}

func TestQueueShrinksAfterSustainedLowUtilization(t *testing.T) {
	var q Queue[int]
	spike := QueueShrinkMinCap + 512
	for i := range spike {
		q.Push(i)
	}
	for q.HasPending() {
		q.Pop()
	}
	if q.FinishFlush() {
		t.Fatal("queue shrunk immediately after spike flush")
	}
	peak := q.PeakCap()
	if peak < spike {
		t.Fatalf("PeakCap = %d, want >= %d", peak, spike)
	}

	// QueueShrinkStreak-1 low flushes must not shrink yet.
	for i := range QueueShrinkStreak - 1 {
		q.Push(i)
		q.Pop()
		if q.FinishFlush() {
			t.Fatalf("queue shrunk prematurely on low flush %d", i+1)
		}
	}
	if q.Shrinks() != 0 {
		t.Fatalf("Shrinks = %d before threshold, want 0", q.Shrinks())
	}

	// The QueueShrinkStreak-th low flush triggers shrink down to QueueShrinkFloor.
	q.Push(1)
	q.Pop()
	if !q.FinishFlush() {
		t.Fatal("queue did not shrink at QueueShrinkStreak")
	}
	if q.Shrinks() != 1 {
		t.Fatalf("Shrinks = %d, want 1", q.Shrinks())
	}
	if q.Cap() != QueueShrinkFloor {
		t.Fatalf("Cap after shrink = %d, want %d", q.Cap(), QueueShrinkFloor)
	}
	if q.PeakCap() != peak {
		t.Fatalf("PeakCap changed after shrink: got %d, want %d", q.PeakCap(), peak)
	}
}

func TestQueueAbortResetPreservesPeakAndClearsRemaining(t *testing.T) {
	var q Queue[int]
	for i := range 20 {
		q.Push(i)
	}
	q.Pop()
	q.Pop()
	if got := len(q.Remaining()); got != 18 {
		t.Fatalf("Remaining len = %d, want 18", got)
	}
	q.AbortReset()
	if q.HasPending() || q.Cap() != 0 {
		t.Fatalf("after AbortReset: HasPending=%v Cap=%d, want false, 0", q.HasPending(), q.Cap())
	}
	if q.PeakCap() < 20 {
		t.Fatalf("PeakCap = %d after AbortReset, want >= 20", q.PeakCap())
	}
}
