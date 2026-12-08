//go:build darwin && !ios

package macos

import (
	"math"
	"testing"
	"time"

	"github.com/ebitengine/purego/objc"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/engine"
	"github.com/nsgo-dev/nsgo/internal/platform/apple"
)

func TestCancelPanClearsPendingAndCancelsActive(t *testing.T) {
	events := make(chan core.PanEvent, 4)
	mounted := make(chan struct{}, 1)
	var (
		window objc.ID
		s      *surface
	)
	onMain(func() {
		loadAppKit()
		pool := objc.ID(apple.Class("NSAutoreleasePool")).Send(selNew)
		defer pool.Send(sel("drain"))

		window = objc.ID(classWindow).Send(selAlloc).Send(sel("initWithContentRect:styleMask:backing:defer:"),
			apple.Rect(0, 0, 200, 100), uint(0), uint(2), false)
		window.Send(sel("setReleasedWhenClosed:"), false)
		s = newSurface(Options{Width: 200, Height: 100}, false)
		s.window = window
		window.Send(sel("setContentView:"), s.native)
		s.engine = engine.Start(s, func(cx *core.Scope) core.Node {
			select {
			case mounted <- struct{}{}:
			default:
			}
			return core.View{
				Style: core.Style{Width: core.Pt(200), Height: core.Pt(100)},
				OnPan: func(e core.PanEvent) { events <- e },
			}
		}, engine.Options{})
		s.engine.Resize(driver.Size{Width: 200, Height: 100}, driver.Geometry{})
	})
	defer onMain(func() {
		pool := objc.ID(apple.Class("NSAutoreleasePool")).Send(selNew)
		defer pool.Send(sel("drain"))
		s.close()
		delete(views, s.native)
		s.native.Send(selRelease)
		window.Send(sel("close"))
		window.Send(selRelease)
	})

	select {
	case <-mounted:
	case <-time.After(2 * time.Second):
		t.Fatal("timed out waiting for root view mount")
	}

	onMain(func() {
		v := &view{
			id:      2,
			native:  s.native,
			surface: s,
			events:  1 << driver.EventPan,
		}

		// Inactive pan should clear silently without emitting GestureCancelled.
		s.pan = &panTrack{view: v, start: apple.CGPoint{X: 20, Y: 40}, active: false}
		s.cancelPan()
		if s.pan != nil {
			t.Fatal("cancelPan did not clear inactive panTrack")
		}
		select {
		case ev := <-events:
			t.Fatalf("unexpected event for inactive pan cancel: %+v", ev)
		default:
		}

		// Active pan should clear and emit GestureCancelled with the last translation and screen position.
		s.pan = &panTrack{
			view:      v,
			start:     apple.CGPoint{X: 20, Y: 40},
			active:    true,
			at:        driver.Point{X: 35, Y: 12},
			screen:    driver.Point{X: 235, Y: 172},
			hasScreen: true,
		}
		s.cancelPan()
		if s.pan != nil {
			t.Fatal("cancelPan did not clear active panTrack")
		}
	})

	select {
	case ev := <-events:
		if ev.Phase != core.GestureCancelled {
			t.Fatalf("cancel phase = %v, want GestureCancelled", ev.Phase)
		}
		if ev.Translation != (core.Point{X: 35, Y: 12}) {
			t.Fatalf("cancel translation = %+v, want {35 12}", ev.Translation)
		}
		if ev.ScreenPosition != (core.Point{X: 235, Y: 172}) {
			t.Fatalf("cancel screen position = %+v, want {235 172}", ev.ScreenPosition)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("timed out waiting for GestureCancelled pan event")
	}
}

func TestPanScreenPositionDragsPanel(t *testing.T) {
	cgAPI := eventCG()
	if cgAPI == nil || cgAPI.mouse == nil {
		t.Skip("CoreGraphics mouse event API unavailable")
	}
	onMain(func() {
		loadAppKit()
		pool := objc.ID(apple.Class("NSAutoreleasePool")).Send(selNew)
		defer pool.Send(sel("drain"))

		infos := displays()
		if len(infos) == 0 {
			t.Skip("no native display")
		}
		vis := infos[0].VisibleFrame
		startOrigin := driver.Point{X: vis.Origin.X + 80, Y: vis.Origin.Y + 80}

		var (
			startFrame  core.WindowFrame
			startScreen core.Point
			seen        []core.PanEvent
		)
		owner := newSurface(Options{Width: 320, Height: 200}, false)
		owner.engine = engine.Start(owner, core.AppRoot(func(cx *core.Scope) {
			cx.SetShutdownMode(core.ShutdownOnExplicit)
			cx.OpenPanel(core.PanelOptions{Width: 200, Height: 100, Transparent: true, NoActivate: true}, func(pcx *core.Scope) core.Node {
				return core.View{
					TestID: "grip",
					Style:  core.Style{FlexGrow: 1, Background: core.RGB(0x2060d0)},
					OnPan: func(e core.PanEvent) {
						seen = append(seen, e)
						switch e.Phase {
						case core.GestureBegan:
							startFrame = pcx.Env().WindowFrame()
							startScreen = e.ScreenPosition
						case core.GestureChanged, core.GestureEnded:
							pcx.SetWindowFrame(core.WindowFrame{
								X:    startFrame.X + (e.ScreenPosition.X - startScreen.X),
								Y:    startFrame.Y + (e.ScreenPosition.Y - startScreen.Y),
								Move: true,
							})
						}
					},
				}
			})
		}), engine.Options{Size: driver.Size{Width: 320, Height: 200}, Environment: owner.environment(), Windows: &engine.WindowOptions{Width: 320, Height: 200}})
		defer owner.destroy()

		var panel *surface
		defer func() {
			if panel != nil {
				panel.destroy()
			}
		}()
		if !panelTestPump(func() bool {
			for s := range surfaces {
				if s.windowOwner == owner && s.kind == driver.SurfacePanel {
					panel = s
					return int(s.root) < len(s.views) && s.views[s.root] != nil && s.views[s.root].framed
				}
			}
			return false
		}, 3*time.Second) {
			t.Fatal("the app's native panel did not lay out")
		}

		panel.setWindowFrame(driver.WindowFrame{X: startOrigin.X, Y: startOrigin.Y, Move: true, Width: 200, Height: 100})
		panel.refresh()
		if !panelTestPump(func() bool {
			f := panel.windowFrame()
			return math.Abs(float64(f.X-startOrigin.X)) < 0.5 && math.Abs(float64(f.Y-startOrigin.Y)) < 0.5
		}, 2*time.Second) {
			t.Fatalf("panel did not settle at startOrigin %+v (got %+v)", startOrigin, panel.windowFrame())
		}

		var grip *view
		for _, v := range panel.views {
			if v != nil && v.events.Has(driver.EventPan) {
				grip = v
				break
			}
		}
		if grip == nil {
			t.Fatal("no pan-listening view mounted on panel")
		}

		makeCGMouse := func(cgType uint32, screenPt driver.Point) objc.ID {
			cg := cgAPI.mouse(0, cgType, apple.CGPoint{X: float64(screenPt.X), Y: float64(screenPt.Y)}, 0)
			defer apple.Release(cg)
			return objc.ID(apple.Class("NSEvent")).Send(sel("eventWithCGEvent:"), cg)
		}

		downAt := driver.Point{X: startOrigin.X + 40, Y: startOrigin.Y + 30}
		beganAt := driver.Point{X: downAt.X + 12, Y: downAt.Y + 6}
		move1 := driver.Point{X: beganAt.X + 35, Y: beganAt.Y + 20}
		move2 := driver.Point{X: beganAt.X + 75, Y: beganAt.Y - 15}
		endAt := driver.Point{X: beganAt.X + 90, Y: beganAt.Y + 25}

		// Down at start, drag past PanActivation threshold to begin pan.
		downEv := makeCGMouse(1, downAt) // kCGEventLeftMouseDown
		panel.startPan(grip.native, downEv)

		beganEv := makeCGMouse(6, beganAt) // kCGEventLeftMouseDragged
		mouseDragged(grip.native, sel("mouseDragged:"), beganEv)
		if !panelTestPump(func() bool { return len(seen) >= 1 }, 2*time.Second) {
			t.Fatal("did not receive GestureBegan")
		}
		if seen[0].Phase != core.GestureBegan ||
			math.Abs(float64(seen[0].ScreenPosition.X-beganAt.X)) > 0.5 ||
			math.Abs(float64(seen[0].ScreenPosition.Y-beganAt.Y)) > 0.5 {
			t.Fatalf("began = %+v, want ScreenPosition %+v", seen[0], beganAt)
		}

		// Move 1: create move2's CGEvent BEFORE move1 repositions the panel,
		// simulating an event already queued when SetWindowFrame runs.
		queuedMove2 := makeCGMouse(6, move2)
		mouseDragged(grip.native, sel("mouseDragged:"), makeCGMouse(6, move1))
		want1 := driver.Point{X: startOrigin.X + (move1.X - beganAt.X), Y: startOrigin.Y + (move1.Y - beganAt.Y)}
		if !panelTestPump(func() bool {
			f := panel.windowFrame()
			return math.Abs(float64(f.X-want1.X)) < 0.5 && math.Abs(float64(f.Y-want1.Y)) < 0.5
		}, 2*time.Second) {
			t.Fatalf("after move1 panel frame = %+v, want origin %+v", panel.windowFrame(), want1)
		}

		// Move 2: panel should follow without oscillating from window-local drift.
		mouseDragged(grip.native, sel("mouseDragged:"), queuedMove2)
		want2 := driver.Point{X: startOrigin.X + (move2.X - beganAt.X), Y: startOrigin.Y + (move2.Y - beganAt.Y)}
		if !panelTestPump(func() bool {
			f := panel.windowFrame()
			return math.Abs(float64(f.X-want2.X)) < 0.5 && math.Abs(float64(f.Y-want2.Y)) < 0.5
		}, 2*time.Second) {
			t.Fatalf("after move2 panel frame = %+v, want origin %+v", panel.windowFrame(), want2)
		}

		// End drag at endAt.
		if !panel.endPan(makeCGMouse(2, endAt)) { // kCGEventLeftMouseUp
			t.Fatal("endPan returned false for active pan")
		}
		wantEnd := driver.Point{X: startOrigin.X + (endAt.X - beganAt.X), Y: startOrigin.Y + (endAt.Y - beganAt.Y)}
		if !panelTestPump(func() bool {
			f := panel.windowFrame()
			return math.Abs(float64(f.X-wantEnd.X)) < 0.5 && math.Abs(float64(f.Y-wantEnd.Y)) < 0.5
		}, 2*time.Second) {
			t.Fatalf("after endPan panel frame = %+v, want origin %+v", panel.windowFrame(), wantEnd)
		}

		// Verify synthetic NSEvent fallback without CGEvent uses convertPointToScreen.
		winNum := objc.Send[int](panel.window, sel("windowNumber"))
		nsEv := objc.ID(apple.Class("NSEvent")).Send(
			sel("mouseEventWithType:location:modifierFlags:timestamp:windowNumber:context:eventNumber:clickCount:pressure:"),
			uint(6), apple.CGPoint{X: 25, Y: 40}, uint(0), 0.0, winNum, objc.ID(0), 0, 1, float32(1),
		)
		gotPt, ok := panel.eventScreenPoint(nsEv, apple.CGPoint{X: 25, Y: 40})
		wantFallback, wantOK := panel.screenPoint(apple.CGPoint{X: 25, Y: 40})
		if !ok || !wantOK || math.Abs(float64(gotPt.X-wantFallback.X)) > 0.5 || math.Abs(float64(gotPt.Y-wantFallback.Y)) > 0.5 {
			t.Fatalf("synthetic NSEvent screenPoint = (%+v, %v), want (%+v, %v)", gotPt, ok, wantFallback, wantOK)
		}
	})
}
