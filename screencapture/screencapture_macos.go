//go:build darwin && !ios

package screencapture

import (
	"errors"
	"fmt"
	"io/fs"
	"math"
	"os"
	"runtime"
	"strconv"
	"structs"
	"sync"
	"time"
	"unsafe"

	"github.com/ebitengine/purego"
	"github.com/ebitengine/purego/objc"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/objcblock"
	"github.com/nsgo-dev/nsgo/internal/platform/privacy"
)

const (
	pixelFormatBGRA       = uint32(0x42475241) // kCVPixelFormatType_32BGRA
	scStreamOutputScreen  = 0
	scFrameStatusComplete = 0
	scFrameStatusStarted  = 4
	scErrUserDeclined     = -3801
	cvPixelBufferReadOnly = 1
)

type cgPoint struct {
	_    structs.HostLayout
	X, Y float64
}

type cgSize struct {
	_             structs.HostLayout
	Width, Height float64
}

type cgRect struct {
	_      structs.HostLayout
	Origin cgPoint
	Size   cgSize
}

type cmTime struct {
	_         structs.HostLayout
	Value     int64
	Timescale int32
	Flags     uint32
	Epoch     int64
}

func cmTimeNs(d time.Duration) cmTime {
	return cmTime{Value: d.Nanoseconds(), Timescale: int32(time.Second), Flags: 1}
}

func cmTimeFPS(fps int) cmTime {
	if fps <= 0 {
		fps = defaultFPS
	}
	return cmTime{Value: 1, Timescale: int32(fps), Flags: 1}
}

func (t cmTime) duration() time.Duration {
	const valid, indefinite = 1, 0x10
	if t.Flags&valid == 0 || t.Flags&indefinite != 0 || t.Timescale == 0 {
		return 0
	}
	return time.Duration(float64(t.Value) / float64(t.Timescale) * float64(time.Second))
}

var (
	selRetain  = objc.RegisterName("retain")
	selRelease = objc.RegisterName("release")
)

func sel(name string) objc.SEL { return objc.RegisterName(name) }

var mac struct {
	once      sync.Once
	supported bool

	// libobjc & GCD
	autoreleasePush func() uintptr
	autoreleasePop  func(uintptr)
	newQueue        func(string, uintptr) uintptr
	releaseQueue    func(uintptr)

	// CoreFoundation
	cfRetain           func(uintptr) uintptr
	cfRelease          func(uintptr)
	cfArrayGetCount    func(uintptr) int
	cfArrayGetValueAt  func(uintptr, int) uintptr
	cfDictionaryGetVal func(uintptr, uintptr) uintptr

	// CoreGraphics
	cgMainDisplayID       func() uint32
	cgDisplayBounds       func(uint32) cgRect
	cgDisplayIsBuiltin    func(uint32) bool
	cgDisplayCopyMode     func(uint32) uintptr
	cgDisplayModeWidth    func(uintptr) uintptr
	cgDisplayModePixWidth func(uintptr) uintptr

	// CoreVideo
	cvPixelLock   func(uintptr, uint64) int32
	cvPixelUnlock func(uintptr, uint64) int32
	cvPixelBase   func(uintptr) unsafe.Pointer
	cvPixelRow    func(uintptr) uintptr
	cvPixelWidth  func(uintptr) int
	cvPixelHeight func(uintptr) int

	// CoreMedia
	cmSampleImageBuffer func(uintptr) uintptr
	cmSamplePTS         func(uintptr) cmTime
	cmSampleAttachments func(uintptr, bool) uintptr

	// ScreenCaptureKit & AVFoundation string constants
	scFrameInfoStatus          objc.ID
	avFileTypeQuickTimeMovie   objc.ID
	avFileTypeMPEG4            objc.ID
	avMediaTypeVideo           objc.ID
	avVideoCodecKey            objc.ID
	avVideoCodecH264           objc.ID
	avVideoCodecHEVC           objc.ID
	avVideoWidthKey            objc.ID
	avVideoHeightKey           objc.ID
	avVideoCompressionKey      objc.ID
	avVideoExpectedFPSKey      objc.ID
	avVideoMaxKeyFrameInterval objc.ID
	avVideoAverageBitRateKey   objc.ID

	delegateClass objc.Class
}

