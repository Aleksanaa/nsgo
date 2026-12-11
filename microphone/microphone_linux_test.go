//go:build linux && !android

package microphone

import (
	"encoding/binary"
	"errors"
	"sync"
	"sync/atomic"
	"syscall"
	"testing"
	"time"
	"unsafe"
)

func TestLinuxAudioLayoutsAndHelpers(t *testing.T) {
	if got := unsafe.Sizeof(paSampleSpec{}); got != 12 {
		t.Errorf("sizeof(pa_sample_spec) = %d, want 12", got)
	}
	if got := unsafe.Sizeof(paBufferAttr{}); got != 20 {
		t.Errorf("sizeof(pa_buffer_attr) = %d, want 20", got)
	}
	pcm := bytesToInt16([]byte{0x00, 0x80, 0xff, 0x7f, 0x01, 0x00})
	if len(pcm) != 3 || pcm[0] != -32768 || pcm[1] != 32767 || pcm[2] != 1 {
		t.Errorf("bytesToInt16 = %v", pcm)
	}
	if free := availableDiskSpace(t.TempDir()); free <= 0 {
		t.Errorf("availableDiskSpace(TempDir) = %d, want > 0", free)
	}
	if !isNoSpaceError(syscall.ENOSPC) || !isNoSpaceError(syscall.EDQUOT) {
		t.Error("isNoSpaceError did not recognize ENOSPC/EDQUOT")
	}
	if _, err := Capture(0, func([]int16) {}); err == nil {
		t.Error("Capture(0) succeeded, want error")
	}
	// No devices are listed here yet, so naming one fails before the system is asked.
	if _, err := CaptureFrom("headset", 16000, func([]int16) {}); !errors.Is(err, ErrNoDevice) {
		t.Errorf("CaptureFrom(headset) = %v, want ErrNoDevice", err)
	}
}

type fakePulseChunk struct {
	data   []byte // nil with nbytes > 0 models a PulseAudio hole
	nbytes uintptr
}

type fakePulse struct {
	mu      sync.Mutex
	cond    *sync.Cond
	waiting chan struct{}
	waitHit atomic.Bool

	ctxState    int32
	streamState int32
	chunks      []fakePulseChunk
	drops       atomic.Int32
	freed       atomic.Bool
	postFree    atomic.Int32
	stopped     atomic.Bool
}

func newFakePulse() *fakePulse {
	fp := &fakePulse{
		waiting:     make(chan struct{}),
		ctxState:    paContextReady,
		streamState: paStreamReady,
	}
	fp.cond = sync.NewCond(&fp.mu)
	return fp
}

func (fp *fakePulse) push(c fakePulseChunk) {
	fp.mu.Lock()
	fp.chunks = append(fp.chunks, c)
	fp.cond.Broadcast()
	fp.mu.Unlock()
}

