//go:build darwin && !ios

package macos

import (
	"slices"
	"sync/atomic"
	"testing"
	"time"

	"github.com/ebitengine/purego/objc"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/engine"
	"github.com/nsgo-dev/nsgo/internal/platform/apple"
)

// TestApplyTakesBatchesANestedRunLoopQueued applies the batch a run loop
// a batch spun queued, as performClose: on a key window does with the
// batch that destroys it: Mount woke the main thread once, into the call
// already applying.
func TestApplyTakesBatchesANestedRunLoopQueued(t *testing.T) {
	onMain(func() {
		loadAppKit()
		pool := objc.ID(apple.Class("NSAutoreleasePool")).Send(selNew)
		defer pool.Send(sel("drain"))
		s := newSurface(Options{}, false)
		root := objc.ID(apple.Class("NSView")).Send(selNew)
		defer root.Send(selRelease)
		s.views = []*view{{native: root}}
		defer func() {
			s.views = nil
			s.destroy()
		}()
		first, nested := &driver.MountBatch{}, &driver.MountBatch{}
		var applied []*driver.MountBatch
		prev := driver.Applied
		defer func() { driver.Applied = prev }()
		driver.Applied = func(b *driver.MountBatch, _ time.Duration) {
			applied = append(applied, b)
			if b == first {
				if !s.batches.Push(nested) {
					t.Fatal("the nested batch did not wake the main thread")
				}
				s.applyBatches(0, true)
			}
		}
		s.batches.Push(first)
		s.applyBatches(0, true)
		if !slices.Equal(applied, []*driver.MountBatch{first, nested}) {
			t.Fatalf("applied %d batches, want the first and the nested one", len(applied))
		}
		if s.batches.Len() != 0 || len(s.waiting) != 0 || s.reapply {
			t.Fatal("a batch queued while applying was left waiting")
		}
	})
}

// TestTickHoldsFrameWhileBatchesWait checks that tick defers FrameAt while
// batches remain in s.waiting (including batches that arrived during an
// over-budget batch) and delivers the frame once the backlog drains.
func TestTickHoldsFrameWhileBatchesWait(t *testing.T) {
	onMain(func() {
		loadAppKit()
		pool := objc.ID(apple.Class("NSAutoreleasePool")).Send(selNew)
		defer pool.Send(sel("drain"))

		var frames atomic.Int32
		eng := engine.Start(actionEngine{}, func(cx *core.Scope) core.Node {
			cx.RequestAnimationFrame(func(time.Time) { frames.Add(1) })
			return core.View{}
		}, engine.Options{})
		defer eng.Close()
		eng.Sync()

		s := newSurface(Options{}, false)
		s.engine = eng
		root := objc.ID(apple.Class("NSView")).Send(selNew)
		defer root.Send(selRelease)
		s.views = []*view{{native: root}}
		defer func() {
			s.stopTicking()
			s.views = nil
			s.destroy()
		}()

		slow, arrived := &driver.MountBatch{}, &driver.MountBatch{}
		var applied []*driver.MountBatch
		prev := driver.Applied
		defer func() { driver.Applied = prev }()
		driver.Applied = func(b *driver.MountBatch, _ time.Duration) {
			applied = append(applied, b)
			if b == slow {
				time.Sleep(frameBatches + 2*time.Millisecond)
				s.batches.Push(arrived)
			}
		}

		// Single over-budget batch with a second batch arriving mid-apply:
		// applyBatches moves the newcomer into s.waiting and tick holds FrameAt.
		s.frameWanted.Store(true)
		s.batches.Push(slow)
		s.tick(time.Second/60, false)
		eng.Sync()

		if !slices.Equal(applied, []*driver.MountBatch{slow}) {
			t.Fatalf("first tick applied %d batches, want 1", len(applied))
		}
		if len(s.waiting) != 1 || s.waiting[0] != arrived {
			t.Fatalf("after over-budget tick, waiting = %d batches, want [arrived]", len(s.waiting))
		}
		if !s.frameWanted.Load() {
			t.Fatal("over-budget tick cleared frameWanted while batches still waited")
		}
		if frames.Load() != 0 {
			t.Fatalf("over-budget tick dispatched FrameAt while batches waited: frames=%d", frames.Load())
		}
		// Backlog keeps full refresh rate even without frameWanted or with a lower preferred rate.
		s.frameWanted.Store(false)
		s.preferredRate = apple.CAFrameRateRange{Minimum: 24, Maximum: 30, Preferred: 30}
		if pace := s.wantedPace(); pace != 0 {
			t.Fatalf("wantedPace while waiting = %v, want 0", pace)
		}
		if got := s.frameRateRange(); got.Preferred <= 30 {
			t.Fatalf("frameRateRange while waiting = %+v, want full display rate (> 30)", got)
		}
		s.frameWanted.Store(true)

		// Next tick drains the remaining batch and delivers the deferred FrameAt.
		s.tick(time.Second/60, false)
		eng.Sync()

		if !slices.Equal(applied, []*driver.MountBatch{slow, arrived}) {
			t.Fatalf("second tick applied %d batches total, want 2", len(applied))
		}
		if len(s.waiting) != 0 {
			t.Fatalf("waiting after drain = %d, want 0", len(s.waiting))
		}
		if s.frameWanted.Load() {
			t.Fatal("frameWanted stayed set after backlog drained")
		}
		if got := s.frameRateRange(); got.Preferred != 30 {
			t.Fatalf("frameRateRange after drain = %+v, want Preferred 30", got)
		}
		if frames.Load() != 1 {
			t.Fatalf("deferred FrameAt did not run after drain: frames=%d, want 1", frames.Load())
		}
	})
}
