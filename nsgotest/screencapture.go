package nsgotest

import (
	"fmt"
	"image"
	"io/fs"
	"math"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"sync"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/screencapture"
)

type fakeScreenSession struct {
	opts      screencapture.Options
	recording bool
	path      string
	width     int
	height    int
	frameStep time.Duration
	frames    int
	lastTS    time.Duration
	onFrame   func(screencapture.Frame)
	doneFrame func(error)
	doneRec   func(screencapture.Recording, error)
	closed    bool
}

type fakeScreenCapture struct {
	t testing.TB

	mu         sync.Mutex
	supported  bool
	denied     bool
	displays   []screencapture.Display
	windows    []screencapture.Window
	dir        string
	active     *fakeScreenSession
	hasOpts    bool
	lastOpts   screencapture.Options
	recordings []screencapture.Recording
}

func newFakeScreenCapture(t testing.TB) *fakeScreenCapture {
	return &fakeScreenCapture{
		t:         t,
		supported: true,
	}
}

func (f *fakeScreenCapture) host() *driver.ScreenCaptureTest[screencapture.Display, screencapture.Window, screencapture.Options, screencapture.Frame, screencapture.Recording] {
	return &driver.ScreenCaptureTest[screencapture.Display, screencapture.Window, screencapture.Options, screencapture.Frame, screencapture.Recording]{
		Supported: f.isSupported,
		Displays:  f.listDisplays,
		Windows:   f.listWindows,
		Frames:    f.startFrames,
		Record:    f.startRecord,
	}
}

func (f *fakeScreenCapture) isSupported() bool {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.supported
}

func (f *fakeScreenCapture) listDisplays(done func([]screencapture.Display, error)) {
	f.mu.Lock()
	supported, denied := f.supported, f.denied
	displays := slices.Clone(f.displays)
	f.mu.Unlock()
	if !supported {
		done(nil, screencapture.ErrUnsupported)
		return
	}
	if denied {
		done(nil, screencapture.ErrDenied)
		return
	}
	done(displays, nil)
}

func (f *fakeScreenCapture) listWindows(done func([]screencapture.Window, error)) {
	f.mu.Lock()
	supported, denied := f.supported, f.denied
	windows := slices.Clone(f.windows)
	f.mu.Unlock()
	if !supported {
		done(nil, screencapture.ErrUnsupported)
		return
	}
	if denied {
		done(nil, screencapture.ErrDenied)
		return
	}
	done(windows, nil)
}

func (f *fakeScreenCapture) resolveTargetLocked(o screencapture.Options, evenOnly bool) (int, int, error) {
	var targetW, targetH, scale float64
	if o.Window != 0 {
		idx := slices.IndexFunc(f.windows, func(w screencapture.Window) bool { return w.ID == o.Window })
		if idx < 0 {
			return 0, 0, fmt.Errorf("%w: window %d", screencapture.ErrNotFound, o.Window)
		}
		targetW = float64(f.windows[idx].Frame.Size.Width)
		targetH = float64(f.windows[idx].Frame.Size.Height)
		scale = 1
	} else {
		idx := slices.IndexFunc(f.displays, func(d screencapture.Display) bool { return d.ID == o.Display })
		if idx < 0 {
			return 0, 0, fmt.Errorf("%w: display %q", screencapture.ErrNotFound, o.Display)
		}
		targetW = float64(f.displays[idx].Frame.Size.Width)
		targetH = float64(f.displays[idx].Frame.Size.Height)
		scale = float64(f.displays[idx].Scale)
	}
	if targetW <= 0 {
		targetW = 1280
	}
	if targetH <= 0 {
		targetH = 720
	}
	if scale <= 0 {
		scale = 1
	}
	srcW, srcH := targetW, targetH
	if o.Region != (image.Rectangle{}) {
		bounds := image.Rect(0, 0, int(math.Round(targetW)), int(math.Round(targetH)))
		crop := o.Region.Intersect(bounds)
		if crop.Empty() {
			return 0, 0, fmt.Errorf("%w: Region lies outside target bounds", screencapture.ErrInvalidOptions)
		}
		srcW = float64(crop.Dx())
		srcH = float64(crop.Dy())
	}
	outW, outH := o.Width, o.Height
	if outW == 0 || outH == 0 {
		outW = max(1, int(math.Round(srcW*scale)))
		outH = max(1, int(math.Round(srcH*scale)))
	}
	if evenOnly {
		if outW < 2 {
			outW = 2
		} else if outW&1 != 0 {
			outW++
		}
		if outH < 2 {
			outH = 2
		} else if outH&1 != 0 {
			outH++
		}
	}
	return outW, outH, nil
}

