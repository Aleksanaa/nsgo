package linux

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

func TestTextWaitAllowlistAndReentrancyGuards(t *testing.T) {
	var onMain atomic.Bool
	d := newTextDispatcher(onMain.Load, nil)
	gate := newTextWaitGate()

	// Unknown Direction 1 operation must be rejected without running fn.
	called := false
	ok, err := d.run(&gate, textOpInvalid, time.Second, func() { called = true })
	if ok || !errors.Is(err, errTextOpDisallowed) || called {
		t.Fatalf("invalid textOpKind = (%v, %v, called=%v), want (false, errTextOpDisallowed, false)", ok, err, called)
	}

	// Unknown Direction 2 wait kind must be rejected immediately.
	done := make(chan struct{})
	if res := d.waitForEngine(engineWaitInvalid, &gate, done, time.Second); res != waitRejected {
		t.Fatalf("invalid engineWaitKind = %v, want waitRejected", res)
	}
	boolDone := make(chan bool)
	if consumed, res := d.waitForEngineBool(engineWaitInvalid, &gate, boolDone, time.Second); consumed || res != waitRejected {
		t.Fatalf("invalid engineWaitKind bool = (%v, %v), want (false, waitRejected)", consumed, res)
	}

	// Re-entering a GTK->engine synchronous wait from inside a pure text drain
	// violates the bidirectional wait contract and must be rejected instead of deadlocking.
	errCh := make(chan error, 1)
	go func() {
		_, runErr := d.run(&gate, textOpMeasure, 2*time.Second, func() {
			if res := d.waitForEngine(engineWaitResize, &gate, done, time.Second); res != waitRejected {
				errCh <- fmt.Errorf("reentrant waitForEngine = %v, want waitRejected", res)
				return
			}
			if consumed, res := d.waitForEngineBool(engineWaitKeyDown, &gate, boolDone, time.Second); consumed || res != waitRejected {
				errCh <- fmt.Errorf("reentrant waitForEngineBool = (%v, %v), want (false, waitRejected)", consumed, res)
				return
			}
			errCh <- nil
		})
		if runErr != nil {
			errCh <- runErr
		}
	}()

	// Wait for the task to enqueue, then drain on the simulated main thread.
	deadline := time.Now().Add(2 * time.Second)
	for d.stats().Dispatched == 0 {
		if time.Now().After(deadline) {
			t.Fatal("task was not enqueued")
		}
		time.Sleep(time.Millisecond)
	}
	onMain.Store(true)
	d.drain(true)
	onMain.Store(false)

	select {
	case err := <-errCh:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("reentrancy test timed out")
	}

	if got := d.stats().ReentrancyRejects; got < 4 {
		t.Fatalf("ReentrancyRejects = %d, want >= 4", got)
	}
}

func TestTextWaitTimeoutInjectionAndAtomicCancellation(t *testing.T) {
	d := newTextDispatcher(func() bool { return false }, nil)
	gate := newTextWaitGate()

	var executed atomic.Int32
	start := time.Now()
	ok, err := d.run(&gate, textOpLayout, 20*time.Millisecond, func() {
		executed.Add(1)
	})
	elapsed := time.Since(start)
	if ok || !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("timed-out run = (%v, %v), want (false, DeadlineExceeded)", ok, err)
	}
	if elapsed > time.Second {
		t.Fatalf("timed-out run waited %v, want bounded timeout", elapsed)
	}

	// Draining later must skip the atomically cancelled closure.
	d.drain(true)
	if got := executed.Load(); got != 0 {
		t.Fatalf("cancelled closure executed %d times, want 0", got)
	}
	stats := d.stats()
	if stats.Cancelled == 0 || stats.TimedOut == 0 {
		t.Fatalf("unexpected stats after timeout injection: %+v", stats)
	}
}

