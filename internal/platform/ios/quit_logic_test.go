package ios

import (
	"sync"
	"sync/atomic"
	"testing"
)

func TestQuitLifecycleBackgroundForegroundRearms(t *testing.T) {
	var q quitLifecycle
	var hides int
	hide := func() { hides++ }

	// First background transition runs OnQuit once.
	if !q.enterBackground(hide) {
		t.Fatal("first enterBackground returned false, want true")
	}
	if hides != 1 {
		t.Fatalf("hides = %d, want 1", hides)
	}

	// Duplicate background signal (e.g. notification after sceneDidEnterBackground:)
	// while still in the background must not double-run OnQuit.
	if q.enterBackground(hide) {
		t.Fatal("duplicate enterBackground returned true, want false")
	}
	if hides != 1 {
		t.Fatalf("hides after duplicate background = %d, want 1", hides)
	}

	// Returning to foreground re-arms background quit handling.
	q.enterForeground()
	if !q.enterBackground(hide) {
		t.Fatal("second enterBackground after foreground returned false, want true")
	}
	if hides != 2 {
		t.Fatalf("hides after second background = %d, want 2", hides)
	}
}

func TestQuitLifecycleTerminateSkipsDoubleRunAfterBackground(t *testing.T) {
	t.Run("background then terminate", func(t *testing.T) {
		var q quitLifecycle
		var hides, closeNormal, closeAfterHide int
		q.enterBackground(func() { hides++ })
		q.terminate(
			func() { closeNormal++ },
			func() { closeAfterHide++ },
		)
		if hides != 1 || closeNormal != 0 || closeAfterHide != 1 {
			t.Fatalf("got hides=%d closeNormal=%d closeAfterHide=%d, want 1, 0, 1", hides, closeNormal, closeAfterHide)
		}
	})

	t.Run("foreground terminate runs normal close", func(t *testing.T) {
		var q quitLifecycle
		var closeNormal, closeAfterHide int
		q.terminate(
			func() { closeNormal++ },
			func() { closeAfterHide++ },
		)
		if closeNormal != 1 || closeAfterHide != 0 {
			t.Fatalf("got closeNormal=%d closeAfterHide=%d, want 1, 0", closeNormal, closeAfterHide)
		}
	})

	t.Run("background then foreground then terminate runs normal close", func(t *testing.T) {
		var q quitLifecycle
		var hides, closeNormal, closeAfterHide int
		q.enterBackground(func() { hides++ })
		q.enterForeground()
		q.terminate(
			func() { closeNormal++ },
			func() { closeAfterHide++ },
		)
		if hides != 1 || closeNormal != 1 || closeAfterHide != 0 {
			t.Fatalf("got hides=%d closeNormal=%d closeAfterHide=%d, want 1, 1, 0", hides, closeNormal, closeAfterHide)
		}
	})
}

func TestQuitLifecycleConcurrentSafety(t *testing.T) {
	var q quitLifecycle
	var hides atomic.Int32
	var wg sync.WaitGroup
	for range 8 {
		wg.Go(func() {
			for range 64 {
				q.enterBackground(func() { hides.Add(1) })
				q.enterForeground()
			}
		})
	}
	wg.Wait()
	if hides.Load() == 0 {
		t.Fatal("expected at least one hide run")
	}
}
