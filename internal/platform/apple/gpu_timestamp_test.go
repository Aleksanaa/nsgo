//go:build darwin

package apple

import (
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/shader/wgsl"
)

func TestMetalTimestampDurationConversion(t *testing.T) {
	// Normal vertex + fragment pass with 1:1 ns/tick calibration.
	d := metalPassDuration([4]uint64{1000, 1400, 1200, 2500}, 10_000_000, 10_000_000)
	if d != 1500*time.Nanosecond {
		t.Fatalf("metalPassDuration = %v, want 1500ns", d)
	}
	// Scaled GPU clock (e.g. 24 MHz GPU ticks -> ns via calibration).
	d = metalPassDuration([4]uint64{100, 200, mtlCounterErrorValue, mtlCounterErrorValue}, 1_000_000_000, 24_000_000)
	want := time.Duration(uint64(100) * 1_000_000_000 / 24_000_000)
	if d != want {
		t.Fatalf("metalPassDuration scaled = %v, want %v", d, want)
	}
	// All error values yield 0.
	if got := metalPassDuration([4]uint64{mtlCounterErrorValue, mtlCounterErrorValue, mtlCounterErrorValue, mtlCounterErrorValue}, 1000, 1000); got != 0 {
		t.Fatalf("metalPassDuration all errors = %v, want 0", got)
	}
	// Fragment-only valid timestamps still measure duration.
	if got := metalPassDuration([4]uint64{mtlCounterErrorValue, mtlCounterErrorValue, 500, 900}, 2000, 1000); got != 800*time.Nanosecond {
		t.Fatalf("metalPassDuration fragment-only = %v, want 800ns", got)
	}
}

