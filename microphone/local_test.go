//go:build darwin || windows || (linux && !android)

package microphone

import (
	"encoding/binary"
	"errors"
	"io/fs"
	"math"
	"os"
	"path/filepath"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

type fakeLocalCapture struct {
	mu          sync.Mutex
	rate        int
	channels    int
	openErr     error
	device      string
	onSamples   func([]int16)
	onInterrupt func(bool)
	onError     func(error)
	stopped     atomic.Bool
	resumed     atomic.Int32
}

func (f *fakeLocalCapture) emit(samples []int16) {
	f.mu.Lock()
	cb := f.onSamples
	f.mu.Unlock()
	if cb != nil {
		cb(samples)
	}
}

func (f *fakeLocalCapture) interrupt(silenced bool) {
	f.mu.Lock()
	cb := f.onInterrupt
	f.mu.Unlock()
	if cb != nil {
		cb(silenced)
	}
}

func withLocalRecorder(t *testing.T, h localRecorderHooks) string {
	t.Helper()
	dir := filepath.Join(t.TempDir(), "recordings")
	prevDir := driver.RecordingsDir()
	driver.SetRecordingsDir(dir)
	if h.hasDevice == nil {
		h.hasDevice = func(string) bool { return true }
	}
	if h.authorize == nil {
		h.authorize = func() error { return nil }
	}
	if h.freeSpace == nil {
		h.freeSpace = func(string) int64 { return 1 << 30 }
	}
	if h.maxData == 0 {
		h.maxData = uint64(driver.MaxWAVDataBytes)
	}
	if h.reserve == 0 {
		h.reserve = diskSpaceReserve
	}
	localRec.mu.Lock()
	prevHooks := localRec.hooks
	localRec.hooks = &h
	localRec.mu.Unlock()
	t.Cleanup(func() {
		localRec.mu.Lock()
		localRec.hooks = prevHooks
		localRec.active = nil
		localRec.mu.Unlock()
		driver.SetRecordingsDir(prevDir)
	})
	return dir
}

func fakeOpener(fc *fakeLocalCapture) func(string, int, int, func([]int16), func(bool), func(error)) (*captureSession, error) {
	return func(device string, rate, channels int, onSamples func([]int16), onInterrupt func(bool), onError func(error)) (*captureSession, error) {
		if fc.openErr != nil {
			return nil, fc.openErr
		}
		actualRate := fc.rate
		if actualRate == 0 {
			actualRate = rate
			if actualRate == 0 {
				actualRate = 48000
			}
		}
		actualCh := fc.channels
		if actualCh == 0 {
			actualCh = channels
		}
		fc.stopped.Store(false)
		fc.mu.Lock()
		fc.device = device
		fc.onSamples = onSamples
		fc.onInterrupt = onInterrupt
		fc.onError = onError
		fc.mu.Unlock()
		return &captureSession{
			rate:     actualRate,
			channels: actualCh,
			stop:     func() { fc.stopped.Store(true) },
			resume:   func() { fc.resumed.Add(1) },
		}, nil
	}
}

// TestLocalRecordWAVOpensTheChosenDevice checks that RecordOptions.Device reaches the platform's capture, empty for the default.
func TestLocalRecordWAVOpensTheChosenDevice(t *testing.T) {
	fc := &fakeLocalCapture{}
	withLocalRecorder(t, localRecorderHooks{open: fakeOpener(fc)})
	for _, device := range []string{"headset-uid", ""} {
		r, err := RecordWAV("take-"+device+".wav", RecordOptions{Device: device})
		if err != nil {
			t.Fatal(err)
		}
		r.Stop()
		fc.mu.Lock()
		got := fc.device
		fc.mu.Unlock()
		if got != device {
			t.Errorf("opened device %q, want %q", got, device)
		}
	}
}

// TestLocalRecordWAVRefusesUnknownDeviceBeforeAsking checks that an input the system does not list fails with ErrNoDevice without the permission prompt or a file.
func TestLocalRecordWAVRefusesUnknownDeviceBeforeAsking(t *testing.T) {
	fc := &fakeLocalCapture{}
	asked := false
	dir := withLocalRecorder(t, localRecorderHooks{
		hasDevice: func(id string) bool { return id == "headset-uid" },
		authorize: func() error { asked = true; return nil },
		open:      fakeOpener(fc),
	})
	if _, err := RecordWAV("take.wav", RecordOptions{Device: "unplugged-uid"}); !errors.Is(err, ErrNoDevice) {
		t.Fatalf("RecordWAV = %v, want ErrNoDevice", err)
	}
	if asked {
		t.Error("RecordWAV asked for the microphone before refusing the device")
	}
	if entries, _ := os.ReadDir(dir); len(entries) != 0 {
		t.Errorf("RecordWAV left %d files", len(entries))
	}
}

func TestLocalRecordWAVMonoAndStereo(t *testing.T) {
	fc := &fakeLocalCapture{rate: 16000, channels: 2}
	dir := withLocalRecorder(t, localRecorderHooks{open: fakeOpener(fc)})

	r, err := RecordWAV("stereo.wav", RecordOptions{Rate: 44100, Channels: 2})
	if err != nil {
		t.Fatal(err)
	}
	if f := r.File(); f.Rate != 16000 || f.Channels != 2 || f.Path != filepath.Join(dir, "stereo.wav") {
		t.Fatalf("File = %+v", f)
	}

	samples := []int16{1000, -1000, 2000, -2000, 3000, -3000, 4000, -4000}
	fc.emit(samples)
	r.Stop()
	r.Stop() // idempotent

	if err := r.Err(); err != nil {
		t.Fatalf("Err = %v", err)
	}
	if got := r.File().Duration; got != 4*time.Second/16000 {
		t.Errorf("Duration = %v, want %v", got, 4*time.Second/16000)
	}
	// .part file must be renamed away.
	if _, err := os.Stat(filepath.Join(dir, ".stereo.wav.part")); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf(".part file still exists: %v", err)
	}

	raw, err := os.ReadFile(r.File().Path)
	if err != nil {
		t.Fatal(err)
	}
	rate, ch, dataLen, ok := driver.ParseWAVHeader(raw)
	if !ok || rate != 16000 || ch != 2 || dataLen != uint32(len(samples)*2) {
		t.Fatalf("ParseWAVHeader = (%d, %d, %d, %v)", rate, ch, dataLen, ok)
	}
	if len(raw) != driver.WAVHeaderSize+len(samples)*2 {
		t.Fatalf("file size = %d, want %d", len(raw), driver.WAVHeaderSize+len(samples)*2)
	}
	for i, want := range samples {
		got := int16(binary.LittleEndian.Uint16(raw[driver.WAVHeaderSize+2*i:]))
		if got != want {
			t.Fatalf("sample %d = %d, want %d", i, got, want)
		}
	}
}

