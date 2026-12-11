//go:build darwin && !ios

package screencapture

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
	"unsafe"

	"github.com/ebitengine/purego/objc"
	"github.com/nsgo-dev/nsgo/internal/platform/objcblock"
)

const (
	avAssetWriterStatusUnknown   = 0
	avAssetWriterStatusWriting   = 1
	avAssetWriterStatusCompleted = 2
	avAssetWriterStatusFailed    = 3
	avAssetWriterStatusCancelled = 4
)

// macVideoWriter encodes CVPixelBuffers to a .mov or .mp4 file through
// AVAssetWriter + AVAssetWriterInputPixelBufferAdaptor, writing to a sibling
// temporary file and atomically renaming on finalization.
type macVideoWriter struct {
	targetPath string
	tempPath   string
	width      int
	height     int
	fps        int
	frameStep  time.Duration
	keepalive  bool
	onError    func(error)

	writer  objc.ID
	input   objc.ID
	adaptor objc.ID

	mu             sync.Mutex
	closed         bool
	sessionStarted bool
	hasStartPTS    bool
	startPTS       time.Duration
	startWall      time.Time
	lastPTS        time.Duration
	lastFrameWall  time.Time
	lastPixelBuf   uintptr
	frameCount     int
	writerErr      error

	stopTicker chan struct{}
	tickerDone chan struct{}
}

