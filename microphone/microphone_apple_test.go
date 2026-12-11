//go:build darwin

package microphone

import (
	"sync"
	"sync/atomic"
	"syscall"
	"testing"
	"unsafe"
)

func TestAppleStructLayouts(t *testing.T) {
	if got := unsafe.Sizeof(streamDescription{}); got != 40 {
		t.Errorf("sizeof(AudioStreamBasicDescription) = %d, want 40", got)
	}
	if !Supported() {
		t.Error("Supported() = false on Apple platform")
	}
	if _, err := Capture(0, func([]int16) {}); err == nil {
		t.Error("Capture(0) succeeded, want error")
	}
	if !isNoSpaceError(syscall.ENOSPC) || !isNoSpaceError(syscall.EDQUOT) {
		t.Error("isNoSpaceError did not recognize ENOSPC/EDQUOT")
	}
}

func TestAudioQueueStopResumeRace(t *testing.T) {
	for iter := range 200 {
		var (
			stateMu          sync.Mutex
			disposed         bool
			inStop           bool
			activeStarts     int
			disposeCount     int
			postDisposeStart atomic.Int32
			overlapErr       atomic.Int32
			nextQueue        atomic.Uintptr
			resumeRef        atomic.Pointer[func()]
		)
		nextQueue.Store(100 + uintptr(iter))

		ops := audioQueueOps{
			newInput: func(_ *streamDescription, _, _, _, _ uintptr, _ uint32, queue *uintptr) int32 {
				*queue = nextQueue.Add(1)
				return 0
			},
			allocate: func(_ uintptr, _ uint32, buffer **queueBuffer) int32 {
				*buffer = &queueBuffer{}
				return 0
			},
			enqueue: func(_ uintptr, _ *queueBuffer, _ uint32, _ uintptr) int32 { return 0 },
			start: func(queue, _ uintptr) int32 {
				stateMu.Lock()
				if disposed || queue == 0 {
					postDisposeStart.Add(1)
				}
				if inStop {
					overlapErr.Add(1)
				}
				activeStarts++
				stateMu.Unlock()

				stateMu.Lock()
				activeStarts--
				stateMu.Unlock()
				return 0
			},
			stop: func(_ uintptr, _ bool) int32 {
				stateMu.Lock()
				if activeStarts > 0 {
					overlapErr.Add(1)
				}
				inStop = true
				stateMu.Unlock()
				return 0
			},
			dispose: func(_ uintptr, _ bool) int32 {
				stateMu.Lock()
				if activeStarts > 0 {
					overlapErr.Add(1)
				}
				disposed = true
				disposeCount++
				inStop = false
				stateMu.Unlock()
				return 0
			},
			useDevice: func(uintptr, string) error { return nil },
		}

		// Simulate NSNotificationCenter firing a pending interruption-end callback
		// synchronously while leave() removes observers; this must not deadlock.
		enter := func(func(bool)) (func(), error) {
			return func() {
				if fn := resumeRef.Load(); fn != nil {
					(*fn)()
				}
			}, nil
		}

		stop, resume, err := openAudioQueueWith(ops, enter, "", 16000, 1, 0.02, 2, func([]int16) {}, func(bool) {})
		if err != nil {
			t.Fatalf("iter %d: openAudioQueueWith: %v", iter, err)
		}
		resumeRef.Store(&resume)

		startGate := make(chan struct{})
		var wg sync.WaitGroup
		for range 4 {
			wg.Go(func() {
				<-startGate
				for range 20 {
					resume()
				}
			})
		}
		wg.Go(func() {
			<-startGate
			stop()
		})
		close(startGate)
		wg.Wait()

		// Calling resume after stop must be a safe no-op.
		resume()
		stop() // idempotent

		if got := postDisposeStart.Load(); got != 0 {
			t.Fatalf("iter %d: AudioQueueStart called %d times after dispose", iter, got)
		}
		if got := overlapErr.Load(); got != 0 {
			t.Fatalf("iter %d: AudioQueueStart overlapped with stop/dispose %d times", iter, got)
		}
		stateMu.Lock()
		gotDispose := disposeCount
		stateMu.Unlock()
		if gotDispose != 1 {
			t.Fatalf("iter %d: AudioQueueDispose called %d times, want 1", iter, gotDispose)
		}
	}
}