func TestLocalRecordWAVPeriodicHeaderPatchAndDurationWithoutLevels(t *testing.T) {
	fc := &fakeLocalCapture{rate: 8000, channels: 1}
	dir := withLocalRecorder(t, localRecorderHooks{open: fakeOpener(fc)})

	r, err := RecordWAV("long.wav", RecordOptions{})
	if err != nil {
		t.Fatal(err)
	}
	// Emit 1 full second (8000 samples) to trigger the 1-second periodic header rewrite.
	chunk := make([]int16, 8000)
	for i := range chunk {
		chunk[i] = 100
	}
	fc.emit(chunk)

	// Wait until Duration updates without calling Stop().
	deadline := time.Now().Add(5 * time.Second)
	for r.File().Duration < time.Second {
		if time.Now().After(deadline) {
			t.Fatalf("Duration did not advance while recording: %v", r.File().Duration)
		}
		time.Sleep(5 * time.Millisecond)
	}

	// Verify the .part file on disk already has a valid WAV header reflecting 1s of PCM.
	partRaw, err := os.ReadFile(filepath.Join(dir, ".long.wav.part"))
	if err != nil {
		t.Fatal(err)
	}
	rate, ch, dataLen, ok := driver.ParseWAVHeader(partRaw)
	if !ok || rate != 8000 || ch != 1 || dataLen != 16000 {
		t.Fatalf("mid-recording .part header = (%d, %d, %d, %v), want (8000, 1, 16000, true)", rate, ch, dataLen, ok)
	}

	r.Stop()
	if d := r.File().Duration; d != time.Second {
		t.Errorf("final Duration = %v, want 1s", d)
	}
}

