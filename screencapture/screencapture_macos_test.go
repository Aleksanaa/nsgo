//go:build darwin && !ios

package screencapture

import (
	"errors"
	"image"
	"io/fs"
	"math"
	"os"
	"path/filepath"
	"sync"
	"sync/atomic"
	"testing"
	"time"
	"unsafe"

	"github.com/ebitengine/purego"
	"github.com/ebitengine/purego/objc"
)

var (
	testCVOnce         sync.Once
	testCVBufferCreate func(uintptr, int, int, uint32, uintptr, *uintptr) int32
)

func createTestBGRAPixelBuffer(t *testing.T, w, h int, b, g, r, a byte) uintptr {
	t.Helper()
	testCVOnce.Do(func() {
		cv, err := purego.Dlopen("/System/Library/Frameworks/CoreVideo.framework/CoreVideo", purego.RTLD_NOW|purego.RTLD_GLOBAL)
		if err != nil {
			t.Fatalf("dlopen CoreVideo: %v", err)
		}
		purego.RegisterLibFunc(&testCVBufferCreate, cv, "CVPixelBufferCreate")
	})
	var pb uintptr
	if status := testCVBufferCreate(0, w, h, pixelFormatBGRA, 0, &pb); status != 0 || pb == 0 {
		t.Fatalf("CVPixelBufferCreate(%dx%d) status=%d pb=%#x", w, h, status, pb)
	}
	if status := mac.cvPixelLock(pb, 0); status != 0 {
		mac.cfRelease(pb)
		t.Fatalf("CVPixelBufferLockBaseAddress status=%d", status)
	}
	base := mac.cvPixelBase(pb)
	rowBytes := int(mac.cvPixelRow(pb))
	buf := unsafe.Slice((*byte)(base), rowBytes*h)
	for y := range h {
		row := buf[y*rowBytes : y*rowBytes+w*4]
		for x := range w {
			off := x * 4
			row[off+0] = b
			row[off+1] = g
			row[off+2] = r
			row[off+3] = a
		}
	}
	mac.cvPixelUnlock(pb, 0)
	return pb
}

// inspectPlayableAsset loads path with AVURLAsset and verifies that AVFoundation
// can play it, returning its video track natural size and duration.
func inspectPlayableAsset(t *testing.T, path string) (playable bool, width, height float64, dur time.Duration) {
	t.Helper()
	if !loadMacFrameworks() {
		t.Fatal("mac frameworks failed to load")
	}
	withAutoreleasePool(func() {
		url := objc.ID(objc.GetClass("NSURL")).Send(sel("fileURLWithPath:"), nsString(path))
		asset := objc.ID(objc.GetClass("AVURLAsset")).Send(sel("assetWithURL:"), url)
		if asset == 0 {
			t.Fatalf("AVURLAsset assetWithURL:%q returned nil", path)
		}
		playable = objc.Send[bool](asset, sel("isPlayable"))
		dur = objc.Send[cmTime](asset, sel("duration")).duration()
		tracks := asset.Send(sel("tracksWithMediaType:"), mac.avMediaTypeVideo)
		if objc.Send[uint](tracks, sel("count")) == 0 {
			t.Fatalf("AVURLAsset %q has no video tracks", path)
		}
		track := tracks.Send(sel("objectAtIndex:"), uint(0))
		size := objc.Send[cgSize](track, sel("naturalSize"))
		width, height = size.Width, size.Height
	})
	return playable, width, height, dur
}

func TestMacOSFrameworksAndSupported(t *testing.T) {
	if !Supported(nil) {
		t.Skip("ScreenCaptureKit 14+ not available on this macOS version")
	}
	if mac.avFileTypeMPEG4 == 0 || mac.avFileTypeQuickTimeMovie == 0 || mac.avVideoCodecH264 == 0 {
		t.Fatalf("AVFoundation constants missing: mp4=%#x mov=%#x h264=%#x",
			mac.avFileTypeMPEG4, mac.avFileTypeQuickTimeMovie, mac.avVideoCodecH264)
	}
}