func loadMacFrameworks() bool {
	mac.once.Do(func() {
		if _, err := purego.Dlopen("/System/Library/Frameworks/Foundation.framework/Foundation", purego.RTLD_NOW|purego.RTLD_GLOBAL); err != nil {
			return
		}
		sck, err := purego.Dlopen("/System/Library/Frameworks/ScreenCaptureKit.framework/ScreenCaptureKit", purego.RTLD_NOW|purego.RTLD_GLOBAL)
		if err != nil {
			return
		}
		avf, err := purego.Dlopen("/System/Library/Frameworks/AVFoundation.framework/AVFoundation", purego.RTLD_NOW|purego.RTLD_GLOBAL)
		if err != nil {
			return
		}
		cf, err := purego.Dlopen("/System/Library/Frameworks/CoreFoundation.framework/CoreFoundation", purego.RTLD_NOW|purego.RTLD_GLOBAL)
		if err != nil {
			return
		}
		cg, err := purego.Dlopen("/System/Library/Frameworks/CoreGraphics.framework/CoreGraphics", purego.RTLD_NOW|purego.RTLD_GLOBAL)
		if err != nil {
			return
		}
		cv, err := purego.Dlopen("/System/Library/Frameworks/CoreVideo.framework/CoreVideo", purego.RTLD_NOW|purego.RTLD_GLOBAL)
		if err != nil {
			return
		}
		cm, err := purego.Dlopen("/System/Library/Frameworks/CoreMedia.framework/CoreMedia", purego.RTLD_NOW|purego.RTLD_GLOBAL)
		if err != nil {
			return
		}

		// Require macOS 14+ ScreenCaptureKit (SCShareableContent +infoForFilter:).
		scContent := objc.GetClass("SCShareableContent")
		if scContent == 0 || objc.GetClass("SCStream") == 0 || objc.GetClass("AVAssetWriter") == 0 {
			return
		}
		if !objc.Send[bool](objc.ID(scContent), sel("respondsToSelector:"), sel("infoForFilter:")) {
			return
		}

		purego.RegisterLibFunc(&mac.autoreleasePush, purego.RTLD_DEFAULT, "objc_autoreleasePoolPush")
		purego.RegisterLibFunc(&mac.autoreleasePop, purego.RTLD_DEFAULT, "objc_autoreleasePoolPop")
		purego.RegisterLibFunc(&mac.newQueue, purego.RTLD_DEFAULT, "dispatch_queue_create")
		purego.RegisterLibFunc(&mac.releaseQueue, purego.RTLD_DEFAULT, "dispatch_release")

		purego.RegisterLibFunc(&mac.cfRetain, cf, "CFRetain")
		purego.RegisterLibFunc(&mac.cfRelease, cf, "CFRelease")
		purego.RegisterLibFunc(&mac.cfArrayGetCount, cf, "CFArrayGetCount")
		purego.RegisterLibFunc(&mac.cfArrayGetValueAt, cf, "CFArrayGetValueAtIndex")
		purego.RegisterLibFunc(&mac.cfDictionaryGetVal, cf, "CFDictionaryGetValue")

		purego.RegisterLibFunc(&mac.cgMainDisplayID, cg, "CGMainDisplayID")
		purego.RegisterLibFunc(&mac.cgDisplayBounds, cg, "CGDisplayBounds")
		purego.RegisterLibFunc(&mac.cgDisplayIsBuiltin, cg, "CGDisplayIsBuiltin")
		purego.RegisterLibFunc(&mac.cgDisplayCopyMode, cg, "CGDisplayCopyDisplayMode")
		purego.RegisterLibFunc(&mac.cgDisplayModeWidth, cg, "CGDisplayModeGetWidth")
		purego.RegisterLibFunc(&mac.cgDisplayModePixWidth, cg, "CGDisplayModeGetPixelWidth")

		purego.RegisterLibFunc(&mac.cvPixelLock, cv, "CVPixelBufferLockBaseAddress")
		purego.RegisterLibFunc(&mac.cvPixelUnlock, cv, "CVPixelBufferUnlockBaseAddress")
		purego.RegisterLibFunc(&mac.cvPixelBase, cv, "CVPixelBufferGetBaseAddress")
		purego.RegisterLibFunc(&mac.cvPixelRow, cv, "CVPixelBufferGetBytesPerRow")
		purego.RegisterLibFunc(&mac.cvPixelWidth, cv, "CVPixelBufferGetWidth")
		purego.RegisterLibFunc(&mac.cvPixelHeight, cv, "CVPixelBufferGetHeight")

		purego.RegisterLibFunc(&mac.cmSampleImageBuffer, cm, "CMSampleBufferGetImageBuffer")
		purego.RegisterLibFunc(&mac.cmSamplePTS, cm, "CMSampleBufferGetPresentationTimeStamp")
		purego.RegisterLibFunc(&mac.cmSampleAttachments, cm, "CMSampleBufferGetSampleAttachmentsArray")

		mac.scFrameInfoStatus = globalID(sck, "SCStreamFrameInfoStatus")
		mac.avFileTypeQuickTimeMovie = globalID(avf, "AVFileTypeQuickTimeMovie")
		mac.avFileTypeMPEG4 = globalID(avf, "AVFileTypeMPEG4")
		mac.avMediaTypeVideo = globalID(avf, "AVMediaTypeVideo")
		mac.avVideoCodecKey = globalID(avf, "AVVideoCodecKey")
		mac.avVideoCodecH264 = globalID(avf, "AVVideoCodecTypeH264")
		mac.avVideoCodecHEVC = globalID(avf, "AVVideoCodecTypeHEVC")
		mac.avVideoWidthKey = globalID(avf, "AVVideoWidthKey")
		mac.avVideoHeightKey = globalID(avf, "AVVideoHeightKey")
		mac.avVideoCompressionKey = globalID(avf, "AVVideoCompressionPropertiesKey")
		mac.avVideoExpectedFPSKey = globalID(avf, "AVVideoExpectedSourceFrameRateKey")
		mac.avVideoMaxKeyFrameInterval = globalID(avf, "AVVideoMaxKeyFrameIntervalKey")
		mac.avVideoAverageBitRateKey = globalID(avf, "AVVideoAverageBitRateKey")

		mac.delegateClass = registerStreamDelegateClass()
		mac.supported = mac.delegateClass != 0
	})
	return mac.supported
}