func TestLocalRecordWAVLevelsAndBackpressure(t *testing.T) {
	fc := &fakeLocalCapture{rate: 10000, channels: 1}
	withLocalRecorder(t, localRecorderHooks{open: fakeOpener(fc)})

	release := make(chan struct{})
	var mu sync.Mutex
	var levels []Level
	r, err := RecordWAV("levels.wav", RecordOptions{
		LevelInterval: 20 * time.Millisecond, // 200 frames per level at 10 kHz
		Level: func(l Level) {
			<-release
			mu.Lock()
			levels = append(levels, l)
			mu.Unlock()
		},
	})
	if err != nil {
		t.Fatal(err)
	}

	// Emit 20 chunks of 200 samples with increasing amplitude while callback is blocked.
	for i := 1; i <= 20; i++ {
		val := int16(i * 1000)
		buf := make([]int16, 200)
		for j := range buf {
			buf[j] = val
		}
		fc.emit(buf)
	}
	// Give writer goroutine a moment to process chunks.
	deadline := time.Now().Add(5 * time.Second)
	for r.File().Duration < 400*time.Millisecond {
		if time.Now().After(deadline) {
			t.Fatalf("writer stalled behind slow level callback: duration=%v", r.File().Duration)
		}
		time.Sleep(5 * time.Millisecond)
	}
	close(release)

	wantPeak := float32(20000.0 / 32768.0)
	deadline = time.Now().Add(5 * time.Second)
	for {
		mu.Lock()
		n := len(levels)
		var last Level
		if n > 0 {
			last = levels[n-1]
		}
		mu.Unlock()
		if n > 0 && math.Abs(float64(last.Peak-wantPeak)) < 1e-4 && math.Abs(float64(last.RMS-wantPeak)) < 1e-4 {
			if n > 4 {
				t.Errorf("callback received %d of 20 levels, want superseded ones dropped", n)
			}
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("last level = %+v (count %d), want peak/rms ≈ %v", last, n, wantPeak)
		}
		time.Sleep(2 * time.Millisecond)
	}
	r.Stop()
}

func TestLocalRecordWAVBusyExistsAndOpenCleanup(t *testing.T) {
	fc := &fakeLocalCapture{rate: 16000, channels: 1}
	dir := withLocalRecorder(t, localRecorderHooks{open: fakeOpener(fc)})

	// Open failure cleans up the .part file and releases the active slot.
	fc.openErr = ErrUnavailable
	if _, err := RecordWAV("fail.wav", RecordOptions{}); !errors.Is(err, ErrUnavailable) {
		t.Fatalf("open error = %v, want ErrUnavailable", err)
	}
	if _, err := os.Stat(filepath.Join(dir, ".fail.wav.part")); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("failed open left .part behind: %v", err)
	}
	fc.openErr = nil

	// Second concurrent recording fails with ErrBusy.
	r, err := RecordWAV("one.wav", RecordOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := RecordWAV("two.wav", RecordOptions{}); !errors.Is(err, ErrBusy) {
		t.Errorf("concurrent RecordWAV = %v, want ErrBusy", err)
	}
	r.Stop()

	// Recording over an existing file fails with fs.ErrExist.
	if _, err := RecordWAV("one.wav", RecordOptions{}); !errors.Is(err, fs.ErrExist) {
		t.Errorf("existing file RecordWAV = %v, want fs.ErrExist", err)
	}
}

func TestLocalRecordWAVInterruptions(t *testing.T) {
	fc := &fakeLocalCapture{rate: 16000, channels: 1}
	withLocalRecorder(t, localRecorderHooks{open: fakeOpener(fc)})

	// Default: interruption ends the recording with ErrInterrupted.
	r, err := RecordWAV("ends.wav", RecordOptions{})
	if err != nil {
		t.Fatal(err)
	}
	fc.emit(make([]int16, 1600))
	fc.interrupt(true)
	<-r.Ended()
	if !errors.Is(r.Err(), ErrInterrupted) {
		t.Errorf("Err = %v, want ErrInterrupted", r.Err())
	}

	// PauseOnInterruption: silences writes while interrupted and resumes after.
	r2, err := RecordWAV("pauses.wav", RecordOptions{PauseOnInterruption: true})
	if err != nil {
		t.Fatal(err)
	}
	fc.emit(make([]int16, 1600)) // 100 ms
	fc.interrupt(true)
	if !r2.Interrupted() {
		t.Error("Interrupted = false while silenced")
	}
	fc.emit(make([]int16, 8000)) // dropped while silenced
	fc.interrupt(false)
	if r2.Interrupted() {
		t.Error("Interrupted = true after silence ended")
	}
	if fc.resumed.Load() != 1 {
		t.Errorf("resume count = %d, want 1", fc.resumed.Load())
	}
	fc.emit(make([]int16, 1600)) // another 100 ms
	r2.Stop()
	if err := r2.Err(); err != nil {
		t.Errorf("Err = %v, want nil", err)
	}
	if d := r2.File().Duration; d != 200*time.Millisecond {
		t.Errorf("Duration = %v, want 200ms (only non-silenced audio)", d)
	}
}

