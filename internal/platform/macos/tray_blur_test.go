//go:build darwin && !ios

package macos

import (
	"context"
	"os"
	"os/exec"
	"sync/atomic"
	"testing"
	"time"

	"github.com/ebitengine/purego/objc"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/engine"
	"github.com/nsgo-dev/nsgo/internal/platform/apple"
)

func TestTraySuppressClickSpendsMark(t *testing.T) {
	// Primary click inside the blur window is suppressed and spends the mark so a quick second click goes through.
	tr := &tray{blurred: time.Now()}
	if !tr.suppressClick(0) {
		t.Fatal("primary click right after blur was not suppressed")
	}
	if !tr.blurred.IsZero() {
		t.Fatal("suppressClick did not spend the blur mark")
	}
	if tr.suppressClick(0) {
		t.Fatal("second primary click after spending the mark was suppressed")
	}

	// Secondary click spends the mark without being dropped, so a subsequent primary click is not swallowed.
	tr.blurred = time.Now()
	if tr.suppressClick(1) {
		t.Fatal("secondary click right after blur was suppressed")
	}
	if !tr.blurred.IsZero() {
		t.Fatal("secondary click did not spend the blur mark")
	}
	if tr.suppressClick(0) {
		t.Fatal("primary click after secondary click was suppressed")
	}

	// Expired blur mark does not suppress the next primary click.
	tr.blurred = time.Now().Add(-trayBlurClick - 10*time.Millisecond)
	if tr.suppressClick(0) {
		t.Fatal("expired blur mark suppressed primary click")
	}
	if !tr.blurred.IsZero() {
		t.Fatal("expired blur mark was not cleared")
	}
}

