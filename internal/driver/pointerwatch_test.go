package driver

import (
	"testing"
	"time"
)

type fakePointerTimer struct {
	wait    time.Duration
	fn      func()
	stopped bool
}

func (t *fakePointerTimer) Stop() bool {
	was := !t.stopped
	t.stopped = true
	return was
}

func TestPointerEventKindString(t *testing.T) {
	cases := []struct {
		kind PointerEventKind
		want string
	}{
		{PointerMove, "move"},
		{PointerDown, "down"},
		{PointerUp, "up"},
		{PointerDrag, "drag"},
		{PointerScroll, "scroll"},
		{PointerEventKind(0), "unknown"},
		{PointerEventKind(99), "unknown"},
	}
	for _, tc := range cases {
		if got := tc.kind.String(); got != tc.want {
			t.Errorf("PointerEventKind(%d).String() = %q, want %q", tc.kind, got, tc.want)
		}
	}
}

func TestPointerCoalescerLimitsToDisplayRateAndFlushesTail(t *testing.T) {
	var got []PointerEvent
	var timers []*fakePointerTimer
	interval := PointerCoalesceInterval(60)
	c := newPointerCoalescerWithTimer(interval, func(ev PointerEvent) {
		got = append(got, ev)
	}, func(d time.Duration, fn func()) pointerTimer {
		tm := &fakePointerTimer{wait: d, fn: fn}
		timers = append(timers, tm)
		return tm
	})

	// First move emits immediately.
	c.Push(PointerEvent{Kind: PointerMove, Point: Point{X: 1, Y: 1}, Time: 100 * time.Millisecond})
	if len(got) != 1 || got[0].Point != (Point{X: 1, Y: 1}) {
		t.Fatalf("first move = %+v", got)
	}
	// Rapid moves inside one 60 Hz frame are coalesced into one pending tail.
	c.Push(PointerEvent{Kind: PointerMove, Point: Point{X: 2, Y: 2}, Time: 102 * time.Millisecond})
	c.Push(PointerEvent{Kind: PointerMove, Point: Point{X: 3, Y: 3}, Time: 105 * time.Millisecond})
	c.Push(PointerEvent{Kind: PointerMove, Point: Point{X: 4, Y: 4}, Time: 110 * time.Millisecond})
	if len(got) != 1 {
		t.Fatalf("coalesced moves emitted early: %+v", got)
	}
	if len(timers) != 1 {
		t.Fatalf("scheduled %d timers, want 1", len(timers))
	}
	// Firing the timer flushes the latest resting point.
	timers[0].fn()
	if len(got) != 2 || got[1].Point != (Point{X: 4, Y: 4}) || got[1].Time != 110*time.Millisecond {
		t.Fatalf("flushed tail = %+v", got)
	}
	// A move after a full frame interval emits immediately.
	c.Push(PointerEvent{Kind: PointerMove, Point: Point{X: 5, Y: 5}, Time: 110*time.Millisecond + interval})
	if len(got) != 3 || got[2].Point != (Point{X: 5, Y: 5}) {
		t.Fatalf("post-interval move = %+v", got)
	}
}

func TestPointerCoalescerFlushesPendingMoveBeforeClickAndStopCancels(t *testing.T) {
	var got []PointerEvent
	var timers []*fakePointerTimer
	c := newPointerCoalescerWithTimer(16*time.Millisecond, func(ev PointerEvent) {
		got = append(got, ev)
	}, func(d time.Duration, fn func()) pointerTimer {
		tm := &fakePointerTimer{wait: d, fn: fn}
		timers = append(timers, tm)
		return tm
	})

	c.Push(PointerEvent{Kind: PointerMove, Point: Point{X: 10, Y: 10}, Time: 10 * time.Millisecond})
	c.Push(PointerEvent{Kind: PointerMove, Point: Point{X: 20, Y: 20}, Time: 14 * time.Millisecond})
	c.Push(PointerEvent{Kind: PointerDown, Button: MouseButtonLeft, Clicks: 1, Point: Point{X: 20, Y: 20}, Time: 15 * time.Millisecond})
	if len(got) != 3 {
		t.Fatalf("got %d events, want 3: %+v", len(got), got)
	}
	if got[1].Kind != PointerMove || got[1].Point != (Point{X: 20, Y: 20}) {
		t.Fatalf("pending move did not precede click: %+v", got)
	}
	if got[2].Kind != PointerDown || got[2].Button != MouseButtonLeft {
		t.Fatalf("click event = %+v", got[2])
	}
	if !timers[0].stopped {
		t.Fatal("stale timer was not stopped when click flushed pending move")
	}
	// A stale timer callback does nothing.
	timers[0].fn()
	if len(got) != 3 {
		t.Fatalf("stale timer emitted event: %+v", got)
	}

	// Queue a pending drag then Stop: Stop cancels it and blocks future pushes.
	c.Push(PointerEvent{Kind: PointerDrag, Button: MouseButtonLeft, Point: Point{X: 25, Y: 25}, Time: 18 * time.Millisecond})
	c.Stop()
	timers[len(timers)-1].fn()
	c.Push(PointerEvent{Kind: PointerUp, Button: MouseButtonLeft, Clicks: 1, Point: Point{X: 25, Y: 25}, Time: 30 * time.Millisecond})
	if len(got) != 3 {
		t.Fatalf("events delivered after Stop: %+v", got)
	}
}