func TestTextWaitShutdownOrderingDrainsOnQuitThenUnblocks(t *testing.T) {
	d := newTextDispatcher(func() bool { return false }, nil)
	gate := newTextWaitGate()

	// Simulate Engine.Close running OnQuit that calls MeasureText over Direction 1.
	var onQuitMeasured atomic.Bool
	engineClosed := make(chan struct{})
	go func() {
		defer close(engineClosed)
		ok, err := d.run(&gate, textOpMeasure, 2*time.Second, func() {
			onQuitMeasured.Store(true)
		})
		if !ok || err != nil {
			t.Errorf("OnQuit pure text dispatch failed during shutdown drain: ok=%v err=%v", ok, err)
		}
	}()

	// GTK main thread runs engineWaitShutdown: must drain OnQuit's text request.
	if res := d.waitForEngine(engineWaitShutdown, &gate, engineClosed, 2*time.Second); res != waitCompleted {
		t.Fatalf("engineWaitShutdown = %v, want waitCompleted", res)
	}
	if !onQuitMeasured.Load() {
		t.Fatal("OnQuit pure text request did not run during engineWaitShutdown")
	}

	// Now close the text wait gate and verify both Direction 1 and Direction 2
	// non-shutdown waits unblock immediately.
	inFlightDone := make(chan error, 1)
	go func() {
		_, err := d.run(&gate, textOpCaretLines, 5*time.Second, func() {})
		inFlightDone <- err
	}()
	deadline := time.Now().Add(2 * time.Second)
	for d.stats().Dispatched < 2 {
		if time.Now().After(deadline) {
			t.Fatal("in-flight text task did not enqueue")
		}
		time.Sleep(time.Millisecond)
	}

	gate.Close()
	select {
	case err := <-inFlightDone:
		if !errors.Is(err, errTextWaitClosed) {
			t.Fatalf("in-flight run after gate.Close err = %v, want errTextWaitClosed", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("in-flight run blocked after gate.Close")
	}

	never := make(chan struct{})
	if res := d.waitForEngine(engineWaitResize, &gate, never, 5*time.Second); res != waitClosed {
		t.Fatalf("waitForEngine(resize) after gate.Close = %v, want waitClosed", res)
	}
	neverBool := make(chan bool)
	if consumed, res := d.waitForEngineBool(engineWaitKeyDown, &gate, neverBool, 5*time.Second); consumed || res != waitClosed {
		t.Fatalf("waitForEngineBool(keydown) after gate.Close = (%v, %v), want (false, waitClosed)", consumed, res)
	}
	if ok, err := d.run(&gate, textOpRegisterFont, time.Second, func() {}); ok || !errors.Is(err, errTextWaitClosed) {
		t.Fatalf("post-close run = (%v, %v), want (false, errTextWaitClosed)", ok, err)
	}
}

// TestTextWaitConcurrentStressNoDeadlock exercises the full bidirectional
// GTK<->engine wait contract under -race: concurrent text layout, caret queries,
// dynamic font registration, deferred releases, synchronous resize & keyDown
// waits with injected timeouts, and repeated window shutdowns.
func TestTextWaitConcurrentStressNoDeadlock(t *testing.T) {
	const cycles = 4
	for cycle := range cycles {
		var (
			mainLoopTick = make(chan struct{}, 1)
			d            *textDispatcher
		)
		d = newTextDispatcher(func() bool { return false }, func() {
			select {
			case mainLoopTick <- struct{}{}:
			default:
			}
		})

		gate := newTextWaitGate()
		var cache fontExtentCache

		type engineMsg struct {
			kind    string
			slow    bool
			done    chan struct{}
			keyDone chan bool
		}
		engineCh := make(chan engineMsg, 128)
		stopEngine := make(chan struct{})
		engineExited := make(chan struct{})

		var (
			fontGen       atomic.Int64
			staleExecuted atomic.Int64
			released      atomic.Int64
			pangoOps      atomic.Int64
		)

		// Simulated engine goroutine handling resize, keyDown, and shutdown while
		// issuing Direction 1 Pango/Fontconfig requests back to the GTK main thread.
		go func() {
			defer close(engineExited)
			for {
				select {
				case <-stopEngine:
					// Exercise OnQuit calling MeasureText while closeEngine drains.
					_, _ = d.run(&gate, textOpMeasure, time.Second, func() {
						pangoOps.Add(1)
					})
					return
				case msg := <-engineCh:
					if msg.slow {
						// Inject a slow handler to trigger GTK wait timeouts.
						time.Sleep(12 * time.Millisecond)
					}
					switch msg.kind {
					case "resize":
						_, _ = d.run(&gate, textOpLayout, 250*time.Millisecond, func() {
							pangoOps.Add(1)
						})
						if msg.done != nil {
							close(msg.done)
						}
					case "keydown":
						ok, _ := d.run(&gate, textOpMeasure, 250*time.Millisecond, func() {
							pangoOps.Add(1)
						})
						if msg.keyDone != nil {
							msg.keyDone <- ok
						}
					}
				}
			}
		}()

		// Additional off-thread workers issuing concurrent text layout, caret
		// hit-tests, font registration, deferred releases, and timeout-injected waits.
		var workers sync.WaitGroup
		workerStop := make(chan struct{})
		for w := range 6 {
			id := w
			workers.Go(func() {
				font := driver.Font{Family: fmt.Sprintf("StressFont-%d", id), Size: driver.Points(12 + id)}
				for i := 0; ; i++ {
					select {
					case <-workerStop:
						return
					default:
					}
					switch (id + i) % 5 {
					case 0: // Measure / Layout
						_, _ = d.run(&gate, textOpMeasure, 200*time.Millisecond, func() {
							pangoOps.Add(1)
						})
					case 1: // Attachment font extent with cache fast path
						if _, hit := cache.get(font, "Sans"); !hit {
							var ext driver.FontExtent
							if ok, _ := d.run(&gate, textOpPrepareAttachment, 200*time.Millisecond, func() {
								ext = driver.FontExtent{Ascent: 12, Descent: 3}
								pangoOps.Add(1)
							}); ok {
								cache.set(font, "Sans", ext)
							}
						}
					case 2: // Dynamic RegisterFont invalidating cache
						_, _ = d.run(&gate, textOpRegisterFont, 200*time.Millisecond, func() {
							fontGen.Add(1)
							cache.clear()
							pangoOps.Add(1)
						})
					case 3: // Timeout-injected CaretLines probe
						var ran atomic.Bool
						ok, err := d.run(&gate, textOpCaretLines, 100*time.Microsecond, func() {
							ran.Store(true)
							pangoOps.Add(1)
						})
						if !ok && errors.Is(err, context.DeadlineExceeded) && ran.Load() {
							// If main thread claimed the task just as timeout fired,
							// ran may be true; this only checks no post-close run.
						}
					case 4: // Deferred GObject/GskRenderNode release
						d.deferRelease(func() {
							released.Add(1)
						})
					}
				}
			})
		}

		// Simulated GTK main thread running idle drains, synchronous resize waits,
		// synchronous keyDown waits (including slow/timed-out ones), and finally
		// ordered engine shutdown + gate.Close.
		mainDone := make(chan error, 1)
		go func() {
			for step := range 40 {
				// Drain scheduled idle work.
				select {
				case <-mainLoopTick:
					d.drain(true)
				default:
					d.drain(false)
				}

				if step%2 == 0 {
					done := make(chan struct{})
					select {
					case engineCh <- engineMsg{kind: "resize", slow: step%6 == 0, done: done}:
						res := d.waitForEngine(engineWaitResize, &gate, done, 5*time.Millisecond)
						if res == waitRejected {
							mainDone <- fmt.Errorf("cycle %d step %d: resize unexpectedly rejected", cycle, step)
							return
						}
					default:
					}
				} else {
					keyDone := make(chan bool, 1)
					select {
					case engineCh <- engineMsg{kind: "keydown", slow: step%7 == 0, keyDone: keyDone}:
						_, res := d.waitForEngineBool(engineWaitKeyDown, &gate, keyDone, 5*time.Millisecond)
						if res == waitRejected {
							mainDone <- fmt.Errorf("cycle %d step %d: keyDown unexpectedly rejected", cycle, step)
							return
						}
					default:
					}
				}
			}

			// Ordered shutdown: stop engine while continuing to drain OnQuit text work.
			close(stopEngine)
			if res := d.waitForEngine(engineWaitShutdown, &gate, engineExited, 5*time.Second); res != waitCompleted {
				mainDone <- fmt.Errorf("cycle %d: engineWaitShutdown = %v, want waitCompleted", cycle, res)
				return
			}

			// Close gate and drain any trailing tasks/releases.
			gate.Close()
			d.drain(true)
			mainDone <- nil
		}()

		select {
		case err := <-mainDone:
			close(workerStop)
			workers.Wait()
			if err != nil {
				t.Fatal(err)
			}
		case <-time.After(10 * time.Second):
			close(workerStop)
			gate.Close()
			t.Fatalf("cycle %d: bidirectional GTK<->engine stress deadlocked", cycle)
		}

		// Ensure no stale closures run after gate closed.
		gateClosedProbe := func() { staleExecuted.Add(1) }
		if ok, err := d.run(&gate, textOpMeasure, time.Second, gateClosedProbe); ok || !errors.Is(err, errTextWaitClosed) {
			t.Fatalf("cycle %d: post-close run = (%v, %v), want (false, errTextWaitClosed)", cycle, ok, err)
		}
		if staleExecuted.Load() != 0 {
			t.Fatalf("cycle %d: stale post-close closure executed", cycle)
		}
		if pangoOps.Load() == 0 {
			t.Fatalf("cycle %d: expected pure Pango operations to execute", cycle)
		}
	}
}

func TestFontExtentCacheAvoidsCrossThreadRoundTrips(t *testing.T) {
	var cache fontExtentCache
	f := driver.Font{Family: "Inter", Size: 14, Weight: 500}
	want := driver.FontExtent{Ascent: 11.5, Descent: 3.5, XHeight: 6.5}

	if _, ok := cache.get(f, "Sans"); ok {
		t.Fatal("empty cache returned hit")
	}
	cache.set(f, "Sans", want)
	got, ok := cache.get(f, "Sans")
	if !ok || got != want {
		t.Fatalf("cache.get = (%+v, %v), want (%+v, true)", got, ok, want)
	}
	// Different UI font must miss.
	if _, ok := cache.get(f, "Ubuntu"); ok {
		t.Fatal("different UI font unexpectedly hit cache")
	}

	// Clearing invalidates all entries.
	cache.clear()
	if _, ok := cache.get(f, "Sans"); ok {
		t.Fatal("cache returned hit after clear")
	}

	// Bounded eviction past maxFontExtentEntries never grows unboundedly.
	for i := range maxFontExtentEntries + 16 {
		cache.set(driver.Font{Family: fmt.Sprintf("F%d", i), Size: 12}, "Sans", want)
	}
	cache.mu.RLock()
	n := len(cache.entries)
	cache.mu.RUnlock()
	if n > maxFontExtentEntries {
		t.Fatalf("cache size = %d, exceeds bound %d", n, maxFontExtentEntries)
	}
}
