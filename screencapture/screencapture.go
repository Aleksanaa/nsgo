// Package screencapture lists displays and other apps' windows and captures
// them as BGRA video frames or H.264/HEVC recordings.
//
// On macOS 14 and later, it uses ScreenCaptureKit (SCShareableContent and
// SCStream) and AVFoundation (AVAssetWriter). Apps check and request Screen
// Recording permission with core.Scope.PermissionStatus and
// core.Scope.RequestPermission of core.PermissionScreenRecording (and
// desktop.GuidePermission); without it, Displays, Windows, Frames and Record
// answer ErrDenied.
//
// Other targets report ErrUnsupported until their platform capture backends
// land. Headless tests drive the package through nsgotest's fake screen
// capture backend.
//
// Experimental: this package's API may change without a deprecation window
// while cross-platform screen capture support settles (see api-stability.yaml).
package screencapture

import (
	"errors"
	"fmt"
	"image"
	"io/fs"
	"math"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/internal/driver"
)

var (
	// ErrUnsupported says this target does not support screen capture yet.
	ErrUnsupported = errors.New("screencapture: not supported on this platform")
	// ErrDenied says the app does not have Screen Recording permission.
	ErrDenied = errors.New("screencapture: screen recording access denied")
	// ErrNotFound says the requested display or window is not available.
	ErrNotFound = errors.New("screencapture: target not found")
	// ErrInvalidOptions says the capture options or output file name are invalid.
	ErrInvalidOptions = errors.New("screencapture: invalid capture options")
	// ErrInterrupted says the system ended the capture stream (for example, the
	// display was disconnected or capture was stopped externally). For Record,
	// any frames already written are still finalized into a playable file.
	ErrInterrupted = errors.New("screencapture: stream ended by the system")
)

// DisplayID identifies a captureable display. Its value matches
// core.DisplayInfo.ID on the same platform: on macOS it is the decimal
// CGDirectDisplayID; on Windows, the monitor device name; on Linux, the GDK
// connector name.
type DisplayID string

// WindowID identifies a top-level window (CGWindowID on macOS, HWND on
// Windows, XID on X11).
type WindowID uint64

// Display describes a captureable display in the platform's screen coordinate
// space (matching core.Env.Displays).
type Display struct {
	ID    DisplayID
	Name  string
	Frame core.Bounds
	Scale float32
	Main  bool
}

// Window describes a captureable window belonging to an application.
type Window struct {
	ID       WindowID
	Title    string
	AppName  string
	BundleID string
	PID      int
	Frame    core.Bounds
	OnScreen bool
}

// Codec selects the video codec written by Record. The zero value is H.264.
type Codec uint8

const (
	// CodecH264 encodes H.264 (AVC) video.
	CodecH264 Codec = iota
	// CodecHEVC encodes H.265 (HEVC) video.
	CodecHEVC
)

// String returns "h264" or "hevc".
func (c Codec) String() string {
	if c == CodecHEVC {
		return "hevc"
	}
	return "h264"
}

// Options configures Frames and Record.
//
// Exactly one of Display or Window must be set. Region optionally crops the
// capture in the target's logical point coordinates (origin at the target's
// top-left corner); the zero rectangle captures the full target. Width and
// Height optionally set the output pixel dimensions; leaving both zero uses
// the target's (or Region's) native pixel size. FPS defaults to 30 when zero.
type Options struct {
	Display     DisplayID
	Window      WindowID
	Region      image.Rectangle
	Width       int
	Height      int
	FPS         int
	Cursor      bool
	ExcludeSelf bool
	Codec       Codec
}

// Frame is one captured 32-bit BGRA frame delivered by Frames.
//
// Pixels holds tightly or stride-aligned BGRA bytes (B, G, R, A per pixel).
// The slice is owned by the caller once delivered.
type Frame struct {
	Pixels    []byte
	Stride    int
	Width     int
	Height    int
	Timestamp time.Duration
}

// Recording describes a video file written by Record.
type Recording struct {
	Path     string
	Width    int
	Height   int
	Frames   int
	Duration time.Duration
}

type testHost = driver.ScreenCaptureTest[Display, Window, Options, Frame, Recording]

const defaultFPS = 30

