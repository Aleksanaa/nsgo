package gpu

import (
	"slices"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/internal/driver"
)

func newTestFenceDevice(framesInFlight int) *Device {
	return newDevice(
		nil,
		nil,
		1,
		32,
		32,
		FormatRGBA8Unorm,
		ColorSpaceSRGB,
		framesInFlight,
		Limits{},
		Features{},
		nil,
		AdapterInfo{},
	)
}

func TestDispatchFrameDropsSignalOnComplete(t *testing.T) {
	t.Run("suspended", func(t *testing.T) {
		dev := newTestFenceDevice(2)
		var submitted atomic.Int32
		dev.submitFn = func(f driver.GPUFrame) {
			submitted.Add(1)
			if f.OnComplete != nil {
				f.OnComplete()
			}
		}
		dev.setSuspended(true)

		var completed atomic.Int32
		dev.dispatchFrame(driver.GPUFrame{
			Generation: 1,
			OnComplete: func() { completed.Add(1) },
		})
		if submitted.Load() != 0 {
			t.Fatalf("submitFn called %d times while suspended, want 0", submitted.Load())
		}
		if completed.Load() != 1 {
			t.Fatalf("OnComplete called %d times, want 1", completed.Load())
		}
	})

	t.Run("disposed_or_lost", func(t *testing.T) {
		dev := newTestFenceDevice(2)
		var submitted atomic.Int32
		dev.submitFn = func(f driver.GPUFrame) {
			submitted.Add(1)
			if f.OnComplete != nil {
				f.OnComplete()
			}
		}
		dev.invalidate(LostDestroyed, "disposed")

		var completed atomic.Int32
		dev.dispatchFrame(driver.GPUFrame{
			Generation: 1,
			OnComplete: func() { completed.Add(1) },
		})
		if submitted.Load() != 0 {
			t.Fatalf("submitFn called %d times after invalidate, want 0", submitted.Load())
		}
		if completed.Load() != 1 {
			t.Fatalf("OnComplete called %d times, want 1", completed.Load())
		}
	})

	t.Run("nil_target", func(t *testing.T) {
		dev := newTestFenceDevice(2)
		var completed atomic.Int32
		dev.dispatchFrame(driver.GPUFrame{
			Generation: 1,
			OnComplete: func() { completed.Add(1) },
		})
		if completed.Load() != 1 {
			t.Fatalf("OnComplete called %d times with nil target, want 1", completed.Load())
		}
	})

	t.Run("completeFence_idempotent", func(t *testing.T) {
		dev := newTestFenceDevice(2)
		f := newFrameFence(fenceIDGen.Add(1), 0, 0)
		dev.registerFence(f)
		dev.completeFence(f.ID())
		dev.completeFence(f.ID())
		if !f.Signaled() {
			t.Fatal("fence was not signaled")
		}
	})
}

func TestSuspendAndResumeNeverDeadlocksBeginFrame(t *testing.T) {
	const slots = 3
	dev := newTestFenceDevice(slots)

	// Simulate a backend that fails to deliver OnComplete for pre-suspend frames.
	var dropFrames atomic.Bool
	dropFrames.Store(true)
	var delivered atomic.Int32
	dev.submitFn = func(f driver.GPUFrame) {
		delivered.Add(1)
		if !dropFrames.Load() && f.OnComplete != nil {
			f.OnComplete()
		}
	}

	// Fill every ring slot with an unsignaled in-flight fence.
	var preSuspendFences []*FrameFence
	for i := range slots {
		f := dev.BeginFrame(time.Unix(0, int64(i+1)))
		pass := f.BeginRenderPass(RenderPassDesc{})
		pass.ClearColor(core.RGB(0x112233))
		pass.End()
		f.Submit()
		preSuspendFences = append(preSuspendFences, f.Fence())
	}
	for i, fence := range preSuspendFences {
		if fence.Signaled() {
			t.Fatalf("pre-suspend fence %d unexpectedly signaled early", i)
		}
	}

	// Transition to suspended: every outstanding fence must be signaled and cleared.
	dev.setSuspended(true)
	for i, fence := range preSuspendFences {
		if !fence.Signaled() {
			t.Fatalf("pre-suspend fence %d was not signaled on suspend", i)
		}
		if sf := dev.SlotFence(i); sf != nil {
			t.Fatalf("SlotFence(%d) = %v after suspend, want nil", i, sf)
		}
	}

	// Submitting while suspended must also signal the active frame's fence cleanly.
	fSusp := dev.BeginFrame(time.Unix(0, 100))
	pass := fSusp.BeginRenderPass(RenderPassDesc{})
	pass.ClearColor(core.RGB(0x223344))
	pass.End()
	fSusp.Submit()
	if !fSusp.Fence().Signaled() {
		t.Fatal("frame submitted while suspended did not signal its fence")
	}

	// Resume and run multiple full ring rotations through BeginFrame -> EndFrame.
	dropFrames.Store(false)
	dev.setSuspended(false)

	done := make(chan struct{})
	go func() {
		defer close(done)
		for i := range slots * 2 {
			f := dev.BeginFrame(time.Unix(0, int64(200+i)))
			p := f.BeginRenderPass(RenderPassDesc{})
			p.ClearColor(core.RGB(0x334455))
			p.End()
			dev.EndFrame(f)
			if !f.Fence().WaitTimeout(time.Second) {
				t.Errorf("post-resume frame %d fence did not signal", i)
				return
			}
		}
		dev.WaitIdle()
	}()
	select {
	case <-done:
	case <-time.After(3 * time.Second):
		t.Fatal("deadlocked in BeginFrame/WaitIdle after suspend -> resume")
	}
}

