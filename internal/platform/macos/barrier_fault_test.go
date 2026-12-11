//go:build darwin && !ios

package macos

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/ebitengine/purego/objc"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/engine"
	"github.com/nsgo-dev/nsgo/internal/platform/apple"
)

var (
	_ engine.EngineBinder             = (*surface)(nil)
	_ engine.BarrierReporter          = (*surface)(nil)
	_ engine.SequencedMounter         = (*surface)(nil)
	_ engine.SequencedFallibleMounter = (*surface)(nil)
)

// pumpUntil runs fn on a background goroutine while pumping AppKit's main run
// loop on the main thread (TestMain serves mainCalls rather than NSApp.run)
// until fn returns or timeout elapses.
func pumpUntil(t *testing.T, timeout time.Duration, fn func(ctx context.Context) error) error {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	done := make(chan error, 1)
	go func() {
		done <- fn(ctx)
	}()
	deadline := time.Now().Add(timeout)
	for {
		select {
		case err := <-done:
			return err
		default:
		}
		if time.Now().After(deadline) {
			return context.DeadlineExceeded
		}
		onMain(func() {
			pool := objc.ID(apple.Class("NSAutoreleasePool")).Send(selNew)
			defer pool.Send(sel("drain"))
			until := objc.ID(apple.Class("NSDate")).Send(sel("dateWithTimeIntervalSinceNow:"), 0.01)
			objc.ID(apple.Class("NSRunLoop")).Send(sel("mainRunLoop")).Send(sel("runUntilDate:"), until)
		})
	}
}

func TestMacOSWaitAppliedAndPresented(t *testing.T) {
	var s *surface
	var scope *core.Scope
	var label *core.Signal[string]
	var win objc.ID

	onMain(func() {
		loadAppKit()
		pool := objc.ID(apple.Class("NSAutoreleasePool")).Send(selNew)
		defer pool.Send(sel("drain"))

		win = objc.ID(classWindow).Send(selAlloc).Send(sel("initWithContentRect:styleMask:backing:defer:"),
			apple.Rect(0, 0, 240, 140), uint(styleTitled|styleClosable), uint(2), false)
		win.Send(sel("setReleasedWhenClosed:"), false)
		win.Send(sel("setAnimationBehavior:"), animationBehaviorNone)

		s = newSurface(Options{Width: 240, Height: 140}, false)
		s.window = win
		win.Send(sel("setContentView:"), s.native)
		s.engine = engine.Start(s, func(cx *core.Scope) core.Node {
			scope = cx
			label = core.NewSignal(cx, "initial-macos")
			return core.Text{ContentFunc: label.Get}
		}, engine.Options{Size: driver.Size{Width: 240, Height: 140}})
	})
	defer onMain(func() {
		if s != nil {
			s.destroy()
		}
	})

	if err := pumpUntil(t, 5*time.Second, func(ctx context.Context) error {
		return s.surfaceEngine().WaitApplied(ctx, 0)
	}); err != nil {
		t.Fatalf("initial WaitApplied = %v, want nil", err)
	}
	if err := pumpUntil(t, 5*time.Second, func(ctx context.Context) error {
		return s.surfaceEngine().WaitPresented(ctx, 0)
	}); err != nil {
		t.Fatalf("initial WaitPresented = %v, want nil", err)
	}

	// Mutate reactive state and verify both WaitApplied and WaitPresented
	// complete promptly after native AppKit application and CATransaction commit.
	scope.Post(func() { label.Set("updated-macos") })
	if err := pumpUntil(t, 5*time.Second, func(ctx context.Context) error {
		return s.surfaceEngine().WaitApplied(ctx, 0)
	}); err != nil {
		t.Fatalf("post-update WaitApplied = %v, want nil", err)
	}
	if err := pumpUntil(t, 5*time.Second, func(ctx context.Context) error {
		return s.surfaceEngine().WaitPresented(ctx, 0)
	}); err != nil {
		t.Fatalf("post-update WaitPresented = %v, want nil", err)
	}

	var gotText string
	onMain(func() {
		for _, v := range s.views {
			if v != nil && v.plain != "" {
				gotText = v.plain
			}
		}
	})
	if gotText != "updated-macos" {
		t.Fatalf("native view text after WaitPresented = %q, want %q", gotText, "updated-macos")
	}
}

