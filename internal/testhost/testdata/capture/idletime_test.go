package capture_test

import (
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/desktop"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

func TestDesktopIdleTime(t *testing.T) {
	target := nsgotest.Target()
	if target != "" && target != "macos" && target != "windows" && target != "linux" {
		t.Skip("desktop idle time")
	}
	type sample struct {
		d              time.Duration
		available, can bool
	}
	reading := make(chan sample, 1)
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		desktop.IdleTime(cx, func(d time.Duration, available bool) {
			reading <- sample{d, available, core.Untracked(cx, func() bool { return desktop.CanReadIdleTime(cx) })}
		})
		return core.Text{Content: "Idle time"}
	})
	// Linux asks a bus service off the main thread, so the answer can take a few frames.
	app.WaitUntil(5*time.Second, func() bool { return len(reading) > 0 })
	select {
	case got := <-reading:
		if got.available != got.can {
			t.Errorf("IdleTime available = %v, CanReadIdleTime = %v", got.available, got.can)
		}
		if (target == "macos" || target == "windows") && !got.available {
			t.Error("the idle time was unavailable on a desktop that always offers it")
		}
		if target == "" && got.available {
			t.Error("the headless platform answered an idle time no test set")
		}
		if got.d < 0 || !got.available && got.d != 0 {
			t.Errorf("idle time %v (available = %v)", got.d, got.available)
		}
	default:
		t.Fatal("the idle time query did not answer")
	}
}
