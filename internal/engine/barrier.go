package engine

import (
	"context"
	"errors"
	"sync"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

var (
	// ErrEngineStopped is returned when a bounded wait cannot complete because
	// the engine stopped or exited first.
	ErrEngineStopped = errors.New("engine: stopped")
	// ErrSurfaceClosed is returned when a surface barrier cannot complete
	// because the surface closed, detached, or was fault-isolated first.
	ErrSurfaceClosed = errors.New("engine: surface closed")
)

// SequencedMounter is an optional Platform interface that receives each
// commit's monotonically increasing per-surface sequence number alongside its
// MountBatch. Asynchronous backends can use the sequence number to call
// Engine.MarkApplied and Engine.MarkPresented once native mounting and on-screen
// presentation complete.
type SequencedMounter interface {
	Platform
	MountCommit(seq uint64, batch *driver.MountBatch)
}

type seqWaiter struct {
	seq  uint64
	done chan struct{}
}

type surfaceProgress struct {
	committed        uint64
	applied          uint64
	presented        uint64
	closed           bool
	appliedWaiters   []seqWaiter
	presentedWaiters []seqWaiter
}

// commitTracker records per-surface commit, native-apply, and screen-presentation
// sequence numbers and coordinates WaitApplied / WaitPresented barriers.
type commitTracker struct {
	mu       sync.Mutex
	stopped  bool
	surfaces map[uint32]*surfaceProgress
}

func (t *commitTracker) surfaceLocked(id uint32) *surfaceProgress {
	if t.surfaces == nil {
		t.surfaces = make(map[uint32]*surfaceProgress, 2)
	}
	sp := t.surfaces[id]
	if sp == nil {
		sp = &surfaceProgress{}
		t.surfaces[id] = sp
	}
	return sp
}

func (t *commitTracker) openSurface(id uint32) {
	t.mu.Lock()
	sp := t.surfaceLocked(id)
	sp.closed = false
	t.mu.Unlock()
}

func (t *commitTracker) recordCommit(id uint32) uint64 {
	t.mu.Lock()
	sp := t.surfaceLocked(id)
	sp.committed++
	seq := sp.committed
	t.mu.Unlock()
	return seq
}

func (t *commitTracker) commitSeq(id uint32) uint64 {
	t.mu.Lock()
	var seq uint64
	if sp := t.surfaces[id]; sp != nil {
		seq = sp.committed
	}
	t.mu.Unlock()
	return seq
}

func (t *commitTracker) markApplied(id uint32, seq uint64) {
	t.mu.Lock()
	sp := t.surfaceLocked(id)
	if seq > sp.applied {
		sp.applied = seq
		sp.appliedWaiters = wakeSeqWaiters(sp.appliedWaiters, sp.applied)
	}
	t.mu.Unlock()
}

func (t *commitTracker) markPresented(id uint32, seq uint64) {
	t.mu.Lock()
	sp := t.surfaceLocked(id)
	if seq > sp.presented {
		sp.presented = seq
		sp.presentedWaiters = wakeSeqWaiters(sp.presentedWaiters, sp.presented)
	}
	t.mu.Unlock()
}

func (t *commitTracker) closeSurface(id uint32) {
	t.mu.Lock()
	sp := t.surfaceLocked(id)
	sp.closed = true
	for _, w := range sp.appliedWaiters {
		close(w.done)
	}
	sp.appliedWaiters = nil
	for _, w := range sp.presentedWaiters {
		close(w.done)
	}
	sp.presentedWaiters = nil
	t.mu.Unlock()
}

func (t *commitTracker) closeAll() {
	t.mu.Lock()
	t.stopped = true
	for _, sp := range t.surfaces {
		for _, w := range sp.appliedWaiters {
			close(w.done)
		}
		sp.appliedWaiters = nil
		for _, w := range sp.presentedWaiters {
			close(w.done)
		}
		sp.presentedWaiters = nil
	}
	t.mu.Unlock()
}

func (t *commitTracker) removeWaiter(id uint32, presented bool, ch chan struct{}) {
	t.mu.Lock()
	defer t.mu.Unlock()
	sp := t.surfaces[id]
	if sp == nil {
		return
	}
	waiters := &sp.appliedWaiters
	if presented {
		waiters = &sp.presentedWaiters
	}
	for i, w := range *waiters {
		if w.done == ch {
			last := len(*waiters) - 1
			(*waiters)[i] = (*waiters)[last]
			(*waiters)[last] = seqWaiter{}
			*waiters = (*waiters)[:last]
			return
		}
	}
}

func wakeSeqWaiters(waiters []seqWaiter, reached uint64) []seqWaiter {
	kept := waiters[:0]
	for _, w := range waiters {
		if w.seq <= reached {
			close(w.done)
		} else {
			kept = append(kept, w)
		}
	}
	clear(waiters[len(kept):])
	return kept
}

func (t *commitTracker) wait(ctx context.Context, id uint32, presented bool, exited <-chan struct{}) error {
	t.mu.Lock()
	if t.stopped {
		t.mu.Unlock()
		return ErrEngineStopped
	}
	sp := t.surfaces[id]
	if sp == nil {
		t.mu.Unlock()
		return nil
	}
	target := sp.committed
	if target == 0 {
		closed := sp.closed
		t.mu.Unlock()
		if closed {
			return ErrSurfaceClosed
		}
		return nil
	}
	cur := sp.applied
	if presented {
		cur = sp.presented
	}
	if cur >= target {
		t.mu.Unlock()
		return nil
	}
	if sp.closed {
		t.mu.Unlock()
		return ErrSurfaceClosed
	}
	ch := make(chan struct{})
	if presented {
		sp.presentedWaiters = append(sp.presentedWaiters, seqWaiter{seq: target, done: ch})
	} else {
		sp.appliedWaiters = append(sp.appliedWaiters, seqWaiter{seq: target, done: ch})
	}
	t.mu.Unlock()

	select {
	case <-ch:
		t.mu.Lock()
		defer t.mu.Unlock()
		if sp := t.surfaces[id]; sp != nil {
			cur := sp.applied
			if presented {
				cur = sp.presented
			}
			if cur >= target {
				return nil
			}
			if sp.closed {
				return ErrSurfaceClosed
			}
		}
		if t.stopped {
			return ErrEngineStopped
		}
		return nil
	case <-ctx.Done():
		t.removeWaiter(id, presented, ch)
		return ctx.Err()
	case <-exited:
		t.removeWaiter(id, presented, ch)
		t.mu.Lock()
		defer t.mu.Unlock()
		if sp := t.surfaces[id]; sp != nil {
			cur := sp.applied
			if presented {
				cur = sp.presented
			}
			if cur >= target {
				return nil
			}
		}
		return ErrEngineStopped
	}
}

// CommitSeq returns the latest commit sequence number handed to the platform
// for this Engine's surface (0 before its first commit). Safe to call from any
// goroutine, including inside Platform.Mount.
func (e *Engine) CommitSeq() uint64 {
	if e == nil || e.runner == nil {
		return 0
	}
	return e.commits.commitSeq(e.surface)
}

// SurfaceCommitSeq returns the latest commit sequence number handed to the
// platform for surfaceID (0 before its first commit).
func (e *Engine) SurfaceCommitSeq(surfaceID uint32) uint64 {
	if e == nil || e.runner == nil {
		return 0
	}
	return e.commits.commitSeq(surfaceID)
}

// MarkApplied reports that surfaceID's platform finished applying commit batches
// through seq to its native views. Older sequence numbers are ignored. Safe to
// call from any goroutine.
func (e *Engine) MarkApplied(surfaceID uint32, seq uint64) {
	if e == nil || e.runner == nil || seq == 0 {
		return
	}
	e.commits.markApplied(surfaceID, seq)
}

// MarkPresented reports that surfaceID's platform presented commit batches
// through seq on screen. Older sequence numbers are ignored. Safe to call from
// any goroutine.
func (e *Engine) MarkPresented(surfaceID uint32, seq uint64) {
	if e == nil || e.runner == nil || seq == 0 {
		return
	}
	e.commits.markPresented(surfaceID, seq)
}

// SyncContext waits until the engine has processed all messages queued before
// the call and handed the resulting MountBatch commits to each surface's
// Platform.Mount, or until ctx is cancelled or the engine stops.
//
// Like Sync, SyncContext is a delivery barrier only: it does not wait for an
// asynchronous platform to apply native views or present them on screen. Use
// WaitApplied or WaitPresented for native-apply or presentation confirmation.
// It must not be called from the engine goroutine.
func (e *Engine) SyncContext(ctx context.Context) error {
	if ctx == nil {
		ctx = context.Background()
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	done := make(chan struct{})
	if !e.push(message{synced: done}) {
		return ErrEngineStopped
	}
	select {
	case <-done:
		if e.isStopped() {
			return ErrEngineStopped
		}
		return nil
	case <-ctx.Done():
		return ctx.Err()
	case <-e.exited:
		return ErrEngineStopped
	}
}

// WaitApplied waits until everything queued before the call has committed
// (as SyncContext does) and surfaceID's platform has reported MarkApplied
// through that surface's latest commit sequence number.
//
// Returns nil once satisfied (including when no commit has been issued for
// surfaceID), ctx.Err() if ctx ends first, ErrSurfaceClosed if the surface
// closed or fault-isolated before reaching that sequence, or ErrEngineStopped
// if the engine exited first. It must not be called from the engine goroutine.
func (e *Engine) WaitApplied(ctx context.Context, surfaceID uint32) error {
	if ctx == nil {
		ctx = context.Background()
	}
	if err := e.SyncContext(ctx); err != nil {
		return err
	}
	return e.commits.wait(ctx, surfaceID, false, e.exited)
}

// WaitPresented waits until everything queued before the call has committed
// (as SyncContext does) and surfaceID's platform has reported MarkPresented
// through that surface's latest commit sequence number.
//
// Returns nil once satisfied (including when no commit has been issued for
// surfaceID), ctx.Err() if ctx ends first, ErrSurfaceClosed if the surface
// closed or fault-isolated before reaching that sequence, or ErrEngineStopped
// if the engine exited first. It must not be called from the engine goroutine.
func (e *Engine) WaitPresented(ctx context.Context, surfaceID uint32) error {
	if ctx == nil {
		ctx = context.Background()
	}
	if err := e.SyncContext(ctx); err != nil {
		return err
	}
	return e.commits.wait(ctx, surfaceID, true, e.exited)
}
