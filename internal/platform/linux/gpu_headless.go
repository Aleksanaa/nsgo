//go:build linux && !android

package linux

import (
	"context"
	"errors"
	"fmt"
	"runtime"
	"strings"
	"sync"

	"github.com/ebitengine/purego"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/imagedecode"
	"github.com/nsgo-dev/nsgo/internal/platform/imageload"
)

// headlessGPU is an OpenGL device of no view, which gpu.HardwareRenderer draws with: an EGL context of its own, without a window or GTK, current on a render goroutine locked to its thread. Frames run there in order, as a GPU view's do in its GtkGLArea, with a framebuffer of its own standing in for the area's.
type headlessGPU struct {
	work         chan func()
	done         chan struct{}
	emit         func(*driver.GPUEvent)
	ready        *driver.GPUEvent
	sourceCtx    context.Context
	sourceCancel context.CancelFunc
	sourceWG     sync.WaitGroup

	// The rest belongs to the render goroutine.
	dpy, ctx, pbuffer uintptr
	gl                *glGPUContext
	fbo, color, depth uint32
	width, height     int32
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

// EGL's names, as egl.h and its extensions give them.
const (
	eglPlatformSurfacelessMesa = 0x31DD
	eglSurfaceType             = 0x3033
	eglPbufferBit              = 0x0001
	eglRenderableType          = 0x3040
	eglOpenGLBit               = 0x0008
	eglOpenGLES3Bit            = 0x0040
	eglOpenGLAPI               = 0x30A2
	eglOpenGLESAPI             = 0x30A0
	eglContextMajorVersion     = 0x3098
	eglContextMinorVersion     = 0x30FB
	eglContextOpenGLProfile    = 0x30FD
	eglContextOpenGLCoreBit    = 0x0001
)

var (
	eglGetPlatformDisplayEXT func(platform uint32, native uintptr, attribs *int32) uintptr
	eglGetDisplay            func(native uintptr) uintptr
	eglInitialize            func(dpy uintptr, major, minor *int32) uint32
	eglBindAPI               func(api uint32) uint32
	eglChooseConfig          func(dpy uintptr, attribs *int32, configs *uintptr, size int32, num *int32) uint32
	eglCreateContext         func(dpy, config, share uintptr, attribs *int32) uintptr
	eglCreatePbufferSurface  func(dpy, config uintptr, attribs *int32) uintptr
	eglMakeCurrent           func(dpy, draw, read, ctx uintptr) uint32
	eglDestroyContext        func(dpy, ctx uintptr) uint32
	eglDestroySurface        func(dpy, surface uintptr) uint32
	eglHeadlessError         func() int32
	glFinish                 func()

	// headlessDesktopGL and headlessGLES are whether a headless context of OpenGL or OpenGL ES can be made: libepoxy aborts on a GL call in one whose library is missing.
	headlessDesktopGL, headlessGLES bool
)

// loadEGLHeadless binds the EGL functions a headless device makes its context with, through libepoxy, once.
var (
	loadEGLHeadlessOnce sync.Once
	loadEGLHeadlessVal  bool
)

func loadEGLHeadless() bool {
	loadEGLHeadlessOnce.Do(func() {
		loadEGLHeadlessVal = func() bool {
			if !eglLibraryLoads(purego.Dlopen) {
				return false
			}
			headlessDesktopGL, headlessGLES = glLibrariesLoad(purego.Dlopen)
			if !headlessDesktopGL && !headlessGLES || !loadGPUFuncs() {
				return false
			}
			epoxy, err := purego.Dlopen("libepoxy.so.0", purego.RTLD_NOW|purego.RTLD_GLOBAL)
			if err != nil {
				return false
			}
			ok := true
			// libepoxy's GL and EGL functions are pointer variables it resolves on the first call.
			pointer := func(out any, name string, required bool) {
				addr, err := purego.Dlsym(epoxy, "epoxy_"+name)
				if err != nil || *(*uintptr)(cPointer(addr)) == 0 {
					ok = ok && !required
					return
				}
				purego.RegisterFunc(out, *(*uintptr)(cPointer(addr)))
			}
			pointer(&eglGetPlatformDisplayEXT, "eglGetPlatformDisplayEXT", false)
			pointer(&eglGetDisplay, "eglGetDisplay", true)
			pointer(&eglInitialize, "eglInitialize", true)
			pointer(&eglBindAPI, "eglBindAPI", true)
			pointer(&eglChooseConfig, "eglChooseConfig", true)
			pointer(&eglCreateContext, "eglCreateContext", true)
			pointer(&eglCreatePbufferSurface, "eglCreatePbufferSurface", true)
			pointer(&eglMakeCurrent, "eglMakeCurrent", true)
			pointer(&eglDestroyContext, "eglDestroyContext", true)
			pointer(&eglDestroySurface, "eglDestroySurface", true)
			pointer(&eglHeadlessError, "eglGetError", true)
			pointer(&glFinish, "glFinish", true)
			return ok
		}()
	})
	return loadEGLHeadlessVal
}

// eglLibraryLoads and glLibrariesLoad report whether open loads libEGL, and libGL or libOpenGL for OpenGL and libGLESv2 for OpenGL ES. libepoxy opens them itself only on the first EGL or GL call and aborts the process when the one it needs is missing, so code that calls through it without a context GTK made checks first and falls back instead (#3659).
func eglLibraryLoads(open func(name string, mode int) (uintptr, error)) bool {
	_, err := open("libEGL.so.1", purego.RTLD_NOW)
	return err == nil
}

func glLibrariesLoad(open func(name string, mode int) (uintptr, error)) (desktopGL, gles bool) {
	for _, name := range []string{"libGL.so.1", "libOpenGL.so.0"} {
		if _, err := open(name, purego.RTLD_NOW); err == nil {
			desktopGL = true
			break
		}
	}
	_, err := open("libGLESv2.so.2", purego.RTLD_NOW)
	return desktopGL, err == nil
}

// softwareRenderers are what GL_RENDERER names a rasterizer on the CPU by, which is no hardware GPU.
var softwareRenderers = []string{"llvmpipe", "softpipe", "swrast", "software rasterizer", "swiftshader"}

// newGPUHeadless makes an OpenGL device of no view whose surface is width by height pixels of cfg's depth, from any goroutine: OpenGL 3.3 Core where the driver has it, else OpenGL ES 3.0. emit reports its events from its render goroutine. It fails where EGL makes no context or only a software rasterizer, such as Mesa's llvmpipe, draws.
func newGPUHeadless(cfg driver.GPUViewConfig, width, height int, emit func(*driver.GPUEvent)) (*headlessGPU, error) {
	if !loadEGLHeadless() {
		return nil, errors.New("libepoxy, EGL or OpenGL is unavailable")
	}
	sctx, scancel := context.WithCancel(context.Background())
	h := &headlessGPU{work: make(chan func(), 64), done: make(chan struct{}), emit: emit, width: int32(width), height: int32(height), sourceCtx: sctx, sourceCancel: scancel}
	started := make(chan error, 1)
	go h.loop(cfg, started)
	if err := <-started; err != nil {
		return nil, err
	}
	return h, nil
}

// loop makes the context current on its own thread, reports whether it could on started, and runs the work it is given until Release.
func (h *headlessGPU) loop(cfg driver.GPUViewConfig, started chan<- error) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	defer close(h.done)
	if err := h.start(cfg); err != nil {
		h.stop()
		started <- err
		return
	}
	started <- nil
	for f := range h.work {
		f()
	}
	h.stop()
}

