package driver

import (
	"sync"
	"time"
)

// PointerEventKind names the kind of a global pointer event observed across apps.
type PointerEventKind uint8

const (
	// PointerMove is the pointer moving with no button held.
	PointerMove PointerEventKind = iota + 1
	// PointerDown is a mouse button pressed.
	PointerDown
	// PointerUp is a mouse button released.
	PointerUp
	// PointerDrag is the pointer moving while a mouse button is held.
	PointerDrag
	// PointerScroll is a mouse wheel or touchpad scroll.
	PointerScroll
)

// String names the pointer event kind for logs and diagnostics.
func (k PointerEventKind) String() string {
	switch k {
	case PointerMove:
		return "move"
	case PointerDown:
		return "down"
	case PointerUp:
		return "up"
	case PointerDrag:
		return "drag"
	case PointerScroll:
		return "scroll"
	default:
		return "unknown"
	}
}

// PointerEvent is one global pointer event observed outside the app's windows.
// Point is in desktop screen points (matching Environment.Displays and
// ItemCursorPoint). Delta is the scroll delta for PointerScroll and zero
// otherwise. Time is monotonic in the platform's event clock.
type PointerEvent struct {
	Kind   PointerEventKind
	Button MouseButton
	Clicks int
	Point  Point
	Delta  Point
	Time   time.Duration
}

// DefaultPointerRate is the fallback display rate in Hz used when a platform
// cannot read a monitor's refresh rate.
const DefaultPointerRate = 60.0

// PointerCoalesceInterval converts a display refresh rate in Hz to the minimum
// interval between delivered PointerMove / PointerDrag events.
func PointerCoalesceInterval(hz float64) time.Duration {
	if hz <= 0 {
		hz = DefaultPointerRate
	}
	hz = min(max(hz, 1), 1000)
	return time.Duration(float64(time.Second) / hz)
}

type pointerTimer interface {
	Stop() bool
}

// PointerCoalescer throttles PointerMove and PointerDrag events to at most the
// display rate while delivering PointerDown, PointerUp and PointerScroll
// immediately in causal order. When movement stops, the final coalesced point
// is flushed once the display interval elapses.
type PointerCoalescer struct {
	emitMu sync.Mutex
	mu     sync.Mutex

	interval time.Duration
	emit     func(PointerEvent)
	after    func(time.Duration, func()) pointerTimer

	stopped    bool
	hasLast    bool
	lastTime   time.Duration
	hasPending bool
	pending    PointerEvent
	timer      pointerTimer
	gen        uint64
}

// NewPointerCoalescer returns a coalescer for the given display refresh rate
// in Hz that forwards events to emit.
func NewPointerCoalescer(hz float64, emit func(PointerEvent)) *PointerCoalescer {
	return newPointerCoalescerWithTimer(PointerCoalesceInterval(hz), emit, func(d time.Duration, fn func()) pointerTimer {
		return time.AfterFunc(d, fn)
	})
}

func newPointerCoalescerWithTimer(interval time.Duration, emit func(PointerEvent), after func(time.Duration, func()) pointerTimer) *PointerCoalescer {
	if interval <= 0 {
		interval = PointerCoalesceInterval(DefaultPointerRate)
	}
	return &PointerCoalescer{
		interval: interval,
		emit:     emit,
		after:    after,
	}
}

// SetRate updates the display refresh rate in Hz used to coalesce subsequent
// moves and drags.
func (c *PointerCoalescer) SetRate(hz float64) {
	c.mu.Lock()
	c.interval = PointerCoalesceInterval(hz)
	c.mu.Unlock()
}

// Push records ev and emits any events ready for delivery.
func (c *PointerCoalescer) Push(ev PointerEvent) {
	c.emitMu.Lock()
	defer c.emitMu.Unlock()

	c.mu.Lock()
	if c.stopped || c.emit == nil {
		c.mu.Unlock()
		return
	}

	if ev.Kind == PointerMove || ev.Kind == PointerDrag {
		if !c.hasLast || ev.Time < c.lastTime || ev.Time-c.lastTime >= c.interval {
			c.cancelTimerLocked()
			c.hasPending = false
			c.hasLast = true
			c.lastTime = ev.Time
			emit := c.emit
			c.mu.Unlock()
			emit(ev)
			return
		}
		c.pending = ev
		c.hasPending = true
		if c.timer == nil {
			wait := max(c.interval-(ev.Time-c.lastTime), time.Millisecond)
			c.gen++
			gen := c.gen
			c.timer = c.after(wait, func() { c.flush(gen) })
		}
		c.mu.Unlock()
		return
	}

	var before *PointerEvent
	if c.hasPending {
		p := c.pending
		before = &p
		c.hasPending = false
		c.cancelTimerLocked()
		c.hasLast = true
		c.lastTime = p.Time
	}
	emit := c.emit
	c.mu.Unlock()

	if before != nil {
		emit(*before)
	}
	emit(ev)
}

func (c *PointerCoalescer) flush(gen uint64) {
	c.emitMu.Lock()
	defer c.emitMu.Unlock()

	c.mu.Lock()
	if c.stopped || c.gen != gen || !c.hasPending || c.emit == nil {
		c.mu.Unlock()
		return
	}
	ev := c.pending
	c.hasPending = false
	c.timer = nil
	c.hasLast = true
	c.lastTime = ev.Time
	emit := c.emit
	c.mu.Unlock()

	emit(ev)
}

func (c *PointerCoalescer) cancelTimerLocked() {
	if c.timer != nil {
		c.timer.Stop()
		c.timer = nil
	}
	c.gen++
}

