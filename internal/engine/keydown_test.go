package engine

import (
	"context"
	"errors"
	"slices"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/internal/driver"
)

func findKeyDownNode(t *testing.T, p *recorder) driver.NodeID {
	t.Helper()
	var id driver.NodeID
	p.mu.Lock()
	for _, b := range p.batches {
		for _, it := range b.Items {
			if it.Kind == driver.ItemEvents && it.Events.Has(driver.EventKeyDown) {
				id = it.ID
			}
		}
	}
	p.mu.Unlock()
	if id == 0 {
		t.Fatal("no view hears key downs")
	}
	return id
}

func TestDispatchKeyDownContextCancellationSkipsLateExecution(t *testing.T) {
	p := &recorder{}
	var mu sync.Mutex
	var heard []string
	e := Start(p, func(cx *core.Scope) core.Node {
		return core.View{Focusable: func() bool { return true }, OnKeyDown: func(k core.KeyEvent) bool {
			mu.Lock()
			heard = append(heard, k.Key)
			mu.Unlock()
			return k.Key == "ok"
		}}
	}, Options{Size: driver.Size{Width: 100, Height: 100}})
	t.Cleanup(e.Close)
	e.Sync()
	id := findKeyDownNode(t, p)

	// Block the engine goroutine so subsequent keydowns stay queued.
	hold, held := make(chan struct{}), make(chan struct{})
	var releaseOnce sync.Once
	release := func() { releaseOnce.Do(func() { close(hold) }) }
	t.Cleanup(release)
	e.push(message{fn: func() { close(held); <-hold }})
	<-held

	// 1. Pre-cancelled context must never enqueue or execute.
	preCtx, preCancel := context.WithCancel(context.Background())
	preCancel()
	if consumed, err := e.DispatchKeyDownContext(preCtx, driver.Event{Kind: driver.EventKeyDown, ID: id, Text: "pre-cancelled"}); consumed || !errors.Is(err, context.Canceled) {
		t.Fatalf("pre-cancelled DispatchKeyDownContext = (%v, %v), want (false, Canceled)", consumed, err)
	}

	// 2. Timed-out queued keydown must return DeadlineExceeded promptly and never run later.
	start := time.Now()
	consumed, err := e.DispatchKeyDownTimeout(driver.Event{Kind: driver.EventKeyDown, ID: id, Text: "timed-out"}, 25*time.Millisecond)
	elapsed := time.Since(start)
	if consumed || !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("DispatchKeyDownTimeout = (%v, %v), want (false, DeadlineExceeded)", consumed, err)
	}
	if elapsed > 2*time.Second {
		t.Fatalf("DispatchKeyDownTimeout waited %v, want bounded timeout", elapsed)
	}

	// 3. Explicitly cancelled queued keydown must also be skipped.
	cancelCtx, cancel := context.WithCancel(context.Background())
	cancelDone := make(chan error, 1)
	go func() {
		_, err := e.DispatchKeyDownContext(cancelCtx, driver.Event{Kind: driver.EventKeyDown, ID: id, Text: "cancelled"})
		cancelDone <- err
	}()
	time.Sleep(15 * time.Millisecond)
	cancel()
	select {
	case err := <-cancelDone:
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("cancelled DispatchKeyDownContext err = %v, want Canceled", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("cancelled DispatchKeyDownContext did not unblock")
	}

	// Release the engine and send a live keydown that should execute.
	release()
	consumed, err = e.DispatchKeyDownTimeout(driver.Event{Kind: driver.EventKeyDown, ID: id, Text: "ok"}, 5*time.Second)
	if err != nil || !consumed {
		t.Fatalf("live DispatchKeyDownTimeout = (%v, %v), want (true, nil)", consumed, err)
	}
	e.Sync()

	mu.Lock()
	got := slices.Clone(heard)
	mu.Unlock()
	if !slices.Equal(got, []string{"ok"}) {
		t.Fatalf("handler executed %v, want only [ok] (cancelled keys must never execute late)", got)
	}

	stats := e.QueueStats()
	if stats.KeyDownCancelled < 3 {
		t.Fatalf("KeyDownCancelled = %d, want >= 3", stats.KeyDownCancelled)
	}
	if stats.KeyDownWait.Count < 3 || stats.KeyDownWait.Max <= 0 {
		t.Fatalf("KeyDownWait stats not recorded: %+v", stats.KeyDownWait)
	}
}