func globalID(lib uintptr, name string) objc.ID {
	sym, err := purego.Dlsym(lib, name)
	if err != nil || sym == 0 {
		return 0
	}
	return **(**objc.ID)(unsafe.Pointer(&sym))
}

func withAutoreleasePool(fn func()) {
	if mac.autoreleasePush == nil {
		fn()
		return
	}
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	pool := mac.autoreleasePush()
	defer mac.autoreleasePop(pool)
	fn()
}

func nsString(s string) objc.ID {
	return objc.ID(objc.GetClass("NSString")).Send(sel("stringWithUTF8String:"), s)
}

func goString(id objc.ID) string {
	if id == 0 {
		return ""
	}
	ptr := objc.Send[*byte](id, sel("UTF8String"))
	if ptr == nil {
		return ""
	}
	var n int
	for *(*byte)(unsafe.Add(unsafe.Pointer(ptr), n)) != 0 {
		n++
	}
	return string(unsafe.Slice(ptr, n))
}

func nsNumberInt(v int) objc.ID {
	return objc.ID(objc.GetClass("NSNumber")).Send(sel("numberWithInteger:"), v)
}

func nsErrorMessage(errObj objc.ID) string {
	if errObj == 0 {
		return "unknown error"
	}
	if desc := goString(errObj.Send(sel("localizedDescription"))); desc != "" {
		return desc
	}
	return fmt.Sprintf("error code %d", objc.Send[int](errObj, sel("code")))
}

func mapSCError(errObj objc.ID, fallback error) error {
	if errObj == 0 {
		return fallback
	}
	code := objc.Send[int](errObj, sel("code"))
	desc := nsErrorMessage(errObj)
	if code == scErrUserDeclined {
		return fmt.Errorf("%w: %s", ErrDenied, desc)
	}
	if fallback != nil {
		return fmt.Errorf("%w: %s", fallback, desc)
	}
	return errors.New("screencapture: " + desc)
}

// screenRecordingAllowed reports whether TCC has granted Screen Recording
// permission to this process (without prompting the user).
func screenRecordingAllowed() bool {
	return privacy.Status(driver.PermissionScreenRecording) == driver.PermissionGranted
}

func platformSupported() bool {
	return loadMacFrameworks()
}

func displayScale(displayID uint32) float32 {
	if displayID == 0 || mac.cgDisplayCopyMode == nil {
		return 1
	}
	mode := mac.cgDisplayCopyMode(displayID)
	if mode == 0 {
		return 1
	}
	defer mac.cfRelease(mode)
	ptW := mac.cgDisplayModeWidth(mode)
	pxW := mac.cgDisplayModePixWidth(mode)
	if ptW == 0 || pxW == 0 {
		return 1
	}
	return float32(pxW) / float32(ptW)
}