func TestLocalRecordWAVLimitsAndAuth(t *testing.T) {
	fc := &fakeLocalCapture{rate: 16000, channels: 1}

	// Denied authorization.
	withLocalRecorder(t, localRecorderHooks{
		authorize: func() error { return ErrDenied },
		open:      fakeOpener(fc),
	})
	if _, err := RecordWAV("denied.wav", RecordOptions{}); !errors.Is(err, ErrDenied) {
		t.Errorf("denied RecordWAV = %v, want ErrDenied", err)
	}

	// Insufficient disk space at start.
	withLocalRecorder(t, localRecorderHooks{
		open:      fakeOpener(fc),
		freeSpace: func(string) int64 { return 1024 },
		reserve:   8 << 20,
	})
	if _, err := RecordWAV("nospace.wav", RecordOptions{}); !errors.Is(err, ErrNoSpace) {
		t.Errorf("low-space RecordWAV = %v, want ErrNoSpace", err)
	}

	// RIFF 4 GiB limit (configured to 200 bytes for fast testing).
	withLocalRecorder(t, localRecorderHooks{
		open:    fakeOpener(fc),
		maxData: 200,
	})
	r, err := RecordWAV("full.wav", RecordOptions{})
	if err != nil {
		t.Fatal(err)
	}
	fc.emit(make([]int16, 80)) // 160 bytes -> fits
	fc.emit(make([]int16, 80)) // +160 = 320 > 200 -> ErrFull
	<-r.Ended()
	if !errors.Is(r.Err(), ErrFull) {
		t.Errorf("Err = %v, want ErrFull", r.Err())
	}
	if raw, err := os.ReadFile(r.File().Path); err != nil {
		t.Fatal(err)
	} else if _, _, dataLen, ok := driver.ParseWAVHeader(raw); !ok || dataLen != 160 {
		t.Errorf("finalized full WAV dataLen = %d (ok=%v), want 160", dataLen, ok)
	}
}

func TestLocalRecordWAVPartialRepairAndEarlier(t *testing.T) {
	fc := &fakeLocalCapture{rate: 16000, channels: 1}
	dir := withLocalRecorder(t, localRecorderHooks{open: fakeOpener(fc)})

	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	// Simulate a killed recording: valid header with stale 0-byte size + 400 bytes PCM + 1 stray byte.
	partPath := filepath.Join(dir, ".crashed.wav.part")
	hdr := driver.WAVHeader(16000, 1, 0)
	payload := append(hdr[:], make([]byte, 401)...)
	if err := os.WriteFile(partPath, payload, 0o644); err != nil {
		t.Fatal(err)
	}
	// Simulate an empty/uninitialized .part file that should be discarded.
	if err := os.WriteFile(filepath.Join(dir, ".empty.wav.part"), []byte("short"), 0o644); err != nil {
		t.Fatal(err)
	}

	// Starting a new recording triggers repair of leftover .part files.
	r, err := RecordWAV("fresh.wav", RecordOptions{})
	if err != nil {
		t.Fatal(err)
	}
	r.Stop()

	if _, err := os.Stat(filepath.Join(dir, ".empty.wav.part")); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("corrupt .part was not deleted: %v", err)
	}

	repairedPath := filepath.Join(dir, "crashed.wav")
	repairedRaw, err := os.ReadFile(repairedPath)
	if err != nil {
		t.Fatalf("repaired file missing: %v", err)
	}
	if len(repairedRaw) != driver.WAVHeaderSize+400 {
		t.Fatalf("repaired file size = %d, want %d (truncated trailing partial frame)", len(repairedRaw), driver.WAVHeaderSize+400)
	}
	if rate, ch, dataLen, ok := driver.ParseWAVHeader(repairedRaw); !ok || rate != 16000 || ch != 1 || dataLen != 400 {
		t.Fatalf("repaired WAV header = (%d, %d, %d, %v)", rate, ch, dataLen, ok)
	}

	earlier := Earlier()
	if len(earlier) != 1 {
		t.Fatalf("Earlier() = %d entries, want 1", len(earlier))
	}
	e := earlier[0]
	select {
	case <-e.Ended():
	default:
		t.Error("earlier recording's Ended is not closed")
	}
	if !errors.Is(e.Err(), ErrPartial) {
		t.Errorf("earlier Err = %v, want ErrPartial", e.Err())
	}
	if f := e.File(); f.Path != repairedPath || f.Rate != 16000 || f.Channels != 1 || f.Duration != 200*time.Second/16000 {
		t.Errorf("earlier File = %+v", f)
	}
	// Earlier reports each record only once.
	if got := Earlier(); len(got) != 0 {
		t.Errorf("second Earlier() = %d entries, want 0", len(got))
	}
}