// Stop cancels any pending trailing move flush and prevents further emissions.
func (c *PointerCoalescer) Stop() {
	c.mu.Lock()
	c.stopped = true
	c.hasPending = false
	c.cancelTimerLocked()
	c.mu.Unlock()
}

// PointerClickTracker counts consecutive multi-clicks for platforms whose raw
// global pointer hooks do not supply a click count (Windows WH_MOUSE_LL and
// Linux XInput2).
type PointerClickTracker struct {
	MaxInterval time.Duration
	MaxDistance Points

	hasDown    bool
	lastButton MouseButton
	lastPoint  Point
	lastTime   time.Duration
	clicks     int
	heldClicks [MouseButtonForward + 1]int
}

// Down records a button press at pt and at, returning its 1-based click count.
func (t *PointerClickTracker) Down(button MouseButton, pt Point, at time.Duration) int {
	if button < MouseButtonLeft || button > MouseButtonForward {
		return 0
	}
	maxInterval := t.MaxInterval
	if maxInterval <= 0 {
		maxInterval = 500 * time.Millisecond
	}
	maxDist := t.MaxDistance
	if maxDist <= 0 {
		maxDist = 4
	}
	if t.hasDown && t.lastButton == button && at >= t.lastTime && at-t.lastTime <= maxInterval &&
		abs(pt.X-t.lastPoint.X) <= maxDist && abs(pt.Y-t.lastPoint.Y) <= maxDist {
		t.clicks++
	} else {
		t.clicks = 1
	}
	t.hasDown = true
	t.lastButton = button
	t.lastPoint = pt
	t.lastTime = at
	t.heldClicks[button] = t.clicks
	return t.clicks
}

// Up records a button release and returns the click count of its matching press.
func (t *PointerClickTracker) Up(button MouseButton) int {
	if button < MouseButtonLeft || button > MouseButtonForward {
		return 0
	}
	n := t.heldClicks[button]
	t.heldClicks[button] = 0
	if n == 0 {
		return 1
	}
	return n
}

// Reset forgets held buttons and consecutive click state.
func (t *PointerClickTracker) Reset() {
	t.hasDown = false
	t.lastButton = MouseButtonNone
	t.lastPoint = Point{}
	t.lastTime = 0
	t.clicks = 0
	t.heldClicks = [MouseButtonForward + 1]int{}
}

// PointerWatchState filters raw global pointer events so presses, drags,
// moves and scrolls targeting the app's own windows are excluded while drags
// that started in another app stay tracked even if the pointer crosses one of
// the app's windows.
type PointerWatchState struct {
	Clicks     PointerClickTracker
	ownButtons uint8
	extButtons uint8
}

// Down processes a raw button press.
func (s *PointerWatchState) Down(button MouseButton, pt Point, at time.Duration, ownWindow bool) (PointerEvent, bool) {
	if button < MouseButtonLeft || button > MouseButtonForward {
		return PointerEvent{}, false
	}
	bit := uint8(1 << button)
	if ownWindow {
		s.ownButtons |= bit
		return PointerEvent{}, false
	}
	s.extButtons |= bit
	clicks := s.Clicks.Down(button, pt, at)
	return PointerEvent{Kind: PointerDown, Button: button, Clicks: clicks, Point: pt, Time: at}, true
}

// Up processes a raw button release.
func (s *PointerWatchState) Up(button MouseButton, pt Point, at time.Duration, ownWindow bool) (PointerEvent, bool) {
	if button < MouseButtonLeft || button > MouseButtonForward {
		return PointerEvent{}, false
	}
	bit := uint8(1 << button)
	if s.ownButtons&bit != 0 {
		s.ownButtons &^= bit
		return PointerEvent{}, false
	}
	if s.extButtons&bit != 0 {
		s.extButtons &^= bit
		clicks := s.Clicks.Up(button)
		return PointerEvent{Kind: PointerUp, Button: button, Clicks: clicks, Point: pt, Time: at}, true
	}
	if ownWindow {
		return PointerEvent{}, false
	}
	clicks := s.Clicks.Up(button)
	return PointerEvent{Kind: PointerUp, Button: button, Clicks: clicks, Point: pt, Time: at}, true
}

// Move processes a raw pointer motion. fallbackHeld is an optional button known
// to be held from the platform's pointer mask when the press began before
// observation started.
func (s *PointerWatchState) Move(pt Point, at time.Duration, ownWindow bool, fallbackHeld MouseButton) (PointerEvent, bool) {
	if s.ownButtons != 0 {
		return PointerEvent{}, false
	}
	if s.extButtons != 0 {
		return PointerEvent{Kind: PointerDrag, Button: firstButtonBit(s.extButtons), Point: pt, Time: at}, true
	}
	if ownWindow {
		return PointerEvent{}, false
	}
	if fallbackHeld >= MouseButtonLeft && fallbackHeld <= MouseButtonForward {
		return PointerEvent{Kind: PointerDrag, Button: fallbackHeld, Point: pt, Time: at}, true
	}
	return PointerEvent{Kind: PointerMove, Point: pt, Time: at}, true
}

// Scroll processes a raw scroll event.
func (s *PointerWatchState) Scroll(pt, delta Point, at time.Duration, ownWindow bool) (PointerEvent, bool) {
	if ownWindow {
		return PointerEvent{}, false
	}
	return PointerEvent{Kind: PointerScroll, Point: pt, Delta: delta, Time: at}, true
}

// Reset clears held button masks and click tracking.
func (s *PointerWatchState) Reset() {
	s.ownButtons = 0
	s.extButtons = 0
	s.Clicks.Reset()
}

func firstButtonBit(mask uint8) MouseButton {
	for b := MouseButtonLeft; b <= MouseButtonForward; b++ {
		if mask&(1<<b) != 0 {
			return b
		}
	}
	return MouseButtonNone
}