func platformDisplays(done func([]Display, error)) {
	if !loadMacFrameworks() {
		done(nil, ErrUnsupported)
		return
	}
	if !screenRecordingAllowed() {
		done(nil, ErrDenied)
		return
	}
	withAutoreleasePool(func() {
		cls := objc.ID(objc.GetClass("SCShareableContent"))
		ready := objcblock.New(func(_ objc.Block, content, errObj objc.ID) {
			withAutoreleasePool(func() {
				if errObj != 0 || content == 0 {
					done(nil, mapSCError(errObj, nil))
					return
				}
				mainID := mac.cgMainDisplayID()
				displays := content.Send(sel("displays"))
				count := objc.Send[uint](displays, sel("count"))
				out := make([]Display, 0, count)
				for i := range count {
					d := displays.Send(sel("objectAtIndex:"), i)
					cgID := objc.Send[uint32](d, sel("displayID"))
					bounds := mac.cgDisplayBounds(cgID)
					if bounds.Size.Width <= 0 || bounds.Size.Height <= 0 {
						bounds = objc.Send[cgRect](d, sel("frame"))
					}
					name := fmt.Sprintf("Display %d", i+1)
					if mac.cgDisplayIsBuiltin != nil && mac.cgDisplayIsBuiltin(cgID) {
						name = "Built-in Display"
					}
					out = append(out, Display{
						ID:   DisplayID(strconv.FormatUint(uint64(cgID), 10)),
						Name: name,
						Frame: core.Bounds{
							Origin: core.Point{X: core.Points(bounds.Origin.X), Y: core.Points(bounds.Origin.Y)},
							Size:   core.Size{Width: core.Points(bounds.Size.Width), Height: core.Points(bounds.Size.Height)},
						},
						Scale: displayScale(cgID),
						Main:  cgID == mainID,
					})
				}
				done(out, nil)
			})
		})
		cls.Send(sel("getShareableContentWithCompletionHandler:"), ready)
		ready.Release()
	})
}

func platformWindows(done func([]Window, error)) {
	if !loadMacFrameworks() {
		done(nil, ErrUnsupported)
		return
	}
	if !screenRecordingAllowed() {
		done(nil, ErrDenied)
		return
	}
	withAutoreleasePool(func() {
		cls := objc.ID(objc.GetClass("SCShareableContent"))
		ready := objcblock.New(func(_ objc.Block, content, errObj objc.ID) {
			withAutoreleasePool(func() {
				if errObj != 0 || content == 0 {
					done(nil, mapSCError(errObj, nil))
					return
				}
				windows := content.Send(sel("windows"))
				count := objc.Send[uint](windows, sel("count"))
				out := make([]Window, 0, count)
				for i := range count {
					w := windows.Send(sel("objectAtIndex:"), i)
					if objc.Send[int](w, sel("windowLayer")) != 0 {
						continue
					}
					owner := w.Send(sel("owningApplication"))
					if owner == 0 {
						continue
					}
					frame := objc.Send[cgRect](w, sel("frame"))
					if frame.Size.Width <= 0 || frame.Size.Height <= 0 {
						continue
					}
					out = append(out, Window{
						ID:       WindowID(objc.Send[uint32](w, sel("windowID"))),
						Title:    goString(w.Send(sel("title"))),
						AppName:  goString(owner.Send(sel("applicationName"))),
						BundleID: goString(owner.Send(sel("bundleIdentifier"))),
						PID:      int(objc.Send[int32](owner, sel("processID"))),
						Frame: core.Bounds{
							Origin: core.Point{X: core.Points(frame.Origin.X), Y: core.Points(frame.Origin.Y)},
							Size:   core.Size{Width: core.Points(frame.Size.Width), Height: core.Points(frame.Size.Height)},
						},
						OnScreen: objc.Send[bool](w, sel("isOnScreen")),
					})
				}
				done(out, nil)
			})
		})
		cls.Send(sel("getShareableContentExcludingDesktopWindows:onScreenWindowsOnly:completionHandler:"), true, false, ready)
		ready.Release()
	})
}

// activeSessions maps each live NsgoScreenCaptureDelegate instance to its Go session.
var activeSessions struct {
	mu   sync.RWMutex
	byID map[objc.ID]*macCaptureSession
}

