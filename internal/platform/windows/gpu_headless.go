//go:build windows

package windows

import (
	"errors"
	"sync"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

// headlessGPU is a Direct3D 11 device of no view, which gpu.HardwareRenderer draws with. It runs frames as a GPU view's controller does, on a hardware device of its own rather than the windows' shared one, so renderers on several goroutines never share an immediate context. Direct3D 11 has no thread affinity: frames run on the goroutine that submits them, one at a time.
type headlessGPU struct {
	mu    sync.Mutex
	g     *gfx
	ctrl  *d3dGPUController
	ready *driver.GPUEvent
}

var _ driver.GPUHeadless = (*headlessGPU)(nil)

// init gives gpu.HardwareRenderer the host's device. Only a renderer calls headlessHost's method, so a program without one links none of it.
func init() { driver.GPUHeadlessHost = headlessHost{} }

type headlessHost struct{}

func (headlessHost) NewGPUHeadless(cfg driver.GPUViewConfig, width, height int, emit func(*driver.GPUEvent)) (driver.GPUHeadless, error) {
	h, err := newGPUHeadless(cfg, width, height, emit)
	if err != nil {
		return nil, err
	}
	return h, nil
}

// newGPUHeadless makes a Direct3D 11 device of no view whose surface is width by height pixels of cfg's depth and sample count, from any goroutine. emit reports its events on the goroutine that submits. It fails where the machine has no hardware Direct3D 11 adapter: WARP, Windows' software one, is no hardware GPU.
func newGPUHeadless(cfg driver.GPUViewConfig, width, height int, emit func(*driver.GPUEvent)) (*headlessGPU, error) {
	if err := d3dCompile.Find(); err != nil {
		return nil, err
	}
	d3d, err := createD3D(d3dDriverHardware)
	if err != nil {
		return nil, err
	}
	// A device's immediate context takes one caller at a time; the lock below keeps that, and the protection keeps a debugger's or driver's thread out too.
	if mt := d3d.query(&iidD3D11Multithread); mt != nil {
		mt.call(multithreadSetProtected, 1)
		mt.release()
	}
	h := &headlessGPU{g: &gfx{d3d: d3d}}
	var failure string
	h.ctrl = newD3DGPUController(&d3d11NativeOps{own: h.g}, func(ev *driver.GPUEvent) {
		switch {
		case ev.Kind == driver.GPUEventDeviceReady && h.ready == nil:
			h.ready = ev
		case h.ready == nil && ev.Kind == driver.GPUEventError:
			failure = ev.Message
		default:
			emit(ev)
		}
	})
	h.ctrl.Configure(cfg)
	if !h.ctrl.MountOrResize(uint32(width), uint32(height)) || h.ready == nil {
		h.release()
		if failure == "" {
			failure = "Direct3D 11 could not make the surface"
		}
		return nil, errors.New(failure)
	}
	return h, nil
}

// Ready returns the device's GPUEventDeviceReady.
func (h *headlessGPU) Ready() *driver.GPUEvent { return h.ready }

// Submit runs frame. Direct3D 11's immediate context copies what the frame holds, so its sender may reuse that memory once Submit returns.
func (h *headlessGPU) Submit(frame driver.GPUFrame) {
	h.mu.Lock()
	if h.ctrl != nil {
		h.ctrl.Submit(frame)
	}
	h.mu.Unlock()
	completeGPUFrame(frame)
}

// Wait flushes any pending GPU timestamp queries so their events are emitted before WaitIdle returns; readbacks already complete inside Submit.
func (h *headlessGPU) Wait() {
	h.mu.Lock()
	if h.ctrl != nil {
		h.ctrl.FlushTimings()
	}
	h.mu.Unlock()
}

// Release lets every resource and the device go.
func (h *headlessGPU) Release() {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.release()
}

func (h *headlessGPU) release() {
	if h.ctrl != nil {
		h.ctrl.Release()
		h.ctrl = nil
	}
	if h.g != nil {
		h.g.release()
		h.g = nil
	}
}
