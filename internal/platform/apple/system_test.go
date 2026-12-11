//go:build darwin && !ios

package apple

import (
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/ebitengine/purego"
	"github.com/ebitengine/purego/objc"
)

func TestOnMainNestedRunLoopDrainsPeersAndSync(t *testing.T) {
	defer holdMainLoop()()

	var cfRunLoopAddCommonMode func(rl, mode uintptr)
	purego.RegisterLibFunc(&cfRunLoopAddCommonMode, cfLib, "CFRunLoopAddCommonMode")

	defaultMode := objc.ID(constant(cfLib, "kCFRunLoopDefaultMode"))
	trackingMode := Global("/System/Library/Frameworks/AppKit.framework/AppKit", "NSEventTrackingRunLoopMode")
	if trackingMode == 0 {
		t.Fatal("NSEventTrackingRunLoopMode constant is 0")
	}
	// AppKit registers NSEventTrackingRunLoopMode as a common mode and attaches
	// its event source when NSApplication initializes; mirror that here so the
	// tracking mode is non-empty without needing a WindowServer connection.
	cfRunLoopAddCommonMode(mainRunLoop, uintptr(trackingMode))
	var trackingPort objc.ID
	onMain(func() {
		trackingPort = objc.ID(Class("NSMachPort")).Send(sel("port")).Send(sel("retain"))
		objc.ID(Class("NSRunLoop")).Send(sel("mainRunLoop")).Send(sel("addPort:forMode:"), trackingPort, trackingMode)
	})
	defer func() {
		onMain(func() {
			objc.ID(Class("NSRunLoop")).Send(sel("mainRunLoop")).Send(sel("removePort:forMode:"), trackingPort, trackingMode)
			trackingPort.Send(sel("release"))
		})
	}()

	for _, tc := range []struct {
		name string
		mode objc.ID
	}{
		{"default", defaultMode},
		{"event-tracking", trackingMode},
	} {
		t.Run(tc.name, func(t *testing.T) {
			entered := make(chan struct{})
			peerRan := make(chan struct{})
			asyncRan := make(chan struct{})
			exited := make(chan struct{})
			var exitNested atomic.Bool

			// Enqueue the blocking task and its peer together from the main
			// thread so both sit in mainFuncs before runMainStep pops the first.
			OnMain(func() {
				OnMain(func() {
					close(entered)
					loop := objc.ID(Class("NSRunLoop")).Send(sel("mainRunLoop"))
					deadline := time.Now().Add(3 * time.Second)
					for !exitNested.Load() && time.Now().Before(deadline) {
						withPool(func() {
							until := objc.ID(Class("NSDate")).Send(sel("dateWithTimeIntervalSinceNow:"), 0.01)
							loop.Send(sel("runMode:beforeDate:"), tc.mode, until)
						})
					}
					close(exited)
				})
				OnMain(func() {
					close(peerRan)
				})
			})

			select {
			case <-entered:
			case <-time.After(3 * time.Second):
				t.Fatal("outer OnMain task did not start")
			}

			select {
			case <-peerRan:
			case <-time.After(2 * time.Second):
				exitNested.Store(true)
				<-exited
				t.Fatal("queued peer OnMain closure stalled during nested run loop")
			}

			OnMain(func() {
				close(asyncRan)
			})
			select {
			case <-asyncRan:
			case <-time.After(2 * time.Second):
				exitNested.Store(true)
				<-exited
				t.Fatal("newly posted OnMain closure stalled during nested run loop")
			}

			syncDone := make(chan bool, 1)
			go func() {
				var onMainThread bool
				OnMainSync(func() {
					onMainThread = IsMainThread()
				})
				syncDone <- onMainThread
			}()

			select {
			case ok := <-syncDone:
				if !ok {
					exitNested.Store(true)
					<-exited
					t.Fatal("OnMainSync did not execute on the main thread")
				}
			case <-time.After(2 * time.Second):
				exitNested.Store(true)
				<-exited
				t.Fatal("OnMainSync deadlocked during nested run loop")
			}

			exitNested.Store(true)
			select {
			case <-exited:
			case <-time.After(3 * time.Second):
				t.Fatal("nested run loop task did not exit")
			}
		})
	}
}

func TestOnMainFIFOOrderAndConcurrentPost(t *testing.T) {
	defer holdMainLoop()()

	const count = 64
	got := make([]int, 0, count)
	done := make(chan struct{})
	OnMain(func() {
		for i := range count {
			idx := i
			OnMain(func() {
				got = append(got, idx)
				if idx == count-1 {
					close(done)
				}
			})
		}
	})
	select {
	case <-done:
	case <-time.After(3 * time.Second):
		t.Fatal("FIFO OnMain tasks timed out")
	}
	if len(got) != count {
		t.Fatalf("got %d tasks, want %d", len(got), count)
	}
	for i, v := range got {
		if v != i {
			t.Fatalf("got[%d] = %d, want %d", i, v, i)
		}
	}

	const workers = 8
	const perWorker = 16
	var ran atomic.Int32
	var wg sync.WaitGroup
	wg.Add(workers)
	for range workers {
		go func() {
			defer wg.Done()
			for j := range perWorker {
				if j%2 == 0 {
					OnMain(func() { ran.Add(1) })
				} else {
					OnMainSync(func() { ran.Add(1) })
				}
			}
		}()
	}
	wg.Wait()
	// Flush any remaining async tasks.
	OnMainSync(func() {})
	if want := int32(workers * perWorker); ran.Load() != want {
		t.Fatalf("ran = %d, want %d", ran.Load(), want)
	}
}

func TestOnMainSyncInlineOnMainThread(t *testing.T) {
	defer holdMainLoop()()

	var inline bool
	done := make(chan struct{})
	OnMain(func() {
		OnMainSync(func() {
			inline = IsMainThread()
		})
		close(done)
	})
	select {
	case <-done:
	case <-time.After(3 * time.Second):
		t.Fatal("inline OnMainSync timed out")
	}
	if !inline {
		t.Fatal("inline OnMainSync did not run on the main thread")
	}
}