func TestLocalRecordWAVStartupInterruptRace(t *testing.T) {
	// 1. Synchronous interruption begin + end inside hooks.open before sess is installed:
	// must record the pending resume and invoke sess.resume once sess is installed.
	t.Run("pending resume before open returns", func(t *testing.T) {
		var resumed atomic.Int32
		withLocalRecorder(t, localRecorderHooks{
			open: func(_ string, _, _ int, _ func([]int16), onInterrupt func(bool), _ func(error)) (*captureSession, error) {
				onInterrupt(true)
				onInterrupt(false)
				return &captureSession{
					rate:     16000,
					channels: 1,
					stop:     func() {},
					resume:   func() { resumed.Add(1) },
				}, nil
			},
		})
		r, err := RecordWAV("pending-resume.wav", RecordOptions{PauseOnInterruption: true})
		if err != nil {
			t.Fatal(err)
		}
		if got := resumed.Load(); got != 1 {
			t.Errorf("resume count = %d, want 1", got)
		}
		if r.Interrupted() {
			t.Error("Interrupted = true after interruption ended during open")
		}
		r.Stop()
	})

	// 2. Concurrent interruption toggles racing with hooks.open returning and r.Stop() under -race.
	t.Run("concurrent startup interrupts", func(t *testing.T) {
		for iter := range 30 {
			var (
				mu       sync.Mutex
				stopped  bool
				stopCnt  int
				resuming atomic.Int32
				wg       sync.WaitGroup
			)
			withLocalRecorder(t, localRecorderHooks{
				open: func(_ string, _, _ int, _ func([]int16), onInterrupt func(bool), _ func(error)) (*captureSession, error) {
					wg.Go(func() {
						for range 10 {
							onInterrupt(true)
							onInterrupt(false)
						}
					})
					return &captureSession{
						rate:     16000,
						channels: 1,
						stop: func() {
							mu.Lock()
							stopped = true
							stopCnt++
							mu.Unlock()
						},
						resume: func() {
							mu.Lock()
							s := stopped
							mu.Unlock()
							if !s {
								resuming.Add(1)
							}
						},
					}, nil
				},
			})
			name := "race-" + string(rune('a'+iter%26)) + string(rune('0'+iter/26)) + ".wav"
			r, err := RecordWAV(name, RecordOptions{PauseOnInterruption: true})
			if err != nil {
				t.Fatalf("iter %d: RecordWAV: %v", iter, err)
			}
			r.Stop()
			wg.Wait()
			if r.Interrupted() {
				t.Fatalf("iter %d: Interrupted = true after Stop", iter)
			}
			mu.Lock()
			gotStop := stopCnt
			mu.Unlock()
			if gotStop != 1 {
				t.Fatalf("iter %d: sess.stop called %d times, want 1", iter, gotStop)
			}
		}
	})

	// 3. Fatal interruption firing before hooks.open returns (PauseOnInterruption: false):
	// sess.stop must still be invoked once, and the recording ends cleanly with ErrInterrupted.
	t.Run("early fatal interrupt before open returns", func(t *testing.T) {
		var stopCnt atomic.Int32
		withLocalRecorder(t, localRecorderHooks{
			open: func(_ string, _, _ int, _ func([]int16), onInterrupt func(bool), _ func(error)) (*captureSession, error) {
				onInterrupt(true)
				// Give the finish goroutine a chance to run before open returns.
				time.Sleep(5 * time.Millisecond)
				return &captureSession{
					rate:     16000,
					channels: 1,
					stop:     func() { stopCnt.Add(1) },
				}, nil
			},
		})
		r, err := RecordWAV("early-fatal.wav", RecordOptions{})
		if err != nil {
			t.Fatal(err)
		}
		select {
		case <-r.Ended():
		case <-time.After(2 * time.Second):
			t.Fatal("recording did not end after early interruption")
		}
		if !errors.Is(r.Err(), ErrInterrupted) {
			t.Errorf("Err = %v, want ErrInterrupted", r.Err())
		}
		if got := stopCnt.Load(); got != 1 {
			t.Errorf("sess.stop called %d times, want 1", got)
		}
	})
}