// Supported reports whether screen capture is supported on this platform (or
// in the headless nsgotest environment bound to cx).
func Supported(cx *core.Scope) bool {
	if h := boundHost(cx); h != nil {
		if h.Supported != nil {
			return h.Supported()
		}
		return true
	}
	return platformSupported()
}

// Displays lists the displays available for capture and calls done on cx's
// engine goroutine. Without Screen Recording permission on macOS, done
// receives ErrDenied rather than an empty slice.
func Displays(cx *core.Scope, done func([]Display, error)) {
	if done == nil {
		return
	}
	if cx != nil && cx.Disposed() {
		return
	}
	reply := func(list []Display, err error) {
		deliver(cx, func() { done(list, err) })
	}
	if h := boundHost(cx); h != nil {
		if h.Displays != nil {
			h.Displays(reply)
			return
		}
		reply(nil, ErrUnsupported)
		return
	}
	if !platformSupported() {
		reply(nil, ErrUnsupported)
		return
	}
	platformDisplays(reply)
}

// Windows lists captureable application windows (including other apps'
// windows) and calls done on cx's engine goroutine. Without Screen Recording
// permission on macOS, done receives ErrDenied rather than an empty slice.
func Windows(cx *core.Scope, done func([]Window, error)) {
	if done == nil {
		return
	}
	if cx != nil && cx.Disposed() {
		return
	}
	reply := func(list []Window, err error) {
		deliver(cx, func() { done(list, err) })
	}
	if h := boundHost(cx); h != nil {
		if h.Windows != nil {
			h.Windows(reply)
			return
		}
		reply(nil, ErrUnsupported)
		return
	}
	if !platformSupported() {
		reply(nil, ErrUnsupported)
		return
	}
	platformWindows(reply)
}

// Frames starts streaming BGRA video frames for the target configured in o.
// frame runs on a capture goroutine (not the engine goroutine) for each
// delivered frame; hop with cx.Post before touching reactive signals.
//
// Calling the returned stop function ends the stream and triggers done(nil) on
// cx's engine goroutine. If startup fails or the system ends the stream
// (display unplugged, permission revoked), done receives the error. Disposing
// cx also stops an active stream.
type captureLifecycle struct {
	mu         sync.Mutex
	stopped    bool
	inner      func()
	cx         *core.Scope
	remove     func()
	detachOnce sync.Once
}

func newCaptureLifecycle(cx *core.Scope) *captureLifecycle {
	lc := &captureLifecycle{cx: cx}
	lc.remove = attachCleanup(cx, lc.stop)
	return lc
}

func (lc *captureLifecycle) bind(inner func()) {
	if inner == nil {
		return
	}
	lc.mu.Lock()
	if lc.stopped {
		lc.mu.Unlock()
		inner()
		return
	}
	lc.inner = inner
	lc.mu.Unlock()
}

func (lc *captureLifecycle) detach() {
	lc.detachOnce.Do(func() {
		if lc.remove != nil {
			deliver(lc.cx, lc.remove)
		}
	})
}

func (lc *captureLifecycle) stop() {
	lc.mu.Lock()
	if lc.stopped {
		lc.mu.Unlock()
		return
	}
	lc.stopped = true
	inner := lc.inner
	lc.inner = nil
	lc.mu.Unlock()
	lc.detach()
	if inner != nil {
		inner()
	}
}

func Frames(cx *core.Scope, o Options, frame func(Frame), done func(error)) (stop func()) {
	if cx != nil && cx.Disposed() {
		return func() {}
	}
	var doneOnce sync.Once
	var lc *captureLifecycle
	finish := func(err error) {
		doneOnce.Do(func() {
			if lc != nil {
				lc.detach()
			}
			if done != nil {
				deliver(cx, func() { done(err) })
			}
		})
	}
	if frame == nil {
		finish(fmt.Errorf("%w: frame callback is required", ErrInvalidOptions))
		return func() {}
	}
	if err := validateOptions(o); err != nil {
		finish(err)
		return func() {}
	}
	o = normalizeOptions(o)

	if h := boundHost(cx); h != nil {
		if h.Frames == nil {
			finish(ErrUnsupported)
			return func() {}
		}
		lc = newCaptureLifecycle(cx)
		lc.bind(h.Frames(o, frame, finish))
		return lc.stop
	}
	if !platformSupported() {
		finish(ErrUnsupported)
		return func() {}
	}
	lc = newCaptureLifecycle(cx)
	lc.bind(platformFrames(o, frame, finish))
	return lc.stop
}

