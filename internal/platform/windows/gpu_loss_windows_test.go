//go:build windows

package windows

import (
	"sync/atomic"
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

func TestWindowsSubmitGPUAfterCloseAlwaysCompletes(t *testing.T) {
	t.Run("closed_window_with_hwnd", func(t *testing.T) {
		w := &window{
			hwnd:      0x1234,
			gpuClosed: true,
		}
		var completed atomic.Int32
		w.SubmitGPU(driver.GPUFrame{
			ViewID:     1,
			Generation: 1,
			Present:    true,
			OnComplete: func() { completed.Add(1) },
		})
		if got := completed.Load(); got != 1 {
			t.Fatalf("SubmitGPU after gpuClosed invoked OnComplete %d times, want 1", got)
		}
		w.gpuMu.Lock()
		queued := len(w.gpuQueue)
		w.gpuMu.Unlock()
		if queued != 0 {
			t.Fatalf("SubmitGPU after gpuClosed queued %d frames, want 0", queued)
		}
	})

	t.Run("zero_hwnd", func(t *testing.T) {
		w := &window{hwnd: 0}
		var completed atomic.Int32
		w.SubmitGPU(driver.GPUFrame{
			ViewID:     1,
			Generation: 1,
			Present:    true,
			OnComplete: func() { completed.Add(1) },
		})
		if got := completed.Load(); got != 1 {
			t.Fatalf("SubmitGPU with hwnd==0 invoked OnComplete %d times, want 1", got)
		}
	})

	t.Run("releaseAllGPUViews_drains_queued_and_closes", func(t *testing.T) {
		var counts [3]atomic.Int32
		w := &window{
			hwnd: 0x5678,
			gpuQueue: []driver.GPUFrame{
				{ViewID: 1, Generation: 1, OnComplete: func() { counts[0].Add(1) }},
				{ViewID: 1, Generation: 1, OnComplete: func() { counts[1].Add(1) }},
			},
		}
		w.releaseAllGPUViews()
		// Late submission after releaseAllGPUViews must complete immediately.
		w.SubmitGPU(driver.GPUFrame{
			ViewID:     1,
			Generation: 1,
			Present:    true,
			OnComplete: func() { counts[2].Add(1) },
		})
		for i := range counts {
			if got := counts[i].Load(); got != 1 {
				t.Fatalf("frame[%d].OnComplete called %d times, want 1", i, got)
			}
		}
		w.gpuMu.Lock()
		closed, queued := w.gpuClosed, len(w.gpuQueue)
		w.gpuMu.Unlock()
		if !closed || queued != 0 {
			t.Fatalf("post-releaseAllGPUViews state: closed=%v queued=%d, want true and 0", closed, queued)
		}
	})

	t.Run("closed_texture_source_only_frame", func(t *testing.T) {
		w := &window{
			hwnd:      0x9999,
			gpuClosed: true,
		}
		var completed atomic.Int32
		w.SubmitGPU(driver.GPUFrame{
			ViewID:     1,
			Generation: 1,
			Ops: []driver.GPUResourceOp{{
				Kind:          driver.GPUOpCreateTextureFromSource,
				ID:            10,
				TextureSource: &driver.GPUTextureSourceDesc{RequestID: 1},
			}},
			OnComplete: func() { completed.Add(1) },
		})
		if got := completed.Load(); got != 1 {
			t.Fatalf("closed texture-source-only SubmitGPU invoked OnComplete %d times, want 1", got)
		}
	})
}
