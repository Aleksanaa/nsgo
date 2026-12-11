package windows

import (
	"context"
	"sync"
	"testing"
	"time"
)

func TestDispatchKeyDownBoundedLifecycleAndTimeout(t *testing.T) {
	closed := make(chan struct{})

	// Normal fast completion returns consumed and winWaitCompleted.
	consumed, status := dispatchKeyDownBounded(closed, time.Second, func(ctx context.Context) (bool, error) {
		return true, nil
	})
	if !consumed || status != winWaitCompleted {
		t.Fatalf("fast dispatch = (%v, %v), want (true, winWaitCompleted)", consumed, status)
	}

	// Slow handler honours timeout and cancels ctx.
	start := time.Now()
	consumed, status = dispatchKeyDownBounded(closed, 25*time.Millisecond, func(ctx context.Context) (bool, error) {
		<-ctx.Done()
		return false, ctx.Err()
	})
	elapsed := time.Since(start)
	if consumed || status != winWaitTimedOut {
		t.Fatalf("timed-out dispatch = (%v, %v), want (false, winWaitTimedOut)", consumed, status)
	}
	if elapsed > time.Second {
		t.Fatalf("timed-out dispatch waited %v, want bounded timeout", elapsed)
	}

	// Closing the window channel mid-wait cancels ctx immediately.
	midClosed := make(chan struct{})
	started := make(chan struct{})
	go func() {
		<-started
		close(midClosed)
	}()
	start = time.Now()
	consumed, status = dispatchKeyDownBounded(midClosed, 5*time.Second, func(ctx context.Context) (bool, error) {
		close(started)
		<-ctx.Done()
		return false, ctx.Err()
	})
	if consumed || status != winWaitClosed {
		t.Fatalf("mid-close dispatch = (%v, %v), want (false, winWaitClosed)", consumed, status)
	}
	if time.Since(start) > time.Second {
		t.Fatalf("mid-close dispatch took too long: %v", time.Since(start))
	}

	// Already-closed window returns immediately without invoking dispatch.
	close(closed)
	called := false
	consumed, status = dispatchKeyDownBounded(closed, time.Second, func(ctx context.Context) (bool, error) {
		called = true
		return true, nil
	})
	if consumed || status != winWaitClosed || called {
		t.Fatalf("closed dispatch = (%v, %v, called=%v), want (false, winWaitClosed, false)", consumed, status, called)
	}
}

func TestWaitResizeBoundedLifecycleAndStress(t *testing.T) {
	closed := make(chan struct{})
	done := make(chan struct{})
	close(done)

	if got := waitResizeBounded(done, closed, time.Second); got != winWaitCompleted {
		t.Fatalf("completed resize = %v, want winWaitCompleted", got)
	}

	never := make(chan struct{})
	start := time.Now()
	if got := waitResizeBounded(never, closed, 20*time.Millisecond); got != winWaitTimedOut {
		t.Fatalf("timed-out resize = %v, want winWaitTimedOut", got)
	}
	if time.Since(start) > time.Second {
		t.Fatalf("timed-out resize waited %v", time.Since(start))
	}

	// Concurrent teardown during active waits must unblock every waiter cleanly.
	var wg sync.WaitGroup
	for range 8 {
		wg.Go(func() {
			got := waitResizeBounded(never, closed, 5*time.Second)
			if got != winWaitClosed {
				t.Errorf("concurrent resize during close = %v, want winWaitClosed", got)
			}
		})
	}
	time.Sleep(5 * time.Millisecond)
	close(closed)
	wg.Wait()
}

func TestSelectCandidateIMELayouts(t *testing.T) {
	const (
		enUS  uintptr = 0x04090409
		jaTSF uintptr = 0x04110411
		zhIMM uintptr = 0xe0080804
		koTSF uintptr = 0x04120412
	)
	layouts := []uintptr{enUS, jaTSF, zhIMM, koTSF, zhIMM}
	isIME := func(hkl uintptr) bool { return hkl == zhIMM }

	// Without preferred language: IMM layouts precede TSF CJK layouts, current is skipped, duplicates removed.
	got := selectCandidateIMELayouts(layouts, enUS, 0, isIME)
	want := []uintptr{zhIMM, jaTSF, koTSF}
	if len(got) != len(want) {
		t.Fatalf("selectCandidateIMELayouts(any) = %#x, want %#x", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("selectCandidateIMELayouts(any)[%d] = %#x, want %#x", i, got[i], want[i])
		}
	}

	// With preferred language: returns only matching layouts.
	for _, tc := range []struct {
		lang uint16
		want uintptr
	}{
		{langIDJapanese, jaTSF},
		{langIDChineseSimplified, zhIMM},
		{langIDKorean, koTSF},
	} {
		got := selectCandidateIMELayouts(layouts, enUS, tc.lang, isIME)
		if len(got) != 1 || got[0] != tc.want {
			t.Fatalf("selectCandidateIMELayouts(%#x) = %#x, want [%#x]", tc.lang, got, tc.want)
		}
	}
}
