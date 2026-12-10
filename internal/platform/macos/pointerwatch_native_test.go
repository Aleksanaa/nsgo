//go:build darwin && !ios

package macos

import (
	"context"
	"math"
	"os"
	"os/exec"
	"testing"
	"time"

	"github.com/ebitengine/purego/objc"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/apple"
)

// TestPointerWatchScreenPointWithKeyPanelNative verifies that macEventScreenPoint
// and WatchPointer report desktop screen coordinates (matching CursorPoint) when
// a non-activating panel is the key window while the app runs with HideDock, as
// well as for window-associated events arriving right after the panel hides (#3788).
func TestPointerWatchScreenPointWithKeyPanelNative(t *testing.T) {
	if os.Getenv("NSGO_TEST_POINTER_WATCH_PROCESS") != t.Name() {
		ctx, cancel := context.WithTimeout(t.Context(), 30*time.Second)
		defer cancel()
		cmd := exec.CommandContext(ctx, os.Args[0], "-test.run=^"+t.Name()+"$", "-test.v")
		cmd.Env = append(os.Environ(), "NSGO_TEST_POINTER_WATCH_PROCESS="+t.Name(), "HOME="+t.TempDir())
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("%v\n%s", err, out)
		}
		return
	}

	var (
		panelRef *core.Window
		appScope *core.Scope
		watched  = make(chan core.PointerEvent, 8)
		appReady = make(chan struct{})
	)
	app := core.AppRoot(func(cx *core.Scope) {
		appScope = cx
		cx.SetShutdownMode(core.ShutdownOnExplicit)
		cx.WatchPointer(func(ev core.PointerEvent) {
			select {
			case watched <- ev:
			default:
			}
		})
		panelRef = cx.OpenPanel(core.PanelOptions{
			Width:  400,
			Height: 200,
		}, func(*core.Scope) core.Node {
			return core.View{Style: core.Style{FlexGrow: 1}}
		})
		close(appReady)
	})

	skipCh := make(chan string, 1)
	errCh := make(chan error, 1)
	go func() {
		<-appReady
		defer apple.OnMain(finish)

		main := func(fn func()) {
			done := make(chan struct{})
			apple.OnMain(func() {
				defer close(done)
				fn()
			})
			<-done
		}

		var (
			panelSurf *surface
			vis       driver.Bounds
			hasDisp   bool
		)
		main(func() {
			all := displays()
			if len(all) > 0 {
				hasDisp = true
				vis = all[0].VisibleFrame
			}
		})
		if !hasDisp {
			skipCh <- "no native display"
			errCh <- nil
			return
		}
		if vis.Size.Width < 500 || vis.Size.Height < 300 {
			skipCh <- "display visible frame too small"
			errCh <- nil
			return
		}

		// Wait for the panel surface to mount and the pointer watcher to register.
		deadline := time.Now().Add(5 * time.Second)
		for time.Now().Before(deadline) {
			var ready bool
			main(func() {
				for s := range surfaces {
					if s.kind == driver.SurfacePanel && s.window != 0 {
						panelSurf = s
					}
				}
				macPointerWatch.mu.RLock()
				watching := len(macPointerWatch.watchers) > 0 && macPointerWatch.coalescer != nil
				macPointerWatch.mu.RUnlock()
				ready = panelSurf != nil && watching
			})
			if ready {
				break
			}
			time.Sleep(15 * time.Millisecond)
		}
		if panelSurf == nil {
			t.Errorf("native panel did not mount")
			errCh <- nil
			return
		}

		// Place the panel at a non-zero desktop origin and show it as key window.
		panelOrigin := driver.Point{X: vis.Origin.X + 180, Y: vis.Origin.Y + 120}
		main(func() {
			panelSurf.setWindowFrame(driver.WindowFrame{
				X:      panelOrigin.X,
				Y:      panelOrigin.Y,
				Move:   true,
				Width:  400,
				Height: 200,
			})
		})
		appScope.Post(func() {
			panelRef.Show()
		})

		deadline = time.Now().Add(5 * time.Second)
		var becameKey bool
		for time.Now().Before(deadline) {
			main(func() {
				f := screenWindowFrame(panelSurf.window)
				becameKey = objc.Send[bool](panelSurf.window, sel("isVisible")) &&
					objc.Send[bool](panelSurf.window, sel("isKeyWindow")) &&
					math.Abs(float64(f.X-panelOrigin.X)) <= 1 &&
					math.Abs(float64(f.Y-panelOrigin.Y)) <= 1
			})
			if becameKey {
				break
			}
			time.Sleep(15 * time.Millisecond)
		}
		if !becameKey {
			t.Errorf("panel did not become visible key window at %+v", panelOrigin)
			errCh <- nil
			return
		}

		approxPt := func(a, b driver.Point) bool {
			return math.Abs(float64(a.X-b.X)) <= 0.5 && math.Abs(float64(a.Y-b.Y)) <= 0.5
		}

		// Panel-local point (200, 100) in a 400x200 panel at panelOrigin corresponds
		// to desktop screen point (panelOrigin.X + 200, panelOrigin.Y + 100).
		localPt := apple.CGPoint{X: 200, Y: 100}
		var (
			winNum  int
			wantPt  driver.Point
			evPanel objc.ID
		)
		main(func() {
			f := screenWindowFrame(panelSurf.window)
			wantPt = driver.Point{
				X: f.X + driver.Points(localPt.X),
				Y: f.Y + f.Height - driver.Points(localPt.Y),
			}
			winNum = objc.Send[int](panelSurf.window, sel("windowNumber"))
			evPanel = objc.ID(apple.Class("NSEvent")).Send(
				sel("mouseEventWithType:location:modifierFlags:timestamp:windowNumber:context:eventNumber:clickCount:pressure:"),
				uint(nsEventLeftMouseDown), localPt, uint(0), 1.0, winNum, objc.ID(0), 0, 1, float32(1),
			).Send(sel("retain"))
			if evPanel.Send(selWindow) != panelSurf.window {
				t.Errorf("synthetic panel event window = %x, want panel %x", evPanel.Send(selWindow), panelSurf.window)
			}

			// 1. Direct macEventScreenPoint while panel is key window.
			got, ok := macEventScreenPoint(evPanel)
			if !ok || !approxPt(got, wantPt) {
				t.Errorf("macEventScreenPoint(key panel event) = (%+v, %v), want (%+v, true)", got, ok, wantPt)
			}

			// 2. Fallback path (window convertPointToScreen:) must also produce screen coordinates.
			gotWin, okWin := macEventWindowScreenPoint(evPanel)
			if !okWin || !approxPt(gotWin, wantPt) {
				t.Errorf("macEventWindowScreenPoint(key panel event) = (%+v, %v), want (%+v, true)", gotWin, okWin, wantPt)
			}

			// 3. End-to-end handleMacGlobalPointer -> WatchPointer callback.
			handleMacGlobalPointer(evPanel)
		})

		select {
		case gotEv := <-watched:
			if !approxPt(gotEv.Point, wantPt) {
				t.Errorf("WatchPointer event point = %+v, want %+v", gotEv.Point, wantPt)
			}
		case <-time.After(3 * time.Second):
			t.Errorf("timed out waiting for WatchPointer event")
		}

		// 4. Right after the panel hides (orderOut:), queued events carrying the panel's
		// windowNumber still have window-local locationInWindow and must convert to screen coords.
		main(func() {
			panelSurf.window.Send(sel("orderOut:"), objc.ID(0))
			gotAfterHide, ok := macEventScreenPoint(evPanel)
			if !ok || !approxPt(gotAfterHide, wantPt) {
				t.Errorf("macEventScreenPoint(after orderOut) = (%+v, %v), want (%+v, true)", gotAfterHide, ok, wantPt)
			}
			gotWinAfterHide, okWin := macEventWindowScreenPoint(evPanel)
			if !okWin || !approxPt(gotWinAfterHide, wantPt) {
				t.Errorf("macEventWindowScreenPoint(after orderOut) = (%+v, %v), want (%+v, true)", gotWinAfterHide, okWin, wantPt)
			}

			// 5. Windowless event (another app's window, windowNumber == 0) keeps screen coordinates.
			screens := objc.ID(apple.Class("NSScreen")).Send(sel("screens"))
			primary := objc.Send[apple.CGRect](screens.Send(sel("objectAtIndex:"), uint(0)), sel("frame"))
			appKitPt := apple.CGPoint{
				X: primary.Origin.X + float64(wantPt.X),
				Y: primary.Origin.Y + primary.Size.Height - float64(wantPt.Y),
			}
			evOther := objc.ID(apple.Class("NSEvent")).Send(
				sel("mouseEventWithType:location:modifierFlags:timestamp:windowNumber:context:eventNumber:clickCount:pressure:"),
				uint(nsEventMouseMoved), appKitPt, uint(0), 2.0, 0, objc.ID(0), 0, 0, float32(0),
			)
			if evOther.Send(selWindow) != 0 {
				t.Errorf("windowless event window = %x, want 0", evOther.Send(selWindow))
			}
			gotOther, okOther := macEventScreenPoint(evOther)
			if !okOther || !approxPt(gotOther, wantPt) {
				t.Errorf("macEventScreenPoint(windowless) = (%+v, %v), want (%+v, true)", gotOther, okOther, wantPt)
			}
			gotOtherWin, okOtherWin := macEventWindowScreenPoint(evOther)
			if !okOtherWin || !approxPt(gotOtherWin, wantPt) {
				t.Errorf("macEventWindowScreenPoint(windowless) = (%+v, %v), want (%+v, true)", gotOtherWin, okOtherWin, wantPt)
			}

			evPanel.Send(selRelease)
		})
		errCh <- nil
	}()

	onMain(func() {
		Run(app, Options{Title: "PointerWatchKeyPanel", HideDock: true})
	})
	<-errCh
	select {
	case reason := <-skipCh:
		t.Skip(reason)
	default:
	}
}