func TestMacOSVideoWriterH264MP4AndHEVCMOV(t *testing.T) {
	if !Supported(nil) {
		t.Skip("ScreenCaptureKit 14+ not available on this macOS version")
	}
	for _, tc := range []struct {
		name  string
		file  string
		codec Codec
	}{
		{"h264_mp4", "clip.mp4", CodecH264},
		{"hevc_mov", "clip.mov", CodecHEVC},
	} {
		t.Run(tc.name, func(t *testing.T) {
			const (
				w      = 320
				h      = 180
				fps    = 30
				frames = 30
			)
			outPath := filepath.Join(t.TempDir(), tc.file)
			writer, err := newMacVideoWriter(outPath, w, h, fps, tc.codec, false, nil)
			if err != nil {
				t.Fatalf("newMacVideoWriter: %v", err)
			}
			step := time.Second / fps
			for i := range frames {
				pb := createTestBGRAPixelBuffer(t, w, h, byte(i*8), 120, byte(255-i*8), 255)
				err := writer.appendPixelBuffer(pb, time.Duration(i)*step)
				mac.cfRelease(pb)
				if err != nil {
					t.Fatalf("appendPixelBuffer(%d): %v", i, err)
				}
			}
			rec, err := writer.finalize(nil)
			if err != nil {
				t.Fatalf("finalize: %v", err)
			}
			if rec.Path != outPath {
				t.Fatalf("rec.Path = %q, want %q", rec.Path, outPath)
			}
			if rec.Width != w || rec.Height != h || rec.Frames != frames {
				t.Fatalf("rec = %+v, want %dx%d %d frames", rec, w, h, frames)
			}
			info, err := os.Stat(outPath)
			if err != nil || info.Size() == 0 {
				t.Fatalf("output file stat: info=%v err=%v", info, err)
			}
			playable, aw, ah, adur := inspectPlayableAsset(t, outPath)
			if !playable {
				t.Fatalf("AVURLAsset reports %q not playable", outPath)
			}
			if math.Round(aw) != w || math.Round(ah) != h {
				t.Fatalf("asset naturalSize = %.0fx%.0f, want %dx%d", aw, ah, w, h)
			}
			if adur < 800*time.Millisecond || adur > 1300*time.Millisecond {
				t.Fatalf("asset duration = %v, want ~1s", adur)
			}
		})
	}
}

func TestMacOSVideoWriterSystemInterruptStillPlayable(t *testing.T) {
	if !Supported(nil) {
		t.Skip("ScreenCaptureKit 14+ not available on this macOS version")
	}
	const (
		w      = 320
		h      = 180
		fps    = 30
		frames = 15
	)
	outPath := filepath.Join(t.TempDir(), "interrupted.mp4")
	writer, err := newMacVideoWriter(outPath, w, h, fps, CodecH264, false, nil)
	if err != nil {
		t.Fatalf("newMacVideoWriter: %v", err)
	}
	step := time.Second / fps
	for i := range frames {
		pb := createTestBGRAPixelBuffer(t, w, h, 40, byte(i*15), 200, 255)
		if err := writer.appendPixelBuffer(pb, time.Duration(i)*step); err != nil {
			mac.cfRelease(pb)
			t.Fatalf("appendPixelBuffer(%d): %v", i, err)
		}
		mac.cfRelease(pb)
	}
	rec, err := writer.finalize(ErrInterrupted)
	if !errors.Is(err, ErrInterrupted) {
		t.Fatalf("finalize(ErrInterrupted) err = %v, want ErrInterrupted", err)
	}
	if rec.Path != outPath || rec.Frames != frames {
		t.Fatalf("rec = %+v, want Path=%q Frames=%d", rec, outPath, frames)
	}
	playable, aw, ah, adur := inspectPlayableAsset(t, outPath)
	if !playable {
		t.Fatalf("interrupted recording %q is not playable", outPath)
	}
	if math.Round(aw) != w || math.Round(ah) != h {
		t.Fatalf("asset naturalSize = %.0fx%.0f, want %dx%d", aw, ah, w, h)
	}
	if adur < 350*time.Millisecond || adur > 750*time.Millisecond {
		t.Fatalf("asset duration = %v, want ~0.5s", adur)
	}
}