func TestPointerClickTracker(t *testing.T) {
	tracker := PointerClickTracker{MaxInterval: 400 * time.Millisecond, MaxDistance: 4}
	if c := tracker.Down(MouseButtonLeft, Point{X: 100, Y: 100}, 1000*time.Millisecond); c != 1 {
		t.Fatalf("first click = %d, want 1", c)
	}
	if c := tracker.Up(MouseButtonLeft); c != 1 {
		t.Fatalf("first up = %d, want 1", c)
	}
	// Double click within time and distance.
	if c := tracker.Down(MouseButtonLeft, Point{X: 103, Y: 98}, 1200*time.Millisecond); c != 2 {
		t.Fatalf("double click = %d, want 2", c)
	}
	if c := tracker.Up(MouseButtonLeft); c != 2 {
		t.Fatalf("double up = %d, want 2", c)
	}
	// Triple click.
	if c := tracker.Down(MouseButtonLeft, Point{X: 101, Y: 100}, 1500*time.Millisecond); c != 3 {
		t.Fatalf("triple click = %d, want 3", c)
	}
	if c := tracker.Up(MouseButtonLeft); c != 3 {
		t.Fatalf("triple up = %d, want 3", c)
	}
	// Outside distance resets to 1.
	if c := tracker.Down(MouseButtonLeft, Point{X: 120, Y: 100}, 1600*time.Millisecond); c != 1 {
		t.Fatalf("distant click = %d, want 1", c)
	}
	// Outside interval resets to 1.
	if c := tracker.Down(MouseButtonLeft, Point{X: 120, Y: 100}, 2100*time.Millisecond); c != 1 {
		t.Fatalf("late click = %d, want 1", c)
	}
	// Different button resets to 1.
	if c := tracker.Down(MouseButtonRight, Point{X: 120, Y: 100}, 2200*time.Millisecond); c != 1 {
		t.Fatalf("right click = %d, want 1", c)
	}
	if c := tracker.Up(MouseButtonRight); c != 1 {
		t.Fatalf("right up = %d, want 1", c)
	}
}

func TestEventPointerWatchMergeable(t *testing.T) {
	if !(Event{Kind: EventPointerWatch, Data: &PointerEvent{Kind: PointerMove}}).Mergeable() {
		t.Fatal("PointerMove should be mergeable")
	}
	if !(Event{Kind: EventPointerWatch, Data: &PointerEvent{Kind: PointerDrag}}).Mergeable() {
		t.Fatal("PointerDrag should be mergeable")
	}
	for _, k := range []PointerEventKind{PointerDown, PointerUp, PointerScroll} {
		if (Event{Kind: EventPointerWatch, Data: &PointerEvent{Kind: k}}).Mergeable() {
			t.Fatalf("%v should not be mergeable", k)
		}
	}
}

func TestPointerWatchStateExcludesOwnWindowsAndTracksDrags(t *testing.T) {
	var st PointerWatchState
	// Move over own window is excluded.
	if _, ok := st.Move(Point{X: 10, Y: 10}, 10*time.Millisecond, true, MouseButtonNone); ok {
		t.Fatal("move over own window was not excluded")
	}
	// Press in own window and drag outside stays excluded until release.
	if _, ok := st.Down(MouseButtonLeft, Point{X: 10, Y: 10}, 20*time.Millisecond, true); ok {
		t.Fatal("down in own window was not excluded")
	}
	if _, ok := st.Move(Point{X: 500, Y: 500}, 30*time.Millisecond, false, MouseButtonNone); ok {
		t.Fatal("drag from own window outside was not excluded")
	}
	if _, ok := st.Up(MouseButtonLeft, Point{X: 500, Y: 500}, 40*time.Millisecond, false); ok {
		t.Fatal("up from own window outside was not excluded")
	}

	// Press in another app and drag across own window keeps delivering drag and up.
	ev, ok := st.Down(MouseButtonLeft, Point{X: 400, Y: 400}, 100*time.Millisecond, false)
	if !ok || ev.Kind != PointerDown || ev.Button != MouseButtonLeft || ev.Clicks != 1 {
		t.Fatalf("external down = %+v, %v", ev, ok)
	}
	ev, ok = st.Move(Point{X: 15, Y: 15}, 120*time.Millisecond, true, MouseButtonNone)
	if !ok || ev.Kind != PointerDrag || ev.Button != MouseButtonLeft {
		t.Fatalf("external drag over own window = %+v, %v", ev, ok)
	}
	ev, ok = st.Up(MouseButtonLeft, Point{X: 15, Y: 15}, 140*time.Millisecond, true)
	if !ok || ev.Kind != PointerUp || ev.Button != MouseButtonLeft || ev.Clicks != 1 {
		t.Fatalf("external up over own window = %+v, %v", ev, ok)
	}

	// Scroll over own window excluded; scroll over other app delivered.
	if _, ok := st.Scroll(Point{X: 15, Y: 15}, Point{Y: -1}, 160*time.Millisecond, true); ok {
		t.Fatal("scroll over own window was not excluded")
	}
	ev, ok = st.Scroll(Point{X: 300, Y: 300}, Point{Y: -1}, 180*time.Millisecond, false)
	if !ok || ev.Kind != PointerScroll || ev.Delta.Y != -1 {
		t.Fatalf("external scroll = %+v, %v", ev, ok)
	}
}
