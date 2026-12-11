//go:build darwin

package apple

import (
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/ebitengine/purego/objc"
	"github.com/nsgo-dev/nsgo/internal/driver"
)

func TestMetalCommandBufferErrorClassification(t *testing.T) {
	t.Run("fatal_codes", func(t *testing.T) {
		cases := []struct {
			name string
			code uintptr
			want driver.GPUDeviceLostReason
		}{
			{"DeviceRemoved", mtlCommandBufferErrorDeviceRemoved, driver.GPULostDeviceRemoved},
			{"Blacklisted", mtlCommandBufferErrorBlacklisted, driver.GPULostReset},
			{"Timeout", mtlCommandBufferErrorTimeout, driver.GPULostReset},
		}
		for _, tc := range cases {
			got, lost := metalCommandBufferLostReason(tc.code)
			if !lost || got != tc.want {
				t.Errorf("%s (%d) = (%v, %v), want (%v, true)", tc.name, tc.code, got, lost, tc.want)
			}
		}
	})

	t.Run("nonfatal_errors_emit_gpu_error", func(t *testing.T) {
		var mu sync.Mutex
		var events []*driver.GPUEvent
		r := &gpuRender{
			emit: func(ev *driver.GPUEvent) {
				mu.Lock()
				events = append(events, ev)
				mu.Unlock()
			},
		}
		r.generation.Store(5)
		r.handleCommandBufferError(5, 1, mtlCommandBufferErrorOutOfMemory, "oom")
		r.handleCommandBufferError(5, 1, 1, "internal")

		mu.Lock()
		defer mu.Unlock()
		if len(events) != 2 {
			t.Fatalf("got %d events, want 2: %+v", len(events), events)
		}
		if events[0].Kind != driver.GPUEventError || events[0].ErrorCode != driver.GPUErrorOutOfMemory || events[0].Generation != 5 {
			t.Errorf("event[0] = %+v, want GPUEventError/GPUErrorOutOfMemory gen 5", events[0])
		}
		if events[1].Kind != driver.GPUEventError || events[1].ErrorCode != driver.GPUErrorFailed || events[1].Generation != 5 {
			t.Errorf("event[1] = %+v, want GPUEventError/GPUErrorFailed gen 5", events[1])
		}
	})
}