func (f *fakeScreenCapture) startFrames(o screencapture.Options, frame func(screencapture.Frame), done func(error)) (stop func()) {
	f.mu.Lock()
	if !f.supported {
		f.mu.Unlock()
		done(screencapture.ErrUnsupported)
		return func() {}
	}
	if f.denied {
		f.mu.Unlock()
		done(screencapture.ErrDenied)
		return func() {}
	}
	outW, outH, err := f.resolveTargetLocked(o, false)
	if err != nil {
		f.mu.Unlock()
		done(err)
		return func() {}
	}
	fps := o.FPS
	if fps <= 0 {
		fps = 30
	}
	s := &fakeScreenSession{
		opts:      o,
		width:     outW,
		height:    outH,
		frameStep: time.Second / time.Duration(fps),
		onFrame:   frame,
		doneFrame: done,
	}
	f.active = s
	f.lastOpts = o
	f.hasOpts = true
	f.mu.Unlock()

	return func() {
		f.finishSession(s, nil)
	}
}

func (f *fakeScreenCapture) recordDirLocked() string {
	if f.dir == "" {
		if runtime.GOOS == "js" {
			f.dir = "/recordings"
		} else {
			f.dir = filepath.Join(f.t.TempDir(), "recordings")
		}
	}
	return f.dir
}

func (f *fakeScreenCapture) startRecord(name string, o screencapture.Options, done func(screencapture.Recording, error)) (stop func()) {
	f.mu.Lock()
	if !f.supported {
		f.mu.Unlock()
		done(screencapture.Recording{}, screencapture.ErrUnsupported)
		return func() {}
	}
	if f.denied {
		f.mu.Unlock()
		done(screencapture.Recording{}, screencapture.ErrDenied)
		return func() {}
	}
	outW, outH, err := f.resolveTargetLocked(o, true)
	if err != nil {
		f.mu.Unlock()
		done(screencapture.Recording{}, err)
		return func() {}
	}
	var path string
	if filepath.IsAbs(name) {
		path = filepath.Clean(name)
	} else {
		path = filepath.Join(f.recordDirLocked(), name)
	}
	if runtime.GOOS != "js" {
		if _, err := os.Stat(path); err == nil {
			f.mu.Unlock()
			done(screencapture.Recording{}, &fs.PathError{Op: "record", Path: path, Err: fs.ErrExist})
			return func() {}
		}
	}
	fps := o.FPS
	if fps <= 0 {
		fps = 30
	}
	s := &fakeScreenSession{
		opts:      o,
		recording: true,
		path:      path,
		width:     outW,
		height:    outH,
		frameStep: time.Second / time.Duration(fps),
		doneRec:   done,
	}
	f.active = s
	f.lastOpts = o
	f.hasOpts = true
	f.mu.Unlock()

	return func() {
		f.finishSession(s, nil)
	}
}

func (f *fakeScreenCapture) finishSession(s *fakeScreenSession, cause error) {
	f.mu.Lock()
	if s == nil || s.closed {
		f.mu.Unlock()
		return
	}
	s.closed = true
	if f.active == s {
		f.active = nil
	}
	if !s.recording {
		done := s.doneFrame
		f.mu.Unlock()
		if done != nil {
			done(cause)
		}
		return
	}

	dur := time.Duration(0)
	if s.frames > 0 {
		dur = s.lastTS + s.frameStep
	}
	rec := screencapture.Recording{
		Path:     s.path,
		Width:    s.width,
		Height:   s.height,
		Frames:   s.frames,
		Duration: dur,
	}
	writeErr := error(nil)
	if runtime.GOOS != "js" {
		if err := os.MkdirAll(filepath.Dir(s.path), 0o755); err != nil {
			writeErr = err
		} else {
			payload := fmt.Sprintf("nsgotest-recording width=%d height=%d frames=%d duration=%s codec=%s\n",
				rec.Width, rec.Height, rec.Frames, rec.Duration, s.opts.Codec)
			if err := os.WriteFile(s.path, []byte(payload), 0o644); err != nil {
				writeErr = err
			}
		}
	}
	if writeErr != nil {
		rec = screencapture.Recording{}
		if cause == nil {
			cause = writeErr
		}
	} else {
		f.recordings = append(f.recordings, rec)
	}
	done := s.doneRec
	f.mu.Unlock()
	if done != nil {
		done(rec, cause)
	}
}