func TestSubmitSuspendedMidCallViaOnErrorDoesNotDeadlock(t *testing.T) {
	dev := newTestFenceDevice(2)
	var submitted atomic.Int32
	dev.submitFn = func(f driver.GPUFrame) {
		submitted.Add(1)
		if f.OnComplete != nil {
			f.OnComplete()
		}
	}
	// When Submit reports a pipeline refusal via onError, suspend the device
	// right before dispatchFrame runs.
	dev.onError = func(Error) {
		dev.setSuspended(true)
	}

	f0 := dev.BeginFrame(time.Unix(0, 1))
	pass := f0.BeginRenderPass(RenderPassDesc{})
	pass.ClearColor(core.RGB(0x000000))
	pass.End()
	cb := f0.enc.Finish()
	cb.refusals = append(cb.refusals, pipelineRefusal{
		pipeline:  1,
		detail:    "format mismatch",
		label:     "test",
		passIndex: 0,
	})
	dev.Submit(cb)

	if submitted.Load() != 0 {
		t.Fatalf("submitFn ran %d times despite mid-Submit suspend, want 0", submitted.Load())
	}
	if !f0.Fence().Signaled() {
		t.Fatal("fence for frame dropped mid-Submit in dispatchFrame was not signaled")
	}

	// Resume and cycle across all slots without blocking.
	dev.onError = nil
	dev.setSuspended(false)
	done := make(chan struct{})
	go func() {
		defer close(done)
		for i := range 4 {
			f := dev.BeginFrame(time.Unix(0, int64(i+2)))
			p := f.BeginRenderPass(RenderPassDesc{})
			p.ClearColor(core.RGB(0x111111))
			p.End()
			f.Submit()
		}
		dev.WaitIdle()
	}()
	select {
	case <-done:
	case <-time.After(3 * time.Second):
		t.Fatal("deadlocked in BeginFrame after mid-Submit drop")
	}
}

func TestSuspendConcurrentWithCompleteFenceRaceFree(t *testing.T) {
	dev := newTestFenceDevice(3)
	for iter := range 100 {
		callbacks := make([]func(), 0, 3)
		var mu sync.Mutex
		dev.submitFn = func(f driver.GPUFrame) {
			mu.Lock()
			callbacks = append(callbacks, f.OnComplete)
			mu.Unlock()
		}
		dev.setSuspended(false)
		for slot := range 3 {
			f := dev.BeginFrame(time.Unix(0, int64(iter*10+slot+1)))
			p := f.BeginRenderPass(RenderPassDesc{})
			p.ClearColor(core.RGB(0xabcdef))
			p.End()
			f.Submit()
		}
		var wg sync.WaitGroup
		wg.Add(2)
		go func() {
			defer wg.Done()
			dev.setSuspended(true)
		}()
		go func() {
			defer wg.Done()
			mu.Lock()
			cbs := slices.Clone(callbacks)
			mu.Unlock()
			for _, cb := range cbs {
				if cb != nil {
					cb()
				}
			}
		}()
		wg.Wait()
		dev.WaitIdle()
	}
}

func TestInvalidateSignalsAllSlotAndPendingFences(t *testing.T) {
	dev := newTestFenceDevice(2)
	dev.submitFn = func(driver.GPUFrame) {
		// Intentionally never invoke OnComplete.
	}
	f0 := dev.BeginFrame(time.Unix(0, 1))
	p0 := f0.BeginRenderPass(RenderPassDesc{})
	p0.ClearColor(core.RGB(0x102030))
	p0.End()
	f0.Submit()

	f1 := dev.BeginFrame(time.Unix(0, 2))
	p1 := f1.BeginRenderPass(RenderPassDesc{})
	p1.ClearColor(core.RGB(0x405060))
	p1.End()
	f1.Submit()

	waitDone := make(chan struct{})
	go func() {
		defer close(waitDone)
		dev.WaitIdle()
	}()

	dev.invalidate(LostDestroyed, "view unmounted")

	select {
	case <-waitDone:
	case <-time.After(2 * time.Second):
		t.Fatal("WaitIdle did not unblock after Device.invalidate")
	}
	if !f0.Fence().Signaled() || !f1.Fence().Signaled() {
		t.Fatal("expected all slot fences signaled after invalidate")
	}
}
