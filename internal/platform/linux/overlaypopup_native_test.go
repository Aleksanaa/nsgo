//go:build linux && !android

package linux

import (
	"sync/atomic"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/internal/driver"
)

// TestOverlayShowsPastItsWindow opens a menu below a trigger near the
// bottom of a 300 by 200 window. With a compositor it shows in a popover of
// its own, which the compositor places, the core taking where it went; a
// press on its row, past the window's bottom, goes to the row, which closes
// it, and its popover with it. Without one it stays in the window.
func TestOverlayShowsPastItsWindow(t *testing.T) {
	if testing.Short() {
		t.Skip("opens a window")
	}
	var pressed atomic.Int32
	app := func(cx *core.Scope) core.Node {
		open := core.NewSignal(cx, true)
		var trigger core.Ref
		return core.View{Style: core.Style{Width: core.Pt(300), Height: core.Pt(200), Background: driver.RGB(0xffffff)}, Children: []core.Node{
			core.View{Ref: &trigger, Style: core.Style{Position: core.Absolute, Left: core.Pt(20), Top: core.Pt(150),
				Width: core.Pt(80), Height: core.Pt(30), Background: driver.RGB(0xcccccc)}},
			core.Show{When: open.Get, Then: func(*core.Scope) core.Node {
				return core.Overlay{Anchor: &trigger, Placement: core.PlaceBottom, Align: core.AlignStart, TestID: "menu",
					Style: core.Style{Width: core.Pt(120), Height: core.Pt(150), Background: driver.RGB(0x2244aa)},
					Children: []core.Node{
						core.View{TestID: "row", OnPress: func(core.PressEvent) { pressed.Add(1); open.Set(false) },
							Style: core.Style{Position: core.Absolute, Top: core.Pt(100), Width: core.Pt(120), Height: core.Pt(30),
								Background: driver.RGB(0xaa2244)}},
					}}
			}},
		}}
	}
	w := startTestWindow(t, app, Options{Title: "nsgo-overlay-past-window", Width: 300, Height: 200})

	var composited, told bool
	var menu *view
	var popup *overlayPopup
	for deadline := time.Now().Add(5 * time.Second); ; time.Sleep(20 * time.Millisecond) {
		w.onLoop(t, func() {
			composited = popupsEnabled(w.surface)
			for _, v := range w.views {
				if v != nil && v.props.TestID == "menu" {
					menu = v
				}
			}
			if len(w.overlayPopups) == 1 {
				popup = w.overlayPopups[0]
				told = popup.toldSet
			}
		})
		if menu != nil && (!composited || told) {
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("the menu showed no popover the compositor placed (composited %v, menu %v, popover %v)", composited, menu != nil, popup != nil)
		}
	}
	if !composited {
		w.onLoop(t, func() {
			if menu.props.BeyondWindow || len(w.overlayPopups) != 0 {
				t.Error("without a compositor the menu went past the window")
			}
		})
		return
	}
	// The compositor's placement, which the core takes, settles below the
	// trigger, where it was asked, unless the screen had no room there.
	var frame, box driver.Bounds
	for deadline := time.Now().Add(3 * time.Second); ; time.Sleep(20 * time.Millisecond) {
		w.onLoop(t, func() { frame, box = menu.frame, menu.props.OverlayAnchor })
		if frame.Origin == (driver.Point{X: 20, Y: 180}) {
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("the menu is at %v, want below its trigger at 20, 180, past the window", frame)
		}
	}
	if frame.Size != (driver.Size{Width: 120, Height: 150}) {
		t.Fatalf("the menu is %v, want its own size", frame.Size)
	}
	if box.Origin.X != 20 || box.Size.Width != 120 {
		t.Errorf("the box the popover goes beside is %v, want the menu's span from x 20", box)
	}

	// A press on the row, past the window's bottom, in the popover.
	w.onLoop(t, func() {
		gesture := gtkGestureClickNew()
		x, y := float64(60)+float64(popup.offX), float64(frame.Origin.Y+115)+float64(popup.offY)
		clickPressedCallback(gesture, 1, x, y, popup.handle)
		clickReleasedCallback(gesture, 1, x, y, popup.handle)
		gObjectUnref(gesture)
	})
	for deadline := time.Now().Add(3 * time.Second); pressed.Load() == 0; time.Sleep(20 * time.Millisecond) {
		if time.Now().After(deadline) {
			t.Fatal("the row past the window did not take the press")
		}
	}
	for deadline := time.Now().Add(3 * time.Second); ; time.Sleep(20 * time.Millisecond) {
		n := -1
		w.onLoop(t, func() { n = len(w.overlayPopups) })
		if n == 0 {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("the popover stayed after its overlay closed")
		}
	}
}

// TestPopupDrawsTopmostOverlayAboveIt opens a menu past its window, then a
// Topmost overlay in the window over it, as a drag's preview: the menu's
// popover draws that overlay over its own while it shows, and lets go of it
// as it goes.
func TestPopupDrawsTopmostOverlayAboveIt(t *testing.T) {
	if testing.Short() {
		t.Skip("opens a window")
	}
	var top *core.Signal[bool]
	var root *core.Scope
	ready := make(chan struct{})
	app := func(cx *core.Scope) core.Node {
		top, root = core.NewSignal(cx, false), cx
		close(ready)
		var trigger core.Ref
		return core.View{Style: core.Style{Width: core.Pt(300), Height: core.Pt(200), Background: driver.RGB(0xffffff)}, Children: []core.Node{
			core.View{Ref: &trigger, Style: core.Style{Position: core.Absolute, Left: core.Pt(20), Top: core.Pt(20),
				Width: core.Pt(80), Height: core.Pt(30), Background: driver.RGB(0xcccccc)}},
			core.Overlay{Anchor: &trigger, Placement: core.PlaceBottom, Align: core.AlignStart,
				Style: core.Style{Width: core.Pt(120), Height: core.Pt(100), Background: driver.RGB(0x2244aa)}},
			core.Show{When: top.Get, Then: func(*core.Scope) core.Node {
				return core.Overlay{Topmost: true, PointerEvents: core.PointerEventsNone,
					Style: core.Style{Position: core.Absolute, Left: core.Pt(40), Top: core.Pt(70), Width: core.Pt(32), Height: core.Pt(32), Background: driver.RGB(0xaa2244)}}
			}},
		}}
	}
	w := startTestWindow(t, app, Options{Title: "nsgo-popup-topmost", Width: 300, Height: 200})
	<-ready

	// wait polls the menu's popover until cond holds of it.
	wait := func(what string, cond func(p *overlayPopup) bool) {
		t.Helper()
		for deadline := time.Now().Add(5 * time.Second); ; time.Sleep(20 * time.Millisecond) {
			ok := false
			w.onLoop(t, func() {
				if !popupsEnabled(w.surface) {
					ok = true
					return
				}
				ok = len(w.overlayPopups) == 1 && cond(w.overlayPopups[0])
			})
			if ok {
				return
			}
			if time.Now().After(deadline) {
				t.Fatal(what)
			}
		}
	}
	wait("the menu showed no popover", func(p *overlayPopup) bool { return p.node != 0 })
	var composited bool
	w.onLoop(t, func() { composited = popupsEnabled(w.surface) })
	if !composited {
		t.Skip("no compositor: overlays stay in the window")
	}
	root.Post(func() { top.Set(true) })
	wait("the popover did not draw the Topmost overlay over the menu", func(p *overlayPopup) bool { return len(p.above) == 1 })
	root.Post(func() { top.Set(false) })
	wait("the popover kept the Topmost overlay after it went", func(p *overlayPopup) bool { return len(p.above) == 0 })
}