func newMacVideoWriter(targetPath string, width, height, fps int, codec Codec, keepalive bool, onError func(error)) (*macVideoWriter, error) {
	if !loadMacFrameworks() {
		return nil, ErrUnsupported
	}
	width = evenDimension(width)
	height = evenDimension(height)
	if fps <= 0 {
		fps = defaultFPS
	}
	if _, err := os.Stat(targetPath); err == nil {
		return nil, &fs.PathError{Op: "record", Path: targetPath, Err: fs.ErrExist}
	}
	dir := filepath.Dir(targetPath)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, fmt.Errorf("screencapture: cannot create output directory: %w", err)
	}
	ext := strings.ToLower(filepath.Ext(targetPath))
	base := strings.TrimSuffix(filepath.Base(targetPath), filepath.Ext(targetPath))
	tempPath := filepath.Join(dir, fmt.Sprintf(".%s.part-%d%s", base, time.Now().UnixNano(), ext))

	var (
		writer  objc.ID
		input   objc.ID
		adaptor objc.ID
		initErr error
	)
	withAutoreleasePool(func() {
		fileType := mac.avFileTypeQuickTimeMovie
		if ext == ".mp4" || ext == ".m4v" {
			fileType = mac.avFileTypeMPEG4
		}
		if fileType == 0 || mac.avMediaTypeVideo == 0 {
			initErr = ErrUnsupported
			return
		}
		fileURL := objc.ID(objc.GetClass("NSURL")).Send(sel("fileURLWithPath:"), nsString(tempPath))
		var nsErr objc.ID
		w := objc.ID(objc.GetClass("AVAssetWriter")).Send(sel("alloc")).Send(sel("initWithURL:fileType:error:"), fileURL, fileType, unsafe.Pointer(&nsErr))
		if w == 0 || nsErr != 0 {
			if w != 0 {
				w.Send(selRelease)
			}
			initErr = fmt.Errorf("screencapture: AVAssetWriter init failed: %s", nsErrorMessage(nsErr))
			return
		}

		codecVal := mac.avVideoCodecH264
		if codec == CodecHEVC && mac.avVideoCodecHEVC != 0 {
			codecVal = mac.avVideoCodecHEVC
		}
		// Scale default bitrate smoothly with pixel area and frame rate.
		bitrate := int(float64(width*height) * float64(fps) * 0.14)
		bitrate = max(1_000_000, min(50_000_000, bitrate))

		compProps := objc.ID(objc.GetClass("NSMutableDictionary")).Send(sel("dictionary"))
		if mac.avVideoExpectedFPSKey != 0 {
			compProps.Send(sel("setObject:forKey:"), nsNumberInt(fps), mac.avVideoExpectedFPSKey)
		}
		if mac.avVideoMaxKeyFrameInterval != 0 {
			compProps.Send(sel("setObject:forKey:"), nsNumberInt(fps*2), mac.avVideoMaxKeyFrameInterval)
		}
		if mac.avVideoAverageBitRateKey != 0 {
			compProps.Send(sel("setObject:forKey:"), nsNumberInt(bitrate), mac.avVideoAverageBitRateKey)
		}

		settings := objc.ID(objc.GetClass("NSMutableDictionary")).Send(sel("dictionary"))
		settings.Send(sel("setObject:forKey:"), codecVal, mac.avVideoCodecKey)
		settings.Send(sel("setObject:forKey:"), nsNumberInt(width), mac.avVideoWidthKey)
		settings.Send(sel("setObject:forKey:"), nsNumberInt(height), mac.avVideoHeightKey)
		if mac.avVideoCompressionKey != 0 {
			settings.Send(sel("setObject:forKey:"), compProps, mac.avVideoCompressionKey)
		}

		in := objc.ID(objc.GetClass("AVAssetWriterInput")).Send(sel("assetWriterInputWithMediaType:outputSettings:"), mac.avMediaTypeVideo, settings)
		if in == 0 {
			w.Send(selRelease)
			initErr = errors.New("screencapture: failed to create AVAssetWriterInput")
			return
		}
		in.Send(sel("setExpectsMediaDataInRealTime:"), keepalive)
		if !objc.Send[bool](w, sel("canAddInput:"), in) {
			w.Send(selRelease)
			initErr = errors.New("screencapture: AVAssetWriter rejected video input")
			return
		}
		ad := objc.ID(objc.GetClass("AVAssetWriterInputPixelBufferAdaptor")).Send(sel("assetWriterInputPixelBufferAdaptorWithAssetWriterInput:sourcePixelBufferAttributes:"), in, objc.ID(0))
		if ad == 0 {
			w.Send(selRelease)
			initErr = errors.New("screencapture: failed to create pixel buffer adaptor")
			return
		}
		w.Send(sel("addInput:"), in)
		if !objc.Send[bool](w, sel("startWriting")) {
			errObj := w.Send(sel("error"))
			w.Send(selRelease)
			initErr = fmt.Errorf("screencapture: AVAssetWriter failed to start: %s", nsErrorMessage(errObj))
			return
		}

		in.Send(selRetain)
		ad.Send(selRetain)
		writer, input, adaptor = w, in, ad
	})
	if initErr != nil {
		os.Remove(tempPath)
		return nil, initErr
	}

	w := &macVideoWriter{
		targetPath: targetPath,
		tempPath:   tempPath,
		width:      width,
		height:     height,
		fps:        fps,
		frameStep:  time.Second / time.Duration(fps),
		keepalive:  keepalive,
		onError:    onError,
		writer:     writer,
		input:      input,
		adaptor:    adaptor,
	}
	if keepalive {
		w.stopTicker = make(chan struct{})
		w.tickerDone = make(chan struct{})
		go w.runKeepalive()
	}
	return w, nil
}

// appendPixelBuffer appends one CVPixelBuffer at raw presentation timestamp pts.
func (w *macVideoWriter) appendPixelBuffer(pixelBuf uintptr, pts time.Duration) error {
	if pixelBuf == 0 {
		return nil
	}
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.closed {
		return nil
	}
	if w.writerErr != nil {
		return w.writerErr
	}
	if w.writer == 0 {
		return nil
	}

	var rel time.Duration
	if !w.hasStartPTS {
		w.hasStartPTS = true
		w.startPTS = pts
		w.startWall = time.Now()
		rel = 0
	} else {
		rel = max(pts-w.startPTS, 0)
	}
	if w.frameCount > 0 && rel <= w.lastPTS {
		rel = w.lastPTS + time.Millisecond
	}

	// Retain latest pixel buffer so static-screen keepalive can emit skip frames.
	if w.keepalive {
		mac.cfRetain(pixelBuf)
		if w.lastPixelBuf != 0 {
			mac.cfRelease(w.lastPixelBuf)
		}
		w.lastPixelBuf = pixelBuf
	}

	err := w.appendLocked(pixelBuf, rel)
	if err != nil {
		w.writerErr = err
		if w.onError != nil {
			go w.onError(err)
		}
	}
	return err
}

