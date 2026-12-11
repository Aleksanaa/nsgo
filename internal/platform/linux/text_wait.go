package linux

import (
	"context"
	"errors"
	"sync"
	"sync/atomic"
	"time"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

// Cross-thread GTK<->engine text wait contract (docs/architecture/text.md).
//
// This file has no Linux build tag so the bidirectional wait coordinator,
// reentrancy guards, timeout/cancellation semantics, and font-extent metadata
// cache are verified under -race on every host.
//
// Two synchronous wait directions exist in windowed Linux mode:
//
//  1. Engine -> GTK main thread (textOpKind): pure Pango/Cairo/Fontconfig work
//     queued on the high-priority main-thread dispatcher. Tasks on this queue
//     must never re-enter GTK widget layout, allocation, event dispatch, or
//     synchronously wait on the engine.
//
//  2. GTK main thread -> Engine (engineWaitKind): bounded synchronous RPCs for
//     resize, keyDown, and engine shutdown. Each wait must pump pure text tasks
//     while blocked so an engine goroutine issuing Direction 1 text operations
//     never deadlocks, and must never be invoked reentrantly from inside a pure
//     text drain.

var (
	// errTextWaitClosed reports that a surface's text wait gate closed before
	// a dispatched pure text operation could execute.
	errTextWaitClosed = errors.New("linux: text wait gate closed")
	// errTextOpDisallowed reports an attempt to dispatch an operation outside
	// the pure text reentrancy allowlist.
	errTextOpDisallowed = errors.New("linux: disallowed text wait operation")
	// errIllegalReentrancy reports an attempt to start a GTK->engine
	// synchronous wait while already executing a pure text drain callback.
	errIllegalReentrancy = errors.New("linux: illegal GTK->engine wait inside pure text drain")
)

// textOpKind enumerates the allowlisted pure Pango/Cairo/Fontconfig operations
// permitted to travel from non-GTK threads onto the GTK main thread.
type textOpKind uint8

const (
	textOpInvalid textOpKind = iota
	textOpPrepareAttachment
	textOpFontExtent
	textOpMeasure
	textOpLayout
	textOpCaretLines
	textOpRegisterFont
	textOpReleaseContexts
	textOpRenderDrawing
)

func (k textOpKind) allowed() bool {
	return k >= textOpPrepareAttachment && k <= textOpRenderDrawing
}

func (k textOpKind) String() string {
	switch k {
	case textOpPrepareAttachment:
		return "prepare_attachment"
	case textOpFontExtent:
		return "font_extent"
	case textOpMeasure:
		return "measure"
	case textOpLayout:
		return "layout"
	case textOpCaretLines:
		return "caret_lines"
	case textOpRegisterFont:
		return "register_font"
	case textOpReleaseContexts:
		return "release_contexts"
	case textOpRenderDrawing:
		return "render_drawing"
	default:
		return "invalid"
	}
}

// engineWaitKind enumerates the allowlisted synchronous waits the GTK main
// thread may perform on the engine goroutine while draining pure text work.
type engineWaitKind uint8

const (
	engineWaitInvalid engineWaitKind = iota
	engineWaitResize
	engineWaitKeyDown
	engineWaitShutdown
)

func (k engineWaitKind) allowed() bool {
	return k >= engineWaitResize && k <= engineWaitShutdown
}

func (k engineWaitKind) String() string {
	switch k {
	case engineWaitResize:
		return "resize"
	case engineWaitKeyDown:
		return "keydown"
	case engineWaitShutdown:
		return "shutdown"
	default:
		return "invalid"
	}
}

// engineWaitResult describes how a GTK->engine synchronous wait concluded.
type engineWaitResult uint8

const (
	waitCompleted engineWaitResult = iota + 1
	waitTimedOut
	waitClosed
	waitRejected
)

func (r engineWaitResult) String() string {
	switch r {
	case waitCompleted:
		return "completed"
	case waitTimedOut:
		return "timed_out"
	case waitClosed:
		return "closed"
	case waitRejected:
		return "rejected"
	default:
		return "unknown"
	}
}

// textWaitGate bounds the lifetime of cross-thread text and input waits for a
// single surface. Close must be called on the GTK main thread so it is strictly
// ordered with respect to pure text tasks running on that thread.
type textWaitGate struct {
	closed     chan struct{}
	closedFlag atomic.Bool
	once       sync.Once
}

func newTextWaitGate() textWaitGate {
	return textWaitGate{closed: make(chan struct{})}
}

// Close marks the surface closed for text dispatch and unblocks any callers
// waiting in run or waitForEngine.
func (g *textWaitGate) Close() {
	if g == nil {
		return
	}
	g.closedFlag.Store(true)
	g.once.Do(func() {
		if g.closed != nil {
			close(g.closed)
		}
	})
}

// Closed reports whether Close has been called.
func (g *textWaitGate) Closed() bool {
	return g != nil && g.closedFlag.Load()
}

// Done returns a channel closed when Close runs, or nil on a zero-value gate.
func (g *textWaitGate) Done() <-chan struct{} {
	if g == nil {
		return nil
	}
	return g.closed
}

const (
	textReqPending int32 = iota
	textReqRunning
	textReqDone
	textReqCancelled
)

type textWaitRequest struct {
	state atomic.Int32
	done  chan struct{}
}

// textWaitStats captures diagnostic counters for a textDispatcher.
type textWaitStats struct {
	Dispatched        uint64
	Drained           uint64
	Cancelled         uint64
	TimedOut          uint64
	ClosedAborts      uint64
	ReentrancyRejects uint64
}

// textDispatcher coordinates Direction 1 (engine->GTK pure text tasks and
// deferred native releases) and Direction 2 (GTK->engine synchronous waits that
// pump pure text tasks).
type textDispatcher struct {
	mu         sync.Mutex
	tasks      []func()
	releases   []func()
	scheduled  bool
	wake       chan struct{}
	onMain     func() bool
	onSchedule func()

	reqPool sync.Pool

	drainDepth atomic.Int32
	waitDepth  atomic.Int32

	dispatched        atomic.Uint64
	drained           atomic.Uint64
	cancelled         atomic.Uint64
	timedOut          atomic.Uint64
	closedAborts      atomic.Uint64
	reentrancyRejects atomic.Uint64
}

func newTextDispatcher(onMain func() bool, onSchedule func()) *textDispatcher {
	d := &textDispatcher{
		wake:       make(chan struct{}, 1),
		onMain:     onMain,
		onSchedule: onSchedule,
	}
	d.reqPool.New = func() any {
		return &textWaitRequest{done: make(chan struct{}, 1)}
	}
	return d
}

func (d *textDispatcher) isOnMain() bool {
	return d.onMain != nil && d.onMain()
}

func (d *textDispatcher) signalWake() {
	select {
	case d.wake <- struct{}{}:
	default:
	}
}

func (d *textDispatcher) stats() textWaitStats {
	return textWaitStats{
		Dispatched:        d.dispatched.Load(),
		Drained:           d.drained.Load(),
		Cancelled:         d.cancelled.Load(),
		TimedOut:          d.timedOut.Load(),
		ClosedAborts:      d.closedAborts.Load(),
		ReentrancyRejects: d.reentrancyRejects.Load(),
	}
}

// run executes fn on the GTK main thread under the pure text contract.
//
// If timeout > 0 and expires before the main thread claims the task, the task
// is atomically cancelled so it is skipped when later drained and run returns
// (false, context.DeadlineExceeded). If gate closes first, run unblocks
// immediately and returns (false, errTextWaitClosed).
func (d *textDispatcher) run(gate *textWaitGate, op textOpKind, timeout time.Duration, fn func()) (bool, error) {
	if !op.allowed() {
		return false, errTextOpDisallowed
	}
	if d.isOnMain() {
		if gate.Closed() {
			d.closedAborts.Add(1)
			return false, errTextWaitClosed
		}
		d.dispatched.Add(1)
		fn()
		d.drained.Add(1)
		return true, nil
	}
	if gate.Closed() {
		d.closedAborts.Add(1)
		return false, errTextWaitClosed
	}

	req := d.reqPool.Get().(*textWaitRequest)
	req.state.Store(textReqPending)
	var ran bool

	d.dispatched.Add(1)
	d.mu.Lock()
	d.tasks = append(d.tasks, func() {
		if !req.state.CompareAndSwap(textReqPending, textReqRunning) {
			return
		}
		if !gate.Closed() {
			fn()
			ran = true
			d.drained.Add(1)
		}
		req.state.Store(textReqDone)
		req.done <- struct{}{}
	})
	schedule := !d.scheduled && d.onSchedule != nil
	if schedule {
		d.scheduled = true
	}
	d.mu.Unlock()

	d.signalWake()
	if schedule {
		d.onSchedule()
	}

	var timer *time.Timer
	var timerC <-chan time.Time
	if timeout > 0 {
		timer = time.NewTimer(timeout)
		defer timer.Stop()
		timerC = timer.C
	}

	closedCh := gate.Done()
	select {
	case <-req.done:
		d.reqPool.Put(req)
		if !ran {
			d.closedAborts.Add(1)
			return false, errTextWaitClosed
		}
		return true, nil
	case <-closedCh:
		if req.state.CompareAndSwap(textReqPending, textReqCancelled) {
			d.cancelled.Add(1)
		}
		d.closedAborts.Add(1)
		return false, errTextWaitClosed
	case <-timerC:
		if req.state.CompareAndSwap(textReqPending, textReqCancelled) {
			d.cancelled.Add(1)
			d.timedOut.Add(1)
			return false, context.DeadlineExceeded
		}
		// Main thread already claimed the task; return its result if ready,
		// otherwise honor the caller's wait budget immediately without pooling req.
		select {
		case <-req.done:
			d.reqPool.Put(req)
			if !ran {
				d.closedAborts.Add(1)
				return false, errTextWaitClosed
			}
			return true, nil
		default:
			d.timedOut.Add(1)
			return false, context.DeadlineExceeded
		}
	}
}

// deferRelease runs fn immediately on the main thread, or queues it onto the
// asynchronous release queue when called from another thread.
func (d *textDispatcher) deferRelease(fn func()) {
	if fn == nil {
		return
	}
	if d.isOnMain() {
		fn()
		return
	}
	d.mu.Lock()
	d.releases = append(d.releases, fn)
	schedule := !d.scheduled && d.onSchedule != nil
	if schedule {
		d.scheduled = true
	}
	d.mu.Unlock()
	if schedule {
		d.onSchedule()
	}
}

// drain executes every queued pure text task and deferred release on the main
// thread. Only the scheduled idle callback passes clearScheduled=true so a
// pending high-priority source is never double-scheduled or lost.
func (d *textDispatcher) drain(clearScheduled bool) {
	d.drainDepth.Add(1)
	defer d.drainDepth.Add(-1)
	for {
		d.mu.Lock()
		tasks := d.tasks
		d.tasks = nil
		releases := d.releases
		d.releases = nil
		if len(tasks) == 0 && len(releases) == 0 {
			if clearScheduled {
				d.scheduled = false
			}
			d.mu.Unlock()
			return
		}
		d.mu.Unlock()
		for _, fn := range tasks {
			fn()
		}
		for _, fn := range releases {
			fn()
		}
	}
}

// waitForEngine waits on the GTK main thread for done while draining queued
// pure text requests so the engine never deadlocks on Direction 1 calls.
//
// Calling waitForEngine from inside a pure text drain callback is rejected
// immediately with waitRejected. Non-shutdown waits abort immediately with
// waitClosed if gate closes. If timeout > 0 elapses first, waitForEngine
// returns waitTimedOut.
func (d *textDispatcher) waitForEngine(kind engineWaitKind, gate *textWaitGate, done <-chan struct{}, timeout time.Duration) engineWaitResult {
	if !kind.allowed() || d.drainDepth.Load() > 0 {
		d.reentrancyRejects.Add(1)
		return waitRejected
	}
	var closedCh <-chan struct{}
	if kind != engineWaitShutdown {
		if gate.Closed() {
			d.closedAborts.Add(1)
			return waitClosed
		}
		closedCh = gate.Done()
	}

	d.waitDepth.Add(1)
	defer d.waitDepth.Add(-1)

	var timer *time.Timer
	var timerC <-chan time.Time
	if timeout > 0 {
		timer = time.NewTimer(timeout)
		defer timer.Stop()
		timerC = timer.C
	}

	for {
		d.drain(false)
		select {
		case <-done:
			if kind == engineWaitShutdown {
				d.drain(false)
			}
			return waitCompleted
		default:
		}
		select {
		case <-done:
			if kind == engineWaitShutdown {
				d.drain(false)
			}
			return waitCompleted
		case <-closedCh:
			d.closedAborts.Add(1)
			return waitClosed
		case <-d.wake:
		case <-timerC:
			d.timedOut.Add(1)
			return waitTimedOut
		}
	}
}

// waitForEngineBool is waitForEngine for boolean reply channels (DispatchKeyDown).
func (d *textDispatcher) waitForEngineBool(kind engineWaitKind, gate *textWaitGate, done <-chan bool, timeout time.Duration) (bool, engineWaitResult) {
	if !kind.allowed() || d.drainDepth.Load() > 0 {
		d.reentrancyRejects.Add(1)
		return false, waitRejected
	}
	var closedCh <-chan struct{}
	if kind != engineWaitShutdown {
		if gate.Closed() {
			d.closedAborts.Add(1)
			return false, waitClosed
		}
		closedCh = gate.Done()
	}

	d.waitDepth.Add(1)
	defer d.waitDepth.Add(-1)

	var timer *time.Timer
	var timerC <-chan time.Time
	if timeout > 0 {
		timer = time.NewTimer(timeout)
		defer timer.Stop()
		timerC = timer.C
	}

	for {
		d.drain(false)
		select {
		case v := <-done:
			return v, waitCompleted
		default:
		}
		select {
		case v := <-done:
			return v, waitCompleted
		case <-closedCh:
			d.closedAborts.Add(1)
			return false, waitClosed
		case <-d.wake:
		case <-timerC:
			d.timedOut.Add(1)
			return false, waitTimedOut
		}
	}
}

const maxFontExtentEntries = 256

type fontExtentKey struct {
	font driver.FontKey
	ui   string
}

// fontExtentCache is a bounded thread-safe cache of pure Go FontExtent values
// populated by Pango on the GTK main thread and read lock-free of main-thread
// hops on the engine goroutine during Prepare and fontExtent probes.
// It is cleared whenever text contexts reset (RegisterFont or UI font change).
type fontExtentCache struct {
	mu      sync.RWMutex
	entries map[fontExtentKey]driver.FontExtent
}

func (c *fontExtentCache) get(f driver.Font, ui string) (driver.FontExtent, bool) {
	if c == nil {
		return driver.FontExtent{}, false
	}
	key := fontExtentKey{font: driver.FontKeyOf(f), ui: ui}
	c.mu.RLock()
	ext, ok := c.entries[key]
	c.mu.RUnlock()
	return ext, ok
}

func (c *fontExtentCache) set(f driver.Font, ui string, ext driver.FontExtent) {
	if c == nil {
		return
	}
	key := fontExtentKey{font: driver.FontKeyOf(f), ui: ui}
	c.mu.Lock()
	if c.entries == nil {
		c.entries = make(map[fontExtentKey]driver.FontExtent, 16)
	} else if len(c.entries) >= maxFontExtentEntries {
		clear(c.entries)
	}
	c.entries[key] = ext
	c.mu.Unlock()
}

func (c *fontExtentCache) clear() {
	if c == nil {
		return
	}
	c.mu.Lock()
	clear(c.entries)
	c.mu.Unlock()
}
