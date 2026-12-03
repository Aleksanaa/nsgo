package gpu_test

import (
	"runtime"
	"testing"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/gpu"
)

// TestSoftwareRendererRetainsNoSubmittedFrames renders many frames that each upload 1 MiB through one SoftwareRenderer and checks the heap stays flat, as an offscreen render of a long animation needs (#3084).
func TestSoftwareRendererRetainsNoSubmittedFrames(t *testing.T) {
	const (
		frames     = 500
		uploadSize = 1 << 20
		maxGrowth  = 64 << 20
	)
	sr := gpu.NewSoftwareRenderer(64, 64, gpu.FormatUndefined)
	defer sr.Close()
	dev := sr.Device()
	buf, err := dev.CreateBuffer(nil, gpu.BufferDesc{Usage: gpu.UsageUniform | gpu.UsageCopyDst, Size: uploadSize})
	if err != nil {
		t.Fatalf("CreateBuffer: %v", err)
	}
	data := make([]byte, uploadSize)
	render := func() {
		dev.WriteBuffer(buf, 0, data)
		enc := dev.BeginEncoder()
		enc.PushDebugGroup("frame")
		p := enc.BeginRenderPass(gpu.RenderPassDesc{Label: "clear"})
		p.ClearColor(core.RGB(0x000000))
		p.End()
		enc.PopDebugGroup()
		dev.Submit(enc.Finish())
	}
	heap := func() uint64 {
		runtime.GC()
		var ms runtime.MemStats
		runtime.ReadMemStats(&ms)
		return ms.HeapAlloc
	}

	render()
	before := heap()
	for range frames {
		render()
	}
	after := heap()
	runtime.KeepAlive(buf)

	if got := sr.FrameCount(); got != frames+1 {
		t.Errorf("FrameCount = %d, want %d", got, frames+1)
	}
	if after > before && after-before > maxGrowth {
		t.Errorf("heap grew by %d MiB over %d frames of %d MiB uploads, want under %d MiB", (after-before)>>20, frames, uploadSize>>20, maxGrowth>>20)
	}
	if gpu.DebugLabelsEnabled {
		events := sr.DebugEvents()
		if len(events) > 4096 {
			t.Errorf("DebugEvents kept %d events, want at most 4096", len(events))
		}
		if n := len(events); n == 0 || events[n-1].Kind != "pop_group" {
			t.Errorf("DebugEvents does not end with the last frame's pop_group: %+v", events[max(0, n-3):])
		}
	}
}