// Record encodes captured frames directly to a .mov or .mp4 video file named
// name using the platform hardware encoder (AVAssetWriter on macOS).
//
// A bare file name (such as "clip.mp4" or "demo.mov") is written inside the
// app's recordings directory under its data directory; an absolute path is
// written at that path. Writing fails with fs.ErrExist if the file already
// exists.
//
// Calling stop finalizes the file and invokes done(rec, nil) on cx's engine
// goroutine. If the system ends the stream while recording (for example, the
// display is disconnected or permission is revoked), Record still finalizes
// any frames written into a playable file and invokes done(rec, err) with both
// the completed Recording and the error. Disposing cx also stops and finalizes
// an active recording.
func Record(cx *core.Scope, name string, o Options, done func(Recording, error)) (stop func()) {
	if cx != nil && cx.Disposed() {
		return func() {}
	}
	var doneOnce sync.Once
	var lc *captureLifecycle
	finish := func(rec Recording, err error) {
		doneOnce.Do(func() {
			if lc != nil {
				lc.detach()
			}
			if done != nil {
				deliver(cx, func() { done(rec, err) })
			}
		})
	}
	if err := validateOptions(o); err != nil {
		finish(Recording{}, err)
		return func() {}
	}
	o = normalizeOptions(o)

	if h := boundHost(cx); h != nil {
		if _, err := validateRecordName(name); err != nil {
			finish(Recording{}, err)
			return func() {}
		}
		if h.Record == nil {
			finish(Recording{}, ErrUnsupported)
			return func() {}
		}
		lc = newCaptureLifecycle(cx)
		lc.bind(h.Record(name, o, finish))
		return lc.stop
	}

	path, err := resolveRecordPath(cx, name)
	if err != nil {
		finish(Recording{}, err)
		return func() {}
	}
	if !platformSupported() {
		finish(Recording{}, ErrUnsupported)
		return func() {}
	}
	lc = newCaptureLifecycle(cx)
	lc.bind(platformRecord(path, o, finish))
	return lc.stop
}

func boundHost(cx *core.Scope) *testHost {
	if cx == nil {
		return nil
	}
	root, _, _ := core.FrameState(cx)
	if root == nil {
		return nil
	}
	return driver.ScreenCaptureFor[*testHost](root)
}

func deliver(cx *core.Scope, fn func()) {
	if fn == nil {
		return
	}
	if cx == nil {
		fn()
		return
	}
	cx.Post(fn)
}

func attachCleanup(cx *core.Scope, fn func()) func() {
	if cx == nil || fn == nil {
		return nil
	}
	if driver.ScopeCleanup != nil {
		return driver.ScopeCleanup(cx, fn)
	}
	cx.Cleanup(fn)
	return nil
}

func validateOptions(o Options) error {
	hasDisplay := o.Display != ""
	hasWindow := o.Window != 0
	if hasDisplay == hasWindow {
		return fmt.Errorf("%w: set exactly one of Display or Window", ErrInvalidOptions)
	}
	if o.FPS < 0 {
		return fmt.Errorf("%w: FPS must be non-negative", ErrInvalidOptions)
	}
	if o.Width < 0 || o.Height < 0 || (o.Width == 0) != (o.Height == 0) {
		return fmt.Errorf("%w: Width and Height must both be zero or both positive", ErrInvalidOptions)
	}
	if o.Region != (image.Rectangle{}) {
		if o.Region.Min.X < 0 || o.Region.Min.Y < 0 || o.Region.Dx() <= 0 || o.Region.Dy() <= 0 {
			return fmt.Errorf("%w: Region must have non-negative origin and positive size", ErrInvalidOptions)
		}
	}
	if o.Codec != CodecH264 && o.Codec != CodecHEVC {
		return fmt.Errorf("%w: unsupported codec %d", ErrInvalidOptions, o.Codec)
	}
	return nil
}

func normalizeOptions(o Options) Options {
	if o.FPS <= 0 {
		o.FPS = defaultFPS
	}
	return o
}