func registerStreamDelegateClass() objc.Class {
	if existing := objc.GetClass("NsgoScreenCaptureDelegate"); existing != 0 {
		return existing
	}
	var protocols []*objc.Protocol
	if p := objc.GetProtocol("SCStreamOutput"); p != nil {
		protocols = append(protocols, p)
	}
	if p := objc.GetProtocol("SCStreamDelegate"); p != nil {
		protocols = append(protocols, p)
	}
	cls, err := objc.RegisterClass("NsgoScreenCaptureDelegate", objc.GetClass("NSObject"), protocols, nil, []objc.MethodDef{
		{
			Cmd: sel("stream:didOutputSampleBuffer:ofType:"),
			Fn: func(self objc.ID, _ objc.SEL, _ objc.ID, sampleBuffer uintptr, outputType int) {
				if outputType != scStreamOutputScreen || sampleBuffer == 0 {
					return
				}
				activeSessions.mu.RLock()
				s := activeSessions.byID[self]
				activeSessions.mu.RUnlock()
				if s != nil {
					s.handleSampleBuffer(sampleBuffer)
				}
			},
		},
		{
			Cmd: sel("stream:didStopWithError:"),
			Fn: func(self objc.ID, _ objc.SEL, _ objc.ID, errObj objc.ID) {
				activeSessions.mu.RLock()
				s := activeSessions.byID[self]
				activeSessions.mu.RUnlock()
				if s != nil {
					s.handleSystemStop(errObj)
				}
			},
		},
	})
	if err != nil {
		return objc.GetClass("NsgoScreenCaptureDelegate")
	}
	return cls
}

type macCaptureSession struct {
	opts      Options
	recordOut string // non-empty for Record; empty for Frames
	onFrame   func(Frame)
	doneFrame func(error)
	doneRec   func(Recording, error)

	mu          sync.Mutex
	stopped     bool
	started     bool
	finished    bool
	stream      objc.ID
	delegate    objc.ID
	queue       uintptr
	writer      *macVideoWriter
	hasFirstPTS bool
	firstPTS    time.Duration
}

func platformFrames(o Options, frame func(Frame), done func(error)) (stop func()) {
	if !loadMacFrameworks() {
		done(ErrUnsupported)
		return func() {}
	}
	if !screenRecordingAllowed() {
		done(ErrDenied)
		return func() {}
	}
	s := &macCaptureSession{
		opts:      o,
		onFrame:   frame,
		doneFrame: done,
	}
	s.start()
	return s.stop
}

func platformRecord(path string, o Options, done func(Recording, error)) (stop func()) {
	if !loadMacFrameworks() {
		done(Recording{}, ErrUnsupported)
		return func() {}
	}
	if !screenRecordingAllowed() {
		done(Recording{}, ErrDenied)
		return func() {}
	}
	if _, err := os.Stat(path); err == nil {
		done(Recording{}, &fs.PathError{Op: "record", Path: path, Err: fs.ErrExist})
		return func() {}
	}
	s := &macCaptureSession{
		opts:      o,
		recordOut: path,
		doneRec:   done,
	}
	s.start()
	return s.stop
}

func (s *macCaptureSession) start() {
	withAutoreleasePool(func() {
		cls := objc.ID(objc.GetClass("SCShareableContent"))
		ready := objcblock.New(func(_ objc.Block, content, errObj objc.ID) {
			withAutoreleasePool(func() {
				s.mu.Lock()
				alreadyStopped := s.stopped
				s.mu.Unlock()
				if alreadyStopped {
					s.deliverDone(Recording{}, nil)
					return
				}
				if errObj != 0 || content == 0 {
					s.deliverDone(Recording{}, mapSCError(errObj, nil))
					return
				}
				s.configureAndStart(content)
			})
		})
		cls.Send(sel("getShareableContentExcludingDesktopWindows:onScreenWindowsOnly:completionHandler:"), false, false, ready)
		ready.Release()
	})
}