func (fp *fakePulse) ops() pulseOps {
	return pulseOps{
		mainloopNew:   func() uintptr { return 0x1001 },
		mainloopFree:  func(uintptr) { fp.freed.Store(true) },
		mainloopStart: func(uintptr) int32 { return 0 },
		mainloopStop:  func(uintptr) { fp.stopped.Store(true) },
		mainloopLock: func(uintptr) {
			if fp.freed.Load() {
				fp.postFree.Add(1)
			}
			fp.mu.Lock()
		},
		mainloopUnlock: func(uintptr) {
			if fp.freed.Load() {
				fp.postFree.Add(1)
			}
			fp.mu.Unlock()
		},
		mainloopWait: func(uintptr) {
			if fp.waitHit.CompareAndSwap(false, true) {
				close(fp.waiting)
			}
			fp.cond.Wait()
		},
		mainloopSignal: func(uintptr, int32) {
			if fp.freed.Load() {
				fp.postFree.Add(1)
			}
			fp.cond.Broadcast()
		},
		mainloopGetAPI:          func(uintptr) uintptr { return 0x1002 },
		contextNew:              func(uintptr, *byte) uintptr { return 0x1003 },
		contextUnref:            func(uintptr) {},
		contextSetStateCallback: func(uintptr, uintptr, uintptr) {},
		contextConnect:          func(uintptr, *byte, uint32, uintptr) int32 { return 0 },
		contextDisconnect:       func(uintptr) {},
		contextGetState:         func(uintptr) int32 { return fp.ctxState },
		contextErrno:            func(uintptr) int32 { return 0 },
		streamNew:               func(uintptr, *byte, *paSampleSpec, uintptr) uintptr { return 0x1004 },
		streamUnref:             func(uintptr) {},
		streamSetStateCallback:  func(uintptr, uintptr, uintptr) {},
		streamSetReadCallback:   func(uintptr, uintptr, uintptr) {},
		streamConnectRecord:     func(uintptr, *byte, *paBufferAttr, uint32) int32 { return 0 },
		streamDisconnect:        func(uintptr) int32 { return 0 },
		streamGetState:          func(uintptr) int32 { return fp.streamState },
		streamPeek: func(_ uintptr, data *unsafe.Pointer, nbytes *uintptr) int32 {
			if len(fp.chunks) == 0 {
				*data = nil
				*nbytes = 0
				return 0
			}
			c := fp.chunks[0]
			if len(c.data) > 0 {
				*data = unsafe.Pointer(&c.data[0])
				*nbytes = uintptr(len(c.data))
			} else {
				*data = nil
				*nbytes = c.nbytes
			}
			return 0
		},
		streamDrop: func(uintptr) int32 {
			if len(fp.chunks) > 0 {
				fp.chunks = fp.chunks[1:]
			}
			fp.drops.Add(1)
			return 0
		},
	}
}

func TestPulseCaptureStopUnblocksStalledSource(t *testing.T) {
	fp := newFakePulse()
	withLocalRecorder(t, localRecorderHooks{
		open: func(_ string, rate, channels int, onSamples func([]int16), _ func(bool), onError func(error)) (*captureSession, error) {
			if rate == 0 {
				rate = 16000
			}
			return openPulseCaptureWith(fp.ops(), rate, max(channels, 1), onSamples, onError)
		},
	})

	r, err := RecordWAV("stalled-pulse.wav", RecordOptions{})
	if err != nil {
		t.Fatal(err)
	}
	select {
	case <-fp.waiting:
	case <-time.After(time.Second):
		t.Fatal("PulseAudio capture did not reach mainloopWait")
	}

	start := time.Now()
	r.Stop()
	if elapsed := time.Since(start); elapsed > 200*time.Millisecond {
		t.Fatalf("Stop() on stalled PulseAudio source took %v, want <= 200ms", elapsed)
	}
	if !fp.stopped.Load() || !fp.freed.Load() {
		t.Errorf("mainloop cleanup incomplete: stopped=%v freed=%v", fp.stopped.Load(), fp.freed.Load())
	}
	if got := fp.postFree.Load(); got != 0 {
		t.Errorf("mainloop touched %d times after free", got)
	}

	// Ensure localRec.active was released so a second RecordWAV does not stick on ErrBusy.
	fp2 := newFakePulse()
	withLocalRecorder(t, localRecorderHooks{
		open: func(_ string, rate, channels int, onSamples func([]int16), _ func(bool), onError func(error)) (*captureSession, error) {
			if rate == 0 {
				rate = 16000
			}
			return openPulseCaptureWith(fp2.ops(), rate, max(channels, 1), onSamples, onError)
		},
	})
	r2, err := RecordWAV("after-stalled-pulse.wav", RecordOptions{})
	if err != nil {
		t.Fatalf("subsequent RecordWAV failed: %v", err)
	}
	r2.Stop()
}