func TestLocalRecordWAVFatalErrorEndsPausedRecording(t *testing.T) {
	fc := &fakeLocalCapture{rate: 16000, channels: 1}
	withLocalRecorder(t, localRecorderHooks{open: fakeOpener(fc)})

	r, err := RecordWAV("fatal-while-pause-enabled.wav", RecordOptions{PauseOnInterruption: true})
	if err != nil {
		t.Fatal(err)
	}
	fc.emit(make([]int16, 800))
	fc.mu.Lock()
	errCB := fc.onError
	fc.mu.Unlock()
	errCB(ErrInterrupted)

	select {
	case <-r.Ended():
	case <-time.After(2 * time.Second):
		t.Fatal("PauseOnInterruption recording hung after fatal ErrInterrupted")
	}
	if !errors.Is(r.Err(), ErrInterrupted) {
		t.Errorf("Err = %v, want ErrInterrupted", r.Err())
	}
	if r.Interrupted() {
		t.Error("Interrupted = true after recording ended")
	}

	// Active slot must be released so a subsequent recording succeeds.
	r2, err := RecordWAV("after-fatal.wav", RecordOptions{PauseOnInterruption: true})
	if err != nil {
		t.Fatalf("subsequent RecordWAV failed: %v", err)
	}
	r2.Stop()
}

func makeConstSamples(n int, val int16) []int16 {
	out := make([]int16, n)
	for i := range out {
		out[i] = val
	}
	return out
}

func readWAVSamples(t *testing.T, path string) (rate, ch int, samples []int16) {
	t.Helper()
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	r, c, dataLen, ok := driver.ParseWAVHeader(raw)
	if !ok {
		t.Fatalf("invalid WAV header in %s", path)
	}
	if len(raw) != driver.WAVHeaderSize+int(dataLen) {
		t.Fatalf("WAV file size = %d, header dataLen = %d (want %d)", len(raw), dataLen, driver.WAVHeaderSize+int(dataLen))
	}
	samples = make([]int16, dataLen/2)
	for i := range samples {
		samples[i] = int16(binary.LittleEndian.Uint16(raw[driver.WAVHeaderSize+2*i:]))
	}
	return r, c, samples
}