func (s *macCaptureSession) configureAndStart(content objc.ID) {
	filter, targetW, targetH, scale, isWindow, err := buildContentFilter(content, s.opts)
	if err != nil {
		s.deliverDone(Recording{}, err)
		return
	}
	defer filter.Send(selRelease)

	recording := s.recordOut != ""
	crop, hasCrop, outW, outH, err := resolveCaptureGeometry(targetW, targetH, scale, s.opts, recording)
	if err != nil {
		s.deliverDone(Recording{}, err)
		return
	}

	config := objc.ID(objc.GetClass("SCStreamConfiguration")).Send(sel("new"))
	defer config.Send(selRelease)
	config.Send(sel("setWidth:"), uint(outW))
	config.Send(sel("setHeight:"), uint(outH))
	config.Send(sel("setMinimumFrameInterval:"), cmTimeFPS(s.opts.FPS))
	config.Send(sel("setPixelFormat:"), pixelFormatBGRA)
	config.Send(sel("setShowsCursor:"), s.opts.Cursor)
	config.Send(sel("setScalesToFit:"), true)
	config.Send(sel("setQueueDepth:"), int(6))
	config.Send(sel("setCapturesAudio:"), false)
	if isWindow {
		config.Send(sel("setIgnoreShadowsSingleWindow:"), true)
	}
	if hasCrop {
		config.Send(sel("setSourceRect:"), cgRect{
			Origin: cgPoint{X: float64(crop.Min.X), Y: float64(crop.Min.Y)},
			Size:   cgSize{Width: float64(crop.Dx()), Height: float64(crop.Dy())},
		})
	}

	var writer *macVideoWriter
	if recording {
		writer, err = newMacVideoWriter(s.recordOut, outW, outH, s.opts.FPS, s.opts.Codec, true, func(wErr error) {
			go s.teardown(wErr, true)
		})
		if err != nil {
			s.deliverDone(Recording{}, err)
			return
		}
	}

	delegate := objc.ID(mac.delegateClass).Send(sel("new"))
	queue := mac.newQueue("dev.nsgo.screencapture", 0)
	stream := objc.ID(objc.GetClass("SCStream")).Send(sel("alloc")).Send(sel("initWithFilter:configuration:delegate:"), filter, config, delegate)
	if stream == 0 {
		delegate.Send(selRelease)
		if queue != 0 {
			mac.releaseQueue(queue)
		}
		if writer != nil {
			_, _ = writer.finalize(errors.New("screencapture: failed to initialize SCStream"))
		}
		s.deliverDone(Recording{}, errors.New("screencapture: failed to initialize SCStream"))
		return
	}

	var nsErr objc.ID
	added := objc.Send[bool](stream, sel("addStreamOutput:type:sampleHandlerQueue:error:"), delegate, scStreamOutputScreen, queue, unsafe.Pointer(&nsErr))
	if !added || nsErr != 0 {
		stream.Send(selRelease)
		delegate.Send(selRelease)
		if queue != 0 {
			mac.releaseQueue(queue)
		}
		addErr := mapSCError(nsErr, nil)
		if writer != nil {
			_, _ = writer.finalize(addErr)
		}
		s.deliverDone(Recording{}, addErr)
		return
	}

	activeSessions.mu.Lock()
	if activeSessions.byID == nil {
		activeSessions.byID = map[objc.ID]*macCaptureSession{}
	}
	activeSessions.byID[delegate] = s
	activeSessions.mu.Unlock()

	s.mu.Lock()
	if s.stopped {
		s.mu.Unlock()
		activeSessions.mu.Lock()
		delete(activeSessions.byID, delegate)
		activeSessions.mu.Unlock()
		stream.Send(selRelease)
		delegate.Send(selRelease)
		if queue != 0 {
			mac.releaseQueue(queue)
		}
		if writer != nil {
			_, _ = writer.finalize(nil)
		}
		s.deliverDone(Recording{}, nil)
		return
	}
	s.stream = stream
	s.delegate = delegate
	s.queue = queue
	s.writer = writer
	s.mu.Unlock()

	startDone := objcblock.New(func(_ objc.Block, startErr objc.ID) {
		withAutoreleasePool(func() {
			if startErr != 0 {
				go s.teardown(mapSCError(startErr, nil), false)
				return
			}
			s.mu.Lock()
			s.started = true
			stoppedEarly := s.stopped
			s.mu.Unlock()
			if stoppedEarly {
				go s.teardown(nil, true)
			}
		})
	})
	stream.Send(sel("startCaptureWithCompletionHandler:"), startDone)
	startDone.Release()
}