func TestMacOSVideoWriterRejectsExistingFile(t *testing.T) {
	if !Supported(nil) {
		t.Skip("ScreenCaptureKit 14+ not available on this macOS version")
	}
	outPath := filepath.Join(t.TempDir(), "existing.mp4")
	if err := os.WriteFile(outPath, []byte("keep"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := newMacVideoWriter(outPath, 320, 180, 30, CodecH264, false, nil); !errors.Is(err, fs.ErrExist) {
		t.Fatalf("err = %v, want fs.ErrExist", err)
	}
	data, err := os.ReadFile(outPath)
	if err != nil || string(data) != "keep" {
		t.Fatalf("existing file altered: data=%q err=%v", data, err)
	}
}

// forceAVAssetWriterFailed transitions a real AVAssetWriter into
// AVAssetWriterStatusFailed after at least one frame has been appended.
func forceAVAssetWriterFailed(t *testing.T, w *macVideoWriter) {
	t.Helper()
	pb := createTestBGRAPixelBuffer(t, w.width, w.height, 0, 0, 0, 255)
	defer mac.cfRelease(pb)

	w.mu.Lock()
	defer w.mu.Unlock()
	withAutoreleasePool(func() {
		// Append out-of-order / duplicate positive timestamps and wait for
		// AVAssetWriter's async FigAssetWriter queue to fail the writer.
		badPTS := cmTimeNs(max(w.lastPTS/2, time.Millisecond))
		deadline := time.Now().Add(5 * time.Second)
		for time.Now().Before(deadline) {
			if objc.Send[int](w.writer, sel("status")) == avAssetWriterStatusFailed {
				break
			}
			if objc.Send[bool](w.input, sel("isReadyForMoreMediaData")) {
				_ = objc.Send[bool](w.adaptor, sel("appendPixelBuffer:withPresentationTime:"), pb, badPTS)
			}
			if objc.Send[int](w.writer, sel("status")) == avAssetWriterStatusFailed {
				break
			}
			time.Sleep(5 * time.Millisecond)
		}
	})
	status := objc.Send[int](w.writer, sel("status"))
	if status != avAssetWriterStatusFailed {
		t.Fatalf("expected AVAssetWriter status %d (Failed), got %d", avAssetWriterStatusFailed, status)
	}
}

func finalizeWithTimeout(t *testing.T, w *macVideoWriter, cause error) (Recording, error) {
	t.Helper()
	type result struct {
		rec Recording
		err error
	}
	ch := make(chan result, 1)
	go func() {
		rec, err := w.finalize(cause)
		ch <- result{rec, err}
	}()
	select {
	case res := <-ch:
		return res.rec, res.err
	case <-time.After(10 * time.Second):
		t.Fatal("finalize hung instead of returning cleanly")
		return Recording{}, nil
	}
}

func TestMacOSVideoWriterFinalizeAfterFailedStatus(t *testing.T) {
	if !Supported(nil) {
		t.Skip("ScreenCaptureKit 14+ not available on this macOS version")
	}

	const (
		w   = 320
		h   = 180
		fps = 30
	)
	step := time.Second / fps

	appendInitialFrames := func(t *testing.T, writer *macVideoWriter) {
		t.Helper()
		for i := range 2 {
			pb := createTestBGRAPixelBuffer(t, w, h, byte(40+i*40), 100, 200, 255)
			err := writer.appendPixelBuffer(pb, time.Duration(i)*step)
			mac.cfRelease(pb)
			if err != nil {
				t.Fatalf("appendPixelBuffer(%d): %v", i, err)
			}
		}
		writer.mu.Lock()
		frames := writer.frameCount
		started := writer.sessionStarted
		lastPB := writer.lastPixelBuf
		// Shift startWall back so finalize's keepalive tail-frame condition
		// (endRel > lastPTS + 2ms) would fire if unguarded.
		writer.startWall = time.Now().Add(-time.Second)
		writer.mu.Unlock()
		if !started || frames < 1 {
			t.Fatalf("expected active session with >=1 frame, got started=%t frames=%d", started, frames)
		}
		if writer.keepalive && lastPB == 0 {
			t.Fatal("expected keepalive writer to retain lastPixelBuf")
		}
	}

	ensureTempFileExists := func(t *testing.T, tempPath string) {
		t.Helper()
		if _, err := os.Stat(tempPath); errors.Is(err, fs.ErrNotExist) {
			if err := os.WriteFile(tempPath, []byte("partial"), 0o644); err != nil {
				t.Fatalf("create partial temp file: %v", err)
			}
		}
	}

	t.Run("keepalive_failed_with_recorded_error", func(t *testing.T) {
		outPath := filepath.Join(t.TempDir(), "failed-recorded.mp4")
		errCh := make(chan error, 1)
		writer, err := newMacVideoWriter(outPath, w, h, fps, CodecH264, true, func(wErr error) {
			select {
			case errCh <- wErr:
			default:
			}
		})
		if err != nil {
			t.Fatalf("newMacVideoWriter: %v", err)
		}
		tempPath := writer.tempPath
		appendInitialFrames(t, writer)

		forceAVAssetWriterFailed(t, writer)
		ensureTempFileExists(t, tempPath)

		// Next append observes Failed status, stores writerErr, and fires onError.
		pb := createTestBGRAPixelBuffer(t, w, h, 10, 20, 30, 255)
		appendErr := writer.appendPixelBuffer(pb, 2*step)
		mac.cfRelease(pb)
		if appendErr == nil {
			t.Fatal("appendPixelBuffer on failed writer returned nil, want error")
		}

		select {
		case cbErr := <-errCh:
			if cbErr == nil {
				t.Fatal("onError received nil error")
			}
		case <-time.After(5 * time.Second):
			t.Fatal("timed out waiting for onError callback")
		}

		rec, finErr := finalizeWithTimeout(t, writer, nil)
		if finErr == nil {
			t.Fatal("finalize on failed writer returned nil error, want non-nil")
		}
		if rec != (Recording{}) {
			t.Fatalf("finalize on failed writer returned non-empty Recording: %+v", rec)
		}
		if _, err := os.Stat(tempPath); !errors.Is(err, fs.ErrNotExist) {
			t.Fatalf("tempPath %q still exists after finalize: err=%v", tempPath, err)
		}
		if _, err := os.Stat(outPath); !errors.Is(err, fs.ErrNotExist) {
			t.Fatalf("outPath %q should not exist after failed finalize: err=%v", outPath, err)
		}
	})

	t.Run("keepalive_async_failed_without_writerErr", func(t *testing.T) {
		outPath := filepath.Join(t.TempDir(), "failed-async.mp4")
		writer, err := newMacVideoWriter(outPath, w, h, fps, CodecH264, true, nil)
		if err != nil {
			t.Fatalf("newMacVideoWriter: %v", err)
		}
		tempPath := writer.tempPath
		appendInitialFrames(t, writer)

		// Stop keepalive ticker before forcing failure so writerErr stays nil
		// until finalize runs, simulating an async AVFoundation failure.
		writer.mu.Lock()
		if !writer.closed {
			writer.closed = true
			close(writer.stopTicker)
		}
		writer.mu.Unlock()
		<-writer.tickerDone

		forceAVAssetWriterFailed(t, writer)
		ensureTempFileExists(t, tempPath)

		writer.mu.Lock()
		writer.writerErr = nil
		writer.mu.Unlock()

		rec, finErr := finalizeWithTimeout(t, writer, nil)
		if finErr == nil {
			t.Fatal("finalize on async-failed writer returned nil error, want non-nil")
		}
		if rec != (Recording{}) {
			t.Fatalf("finalize on async-failed writer returned non-empty Recording: %+v", rec)
		}
		writer.mu.Lock()
		capturedErr := writer.writerErr
		writer.mu.Unlock()
		if capturedErr == nil {
			t.Fatal("expected finalize to record writer.error into writer.writerErr")
		}
		if _, err := os.Stat(tempPath); !errors.Is(err, fs.ErrNotExist) {
			t.Fatalf("tempPath %q still exists after finalize: err=%v", tempPath, err)
		}
		if _, err := os.Stat(outPath); !errors.Is(err, fs.ErrNotExist) {
			t.Fatalf("outPath %q should not exist after failed finalize: err=%v", outPath, err)
		}
	})

	t.Run("cancelled_status_after_frames", func(t *testing.T) {
		outPath := filepath.Join(t.TempDir(), "cancelled.mp4")
		writer, err := newMacVideoWriter(outPath, w, h, fps, CodecH264, true, nil)
		if err != nil {
			t.Fatalf("newMacVideoWriter: %v", err)
		}
		tempPath := writer.tempPath
		appendInitialFrames(t, writer)

		writer.mu.Lock()
		withAutoreleasePool(func() {
			writer.writer.Send(sel("cancelWriting"))
		})
		status := objc.Send[int](writer.writer, sel("status"))
		writer.mu.Unlock()
		if status != avAssetWriterStatusCancelled {
			t.Fatalf("expected AVAssetWriter status %d (Cancelled), got %d", avAssetWriterStatusCancelled, status)
		}
		ensureTempFileExists(t, tempPath)

		rec, finErr := finalizeWithTimeout(t, writer, nil)
		if finErr == nil {
			t.Fatal("finalize on cancelled writer returned nil error, want non-nil")
		}
		if rec != (Recording{}) {
			t.Fatalf("finalize on cancelled writer returned non-empty Recording: %+v", rec)
		}
		if _, err := os.Stat(tempPath); !errors.Is(err, fs.ErrNotExist) {
			t.Fatalf("tempPath %q still exists after finalize: err=%v", tempPath, err)
		}
		if _, err := os.Stat(outPath); !errors.Is(err, fs.ErrNotExist) {
			t.Fatalf("outPath %q should not exist after cancelled finalize: err=%v", outPath, err)
		}
	})

	t.Run("failed_with_explicit_cause", func(t *testing.T) {
		outPath := filepath.Join(t.TempDir(), "failed-cause.mp4")
		writer, err := newMacVideoWriter(outPath, w, h, fps, CodecH264, false, nil)
		if err != nil {
			t.Fatalf("newMacVideoWriter: %v", err)
		}
		tempPath := writer.tempPath
		appendInitialFrames(t, writer)

		forceAVAssetWriterFailed(t, writer)
		ensureTempFileExists(t, tempPath)

		rec, finErr := finalizeWithTimeout(t, writer, ErrInterrupted)
		if !errors.Is(finErr, ErrInterrupted) {
			t.Fatalf("finalize(ErrInterrupted) err = %v, want ErrInterrupted", finErr)
		}
		if rec != (Recording{}) {
			t.Fatalf("finalize on failed writer returned non-empty Recording: %+v", rec)
		}
		if _, err := os.Stat(tempPath); !errors.Is(err, fs.ErrNotExist) {
			t.Fatalf("tempPath %q still exists after finalize: err=%v", tempPath, err)
		}
	})
}

func TestMacOSPermissionBehavior(t *testing.T) {
	if !Supported(nil) {
		t.Skip("ScreenCaptureKit 14+ not available on this macOS version")
	}
	if screenRecordingAllowed() {
		// Permission is granted on this machine: verify live display/window listing.
		dispCh := make(chan struct {
			list []Display
			err  error
		}, 1)
		Displays(nil, func(list []Display, err error) {
			dispCh <- struct {
				list []Display
				err  error
			}{list, err}
		})
		res := <-dispCh
		if res.err != nil {
			t.Fatalf("Displays with permission granted failed: %v", res.err)
		}
		if len(res.list) == 0 {
			t.Fatal("Displays returned empty list with permission granted")
		}
		winCh := make(chan struct {
			list []Window
			err  error
		}, 1)
		Windows(nil, func(list []Window, err error) {
			winCh <- struct {
				list []Window
				err  error
			}{list, err}
		})
		wres := <-winCh
		if wres.err != nil {
			t.Fatalf("Windows with permission granted failed: %v", wres.err)
		}

		// Verify live Frames and short Record on a cropped region of the main display.
		target := res.list[0]
		for _, d := range res.list {
			if d.Main {
				target = d
				break
			}
		}
		if target.ID == "" || target.Frame.Size.Width <= 0 || target.Frame.Size.Height <= 0 || target.Scale <= 0 {
			t.Fatalf("unexpected display metadata: %+v", target)
		}

		region := image.Rect(0, 0, min(320, int(target.Frame.Size.Width)), min(180, int(target.Frame.Size.Height)))
		var frameCount atomic.Int32
		firstFrame := make(chan Frame, 1)
		frameDone := make(chan error, 1)
		stopFrames := Frames(nil, Options{
			Display:     target.ID,
			Region:      region,
			FPS:         30,
			Cursor:      false,
			ExcludeSelf: true,
		}, func(f Frame) {
			if frameCount.Add(1) == 1 {
				firstFrame <- f
			}
		}, func(err error) {
			frameDone <- err
		})
		select {
		case f := <-firstFrame:
			if f.Width <= 0 || f.Height <= 0 || len(f.Pixels) != f.Stride*f.Height {
				t.Fatalf("invalid live frame: %dx%d stride=%d pixels=%d", f.Width, f.Height, f.Stride, len(f.Pixels))
			}
		case err := <-frameDone:
			t.Fatalf("Frames ended before delivering a frame: %v", err)
		case <-time.After(15 * time.Second):
			stopFrames()
			t.Fatal("timed out waiting for first live frame")
		}
		stopFrames()
		if err := <-frameDone; err != nil {
			t.Fatalf("Frames done err = %v, want nil", err)
		}

		recDir := t.TempDir()
		outPath := filepath.Join(recDir, "live.mp4")
		recDone := make(chan struct {
			rec Recording
			err error
		}, 1)
		stopRec := Record(nil, outPath, Options{
			Display:     target.ID,
			Region:      region,
			Width:       320,
			Height:      180,
			FPS:         30,
			Cursor:      true,
			ExcludeSelf: true,
		}, func(rec Recording, err error) {
			recDone <- struct {
				rec Recording
				err error
			}{rec, err}
		})
		// Wait for SCShareableContent + AVAssetWriter startup (temp file appears in recDir), then record 1s.
		deadline := time.Now().Add(15 * time.Second)
		for time.Now().Before(deadline) {
			entries, _ := os.ReadDir(recDir)
			if len(entries) > 0 {
				break
			}
			time.Sleep(50 * time.Millisecond)
		}
		time.Sleep(1 * time.Second)
		stopRec()
		rr := <-recDone
		if rr.err != nil {
			t.Fatalf("live Record failed: %v", rr.err)
		}
		if rr.rec.Path != outPath || rr.rec.Width != 320 || rr.rec.Height != 180 || rr.rec.Frames == 0 {
			t.Fatalf("live rec = %+v", rr.rec)
		}
		playable, aw, ah, adur := inspectPlayableAsset(t, outPath)
		if !playable || math.Round(aw) != 320 || math.Round(ah) != 180 || adur < 500*time.Millisecond {
			t.Fatalf("live AVURLAsset playable=%t size=%.0fx%.0f dur=%v", playable, aw, ah, adur)
		}
		return
	}

	// Without Screen Recording permission, all entry points must report ErrDenied, never empty success.
	var gotErr error
	Displays(nil, func(_ []Display, err error) { gotErr = err })
	if !errors.Is(gotErr, ErrDenied) {
		t.Fatalf("Displays without permission: err = %v, want ErrDenied", gotErr)
	}
	gotErr = nil
	Windows(nil, func(_ []Window, err error) { gotErr = err })
	if !errors.Is(gotErr, ErrDenied) {
		t.Fatalf("Windows without permission: err = %v, want ErrDenied", gotErr)
	}
	gotErr = nil
	Frames(nil, Options{Display: "1"}, func(Frame) {}, func(err error) { gotErr = err })
	if !errors.Is(gotErr, ErrDenied) {
		t.Fatalf("Frames without permission: err = %v, want ErrDenied", gotErr)
	}
	gotErr = nil
	Record(nil, filepath.Join(t.TempDir(), "denied.mp4"), Options{Display: "1"}, func(_ Recording, err error) { gotErr = err })
	if !errors.Is(gotErr, ErrDenied) {
		t.Fatalf("Record without permission: err = %v, want ErrDenied", gotErr)
	}
}