func TestLocalRecordWAVShortWriteStallLosesNoAudio(t *testing.T) {
	// Rate 16 kHz mono: 100 slices of 10 ms (160 samples each) = 1.0 s total.
	// The old 64-slice channel would drop 36 slices (360 ms); the duration-based
	// buffer (default 4 s) must absorb the entire stall without losing a sample.
	fc := &fakeLocalCapture{rate: 16000, channels: 1}
	inWrite := make(chan struct{}, 1)
	releaseWrite := make(chan struct{})
	var blockedOnce atomic.Bool

	withLocalRecorder(t, localRecorderHooks{
		open: fakeOpener(fc),
		writeAt: func(f *os.File, b []byte, off int64) (int, error) {
			if off >= driver.WAVHeaderSize && blockedOnce.CompareAndSwap(false, true) {
				inWrite <- struct{}{}
				<-releaseWrite
			}
			return f.WriteAt(b, off)
		},
	})

	r, err := RecordWAV("short-stall.wav", RecordOptions{})
	if err != nil {
		t.Fatal(err)
	}

	// Emit first slice so the writer blocks inside writeAt.
	fc.emit(makeConstSamples(160, 100))
	select {
	case <-inWrite:
	case <-time.After(5 * time.Second):
		t.Fatal("writer did not enter writeAt")
	}

	// Emit 100 more 10 ms slices (1.0 s < 4 s buffer) while writes are stalled.
	for i := 1; i <= 100; i++ {
		fc.emit(makeConstSamples(160, int16(100+i)))
	}

	close(releaseWrite)
	r.Stop()

	if err := r.Err(); err != nil {
		t.Fatalf("Err = %v, want nil", err)
	}
	if d := r.Dropped(); d != 0 {
		t.Fatalf("Dropped = %v, want 0", d)
	}
	wantFrames := 101 * 160
	wantDur := time.Duration(wantFrames) * time.Second / 16000
	if d := r.File().Duration; d != wantDur {
		t.Fatalf("Duration = %v, want %v", d, wantDur)
	}

	rate, ch, samples := readWAVSamples(t, r.File().Path)
	if rate != 16000 || ch != 1 || len(samples) != wantFrames {
		t.Fatalf("WAV = (%d Hz, %d ch, %d samples), want (16000, 1, %d)", rate, ch, len(samples), wantFrames)
	}
	for sliceIdx := range 101 {
		want := int16(100 + sliceIdx)
		for j := range 160 {
			if got := samples[sliceIdx*160+j]; got != want {
				t.Fatalf("sample[%d] (slice %d) = %d, want %d", sliceIdx*160+j, sliceIdx, got, want)
			}
		}
	}
}

func TestLocalRecordWAVLongWriteStallWritesSilenceAndReportsDropped(t *testing.T) {
	// Rate 8 kHz mono, 200 ms buffer (1600 samples).
	// Block writes on the first 400-sample chunk, emit 1600 samples (fills buffer)
	// plus 1200 overflow samples (150 ms), unblock, emit a final 400-sample chunk.
	// Expected WAV: 400 (pre) + 1600 (buffered) + 1200 (silence) + 400 (post) = 3600 frames.
	fc := &fakeLocalCapture{rate: 8000, channels: 1}
	inWrite := make(chan struct{}, 1)
	releaseWrite := make(chan struct{})
	var blockedOnce atomic.Bool

	withLocalRecorder(t, localRecorderHooks{
		open:           fakeOpener(fc),
		bufferDuration: 200 * time.Millisecond,
		writeAt: func(f *os.File, b []byte, off int64) (int, error) {
			if off >= driver.WAVHeaderSize && blockedOnce.CompareAndSwap(false, true) {
				inWrite <- struct{}{}
				<-releaseWrite
			}
			return f.WriteAt(b, off)
		},
	})

	r, err := RecordWAV("long-stall.wav", RecordOptions{})
	if err != nil {
		t.Fatal(err)
	}

	// 1. Trigger stalled write on chunk 0 (400 samples = 50 ms).
	fc.emit(makeConstSamples(400, 1111))
	select {
	case <-inWrite:
	case <-time.After(5 * time.Second):
		t.Fatal("writer did not enter writeAt")
	}

	// 2. Fill the 200 ms (1600-sample) buffer completely.
	for range 4 {
		fc.emit(makeConstSamples(400, 2222))
	}

	// 3. Overflow by 1200 samples (150 ms).
	for range 3 {
		fc.emit(makeConstSamples(400, 3333))
	}

	// 4. Unblock writes and let the recorder drain, then emit post-stall audio.
	close(releaseWrite)
	deadline := time.Now().Add(5 * time.Second)
	for r.Dropped() < 150*time.Millisecond {
		if time.Now().After(deadline) {
			t.Fatalf("Dropped did not reach 150ms after unblocking: got %v", r.Dropped())
		}
		time.Sleep(2 * time.Millisecond)
	}

	fc.emit(makeConstSamples(400, 4444))
	r.Stop()

	if err := r.Err(); err != nil {
		t.Fatalf("Err = %v, want nil", err)
	}
	if d := r.Dropped(); d != 150*time.Millisecond {
		t.Fatalf("Dropped = %v, want 150ms", d)
	}
	if d := r.File().Duration; d != 450*time.Millisecond {
		t.Fatalf("Duration = %v, want 450ms (timing preserved)", d)
	}

	rate, ch, samples := readWAVSamples(t, r.File().Path)
	if rate != 8000 || ch != 1 || len(samples) != 3600 {
		t.Fatalf("WAV = (%d Hz, %d ch, %d samples), want (8000, 1, 3600)", rate, ch, len(samples))
	}
	checkRange := func(label string, start, end int, want int16) {
		t.Helper()
		for i := start; i < end; i++ {
			if samples[i] != want {
				t.Fatalf("%s: sample[%d] = %d, want %d", label, i, samples[i], want)
			}
		}
	}
	checkRange("pre-stall", 0, 400, 1111)
	checkRange("buffered", 400, 2000, 2222)
	checkRange("silence-gap", 2000, 3200, 0)
	checkRange("post-stall", 3200, 3600, 4444)
}