func buildContentFilter(content objc.ID, o Options) (filter objc.ID, targetW, targetH, scale float64, isWindow bool, err error) {
	if o.Window != 0 {
		windows := content.Send(sel("windows"))
		for i := range objc.Send[uint](windows, sel("count")) {
			w := windows.Send(sel("objectAtIndex:"), i)
			if WindowID(objc.Send[uint32](w, sel("windowID"))) == o.Window {
				f := objc.ID(objc.GetClass("SCContentFilter")).Send(sel("alloc")).Send(sel("initWithDesktopIndependentWindow:"), w)
				if f == 0 {
					return 0, 0, 0, 0, true, errors.New("screencapture: failed to create window content filter")
				}
				rect := objc.Send[cgRect](f, sel("contentRect"))
				if rect.Size.Width <= 0 || rect.Size.Height <= 0 {
					rect = objc.Send[cgRect](w, sel("frame"))
				}
				sc := float64(objc.Send[float32](f, sel("pointPixelScale")))
				if sc <= 0 {
					sc = 1
				}
				return f, rect.Size.Width, rect.Size.Height, sc, true, nil
			}
		}
		return 0, 0, 0, 0, true, fmt.Errorf("%w: window %d", ErrNotFound, o.Window)
	}

	displays := content.Send(sel("displays"))
	var targetDisplay objc.ID
	var targetCGID uint32
	for i := range objc.Send[uint](displays, sel("count")) {
		d := displays.Send(sel("objectAtIndex:"), i)
		cgID := objc.Send[uint32](d, sel("displayID"))
		if DisplayID(strconv.FormatUint(uint64(cgID), 10)) == o.Display {
			targetDisplay = d
			targetCGID = cgID
			break
		}
	}
	if targetDisplay == 0 {
		return 0, 0, 0, 0, false, fmt.Errorf("%w: display %q", ErrNotFound, o.Display)
	}

	empty := objc.ID(objc.GetClass("NSArray")).Send(sel("array"))
	var f objc.ID
	if o.ExcludeSelf {
		pid := int32(os.Getpid())
		excludedApps := objc.ID(objc.GetClass("NSMutableArray")).Send(sel("array"))
		apps := content.Send(sel("applications"))
		for i := range objc.Send[uint](apps, sel("count")) {
			app := apps.Send(sel("objectAtIndex:"), i)
			if objc.Send[int32](app, sel("processID")) == pid {
				excludedApps.Send(sel("addObject:"), app)
			}
		}
		if objc.Send[uint](excludedApps, sel("count")) > 0 {
			f = objc.ID(objc.GetClass("SCContentFilter")).Send(sel("alloc")).Send(sel("initWithDisplay:excludingApplications:exceptingWindows:"), targetDisplay, excludedApps, empty)
		} else {
			excludedWins := objc.ID(objc.GetClass("NSMutableArray")).Send(sel("array"))
			windows := content.Send(sel("windows"))
			for i := range objc.Send[uint](windows, sel("count")) {
				w := windows.Send(sel("objectAtIndex:"), i)
				owner := w.Send(sel("owningApplication"))
				if owner != 0 && objc.Send[int32](owner, sel("processID")) == pid {
					excludedWins.Send(sel("addObject:"), w)
				}
			}
			f = objc.ID(objc.GetClass("SCContentFilter")).Send(sel("alloc")).Send(sel("initWithDisplay:excludingWindows:"), targetDisplay, excludedWins)
		}
	} else {
		f = objc.ID(objc.GetClass("SCContentFilter")).Send(sel("alloc")).Send(sel("initWithDisplay:excludingWindows:"), targetDisplay, empty)
	}
	if f == 0 {
		return 0, 0, 0, 0, false, errors.New("screencapture: failed to create display content filter")
	}

	rect := objc.Send[cgRect](f, sel("contentRect"))
	wPts, hPts := rect.Size.Width, rect.Size.Height
	if wPts <= 0 || hPts <= 0 {
		wPts = float64(objc.Send[int](targetDisplay, sel("width")))
		hPts = float64(objc.Send[int](targetDisplay, sel("height")))
	}
	sc := float64(objc.Send[float32](f, sel("pointPixelScale")))
	if sc <= 0 {
		sc = float64(displayScale(targetCGID))
	}
	if sc <= 0 {
		sc = 1
	}
	return f, math.Round(wPts), math.Round(hPts), sc, false, nil
}

func (s *macCaptureSession) handleSampleBuffer(sampleBuffer uintptr) {
	withAutoreleasePool(func() {
		if !sampleFrameDeliverable(sampleBuffer) {
			return
		}
		pixelBuf := mac.cmSampleImageBuffer(sampleBuffer)
		if pixelBuf == 0 {
			return
		}
		pts := mac.cmSamplePTS(sampleBuffer).duration()

		s.mu.Lock()
		if s.stopped || s.finished {
			s.mu.Unlock()
			return
		}
		writer := s.writer
		onFrame := s.onFrame
		var rel time.Duration
		if !s.hasFirstPTS {
			s.hasFirstPTS = true
			s.firstPTS = pts
		} else if pts > s.firstPTS {
			rel = pts - s.firstPTS
		}
		s.mu.Unlock()

		if writer != nil {
			_ = writer.appendPixelBuffer(pixelBuf, pts)
			return
		}
		if onFrame != nil {
			if f, ok := copyBGRAFrame(pixelBuf, rel); ok {
				onFrame(f)
			}
		}
	})
}