func writerStatusError(writer objc.ID, status int, prefix string) error {
	errObj := writer.Send(sel("error"))
	if errObj != 0 {
		return fmt.Errorf("%s: %s", prefix, nsErrorMessage(errObj))
	}
	switch status {
	case avAssetWriterStatusCancelled:
		return fmt.Errorf("%s: writer cancelled", prefix)
	case avAssetWriterStatusFailed:
		return fmt.Errorf("%s: unknown error", prefix)
	default:
		return fmt.Errorf("%s: writer status %d", prefix, status)
	}
}

// appendLocked starts the writer session on the first frame and appends
// pixelBuf at rel; w.mu must be held.
func (w *macVideoWriter) appendLocked(pixelBuf uintptr, rel time.Duration) error {
	if w.writer == 0 {
		return nil
	}
	var err error
	withAutoreleasePool(func() {
		if status := objc.Send[int](w.writer, sel("status")); status != avAssetWriterStatusWriting {
			err = writerStatusError(w.writer, status, "screencapture: video encode failed")
			return
		}
		if !w.sessionStarted {
			w.writer.Send(sel("startSessionAtSourceTime:"), cmTimeNs(0))
			w.sessionStarted = true
		}
		if !objc.Send[bool](w.input, sel("isReadyForMoreMediaData")) {
			// For real-time streams drop the frame when encoder is backpressured;
			// non-realtime (test) callers spin briefly until ready.
			if w.keepalive {
				if status := objc.Send[int](w.writer, sel("status")); status != avAssetWriterStatusWriting {
					err = writerStatusError(w.writer, status, "screencapture: video encode failed")
				}
				return
			}
			for range 2000 {
				if objc.Send[bool](w.input, sel("isReadyForMoreMediaData")) || objc.Send[int](w.writer, sel("status")) != avAssetWriterStatusWriting {
					break
				}
				time.Sleep(time.Millisecond)
			}
			if status := objc.Send[int](w.writer, sel("status")); status != avAssetWriterStatusWriting {
				err = writerStatusError(w.writer, status, "screencapture: video encode failed")
				return
			}
			if !objc.Send[bool](w.input, sel("isReadyForMoreMediaData")) {
				return
			}
		}
		if status := objc.Send[int](w.writer, sel("status")); status != avAssetWriterStatusWriting {
			err = writerStatusError(w.writer, status, "screencapture: video encode failed")
			return
		}
		ok := objc.Send[bool](w.adaptor, sel("appendPixelBuffer:withPresentationTime:"), pixelBuf, cmTimeNs(rel))
		if !ok {
			if status := objc.Send[int](w.writer, sel("status")); status != avAssetWriterStatusWriting {
				err = writerStatusError(w.writer, status, "screencapture: video encode failed")
			}
			return
		}
		w.frameCount++
		w.lastPTS = rel
		w.lastFrameWall = time.Now()
	})
	return err
}

// runKeepalive re-appends the last pixel buffer at the configured FPS when the
// screen is static so recordings reach the requested wall-clock duration.
func (w *macVideoWriter) runKeepalive() {
	defer close(w.tickerDone)
	ticker := time.NewTicker(w.frameStep)
	defer ticker.Stop()
	for {
		select {
		case <-w.stopTicker:
			return
		case <-ticker.C:
			w.mu.Lock()
			if w.closed || w.writerErr != nil {
				w.mu.Unlock()
				return
			}
			if !w.sessionStarted || w.lastPixelBuf == 0 {
				w.mu.Unlock()
				continue
			}
			if time.Since(w.lastFrameWall) < w.frameStep {
				w.mu.Unlock()
				continue
			}
			rel := time.Since(w.startWall)
			if rel <= w.lastPTS {
				rel = w.lastPTS + w.frameStep
			}
			err := w.appendLocked(w.lastPixelBuf, rel)
			if err != nil {
				w.writerErr = err
				onErr := w.onError
				w.mu.Unlock()
				if onErr != nil {
					go onErr(err)
				}
				return
			}
			w.mu.Unlock()
		}
	}
}