func TestDispatchKeyDownContextCancelledDuringSlowHandlerReturnsBounded(t *testing.T) {
	p := &recorder{}
	handlerEntered, handlerRelease := make(chan struct{}), make(chan struct{})
	var releaseOnce sync.Once
	release := func() { releaseOnce.Do(func() { close(handlerRelease) }) }
	t.Cleanup(release)

	e := Start(p, func(cx *core.Scope) core.Node {
		return core.View{Focusable: func() bool { return true }, OnKeyDown: func(k core.KeyEvent) bool {
			if k.Key == "slow" {
				close(handlerEntered)
				<-handlerRelease
			}
			return true
		}}
	}, Options{Size: driver.Size{Width: 100, Height: 100}})
	t.Cleanup(e.Close)
	e.Sync()
	id := findKeyDownNode(t, p)

	start := time.Now()
	consumed, err := e.DispatchKeyDownTimeout(driver.Event{Kind: driver.EventKeyDown, ID: id, Text: "slow"}, 30*time.Millisecond)
	elapsed := time.Since(start)
	if consumed || !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("DispatchKeyDownTimeout during slow handler = (%v, %v), want (false, DeadlineExceeded)", consumed, err)
	}
	if elapsed > 2*time.Second {
		t.Fatalf("DispatchKeyDownTimeout waited %v while slow handler was blocked", elapsed)
	}
	select {
	case <-handlerEntered:
	case <-time.After(2 * time.Second):
		t.Fatal("slow handler did not start")
	}
	release()
	e.Sync()
}