// start makes the EGL context and the surface's framebuffer, on the render goroutine.
func (h *headlessGPU) start(cfg driver.GPUViewConfig) error {
	// Mesa's surfaceless platform needs no window system; elsewhere, such as NVIDIA's driver, the default display finds the GPU.
	if eglGetPlatformDisplayEXT != nil {
		h.dpy = eglGetPlatformDisplayEXT(eglPlatformSurfacelessMesa, 0, nil)
	}
	if h.dpy == 0 || eglInitialize(h.dpy, nil, nil) == 0 {
		h.dpy = eglGetDisplay(0)
		if h.dpy == 0 || eglInitialize(h.dpy, nil, nil) == 0 {
			h.dpy = 0
			return fmt.Errorf("EGL has no display (error %#x)", eglHeadlessError())
		}
	}
	var (
		es     bool
		config uintptr
		ok     bool
	)
	if headlessDesktopGL {
		if config, ok = h.chooseConfig(eglOpenGLAPI, eglOpenGLBit); ok {
			h.ctx = eglCreateContext(h.dpy, config, 0, &[]int32{eglContextMajorVersion, 3, eglContextMinorVersion, 3, eglContextOpenGLProfile, eglContextOpenGLCoreBit, eglNone}[0])
		}
	}
	if h.ctx == 0 && headlessGLES {
		es = true
		if config, ok = h.chooseConfig(eglOpenGLESAPI, eglOpenGLES3Bit); ok {
			h.ctx = eglCreateContext(h.dpy, config, 0, &[]int32{eglContextMajorVersion, 3, eglNone}[0])
		}
	}
	if h.ctx == 0 {
		return fmt.Errorf("EGL makes no OpenGL 3.3 or OpenGL ES 3.0 context (error %#x)", eglHeadlessError())
	}
	// EGL_KHR_surfaceless_context needs no surface; a driver without it takes a pixel buffer that nothing draws in.
	if eglMakeCurrent(h.dpy, 0, 0, h.ctx) == 0 {
		h.pbuffer = eglCreatePbufferSurface(h.dpy, config, &[]int32{eglWidth, 1, eglHeight, 1, eglNone}[0])
		if h.pbuffer == 0 || eglMakeCurrent(h.dpy, h.pbuffer, h.pbuffer, h.ctx) == 0 {
			return fmt.Errorf("EGL could not make its context current (error %#x)", eglHeadlessError())
		}
	}
	renderer := goString(glGetString(gpuGLRenderer))
	for _, name := range softwareRenderers {
		if strings.Contains(strings.ToLower(renderer), name) {
			return fmt.Errorf("only %s, a software rasterizer, draws OpenGL", renderer)
		}
	}

	api := epoxyGL{es: es}
	lim := mergeGPULimits(
		api.GetIntegerv(gpuGLMaxTextureSize),
		api.GetIntegerv(gpuGLMaxUniformBlockSize),
		api.GetIntegerv(gpuGLUniformBufferOffsetAlign),
		api.GetIntegerv(gpuGLMaxVertexAttribs),
	)
	if max3D := api.GetIntegerv(gpuGLMax3DTextureSize); max3D > 0 {
		lim.MaxTextureDimension3D = uint32(max3D)
	}
	bc, etc2, astc, compFormats := probeGLCompressionFeatures(api, es)
	feat := driver.GPUFeatures{
		Depth32Float:           true,
		Texture3D:              true,
		TextureCompressionBC:   bc,
		TextureCompressionETC2: etc2,
		TextureCompressionASTC: astc,
		CompressedFormats:      compFormats,
	}
	importer := newEGLImporter()
	feat.ImportDMABuf = importer != nil
	h.gl = newGLGPUContext(api, es, 1, lim, feat)
	feat = h.gl.features
	if glDrawArraysIndirect == nil || glDrawElementsIndirect == nil {
		h.gl.hasDrawIndirect = false
	}
	if importer != nil {
		h.gl.importer = importer
	}
	if err := h.makeSurface(cfg.DepthFormat); err != nil {
		return err
	}
	h.ready = &driver.GPUEvent{
		Kind:              driver.GPUEventDeviceReady,
		Generation:        1,
		Width:             int(h.width),
		Height:            int(h.height),
		SurfaceFormat:     driver.GPUFormatRGBA8Unorm,
		SurfaceColorSpace: driver.GPUColorSpaceSRGB,
		Limits:            lim,
		Features:          feat,
		Adapter:           driver.GPUAdapterInfo{API: glAPIName(es), Vendor: goString(glGetString(gpuGLVendor)), Description: renderer},
	}
	return nil
}