func TestMetalDeviceLostCommandBufferErrorsRecover(t *testing.T) {
	if !GPUSupported() {
		t.Skip("Metal unavailable")
	}

	cases := []struct {
		name       string
		errCode    uintptr
		wantReason driver.GPUDeviceLostReason
	}{
		{"DeviceRemoved", mtlCommandBufferErrorDeviceRemoved, driver.GPULostDeviceRemoved},
		{"Blacklisted", mtlCommandBufferErrorBlacklisted, driver.GPULostReset},
		{"Timeout", mtlCommandBufferErrorTimeout, driver.GPULostReset},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			events := make(chan *driver.GPUEvent, 64)
			var layer *GPULayer
			withPool(func() {
				layer = NewGPULayer(driver.GPUViewConfig{SampleCount: 1}, func(ev *driver.GPUEvent) {
					events <- ev
				})
				if layer != nil {
					layer.Resize(8, 8, 1)
				}
			})
			if layer == nil {
				t.Skip("Metal unavailable")
			}
			t.Cleanup(func() {
				withPool(layer.Release)
				<-layer.render.done
			})

			waitEvent := func(kind driver.GPUEventKind) *driver.GPUEvent {
				t.Helper()
				deadline := time.After(10 * time.Second)
				for {
					select {
					case ev := <-events:
						if ev.Kind == kind {
							return ev
						}
						if ev.Kind == driver.GPUEventError {
							t.Fatalf("unexpected GPU error %d: %s", ev.ErrorCode, ev.Message)
						}
					case <-deadline:
						t.Fatalf("timed out waiting for event kind %d", kind)
					}
				}
			}

			ready1 := waitEvent(driver.GPUEventDeviceReady)
			gen1 := ready1.Generation

			// Allocate a retained resource and render a frame on gen1.
			var completed atomic.Int32
			done := func() { completed.Add(1) }
			layer.Submit(driver.GPUFrame{
				Generation: gen1,
				Ops: []driver.GPUResourceOp{
					{Kind: driver.GPUOpCreateBuffer, ID: 1, Buffer: &driver.GPUBufferDesc{Size: 64, Usage: driver.GPUBufferUniform, Data: make([]byte, 64)}},
					{Kind: driver.GPUOpCreateTexture, ID: 2, Texture: &driver.GPUTextureDesc{Width: 4, Height: 4, Layers: 1, MipLevels: 1, Format: driver.GPUFormatRGBA8Unorm, Usage: driver.GPUTextureRenderAttachment | driver.GPUTextureCopySrc}},
				},
				Passes: []driver.GPUPass{{
					ColorAttachments: []driver.GPUColorAttachment{{LoadOp: driver.GPULoadClear, StoreOp: driver.GPUStoreStore, ClearColor: driver.RGB(0x112233)}},
				}},
				OnComplete: done,
			})
			waitBarrier(t, layer.render)
			if got := completed.Load(); got != 1 {
				t.Fatalf("pre-loss completed = %d, want 1", got)
			}

			devGenBefore := mtlDeviceGen.Load()

			// Queue additional frames on gen1 concurrently with injecting the fatal command buffer error.
			for range 4 {
				layer.Submit(driver.GPUFrame{
					Generation: gen1,
					Passes: []driver.GPUPass{{
						ColorAttachments: []driver.GPUColorAttachment{{LoadOp: driver.GPULoadClear, StoreOp: driver.GPUStoreStore, ClearColor: driver.RGB(0x223344)}},
					}},
					OnComplete: done,
				})
			}
			layer.render.handleCommandBufferError(gen1, devGenBefore, tc.errCode, "simulated "+tc.name)

			lostEv := waitEvent(driver.GPUEventDeviceLost)
			if lostEv.Generation != gen1 {
				t.Fatalf("GPUEventDeviceLost generation = %d, want %d", lostEv.Generation, gen1)
			}
			if lostEv.LostReason != tc.wantReason {
				t.Fatalf("GPUEventDeviceLost reason = %v, want %v", lostEv.LostReason, tc.wantReason)
			}

			ready2 := waitEvent(driver.GPUEventDeviceReady)
			gen2 := ready2.Generation
			if gen2 <= gen1 {
				t.Fatalf("recovered generation = %d, want > %d", gen2, gen1)
			}
			if mtlDeviceGen.Load() <= devGenBefore {
				t.Fatalf("mtlDeviceGen = %d, want > %d", mtlDeviceGen.Load(), devGenBefore)
			}

			// Stale gen1 frame submitted after recovery must complete immediately without hanging.
			layer.Submit(driver.GPUFrame{Generation: gen1, OnComplete: done})

			// Verify old resources were torn down on the render goroutine.
			counts := make(chan [2]int, 1)
			layer.render.enqueue(gpuWork{fn: func(run bool) {
				if run {
					counts <- [2]int{len(layer.render.buffers), len(layer.render.textures)}
				}
			}})
			if c := <-counts; c != [2]int{0, 0} {
				t.Fatalf("post-recovery resource counts (buffers, textures) = %v, want [0 0]", c)
			}

			// Render and read back a new frame on gen2 to confirm the recovered device/queue works.
			layer.Submit(driver.GPUFrame{
				Generation: gen2,
				Passes: []driver.GPUPass{{
					ColorAttachments: []driver.GPUColorAttachment{{LoadOp: driver.GPULoadClear, StoreOp: driver.GPUStoreStore, ClearColor: driver.RGB(0x44aa22)}},
				}},
				OnComplete: done,
			})
			layer.Submit(driver.GPUFrame{
				Generation: gen2,
				Ops: []driver.GPUResourceOp{
					{Kind: driver.GPUOpReadTexture, ReadbackID: 99, ReadbackSurface: true, ReadbackRegion: driver.GPUTextureRegion{Width: 1, Height: 1}},
				},
				OnComplete: done,
			})
			rb := waitEvent(driver.GPUEventReadback)
			if rb.Generation != gen2 || rb.ReadbackID != 99 || rb.Message != "" {
				t.Fatalf("post-recovery readback = %+v", rb)
			}
			if len(rb.Pixels) != 4 || rb.Pixels[0] != 0x44 || rb.Pixels[1] != 0xaa || rb.Pixels[2] != 0x22 || rb.Pixels[3] != 0xff {
				t.Fatalf("post-recovery pixel = %v, want [68 170 34 255]", rb.Pixels)
			}

			waitBarrier(t, layer.render)
			const wantCompleted = 1 + 4 + 1 + 2
			if got := completed.Load(); got != wantCompleted {
				t.Fatalf("total completed OnComplete callbacks = %d, want %d", got, wantCompleted)
			}
		})
	}
}