func TestMacOSRecoverableMountFaultIsolatesSingleWindow(t *testing.T) {
	errorsSeen := make(chan error, 8)
	var owner *surface
	var scope *core.Scope
	var label *core.Signal[string]

	onMain(func() {
		loadAppKit()
		pool := objc.ID(apple.Class("NSAutoreleasePool")).Send(selNew)
		defer pool.Send(sel("drain"))

		owner = newSurface(Options{Title: "FaultTest"}, false)
		owner.engine = engine.Start(owner, core.AppRoot(func(cx *core.Scope) {
			scope = cx
			label = core.NewSignal(cx, "both-alive")
			view := func(*core.Scope) core.Node { return core.Text{ContentFunc: label.Get} }
			cx.SetMainView(view)
			cx.OpenWindow(core.WindowOptions{Title: "Sibling", Width: 220, Height: 120, Hidden: true}, view)
		}), engine.Options{
			CheckCommits: true,
			Windows:      &core.WindowOptions{Title: "Main", Width: 220, Height: 120, Hidden: true},
			Host: engine.HostOptions{
				Channel: engine.NewHost(),
				OnError: func(err error) { errorsSeen <- err },
			},
		})
	})
	defer onMain(func() {
		for s := range surfaces {
			if s.windowOwner == owner {
				s.destroy()
			}
		}
		if owner != nil {
			owner.destroy()
		}
	})

	// Pump the main run loop until both windows are opened and attached.
	var winA, winB *surface
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		onMain(func() {
			pool := objc.ID(apple.Class("NSAutoreleasePool")).Send(selNew)
			defer pool.Send(sel("drain"))
			until := objc.ID(apple.Class("NSDate")).Send(sel("dateWithTimeIntervalSinceNow:"), 0.01)
			objc.ID(apple.Class("NSRunLoop")).Send(sel("mainRunLoop")).Send(sel("runUntilDate:"), until)
			for s := range surfaces {
				if s.windowOwner != owner || s.id == 0 {
					continue
				}
				if winA == nil || s.id < winA.id {
					if winA != nil && winA.id != s.id {
						winB = winA
					}
					winA = s
				} else if s.id != winA.id {
					winB = s
				}
			}
		})
		if winA != nil && winB != nil {
			break
		}
	}
	if winA == nil || winB == nil {
		t.Fatalf("expected two opened macOS windows, got winA=%v winB=%v", winA, winB)
	}

	if err := pumpUntil(t, 5*time.Second, func(ctx context.Context) error {
		return owner.surfaceEngine().WaitPresented(ctx, winA.id)
	}); err != nil {
		t.Fatalf("winA initial WaitPresented = %v", err)
	}
	if err := pumpUntil(t, 5*time.Second, func(ctx context.Context) error {
		return owner.surfaceEngine().WaitPresented(ctx, winB.id)
	}); err != nil {
		t.Fatalf("winB initial WaitPresented = %v", err)
	}

	// Simulate a lost native NSWindow on winA while winB remains healthy.
	var detachedWin objc.ID
	onMain(func() {
		detachedWin = winA.window
		winA.window = 0
	})
	defer onMain(func() {
		if detachedWin != 0 {
			detachedWin.Send(sel("close"))
			detachedWin.Send(selRelease)
		}
	})

	// Trigger a commit: winA reports a recoverable SurfaceFault and isolates,
	// while winB keeps running and presents the new state.
	scope.Post(func() { label.Set("sibling-survives") })

	if err := pumpUntil(t, 5*time.Second, func(ctx context.Context) error {
		select {
		case err := <-errorsSeen:
			var sf *engine.SurfaceFault
			if !errors.As(err, &sf) || sf.Surface != winA.id {
				return errors.New("unexpected OnError: " + err.Error())
			}
			return nil
		case <-ctx.Done():
			return ctx.Err()
		}
	}); err != nil {
		t.Fatalf("SurfaceFault on OnError: %v", err)
	}

	if err := pumpUntil(t, 5*time.Second, func(ctx context.Context) error {
		return owner.surfaceEngine().WaitApplied(ctx, winA.id)
	}); !errors.Is(err, engine.ErrSurfaceClosed) {
		t.Fatalf("winA WaitApplied after fault = %v, want ErrSurfaceClosed", err)
	}
	if err := pumpUntil(t, 5*time.Second, func(ctx context.Context) error {
		return owner.surfaceEngine().WaitApplied(ctx, winB.id)
	}); err != nil {
		t.Fatalf("winB WaitApplied after peer fault = %v, want nil", err)
	}
	if err := pumpUntil(t, 5*time.Second, func(ctx context.Context) error {
		return owner.surfaceEngine().WaitPresented(ctx, winB.id)
	}); err != nil {
		t.Fatalf("winB WaitPresented after peer fault = %v, want nil", err)
	}

	// Verify a subsequent update still reaches and presents on winB, while winA stays closed.
	scope.Post(func() { label.Set("sibling-still-updating") })
	if err := pumpUntil(t, 5*time.Second, func(ctx context.Context) error {
		return owner.surfaceEngine().WaitPresented(ctx, winB.id)
	}); err != nil {
		t.Fatalf("winB second WaitPresented = %v, want nil", err)
	}

	var winAClosed, winBClosed bool
	var winBText string
	onMain(func() {
		winAClosed = winA.closed
		winBClosed = winB.closed
		for _, v := range winB.views {
			if v != nil && v.plain != "" {
				winBText = v.plain
			}
		}
	})
	if !winAClosed {
		t.Fatal("failing surface winA was not destroyed/closed")
	}
	if winBClosed {
		t.Fatal("sibling surface winB was erroneously closed")
	}
	if winBText != "sibling-still-updating" {
		t.Fatalf("winB native text = %q, want %q", winBText, "sibling-still-updating")
	}
}