func sampleFrameDeliverable(sampleBuffer uintptr) bool {
	if mac.scFrameInfoStatus == 0 {
		return true
	}
	attachments := mac.cmSampleAttachments(sampleBuffer, false)
	if attachments == 0 || mac.cfArrayGetCount(attachments) == 0 {
		return true
	}
	dict := mac.cfArrayGetValueAt(attachments, 0)
	if dict == 0 {
		return true
	}
	val := mac.cfDictionaryGetVal(dict, uintptr(mac.scFrameInfoStatus))
	if val == 0 {
		return true
	}
	status := objc.Send[int](objc.ID(val), sel("integerValue"))
	return status == scFrameStatusComplete || status == scFrameStatusStarted
}

func copyBGRAFrame(pixelBuf uintptr, ts time.Duration) (Frame, bool) {
	if mac.cvPixelLock(pixelBuf, cvPixelBufferReadOnly) != 0 {
		return Frame{}, false
	}
	defer mac.cvPixelUnlock(pixelBuf, cvPixelBufferReadOnly)

	w := mac.cvPixelWidth(pixelBuf)
	h := mac.cvPixelHeight(pixelBuf)
	rowBytes := int(mac.cvPixelRow(pixelBuf))
	base := mac.cvPixelBase(pixelBuf)
	if w <= 0 || h <= 0 || rowBytes < w*4 || base == nil {
		return Frame{}, false
	}

	stride := w * 4
	pixels := make([]byte, stride*h)
	src := unsafe.Slice((*byte)(base), rowBytes*h)
	if rowBytes == stride {
		copy(pixels, src)
	} else {
		for y := range h {
			copy(pixels[y*stride:(y+1)*stride], src[y*rowBytes:y*rowBytes+stride])
		}
	}
	return Frame{
		Pixels:    pixels,
		Stride:    stride,
		Width:     w,
		Height:    h,
		Timestamp: ts,
	}, true
}

func (s *macCaptureSession) stop() {
	s.mu.Lock()
	if s.stopped {
		s.mu.Unlock()
		return
	}
	s.stopped = true
	started := s.started
	s.mu.Unlock()
	if started {
		go s.teardown(nil, true)
	}
}

func (s *macCaptureSession) handleSystemStop(errObj objc.ID) {
	withAutoreleasePool(func() {
		err := mapSCError(errObj, ErrInterrupted)
		go s.teardown(err, false)
	})
}

func (s *macCaptureSession) teardown(cause error, stopStream bool) {
	s.mu.Lock()
	if s.finished {
		s.mu.Unlock()
		return
	}
	s.finished = true
	s.stopped = true
	stream := s.stream
	delegate := s.delegate
	queue := s.queue
	writer := s.writer
	s.stream, s.delegate, s.queue, s.writer = 0, 0, 0, nil
	s.mu.Unlock()

	if stream != 0 && stopStream {
		stopDone := make(chan struct{})
		withAutoreleasePool(func() {
			block := objcblock.New(func(_ objc.Block, _ objc.ID) {
				close(stopDone)
			})
			stream.Send(sel("stopCaptureWithCompletionHandler:"), block)
			block.Release()
		})
		select {
		case <-stopDone:
		case <-time.After(5 * time.Second):
		}
	}

	if delegate != 0 {
		activeSessions.mu.Lock()
		delete(activeSessions.byID, delegate)
		activeSessions.mu.Unlock()
	}

	var rec Recording
	finalErr := cause
	if writer != nil {
		rec, finalErr = writer.finalize(cause)
	}

	withAutoreleasePool(func() {
		if stream != 0 {
			stream.Send(selRelease)
		}
		if delegate != 0 {
			delegate.Send(selRelease)
		}
	})
	if queue != 0 {
		mac.releaseQueue(queue)
	}

	s.deliverDone(rec, finalErr)
}

func (s *macCaptureSession) deliverDone(rec Recording, err error) {
	if s.doneRec != nil {
		s.doneRec(rec, err)
	} else if s.doneFrame != nil {
		s.doneFrame(err)
	}
}
