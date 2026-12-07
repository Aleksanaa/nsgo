//go:build darwin && !ios && nsgotest

package macos

import (
	"sync/atomic"
	"testing"
	"time"

	"github.com/ebitengine/purego/objc"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/apple"
)

// An anchored overlay taller than the room below its trigger shows past
// the window's bottom in a panel of its own, its rows there take presses,
// and the panel goes when the overlay does, as a press on the row closes
// it.
func TestOverlayShowsPastItsWindow(t *testing.T) {
	onMain(func() { overlayShowsPastItsWindow(t) })
}

func overlayShowsPastItsWindow(t *testing.T) {
	loadAppKit()
	pool := objc.ID(apple.Class("NSAutoreleasePool")).Send(selNew)
	defer pool.Send(sel("drain"))
	window := objc.ID(classWindow).Send(selAlloc).Send(sel("initWithContentRect:styleMask:backing:defer:"),
		apple.Rect(200, 400, 300, 200), uint(0), uint(2), false)
	window.Send(sel("setReleasedWhenClosed:"), false)
	defer func() {
		window.Send(sel("close"))
		window.Send(selRelease)
	}()

	var pressed atomic.Int32
	var open *core.Signal[bool]
	ev := NewView(func(cx *core.Scope) core.Node {
		open = core.NewSignal(cx, true)
		var trigger core.Ref
		return core.View{Style: core.Style{Width: core.Pt(300), Height: core.Pt(200)}, Children: []core.Node{
			core.View{Ref: &trigger, Style: core.Style{Position: core.Absolute, Left: core.Pt(20), Top: core.Pt(150),
				Width: core.Pt(80), Height: core.Pt(30)}},
			core.Show{When: open.Get, Then: func(*core.Scope) core.Node {
				return core.Overlay{Anchor: &trigger, Placement: core.PlaceBottom, Align: core.AlignStart, TestID: "menu",
					Style: core.Style{Width: core.Pt(120), Height: core.Pt(150), Background: core.RGB(0xeeeeee)},
					Children: []core.Node{
						core.View{TestID: "row", Role: core.RoleButton, Label: "Row", OnPress: func(core.PressEvent) { pressed.Add(1); open.Set(false) },
							Style: core.Style{Position: core.Absolute, Top: core.Pt(100), Width: core.Pt(120), Height: core.Pt(30)}},
					}}
			}},
		}}
	}, Options{Width: 300, Height: 200})
	defer ev.Close()
	window.Send(sel("setContentView:"), objc.ID(ev.Handle()))
	window.Send(sel("orderFrontRegardless"))

	// pump turns the main run loop, handing out the events posted to the
	// app, until cond holds.
	pump := func(cond func() bool) bool {
		app := nsApp()
		mode := apple.NSString("kCFRunLoopDefaultMode")
		for deadline := time.Now().Add(3 * time.Second); time.Now().Before(deadline); {
			if cond() {
				return true
			}
			until := objc.ID(apple.Class("NSDate")).Send(sel("dateWithTimeIntervalSinceNow:"), 0.01)
			if e := app.Send(sel("nextEventMatchingMask:untilDate:inMode:dequeue:"), ^uint64(0), until, mode, true); e != 0 {
				app.Send(sel("sendEvent:"), e)
			}
		}
		return cond()
	}
	find := func(id string) *view {
		for _, v := range ev.s.views {
			if v != nil && v.viewProps().TestID == id {
				return v
			}
		}
		return nil
	}
	if !pump(func() bool { return find("menu") != nil && overlayPanelOf(find("menu")) != nil }) {
		menu := find("menu")
		if menu == nil {
			t.Fatal("the menu did not mount")
		}
		t.Fatalf("the menu shows in its window (props %+v, area %v sent %v)", menu.props, ev.s.overlayArea, ev.s.overlayAreaSent)
	}
	menu, row := find("menu"), find("row")
	p := overlayPanelOf(menu)
	if got := menu.nativeFrame().Origin; got != (driver.Point{X: 20, Y: 180}) {
		t.Errorf("the menu is at %v, want below its trigger", got)
	}
	// The panel reaches past the window's bottom, AppKit's y going up.
	panel := objc.Send[apple.CGRect](p.panel, selFrame)
	frame := objc.Send[apple.CGRect](window, selFrame)
	if panel.Origin.Y >= frame.Origin.Y {
		t.Errorf("the panel %v does not reach below the window %v", panel, frame)
	}
	if objc.Send[objc.ID](p.panel, sel("parentWindow")) != window {
		t.Error("the panel is no child window of the window")
	}

	// A press on the row, past the window's bottom, goes to it.
	ts := &testSurface{s: ev.s, fixed: true}
	ev.s.testPointer = &apple.CGPoint{}
	at := driver.Point{X: 80, Y: 295}
	if got := ts.hit(at); got != row.native {
		t.Errorf("a press at %v hits %v, want the row %v", at, got, row.native)
	}
	done := make(chan struct{})
	go func() {
		defer close(done)
		_ = ts.Press(at, 0, driver.Modifiers{})
	}()
	if !pump(func() bool {
		select {
		case <-done:
			return pressed.Load() == 1
		default:
			return false
		}
	}) {
		t.Errorf("the row was pressed %d times, want once", pressed.Load())
	}

	// The press closed the menu.
	if !pump(func() bool { return len(overlayPanels) == 0 }) {
		t.Fatal("the panel stayed after its overlay went")
	}
	if objc.Send[bool](p.panel, sel("isVisible")) {
		t.Error("the panel still shows")
	}
}