func TestMetalTimestampQueriesRealGPU(t *testing.T) {
	if !GPUSupported() {
		t.Skip("Metal unavailable")
	}
	const wgslSrc = `
@vertex
fn vs_main(@builtin(vertex_index) vid: u32) -> @builtin(position) vec4<f32> {
	let x = f32((vid & 1u) * 4u) - 1.0;
	let y = f32(((vid >> 1u) & 1u) * 4u) - 1.0;
	return vec4<f32>(x, y, 0.0, 1.0);
}

@fragment
fn fs_main(@builtin(position) pos: vec4<f32>) -> @location(0) vec4<f32> {
	var acc = pos.xy * 0.001;
	for (var i = 0; i < 64; i = i + 1) {
		acc = vec2<f32>(sin(acc.x + 0.1), cos(acc.y + 0.2));
	}
	return vec4<f32>(acc.x * 0.5 + 0.5, acc.y * 0.5 + 0.5, 0.25, 1.0);
}
`
	prog, err := wgsl.CompilePipeline(wgslSrc)
	if err != nil {
		t.Fatalf("wgsl.CompilePipeline: %v", err)
	}

	events := make(chan *driver.GPUEvent, 64)
	h, err := newGPUHeadless(driver.GPUViewConfig{ColorFormat: driver.GPUFormatRGBA8Unorm, SampleCount: 1}, 256, 256, func(ev *driver.GPUEvent) {
		events <- ev
	})
	if err != nil {
		t.Skipf("headless Metal unavailable: %v", err)
	}
	defer h.Release()

	ready := h.Ready()
	if !ready.Features.TimestampQueries {
		t.Skip("Metal device does not support stage-boundary timestamp queries")
	}

	// Verify sampleTimestamps CPU clock is in nanoseconds (matches Go monotonic clock).
	c0, g0 := sampleMetalTimestamps()
	t0 := time.Now()
	time.Sleep(10 * time.Millisecond)
	c1, g1 := sampleMetalTimestamps()
	wallNS := uint64(time.Since(t0).Nanoseconds())
	if c1 <= c0 || g1 <= g0 {
		t.Fatalf("sampleTimestamps did not advance: cpu %d->%d gpu %d->%d", c0, c1, g0, g1)
	}
	cpuDelta := c1 - c0
	if cpuDelta < wallNS/2 || cpuDelta > wallNS*2 {
		t.Fatalf("sampleTimestamps CPU delta = %d, wall = %d ns (expected nanosecond units)", cpuDelta, wallNS)
	}

	const (
		pipeID  driver.GPUID = 1
		queryID driver.GPUID = 77
	)
	blend := &driver.GPUBlendState{
		Color: driver.GPUBlendComponent{
			SrcFactor: driver.GPUBlendOne,
			DstFactor: driver.GPUBlendOne,
			Operation: driver.GPUBlendAdd,
		},
		Alpha: driver.GPUBlendComponent{
			SrcFactor: driver.GPUBlendOne,
			DstFactor: driver.GPUBlendOne,
			Operation: driver.GPUBlendAdd,
		},
	}
	// Warm up pipeline state compilation and GPU clocks on frame 1 (untimed).
	h.Submit(driver.GPUFrame{
		Generation: ready.Generation,
		Ops: []driver.GPUResourceOp{{
			Kind: driver.GPUOpCreatePipeline,
			ID:   pipeID,
			Pipeline: &driver.GPUPipelineDesc{
				Label:    "timing-pipe",
				Vertex:   driver.GPUShaderStage{IR: prog.IR},
				Fragment: driver.GPUShaderStage{IR: prog.IR},
				Primitive: driver.GPUPrimitiveState{
					Topology: driver.GPUTopologyTriangleList,
				},
				Targets: []driver.GPUColorTargetState{{
					Format:    driver.GPUFormatRGBA8Unorm,
					Blend:     blend,
					WriteMask: driver.GPUColorWriteAll,
				}},
			},
		}},
		Passes: []driver.GPUPass{{
			ColorAttachments: []driver.GPUColorAttachment{{
				LoadOp:  driver.GPULoadClear,
				StoreOp: driver.GPUStoreStore,
			}},
			Commands: []driver.GPUCommand{
				{Kind: driver.GPUCmdSetPipeline, ID: pipeID},
				{Kind: driver.GPUCmdDraw, U0: 3},
			},
		}},
	})
	h.Wait()

	// Submit a frame with a light timed pass, an untimed pass, and a heavy timed pass (200 fullscreen draws).
	heavyCmds := make([]driver.GPUCommand, 0, 201)
	heavyCmds = append(heavyCmds, driver.GPUCommand{Kind: driver.GPUCmdSetPipeline, ID: pipeID})
	for range 200 {
		heavyCmds = append(heavyCmds, driver.GPUCommand{Kind: driver.GPUCmdDraw, U0: 3})
	}
	h.Submit(driver.GPUFrame{
		Generation: ready.Generation,
		Passes: []driver.GPUPass{
			{
				TimingLabel: "light-pass",
				ColorAttachments: []driver.GPUColorAttachment{{
					LoadOp:  driver.GPULoadClear,
					StoreOp: driver.GPUStoreStore,
				}},
				Commands: []driver.GPUCommand{
					{Kind: driver.GPUCmdSetPipeline, ID: pipeID},
					{Kind: driver.GPUCmdDraw, U0: 3},
				},
			},
			{
				// Untimed pass must not appear in results.
				ColorAttachments: []driver.GPUColorAttachment{{
					LoadOp:  driver.GPULoadLoad,
					StoreOp: driver.GPUStoreStore,
				}},
			},
			{
				TimingLabel:      "heavy-pass",
				TimestampQueryID: queryID,
				ColorAttachments: []driver.GPUColorAttachment{{
					LoadOp:  driver.GPULoadClear,
					StoreOp: driver.GPUStoreStore,
				}},
				Commands: heavyCmds,
			},
		},
	})
	h.Wait()

	var got []driver.GPUPassTiming
	for len(events) > 0 {
		ev := <-events
		if ev.Kind == driver.GPUEventError {
			t.Fatalf("GPU error %d: %s", ev.ErrorCode, ev.Message)
		}
		if ev.Kind == driver.GPUEventPassTimings {
			got = ev.PassTimings
		}
	}
	if len(got) != 2 {
		t.Fatalf("PassTimings len = %d (%+v), want 2", len(got), got)
	}
	if got[0].Label != "light-pass" || got[0].PassIndex != 0 || got[0].QueryID != 0 {
		t.Errorf("got[0] metadata = %+v, want light-pass index 0 query 0", got[0])
	}
	if got[1].Label != "heavy-pass" || got[1].PassIndex != 2 || got[1].QueryID != queryID {
		t.Errorf("got[1] metadata = %+v, want heavy-pass index 2 query %d", got[1], queryID)
	}
	t.Logf("Metal timings: light=%v heavy=%v", got[0].Duration, got[1].Duration)
	if got[0].Duration <= 0 {
		t.Errorf("light-pass duration = %v, want > 0", got[0].Duration)
	}
	if got[1].Duration <= got[0].Duration {
		t.Errorf("heavy-pass duration (%v) should exceed light-pass duration (%v)", got[1].Duration, got[0].Duration)
	}
}
