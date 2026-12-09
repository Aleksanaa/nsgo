package gpu

import (
	"fmt"
	"image"
	"sync"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

// HardwareRenderer hosts a hardware GPU device with no window, for offscreen rendering and readback in a process that mounts no View: Metal on macOS and iOS, Direct3D 11 on Windows, OpenGL on Linux. Like SoftwareRenderer, it needs no core.Scope and no engine: create resources on its Device with a nil scope and close them, or the renderer, yourself.
//
// A renderer and its Device belong to one goroutine at a time, as a view's Device belongs to the engine goroutine. To draw on several goroutines at once, make a renderer for each: every renderer has its own queue on the GPU.
//
// The GPU runs submitted frames while the goroutine records the next. Device.ReadTexture, ReadBuffer and ReadSurface callbacks, pass timings and errors arrive in WaitIdle, on the goroutine that calls it, so the goroutine that renders gets the pixels:
//
//	var pixels []byte
//	dev.ReadTexture(target, gpu.TextureRegion{}, func(rgba []byte, err error) { pixels = rgba })
//	r.WaitIdle()
//
// The same code runs on a SoftwareRenderer, whose callbacks arrive before ReadTexture returns.
type HardwareRenderer struct {
	backend driver.GPUHeadless
	dev     *Device

	mu     sync.Mutex
	events []*driver.GPUEvent // what the backend reported since the last WaitIdle
	err    error
	closed bool
}

// NewHardwareRenderer creates a hardware GPU renderer whose surface is width by height pixels of FormatRGBA8Unorm, with an optional depthFormat (such as FormatDepth24Plus) and DefaultFramesInFlight ring-buffer slots. The program must link the host's backend: NSGo apps and nsgotest do, and any other program imports package gpu/headless for its side effect. On a machine with no hardware GPU, or a target with no headless backend, it returns an Error with ErrUnsupported: fall back to NewSoftwareRenderer.
func NewHardwareRenderer(width, height int, depthFormat TextureFormat) (*HardwareRenderer, error) {
	if width <= 0 || height <= 0 {
		return nil, Error{Code: ErrInvalidDescriptor, Message: fmt.Sprintf("renderer size %dx%d must be positive", width, height)}
	}
	if depthFormat != FormatUndefined && !depthFormat.IsDepth() {
		return nil, Error{Code: ErrInvalidDescriptor, Message: fmt.Sprintf("%s is not a depth format", depthFormat)}
	}
	r := &HardwareRenderer{}
	cfg := driver.GPUViewConfig{
		ColorFormat:    driver.GPUFormatRGBA8Unorm,
		DepthFormat:    driver.GPUTextureFormat(depthFormat),
		SampleCount:    1,
		FramesInFlight: DefaultFramesInFlight,
	}
	host, ok := driver.GPUHeadlessHost.(driver.GPUHeadlessMaker)
	if !ok {
		return nil, Error{Code: ErrUnsupported, Message: "the program links no GPU backend: import github.com/nsgo-dev/nsgo/gpu/headless"}
	}
	backend, err := host.NewGPUHeadless(cfg, width, height, r.receive)
	if err != nil {
		return nil, Error{Code: ErrUnsupported, Message: "no hardware GPU device: " + err.Error(), Cause: err}
	}
	ready := backend.Ready()
	dev := newDevice(
		nil,
		nil,
		ready.Generation,
		ready.Width,
		ready.Height,
		TextureFormat(ready.SurfaceFormat),
		ColorSpace(ready.SurfaceColorSpace),
		DefaultFramesInFlight,
		limitsFromDriver(ready.Limits),
		featuresFromDriver(ready.Features),
		compressedFormatsFromDriver(ready.Features),
		adapterFromDriver(ready.Adapter),
	)
	dev.surfaceSamples = 1
	dev.surfaceDepth = depthFormat
	dev.onError = r.fail
	dev.submitFn = backend.Submit
	r.backend, r.dev = backend, dev
	return r, nil
}

// receive keeps what the backend reports, from any goroutine, for WaitIdle to deliver; a finished frame releases its FrameFence at once.
func (r *HardwareRenderer) receive(ev *driver.GPUEvent) {
	if ev == nil {
		return
	}
	if ev.Kind == driver.GPUEventFrameComplete {
		r.dev.completeFence(ev.FenceID)
		return
	}
	r.mu.Lock()
	r.events = append(r.events, ev)
	r.mu.Unlock()
}

func (r *HardwareRenderer) fail(err Error) {
	r.mu.Lock()
	r.err = err
	r.mu.Unlock()
}

// Device returns the renderer's Device.
func (r *HardwareRenderer) Device() *Device { return r.dev }

// WaitIdle blocks until the GPU has finished every frame submitted, then runs the callbacks of the readbacks they made on the calling goroutine and records their errors for LastError.
func (r *HardwareRenderer) WaitIdle() {
	r.mu.Lock()
	closed := r.closed
	r.mu.Unlock()
	if !closed {
		r.backend.Wait()
	}
	r.deliver()
}

// deliver hands the device what the backend reported.
func (r *HardwareRenderer) deliver() {
	r.mu.Lock()
	events := r.events
	r.events = nil
	r.mu.Unlock()
	for _, ev := range events {
		switch ev.Kind {
		case driver.GPUEventReadback:
			r.dev.completeReadback(ev.ReadbackID, ev.Pixels, ev.Message)
		case driver.GPUEventTextureSource:
			r.dev.completeTextureSource(ev)
		case driver.GPUEventPassTimings:
			r.dev.completePassTimings(ev.PassTimings)
		case driver.GPUEventError:
			r.fail(Error{Code: ErrorCode(ev.ErrorCode), Message: ev.Message})
		case driver.GPUEventDeviceLost:
			r.fail(Error{Code: ErrDeviceLost, Message: ev.Message})
			r.dev.invalidate(DeviceLostReason(ev.LostReason), ev.Message)
		}
	}
}

// Image reads the renderer's surface back as an independent RGBA image, waiting for the GPU.
func (r *HardwareRenderer) Image() (*image.RGBA, error) {
	var (
		img *image.RGBA
		err error
	)
	w, h := r.dev.SurfaceSize()
	r.dev.ReadSurface(func(rgba []byte, e error) {
		if e != nil {
			err = e
			return
		}
		img = &image.RGBA{Pix: rgba, Stride: w * 4, Rect: image.Rect(0, 0, w, h)}
	})
	r.WaitIdle()
	if img == nil && err == nil {
		err = Error{Code: ErrFailed, Message: "the surface was not read back"}
	}
	return img, err
}

// PassTimings returns the per-pass timings measured during the most recent frame WaitIdle delivered.
func (r *HardwareRenderer) PassTimings() []PassTiming {
	return r.dev.LastPassTimings()
}

// LastError returns the last error the device reported: a GPU failure WaitIdle delivered, or a validation error found while recording, such as a pipeline RenderPass.SetPipeline refused.
func (r *HardwareRenderer) LastError() error {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.err
}

// Close waits for the frames submitted, delivers their readbacks, and releases the device and every resource made on it; the Device is lost afterwards. It is safe to call more than once.
func (r *HardwareRenderer) Close() {
	r.mu.Lock()
	closed := r.closed
	r.mu.Unlock()
	if closed {
		return
	}
	r.WaitIdle()
	// The device is lost before the backend goes, so a callback that reads again fails rather than submitting to it.
	r.dev.invalidate(LostDestroyed, "renderer closed")
	r.mu.Lock()
	r.closed = true
	r.mu.Unlock()
	r.backend.Release()
}