// finalize closes the writer and atomically moves the completed video into
// targetPath. Even when cause is non-nil (for example, the system ended the
// stream), any frames already written are finalized into a playable file.
func (w *macVideoWriter) finalize(cause error) (Recording, error) {
	if w.stopTicker != nil {
		w.mu.Lock()
		alreadyClosed := w.closed
		w.closed = true
		w.mu.Unlock()
		if !alreadyClosed {
			close(w.stopTicker)
		}
		<-w.tickerDone
	}

	w.mu.Lock()
	w.closed = true
	if w.keepalive && w.sessionStarted && w.lastPixelBuf != 0 && w.writerErr == nil && w.writer != 0 {
		endRel := time.Since(w.startWall)
		if endRel > w.lastPTS+2*time.Millisecond {
			var status int
			withAutoreleasePool(func() {
				status = objc.Send[int](w.writer, sel("status"))
			})
			if status == avAssetWriterStatusWriting {
				if err := w.appendLocked(w.lastPixelBuf, endRel); err != nil {
					w.writerErr = err
				}
			}
		}
	}
	sessionStarted := w.sessionStarted
	frames := w.frameCount
	duration := time.Duration(0)
	if frames > 0 {
		duration = w.lastPTS + w.frameStep
	}
	writerErr := w.writerErr
	if w.lastPixelBuf != 0 {
		mac.cfRelease(w.lastPixelBuf)
		w.lastPixelBuf = 0
	}
	writer, input, adaptor := w.writer, w.input, w.adaptor
	w.writer, w.input, w.adaptor = 0, 0, 0
	w.mu.Unlock()

	if writer == 0 {
		if cause != nil {
			return Recording{}, cause
		}
		return Recording{}, writerErr
	}

	var rec Recording
	var finishErr error
	withAutoreleasePool(func() {
		defer func() {
			if adaptor != 0 {
				adaptor.Send(selRelease)
			}
			if input != 0 {
				input.Send(selRelease)
			}
			writer.Send(selRelease)
		}()

		failFinalize := func(status int) {
			os.Remove(w.tempPath)
			if writerErr == nil {
				writerErr = writerStatusError(writer, status, "screencapture: AVAssetWriter failed to finalize")
				w.mu.Lock()
				if w.writerErr == nil {
					w.writerErr = writerErr
				}
				w.mu.Unlock()
			}
			if cause != nil {
				finishErr = cause
			} else {
				finishErr = writerErr
			}
		}

		// AVAssetWriter forbids endSessionAtSourceTime: and
		// finishWritingWithCompletionHandler: unless status is Writing;
		// calling them on a Failed/Cancelled/Unknown writer throws an
		// uncaught NSInternalInconsistencyException across purego.
		status := objc.Send[int](writer, sel("status"))
		if status != avAssetWriterStatusWriting {
			failFinalize(status)
			return
		}

		if !sessionStarted || frames == 0 || writerErr != nil {
			writer.Send(sel("cancelWriting"))
			os.Remove(w.tempPath)
			if cause != nil {
				finishErr = cause
			} else {
				finishErr = writerErr
			}
			return
		}

		input.Send(sel("markAsFinished"))
		if status = objc.Send[int](writer, sel("status")); status != avAssetWriterStatusWriting {
			failFinalize(status)
			return
		}
		writer.Send(sel("endSessionAtSourceTime:"), cmTimeNs(duration))
		if status = objc.Send[int](writer, sel("status")); status != avAssetWriterStatusWriting {
			failFinalize(status)
			return
		}

		doneCh := make(chan struct{})
		block := objcblock.New(func(_ objc.Block) {
			close(doneCh)
		})
		writer.Send(sel("finishWritingWithCompletionHandler:"), block)
		block.Release()
		<-doneCh

		status = objc.Send[int](writer, sel("status"))
		if status != avAssetWriterStatusCompleted {
			failFinalize(status)
			return
		}

		if err := os.Rename(w.tempPath, w.targetPath); err != nil {
			os.Remove(w.tempPath)
			if cause != nil {
				finishErr = cause
			} else {
				finishErr = fmt.Errorf("screencapture: cannot move recording into place: %w", err)
			}
			return
		}

		rec = Recording{
			Path:     w.targetPath,
			Width:    w.width,
			Height:   w.height,
			Frames:   frames,
			Duration: duration,
		}
		if cause != nil {
			finishErr = cause
		} else {
			finishErr = writerErr
		}
	})
	return rec, finishErr
}