func TestPulseCaptureHandlesUnalignedChunksAndHoles(t *testing.T) {
	fp := newFakePulse()
	want := []int16{1000, -1000, 2000, -2000}
	raw := make([]byte, len(want)*2)
	for i, s := range want {
		binary.LittleEndian.PutUint16(raw[2*i:], uint16(s))
	}

	gotCh := make(chan []int16, 4)
	sess, err := openPulseCaptureWith(fp.ops(), 16000, 2, func(s []int16) {
		gotCh <- s
	}, func(err error) {
		t.Errorf("unexpected error: %v", err)
	})
	if err != nil {
		t.Fatal(err)
	}
	defer sess.stop()

	// Push 3 bytes (< 1 stereo frame of 4 bytes), then a hole, then the remaining 5 bytes.
	fp.push(fakePulseChunk{data: raw[:3]})
	fp.push(fakePulseChunk{data: nil, nbytes: 8})
	fp.push(fakePulseChunk{data: raw[3:]})

	var got []int16
	deadline := time.After(time.Second)
	for len(got) < len(want) {
		select {
		case s := <-gotCh:
			got = append(got, s...)
		case <-deadline:
			t.Fatalf("timed out waiting for samples; got %v, want %v", got, want)
		}
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("sample[%d] = %d, want %d (all=%v)", i, got[i], want[i], got)
		}
	}
	if fp.drops.Load() != 3 {
		t.Errorf("streamDrop count = %d, want 3", fp.drops.Load())
	}
}

func TestALSACaptureStopUnblocksStalledSource(t *testing.T) {
	var (
		gotMode   atomic.Int32
		waitCalls atomic.Int32
		closed    atomic.Bool
		postClose atomic.Int32
		waited    = make(chan struct{})
		waitOnce  sync.Once
	)
	ops := alsaOps{
		open: func(pcmp *uintptr, _ *byte, _, mode int32) int32 {
			gotMode.Store(mode)
			*pcmp = 0x2001
			return 0
		},
		setParams: func(uintptr, int32, int32, uint32, uint32, int32, uint32) int32 { return 0 },
		prepare:   func(uintptr) int32 { return 0 },
		readi: func(uintptr, unsafe.Pointer, uint64) int64 {
			if closed.Load() {
				postClose.Add(1)
			}
			return -int64(syscall.EAGAIN)
		},
		wait: func(_ uintptr, timeout int32) int32 {
			if closed.Load() {
				postClose.Add(1)
			}
			if timeout != alsaWaitTimeoutMS {
				t.Errorf("snd_pcm_wait timeout = %d, want %d", timeout, alsaWaitTimeoutMS)
			}
			waitCalls.Add(1)
			waitOnce.Do(func() { close(waited) })
			time.Sleep(time.Duration(timeout) * time.Millisecond)
			return 0
		},
		recover: func(uintptr, int32, int32) int32 { return 0 },
		close: func(uintptr) int32 {
			closed.Store(true)
			return 0
		},
	}

	withLocalRecorder(t, localRecorderHooks{
		open: func(_ string, rate, channels int, onSamples func([]int16), _ func(bool), onError func(error)) (*captureSession, error) {
			if rate == 0 {
				rate = 16000
			}
			return openALSACaptureWith(ops, rate, max(channels, 1), onSamples, onError)
		},
	})

	r, err := RecordWAV("stalled-alsa.wav", RecordOptions{})
	if err != nil {
		t.Fatal(err)
	}
	select {
	case <-waited:
	case <-time.After(time.Second):
		t.Fatal("ALSA capture did not enter snd_pcm_wait")
	}
	if gotMode.Load() != sndPCMNonblock {
		t.Errorf("snd_pcm_open mode = %d, want %d (SND_PCM_NONBLOCK)", gotMode.Load(), sndPCMNonblock)
	}

	start := time.Now()
	r.Stop()
	if elapsed := time.Since(start); elapsed > 200*time.Millisecond {
		t.Fatalf("Stop() on stalled ALSA source took %v, want <= 200ms", elapsed)
	}
	if !closed.Load() {
		t.Error("snd_pcm_close was not called")
	}
	if got := postClose.Load(); got != 0 {
		t.Errorf("ALSA PCM touched %d times after close", got)
	}
	if waitCalls.Load() == 0 {
		t.Error("expected at least one snd_pcm_wait call")
	}

	// Ensure a second RecordWAV does not stick on ErrBusy.
	closed.Store(false)
	r2, err := RecordWAV("after-stalled-alsa.wav", RecordOptions{})
	if err != nil {
		t.Fatalf("subsequent RecordWAV failed: %v", err)
	}
	r2.Stop()
}