// TestTrayOnClickShowAtPanelBlurGuard verifies that a HideOnBlur panel opened from a tray's OnClick (with ShowAt or Toggle) closes when the icon is clicked again and does not reopen (#2875).
func TestTrayOnClickShowAtPanelBlurGuard(t *testing.T) {
	// Run in a dedicated process so pumping NSRunLoop cannot fire timers left on the main run loop by earlier unit tests in the package.
	if os.Getenv("NSGO_TEST_TRAY_BLUR_PROCESS") != t.Name() {
		ctx, cancel := context.WithTimeout(t.Context(), 2*time.Minute)
		defer cancel()
		cmd := exec.CommandContext(ctx, os.Args[0], "-test.run=^"+t.Name()+"$", "-test.v")
		cmd.Env = append(os.Environ(), "NSGO_TEST_TRAY_BLUR_PROCESS="+t.Name(), "HOME="+t.TempDir())
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("%v\n%s", err, out)
		}
		return
	}
	onMain(func() {
		loadAppKit()
		pool := objc.ID(apple.Class("NSAutoreleasePool")).Send(selNew)
		defer pool.Send(sel("drain"))
		if len(screenFrames("visibleFrame")) == 0 {
			t.Skip("no native display")
		}

		var (
			clicks      atomic.Int32
			otherClicks atomic.Int32
			useToggle   atomic.Bool
			panelWin    *core.Window
			appScope    *core.Scope
		)
		anchorBounds := core.Bounds{Origin: core.Point{X: 200, Y: 24}, Size: core.Size{Width: 28, Height: 22}}

		owner := newSurface(Options{Width: 320, Height: 200}, false)
		owner.engine = engine.Start(owner, core.AppRoot(func(cx *core.Scope) {
			appScope = cx
			cx.SetShutdownMode(core.ShutdownOnExplicit)
			panelWin = cx.OpenPanel(core.PanelOptions{
				Width:      160,
				Height:     90,
				HideOnBlur: true,
				NoActivate: true,
			}, func(*core.Scope) core.Node {
				return core.View{Style: core.Style{FlexGrow: 1}}
			})
			cx.NewTray(core.TrayOptions{OnClick: func() {
				clicks.Add(1)
				if panelWin.Visible() {
					panelWin.Hide()
					return
				}
				if useToggle.Load() {
					panelWin.Toggle()
					return
				}
				_ = panelWin.ShowAt(anchorBounds, core.PlaceBottom)
			}})
			cx.NewTray(core.TrayOptions{OnClick: func() {
				otherClicks.Add(1)
			}})
		}), engine.Options{
			Size:        driver.Size{Width: 320, Height: 200},
			Environment: owner.environment(),
			Windows:     &engine.WindowOptions{Width: 320, Height: 200},
		})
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
					break
				}
			}
			return panel != nil && trays[1] != nil && trays[2] != nil
		}, 3*time.Second) {
			t.Fatal("app did not open its panel and trays")
		}
		defer func() {
			for _, id := range []uint32{1, 2} {
				if tr := trays[id]; tr != nil && tr.item != 0 {
					tr.remove()
				}
			}
		}()

		tr1, tr2 := trays[1], trays[2]
		btn1 := tr1.item.Send(sel("button"))
		btn2 := tr2.item.Send(sel("button"))
		isVisible := func() bool { return objc.Send[bool](panel.window, sel("isVisible")) }

		// 1. Primary click on tray 1 opens the HideOnBlur panel via ShowAt (anchor 0, blurTray 1).
		trayClicked(0, 0, btn1)
		if !panelTestPump(func() bool { return clicks.Load() == 1 && isVisible() }, 2*time.Second) {
			t.Fatalf("first tray click did not show panel: clicks=%d visible=%v", clicks.Load(), isVisible())
		}
		if panel.anchor != 0 || panel.blurTray != 1 {
			t.Fatalf("after ShowAt from OnClick: anchor=%d blurTray=%d, want 0 and 1", panel.anchor, panel.blurTray)
		}

		// 2. Clicking the status item first blurs the panel (hidePanel(true)), then delivers trayClicked.
		// The blur guard must suppress that click so the panel stays closed and OnClick does not run again.
		panel.hidePanel(true)
		if isVisible() {
			t.Fatal("hidePanel(true) left panel visible")
		}
		if tr1.blurred.IsZero() {
			t.Fatal("hidePanel(true) did not mark tray 1 as blurred")
		}
		trayClicked(0, 0, btn1)
		panelTestPump(func() bool { return clicks.Load() > 1 || isVisible() }, 100*time.Millisecond)
		if clicks.Load() != 1 || isVisible() {
			t.Fatalf("tray click reopened blurred ShowAt panel: clicks=%d visible=%v", clicks.Load(), isVisible())
		}
		if !tr1.blurred.IsZero() {
			t.Fatal("suppressed click did not spend tray 1's blur mark")
		}

		// 3. The next primary click immediately reopens the panel (using Toggle / WindowOrderFront).
		useToggle.Store(true)
		trayClicked(0, 0, btn1)
		if !panelTestPump(func() bool { return clicks.Load() == 2 && isVisible() }, 2*time.Second) {
			t.Fatalf("next tray click did not reopen panel via Toggle: clicks=%d visible=%v", clicks.Load(), isVisible())
		}
		if panel.anchor != 0 || panel.blurTray != 1 {
			t.Fatalf("after Toggle from OnClick: anchor=%d blurTray=%d, want 0 and 1", panel.anchor, panel.blurTray)
		}

		// Blurring a Toggle-opened panel guards tray 1 too, without affecting tray 2.
		panel.hidePanel(true)
		if tr1.blurred.IsZero() || !tr2.blurred.IsZero() {
			t.Fatalf("blur marks: tr1=%v tr2=%v", tr1.blurred, tr2.blurred)
		}
		trayClicked(0, 0, btn2)
		if !panelTestPump(func() bool { return otherClicks.Load() == 1 }, 2*time.Second) {
			t.Fatalf("tray 2 click was suppressed by tray 1's panel blur: otherClicks=%d", otherClicks.Load())
		}
		trayClicked(0, 0, btn1)
		panelTestPump(func() bool { return clicks.Load() > 2 || isVisible() }, 100*time.Millisecond)
		if clicks.Load() != 2 || isVisible() {
			t.Fatalf("tray click reopened blurred Toggle panel: clicks=%d visible=%v", clicks.Load(), isVisible())
		}

		// 4. Showing the panel from outside a tray click clears blurTray so blurring it does not suppress tray 1.
		doneShow := make(chan struct{})
		appScope.Post(func() {
			_ = panelWin.ShowAt(anchorBounds, core.PlaceBottom)
			close(doneShow)
		})
		<-doneShow
		if !panelTestPump(isVisible, 2*time.Second) {
			t.Fatal("outside ShowAt did not show panel")
		}
		if panel.blurTray != 0 {
			t.Fatalf("outside ShowAt kept blurTray=%d, want 0", panel.blurTray)
		}
		panel.hidePanel(true)
		if !tr1.blurred.IsZero() {
			t.Fatal("blurring a panel shown outside a tray click marked tray 1")
		}

		// 5. Explicit WindowHide (non-blur) clears blurTray without marking tray 1.
		useToggle.Store(false)
		trayClicked(0, 0, btn1)
		if !panelTestPump(func() bool { return clicks.Load() == 3 && isVisible() }, 2*time.Second) {
			t.Fatalf("reopen before explicit hide failed: clicks=%d visible=%v", clicks.Load(), isVisible())
		}
		panel.hidePanel(false)
		if !tr1.blurred.IsZero() || panel.blurTray != 0 {
			t.Fatalf("explicit hide left blur state: tr1.blurred=%v panel.blurTray=%d", tr1.blurred, panel.blurTray)
		}
	})
}