func TestLocalRecordWAVLongWriteStallStereoPartialFit(t *testing.T) {
	// Rate 8 kHz stereo (2 ch), 100 ms buffer = 800 frames = 1600 samples.
	fc := &fakeLocalCapture{rate: 8000, channels: 2}
	inWrite := make(chan struct{}, 1)
	releaseWrite := make(chan struct{})
	var blockedOnce atomic.Bool

	withLocalRecorder(t, localRecorderHooks{
		open:           fakeOpener(fc),
		bufferDuration: 100 * time.Millisecond,
		writeAt: func(f *os.File, b []byte, off int64) (int, error) {
			if off >= driver.WAVHeaderSize && blockedOnce.CompareAndSwap(false, true) {
				inWrite <- struct{}{}
				<-releaseWrite
			}
			return f.WriteAt(b, off)
		},
	})

	r, err := RecordWAV("stereo-stall.wav", RecordOptions{Channels: 2})
	if err != nil {
		t.Fatal(err)
	}

	makeStereo := func(frames int, left, right int16) []int16 {
		out := make([]int16, frames*2)
		for i := range frames {
			out[2*i] = left
			out[2*i+1] = right
		}
		return out
	}

	// Block on initial 200 stereo frames (25 ms).
	fc.emit(makeStereo(200, 100, -100))
	select {
	case <-inWrite:
	case <-time.After(5 * time.Second):
		t.Fatal("writer did not enter writeAt")
	}

	// Queue 500 frames (fits), then 600 frames (300 fit -> 800 buffered, 300 dropped).
	fc.emit(makeStereo(500, 200, -200))
	fc.emit(makeStereo(600, 300, -300))

	close(releaseWrite)
	r.Stop()

	if err := r.Err(); err != nil {
		t.Fatalf("Err = %v, want nil", err)
	}
	wantDropped := 300 * time.Second / 8000
	if d := r.Dropped(); d != wantDropped {
		t.Fatalf("Dropped = %v, want %v", d, wantDropped)
	}
	wantTotalFrames := 200 + 500 + 600
	if d := r.File().Duration; d != time.Duration(wantTotalFrames)*time.Second/8000 {
		t.Fatalf("Duration = %v, want %v", d, time.Duration(wantTotalFrames)*time.Second/8000)
	}

	rate, ch, samples := readWAVSamples(t, r.File().Path)
	if rate != 8000 || ch != 2 || len(samples) != wantTotalFrames*2 {
		t.Fatalf("WAV = (%d Hz, %d ch, %d samples), want (8000, 2, %d)", rate, ch, len(samples), wantTotalFrames*2)
	}
	checkStereo := func(label string, startFrame, endFrame int, left, right int16) {
		t.Helper()
		for f := startFrame; f < endFrame; f++ {
			if samples[2*f] != left || samples[2*f+1] != right {
				t.Fatalf("%s frame %d = (%d, %d), want (%d, %d)", label, f, samples[2*f], samples[2*f+1], left, right)
			}
		}
	}
	checkStereo("pre-stall", 0, 200, 100, -100)
	checkStereo("buffered-1", 200, 700, 200, -200)
	checkStereo("buffered-2-prefix", 700, 1000, 300, -300)
	checkStereo("silence-gap", 1000, 1300, 0, 0)
}