// chooseConfig binds api and returns a config of renderable type renderable.
func (h *headlessGPU) chooseConfig(api uint32, renderable int32) (uintptr, bool) {
	if eglBindAPI(api) == 0 {
		return 0, false
	}
	var (
		config uintptr
		n      int32
	)
	attribs := []int32{eglRenderableType, renderable, eglSurfaceType, eglPbufferBit, eglNone}
	if eglChooseConfig(h.dpy, &attribs[0], &config, 1, &n) == 0 || n < 1 {
		return 0, false
	}
	return config, true
}

// makeSurface makes the framebuffer passes that target the surface draw into: an RGBA8 color texture and, with a depth format, a depth texture.
func (h *headlessGPU) makeSurface(depth driver.GPUTextureFormat) error {
	gl := h.gl.gl
	texture := func(format driver.GPUTextureFormat) uint32 {
		internalFmt, pixelFmt, pixelType, _, _ := glTextureFormatInfo(format)
		t := gl.GenTexture()
		gl.BindTexture(gpuGLTexture2D, t)
		gl.TexImage2D(gpuGLTexture2D, 0, internalFmt, h.width, h.height, 0, pixelFmt, pixelType, nil)
		gl.TexParameteri(gpuGLTexture2D, gpuGLTextureMinFilter, gpuGLNearest)
		gl.TexParameteri(gpuGLTexture2D, gpuGLTextureMagFilter, gpuGLNearest)
		gl.BindTexture(gpuGLTexture2D, 0)
		return t
	}
	h.color = texture(driver.GPUFormatRGBA8Unorm)
	h.fbo = gl.GenFramebuffer()
	gl.BindFramebuffer(gpuGLFramebuffer, h.fbo)
	gl.FramebufferTexture2D(gpuGLFramebuffer, gpuGLColorAttachment0, gpuGLTexture2D, h.color, 0)
	if depth.IsDepth() {
		h.depth = texture(depth)
		attach := uint32(gpuGLDepthAttachment)
		if depth == driver.GPUFormatDepth24PlusStencil8 {
			attach = gpuGLDepthStencilAttach
		}
		gl.FramebufferTexture2D(gpuGLFramebuffer, attach, gpuGLTexture2D, h.depth, 0)
	}
	if status := gl.CheckFramebufferStatus(gpuGLFramebuffer); status != gpuGLFramebufferComplete {
		return fmt.Errorf("OpenGL could not make the %dx%d surface (framebuffer status %#x)", h.width, h.height, status)
	}
	return nil
}