func TestDispatchKeyDownContextReturnsStoppedOnShutdown(t *testing.T) {
	p := &recorder{}
	e := Start(p, func(cx *core.Scope) core.Node {
		return core.View{Focusable: func() bool { return true }, OnKeyDown: func(k core.KeyEvent) bool {
			return true
		}}
	}, Options{Size: driver.Size{Width: 100, Height: 100}})
	e.Sync()
	id := findKeyDownNode(t, p)

	// Block engine, queue a keydown, then close engine while keydown is pending.
	hold, held := make(chan struct{}), make(chan struct{})
	e.push(message{fn: func() { close(held); <-hold }})
	<-held

	resCh := make(chan error, 1)
	go func() {
		_, err := e.DispatchKeyDownContext(context.Background(), driver.Event{Kind: driver.EventKeyDown, ID: id, Text: "during-stop"})
		resCh <- err
	}()
	time.Sleep(15 * time.Millisecond)

	closed := make(chan struct{})
	go func() {
		e.Close()
		close(closed)
	}()
	close(hold)

	select {
	case err := <-resCh:
		// Depending on scheduling, the keydown either completed right before shutdown
		// or aborted with ErrEngineStopped; it must never deadlock.
		if err != nil && !errors.Is(err, ErrEngineStopped) {
			t.Fatalf("unexpected error during shutdown: %v", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("DispatchKeyDownContext deadlocked on shutdown")
	}
	<-closed

	// Calling after shutdown must immediately return ErrEngineStopped (and false for DispatchKeyDown).
	if consumed, err := e.DispatchKeyDownContext(context.Background(), driver.Event{Kind: driver.EventKeyDown, ID: id, Text: "after-stop"}); consumed || !errors.Is(err, ErrEngineStopped) {
		t.Fatalf("post-stop DispatchKeyDownContext = (%v, %v), want (false, ErrEngineStopped)", consumed, err)
	}
	if e.DispatchKeyDown(driver.Event{Kind: driver.EventKeyDown, ID: id, Text: "after-stop"}) {
		t.Fatal("post-stop DispatchKeyDown returned true")
	}
}

func TestDispatchKeyDownContextStress(t *testing.T) {
	p := &recorder{}
	var scope *core.Scope
	var mu sync.Mutex
	executed := make(map[string]int)
	var slowCount atomic.Int32

	e := Start(p, func(cx *core.Scope) core.Node {
		scope = cx
		return core.View{Focusable: func() bool { return true }, OnKeyDown: func(k core.KeyEvent) bool {
			if k.Key == "slow-key" {
				slowCount.Add(1)
				time.Sleep(2 * time.Millisecond)
			}
			mu.Lock()
			executed[k.Key]++
			mu.Unlock()
			return true
		}}
	}, Options{
		Size: driver.Size{Width: 100, Height: 100},
		Queue: QueueOptions{
			MaxBatchMessages: 32,
		},
	})
	e.Sync()
	id := findKeyDownNode(t, p)

	var wg sync.WaitGroup
	// Producer 1: slow Post backlog competing for engine time.
	wg.Add(1)
	go func() {
		defer wg.Done()
		for i := range 30 {
			idx := i
			scope.Post(func() {
				if idx%3 == 0 {
					time.Sleep(2 * time.Millisecond)
				}
			})
		}
	}()

	// Producer 2: bounded keydowns with tight timeouts (many will time out and must be skipped if queued).
	var cancelledKeys sync.Map
	wg.Add(1)
	go func() {
		defer wg.Done()
		for i := range 40 {
			key := "tight-" + string(rune('A'+i%26)) + string(rune('0'+i/26))
			// Queue a brief hold right before a few keys to guarantee in-queue cancellation.
			if i%5 == 0 {
				e.push(message{fn: func() { time.Sleep(4 * time.Millisecond) }})
			}
			consumed, err := e.DispatchKeyDownTimeout(driver.Event{Kind: driver.EventKeyDown, ID: id, Text: key}, 500*time.Microsecond)
			if errors.Is(err, context.DeadlineExceeded) {
				if consumed {
					t.Errorf("timed-out key %q returned consumed=true", key)
				}
			} else if err == nil && !consumed {
				t.Errorf("live key %q returned consumed=false", key)
			}
		}
	}()

	// Producer 3: keydowns that cancel strictly while queued behind an explicit barrier.
	wg.Add(1)
	go func() {
		defer wg.Done()
		for i := range 10 {
			key := "must-skip-" + string(rune('0'+i))
			hold, held := make(chan struct{}), make(chan struct{})
			e.push(message{fn: func() { close(held); <-hold }})
			select {
			case <-held:
			case <-e.exited:
				return
			}
			_, err := e.DispatchKeyDownTimeout(driver.Event{Kind: driver.EventKeyDown, ID: id, Text: key}, 5*time.Millisecond)
			if errors.Is(err, context.DeadlineExceeded) {
				cancelledKeys.Store(key, true)
			}
			close(hold)
		}
	}()

	// Producer 4: normal synchronous & async keydowns.
	wg.Add(1)
	go func() {
		defer wg.Done()
		for i := range 20 {
			if i%2 == 0 {
				_, _ = e.DispatchKeyDownTimeout(driver.Event{Kind: driver.EventKeyDown, ID: id, Text: "slow-key"}, 5*time.Second)
			} else {
				ch := e.DispatchKeyDownAsync(driver.Event{Kind: driver.EventKeyDown, ID: id, Text: "async-key"})
				<-ch
			}
		}
	}()

	wg.Wait()
	e.Sync()

	// Verify ZERO late execution of keys cancelled while queued!
	mu.Lock()
	cancelledKeys.Range(func(k, _ any) bool {
		key := k.(string)
		if count := executed[key]; count != 0 {
			t.Errorf("queued-cancelled key %q was executed late %d time(s)", key, count)
		}
		return true
	})
	mu.Unlock()

	stats := e.QueueStats()
	if stats.KeyDownWait.Count == 0 {
		t.Fatalf("expected measurable KeyDownWait samples, got %+v", stats.KeyDownWait)
	}
	if stats.KeyDownWait.P50 < 0 || stats.KeyDownWait.P95 < stats.KeyDownWait.P50 || stats.KeyDownWait.P99 < stats.KeyDownWait.P95 || stats.KeyDownWait.Max < stats.KeyDownWait.P99 {
		t.Fatalf("invalid KeyDownWait percentiles: %+v", stats.KeyDownWait)
	}
	if stats.KeyDownCancelled == 0 {
		t.Fatalf("expected KeyDownCancelled > 0 under tight timeout stress, got %+v", stats)
	}

	e.Close()
}