func TestMetalDeviceWasRemovedNotificationFansOutToAllLayers(t *testing.T) {
	if !GPUSupported() {
		t.Skip("Metal unavailable")
	}

	events1 := make(chan *driver.GPUEvent, 64)
	events2 := make(chan *driver.GPUEvent, 64)
	var layer1, layer2 *GPULayer
	withPool(func() {
		layer1 = NewGPULayer(driver.GPUViewConfig{SampleCount: 1}, func(ev *driver.GPUEvent) { events1 <- ev })
		layer2 = NewGPULayer(driver.GPUViewConfig{SampleCount: 1}, func(ev *driver.GPUEvent) { events2 <- ev })
		if layer1 != nil {
			layer1.Resize(8, 8, 1)
		}
		if layer2 != nil {
			layer2.Resize(8, 8, 1)
		}
	})
	if layer1 == nil || layer2 == nil {
		t.Skip("Metal unavailable")
	}
	t.Cleanup(func() {
		withPool(func() {
			layer1.Release()
			layer2.Release()
		})
		<-layer1.render.done
		<-layer2.render.done
	})

	waitFor := func(ch <-chan *driver.GPUEvent, kind driver.GPUEventKind) *driver.GPUEvent {
		t.Helper()
		deadline := time.After(10 * time.Second)
		for {
			select {
			case ev := <-ch:
				if ev.Kind == kind {
					return ev
				}
				if ev.Kind == driver.GPUEventError {
					t.Fatalf("unexpected GPU error: %+v", ev)
				}
			case <-deadline:
				t.Fatalf("timed out waiting for event kind %d", kind)
			}
		}
	}

	gen1a := waitFor(events1, driver.GPUEventDeviceReady).Generation
	gen1b := waitFor(events2, driver.GPUEventDeviceReady).Generation
	devGenBefore := mtlDeviceGen.Load()

	var completed atomic.Int32
	done := func() { completed.Add(1) }

	// Submit work to both layers concurrently with posting MTLDeviceWasRemovedNotification.
	for range 3 {
		layer1.Submit(driver.GPUFrame{Generation: gen1a, OnComplete: done})
		layer2.Submit(driver.GPUFrame{Generation: gen1b, OnComplete: done})
	}

	withPool(func() {
		center := objc.ID(Class("NSNotificationCenter")).Send(sel("defaultCenter"))
		name := Global("/System/Library/Frameworks/Metal.framework/Metal", metalDeviceWasRemovedName)
		if name == 0 {
			name = NSString(metalDeviceWasRemovedName)
		}
		center.Send(sel("postNotificationName:object:"), name, objc.ID(0))
	})

	lost1 := waitFor(events1, driver.GPUEventDeviceLost)
	lost2 := waitFor(events2, driver.GPUEventDeviceLost)
	if lost1.Generation != gen1a || lost1.LostReason != driver.GPULostDeviceRemoved {
		t.Fatalf("layer1 lost = %+v, want gen %d GPULostDeviceRemoved", lost1, gen1a)
	}
	if lost2.Generation != gen1b || lost2.LostReason != driver.GPULostDeviceRemoved {
		t.Fatalf("layer2 lost = %+v, want gen %d GPULostDeviceRemoved", lost2, gen1b)
	}

	gen2a := waitFor(events1, driver.GPUEventDeviceReady).Generation
	gen2b := waitFor(events2, driver.GPUEventDeviceReady).Generation
	if gen2a <= gen1a || gen2b <= gen1b {
		t.Fatalf("recovered generations (%d, %d) did not advance past (%d, %d)", gen2a, gen2b, gen1a, gen1b)
	}
	if got := mtlDeviceGen.Load(); got != devGenBefore+1 {
		t.Fatalf("mtlDeviceGen = %d, want %d (single shared rotation across both views)", got, devGenBefore+1)
	}

	// Both layers must render and readback cleanly on their new generations.
	layer1.Submit(driver.GPUFrame{
		Generation: gen2a,
		Passes:     []driver.GPUPass{{ColorAttachments: []driver.GPUColorAttachment{{LoadOp: driver.GPULoadClear, StoreOp: driver.GPUStoreStore, ClearColor: driver.RGB(0xaa1122)}}}},
		OnComplete: done,
	})
	layer1.Submit(driver.GPUFrame{
		Generation: gen2a,
		Ops:        []driver.GPUResourceOp{{Kind: driver.GPUOpReadTexture, ReadbackID: 1, ReadbackSurface: true, ReadbackRegion: driver.GPUTextureRegion{Width: 1, Height: 1}}},
		OnComplete: done,
	})
	layer2.Submit(driver.GPUFrame{
		Generation: gen2b,
		Passes:     []driver.GPUPass{{ColorAttachments: []driver.GPUColorAttachment{{LoadOp: driver.GPULoadClear, StoreOp: driver.GPUStoreStore, ClearColor: driver.RGB(0x2233cc)}}}},
		OnComplete: done,
	})
	layer2.Submit(driver.GPUFrame{
		Generation: gen2b,
		Ops:        []driver.GPUResourceOp{{Kind: driver.GPUOpReadTexture, ReadbackID: 2, ReadbackSurface: true, ReadbackRegion: driver.GPUTextureRegion{Width: 1, Height: 1}}},
		OnComplete: done,
	})

	rb1 := waitFor(events1, driver.GPUEventReadback)
	rb2 := waitFor(events2, driver.GPUEventReadback)
	if len(rb1.Pixels) != 4 || rb1.Pixels[0] != 0xaa || rb1.Pixels[1] != 0x11 || rb1.Pixels[2] != 0x22 {
		t.Fatalf("layer1 post-recovery pixel = %v, want [170 17 34 255]", rb1.Pixels)
	}
	if len(rb2.Pixels) != 4 || rb2.Pixels[0] != 0x22 || rb2.Pixels[1] != 0x33 || rb2.Pixels[2] != 0xcc {
		t.Fatalf("layer2 post-recovery pixel = %v, want [34 51 204 255]", rb2.Pixels)
	}

	waitBarrier(t, layer1.render)
	waitBarrier(t, layer2.render)
	if got := completed.Load(); got != 10 {
		t.Fatalf("completed OnComplete callbacks = %d, want 10", got)
	}
}

func waitBarrier(t *testing.T, r *gpuRender) {
	t.Helper()
	done := make(chan struct{})
	if !r.enqueue(gpuWork{done: done}) {
		return
	}
	select {
	case <-done:
	case <-time.After(10 * time.Second):
		t.Fatal("timed out waiting for gpuRender barrier")
	}
}