// stop lets every OpenGL object and the context go, on the render goroutine.
func (h *headlessGPU) stop() {
	if h.gl != nil {
		gl := h.gl.gl
		h.gl.destroyAll()
		if h.fbo != 0 {
			gl.DeleteFramebuffer(h.fbo)
		}
		for _, t := range []uint32{h.color, h.depth} {
			if t != 0 {
				gl.DeleteTexture(t)
			}
		}
		h.gl = nil
	}
	if h.dpy != 0 {
		eglMakeCurrent(h.dpy, 0, 0, 0)
		if h.ctx != 0 {
			eglDestroyContext(h.dpy, h.ctx)
		}
		if h.pbuffer != 0 {
			eglDestroySurface(h.dpy, h.pbuffer)
		}
	}
}

// Ready returns the device's GPUEventDeviceReady.
func (h *headlessGPU) Ready() *driver.GPUEvent { return h.ready }

// Submit queues frame for the render goroutine.
func (h *headlessGPU) Submit(frame driver.GPUFrame) {
	frame, sources := imagedecode.SplitTextureSourceOps(frame)
	maxDim := uint32(0)
	if h.ready != nil {
		maxDim = h.ready.Limits.MaxTextureDimension2D
	}
	for _, op := range sources {
		imagedecode.RunTextureSource(h.sourceCtx, &h.sourceWG, frame.SurfaceID, frame.ViewID, frame.Generation, op, maxDim, func(ctx context.Context, src driver.ImageSource) ([]byte, error) {
			return imageload.Load(ctx, src, nil)
		}, func(f driver.GPUFrame) {
			h.work <- func() { h.run(f) }
		}, h.emit)
	}
	if len(sources) > 0 && len(frame.Ops) == 0 && len(frame.Copies) == 0 && len(frame.Passes) == 0 && !frame.Present {
		completeGPUFrames([]driver.GPUFrame{frame})
		return
	}
	h.work <- func() { h.run(frame) }
}

// run executes frame and reports its readbacks and errors. OpenGL has copied what the frame holds once its calls return, so its sender may reuse that memory.
func (h *headlessGPU) run(frame driver.GPUFrame) {
	defer completeGPUFrames([]driver.GPUFrame{frame})
	if frame.Generation != 0 && frame.Generation != h.gl.generation {
		return
	}
	readbacks, errs := h.gl.executeFrame(frame, h.fbo, h.width, h.height)
	for _, e := range errs {
		h.emit(&driver.GPUEvent{Kind: driver.GPUEventError, Generation: h.gl.generation, ErrorCode: e.code, Message: e.message})
	}
	for _, rb := range readbacks {
		h.emit(&driver.GPUEvent{Kind: driver.GPUEventReadback, Generation: h.gl.generation, ReadbackID: rb.id, Pixels: rb.pixels, Message: rb.errMsg})
	}
	for _, batch := range h.gl.drainTimings(false) {
		h.emit(&driver.GPUEvent{Kind: driver.GPUEventPassTimings, Generation: h.gl.generation, PassTimings: batch})
	}
}

// Wait blocks until the GPU has finished every frame submitted before it, including any asynchronous texture-source decodes.
func (h *headlessGPU) Wait() {
	h.sourceWG.Wait()
	done := make(chan struct{})
	h.work <- func() {
		glFinish()
		for _, batch := range h.gl.drainTimings(true) {
			h.emit(&driver.GPUEvent{Kind: driver.GPUEventPassTimings, Generation: h.gl.generation, PassTimings: batch})
		}
		close(done)
	}
	<-done
}

// Release runs the frames submitted, then lets the context and every OpenGL object go.
func (h *headlessGPU) Release() {
	if h.sourceCancel != nil {
		h.sourceCancel()
	}
	h.sourceWG.Wait()
	close(h.work)
	<-h.done
}