// validateRecordName validates the file name and returns its normalized lower-case extension.
func validateRecordName(name string) (string, error) {
	if name == "" || strings.ContainsRune(name, '\x00') {
		return "", &fs.PathError{Op: "record", Path: name, Err: fs.ErrInvalid}
	}
	if !filepath.IsAbs(name) {
		if strings.ContainsAny(name, `/\`) || strings.HasPrefix(name, ".") {
			return "", &fs.PathError{Op: "record", Path: name, Err: fs.ErrInvalid}
		}
	} else {
		clean := filepath.Clean(name)
		base := filepath.Base(clean)
		if base == "" || base == "." || base == string(filepath.Separator) {
			return "", &fs.PathError{Op: "record", Path: name, Err: fs.ErrInvalid}
		}
	}
	ext := strings.ToLower(filepath.Ext(name))
	switch ext {
	case ".mov", ".mp4", ".m4v":
		return ext, nil
	default:
		return "", fmt.Errorf("%w: output file must have .mov or .mp4 extension", ErrInvalidOptions)
	}
}

func resolveRecordPath(cx *core.Scope, name string) (string, error) {
	if _, err := validateRecordName(name); err != nil {
		return "", err
	}
	if filepath.IsAbs(name) {
		return filepath.Clean(name), nil
	}
	dir, err := recordingsDir(cx)
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, name), nil
}

func recordingsDir(cx *core.Scope) (string, error) {
	if cx != nil {
		if dir := cx.DataDir(); dir != "" {
			return filepath.Join(dir, "recordings"), nil
		}
	}
	if dir := driver.RecordingsDir(); dir != "" {
		return dir, nil
	}
	base := defaultAppDataDir()
	if base == "" {
		return "", errors.New("screencapture: cannot locate the app's data directory")
	}
	return filepath.Join(base, "default", "recordings"), nil
}

func defaultAppDataDir() string {
	switch runtime.GOOS {
	case "darwin", "ios":
		home, _ := os.UserHomeDir()
		if home == "" {
			home = os.Getenv("HOME")
		}
		if home == "" {
			return ""
		}
		return filepath.Join(home, "Library", "Application Support")
	case "windows":
		if dir := os.Getenv("APPDATA"); dir != "" {
			return dir
		}
		dir, _ := os.UserConfigDir()
		return dir
	default:
		if dir := os.Getenv("XDG_DATA_HOME"); dir != "" {
			return dir
		}
		home, _ := os.UserHomeDir()
		if home == "" {
			home = os.Getenv("HOME")
		}
		if home == "" {
			return ""
		}
		return filepath.Join(home, ".local", "share")
	}
}

// resolveCaptureGeometry computes the source crop rectangle (in target points)
// and output pixel dimensions from target logical size, display/window scale,
// and Options. When evenOnly is true (for H.264/HEVC encoding), pixel
// dimensions are rounded up to even integers of at least 2.
func resolveCaptureGeometry(targetW, targetH, scale float64, o Options, evenOnly bool) (crop image.Rectangle, hasCrop bool, outW, outH int, err error) {
	if targetW <= 0 || targetH <= 0 {
		return image.Rectangle{}, false, 0, 0, fmt.Errorf("%w: target has empty bounds", ErrInvalidOptions)
	}
	if scale <= 0 {
		scale = 1
	}
	srcW, srcH := targetW, targetH
	if o.Region != (image.Rectangle{}) {
		bounds := image.Rect(0, 0, int(math.Round(targetW)), int(math.Round(targetH)))
		crop = o.Region.Intersect(bounds)
		if crop.Empty() {
			return image.Rectangle{}, false, 0, 0, fmt.Errorf("%w: Region lies outside target bounds", ErrInvalidOptions)
		}
		hasCrop = true
		srcW = float64(crop.Dx())
		srcH = float64(crop.Dy())
	}
	if o.Width > 0 && o.Height > 0 {
		outW, outH = o.Width, o.Height
	} else {
		outW = max(1, int(math.Round(srcW*scale)))
		outH = max(1, int(math.Round(srcH*scale)))
	}
	if evenOnly {
		outW = evenDimension(outW)
		outH = evenDimension(outH)
	}
	return crop, hasCrop, outW, outH, nil
}

func evenDimension(n int) int {
	if n < 2 {
		return 2
	}
	if n&1 != 0 {
		return n + 1
	}
	return n
}