func (f *fakeScreenCapture) emitFrame(frame screencapture.Frame) {
	f.mu.Lock()
	s := f.active
	if s == nil || s.closed {
		f.mu.Unlock()
		return
	}
	if frame.Width <= 0 {
		frame.Width = s.width
	}
	if frame.Height <= 0 {
		frame.Height = s.height
	}
	if frame.Stride <= 0 {
		frame.Stride = frame.Width * 4
	}
	if len(frame.Pixels) == 0 && !s.recording {
		frame.Pixels = make([]byte, frame.Stride*frame.Height)
	}
	if frame.Timestamp == 0 && s.frames > 0 {
		frame.Timestamp = s.lastTS + s.frameStep
	}
	s.frames++
	s.lastTS = frame.Timestamp
	s.width = frame.Width
	s.height = frame.Height
	onFrame := s.onFrame
	f.mu.Unlock()

	if onFrame != nil {
		onFrame(frame)
	}
}

func (f *fakeScreenCapture) interrupt(err error) {
	if err == nil {
		err = screencapture.ErrInterrupted
	}
	f.mu.Lock()
	s := f.active
	f.mu.Unlock()
	if s != nil {
		f.finishSession(s, err)
	}
}

func (a *App) screenCaptureRoot() *App {
	if a.owner != nil {
		return a.owner
	}
	return a
}

// SetScreenCaptureSupported controls whether this app's fake screen capture
// backend reports support (true by default in headless tests). When false,
// screencapture.Displays, Windows, Frames and Record answer
// screencapture.ErrUnsupported.
func (a *App) SetScreenCaptureSupported(supported bool) {
	r := a.screenCaptureRoot()
	r.screenCapture.mu.Lock()
	r.screenCapture.supported = supported
	r.screenCapture.mu.Unlock()
}

// SetScreenCaptureDenied controls whether this app's fake screen capture
// backend refuses access with screencapture.ErrDenied (false by default).
func (a *App) SetScreenCaptureDenied(denied bool) {
	r := a.screenCaptureRoot()
	r.screenCapture.mu.Lock()
	r.screenCapture.denied = denied
	r.screenCapture.mu.Unlock()
}

// SetScreenDisplays sets the displays returned by screencapture.Displays for
// this app.
func (a *App) SetScreenDisplays(displays ...screencapture.Display) {
	r := a.screenCaptureRoot()
	r.screenCapture.mu.Lock()
	r.screenCapture.displays = slices.Clone(displays)
	r.screenCapture.mu.Unlock()
}

// SetScreenWindows sets the windows returned by screencapture.Windows for this
// app.
func (a *App) SetScreenWindows(windows ...screencapture.Window) {
	r := a.screenCaptureRoot()
	r.screenCapture.mu.Lock()
	r.screenCapture.windows = slices.Clone(windows)
	r.screenCapture.mu.Unlock()
}

// EmitScreenFrame delivers frame to this app's active screencapture.Frames or
// screencapture.Record session and settles any posted UI updates. Zero
// dimensions, stride, pixels or timestamp are filled from the active session's
// target size and FPS.
func (a *App) EmitScreenFrame(frame screencapture.Frame) {
	a.t.Helper()
	r := a.screenCaptureRoot()
	r.screenCapture.emitFrame(frame)
	a.Settle()
}

// InterruptScreenCapture simulates the system ending this app's active
// screencapture.Frames or screencapture.Record session (for example, display
// unplugged or permission revoked), finalizing any active recording file, and
// settles. Passing nil defaults to screencapture.ErrInterrupted.
func (a *App) InterruptScreenCapture(err error) {
	a.t.Helper()
	r := a.screenCaptureRoot()
	r.screenCapture.interrupt(err)
	a.Settle()
}

// ScreenCapturing reports whether a screencapture.Frames or
// screencapture.Record session is currently active on this app.
func (a *App) ScreenCapturing() bool {
	r := a.screenCaptureRoot()
	r.screenCapture.mu.Lock()
	defer r.screenCapture.mu.Unlock()
	return r.screenCapture.active != nil && !r.screenCapture.active.closed
}

// ScreenCaptureOptions returns the options of the active or most recently
// started screencapture.Frames or screencapture.Record session on this app.
func (a *App) ScreenCaptureOptions() (screencapture.Options, bool) {
	r := a.screenCaptureRoot()
	r.screenCapture.mu.Lock()
	defer r.screenCapture.mu.Unlock()
	return r.screenCapture.lastOpts, r.screenCapture.hasOpts
}

// ScreenRecordings returns every recording finalized by screencapture.Record on
// this app, oldest first.
func (a *App) ScreenRecordings() []screencapture.Recording {
	r := a.screenCaptureRoot()
	r.screenCapture.mu.Lock()
	defer r.screenCapture.mu.Unlock()
	return slices.Clone(r.screenCapture.recordings)
}
