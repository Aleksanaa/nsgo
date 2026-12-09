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
	panelID := p.panel.Send(sel("retain"))
	defer panelID.Send(selRelease)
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
	if p.panel != 0 {
		t.Error("closed overlayPanel kept its panel reference")
	}
	if objc.Send[bool](panelID, sel("isVisible")) {
		t.Error("the panel still shows")
	}
}

// Closing an overlay panel whose focused input made the panel key synchronously
// posts NSWindowDidBecomeKeyNotification for the owner window, which re-enters
// syncOverlayPanels; close must not double-release the NSPanel.
func TestOverlayPanelCloseFocusedInput(t *testing.T) {
	onMain(func() { overlayPanelCloseFocusedInput(t) })
}

func overlayPanelCloseFocusedInput(t *testing.T) {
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

	var open *core.Signal[bool]
	var inputRef core.Ref
	ev := NewView(func(cx *core.Scope) core.Node {
		open = core.NewSignal(cx, true)
		var trigger core.Ref
		return core.View{Style: core.Style{Width: core.Pt(300), Height: core.Pt(200)}, Children: []core.Node{
			core.View{Ref: &trigger, Style: core.Style{Position: core.Absolute, Left: core.Pt(20), Top: core.Pt(150),
				Width: core.Pt(80), Height: core.Pt(30)}},
			core.Show{When: open.Get, Then: func(*core.Scope) core.Node {
				return core.Overlay{Anchor: &trigger, Placement: core.PlaceBottom, Align: core.AlignStart, TestID: "menu",
					Style: core.Style{Width: core.Pt(160), Height: core.Pt(150), Background: core.RGB(0xeeeeee)},
					Children: []core.Node{
						core.Input{Ref: &inputRef, AutoFocus: true, TestID: "search",
							Style: core.Style{Width: core.Pt(140), Height: core.Pt(30)}},
					}}
			}},
		}}
	}, Options{Width: 300, Height: 200})
	defer ev.Close()
	window.Send(sel("setContentView:"), objc.ID(ev.Handle()))
	window.Send(sel("makeKeyAndOrderFront:"), objc.ID(0))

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
		t.Fatal("the overlay panel did not open")
	}
	p := overlayPanelOf(find("menu"))
	// Keep an inner autorelease pool around close without extra retains so a
	// double-release fails on drain.
	inner := objc.ID(apple.Class("NSAutoreleasePool")).Send(selNew)
	inputRef.Focus()
	if !pump(func() bool { return p.focused && objc.Send[bool](p.panel, sel("isKeyWindow")) }) {
		// Headless test runners may not activate the app; force the key-panel state directly.
		p.focused = true
		p.panel.Send(sel("makeKeyWindow"))
	}
	open.Set(false)
	if !pump(func() bool { return len(overlayPanels) == 0 }) {
		inner.Send(sel("drain"))
		t.Fatal("the panel stayed after its overlay closed")
	}
	inner.Send(sel("drain"))
	if p.panel != 0 {
		t.Error("closed overlayPanel kept its panel reference")
	}
	// Closing again must be a no-op.
	p.close()
}

// An anchored overlay with a menu backdrop material in an overlay panel uses
// NSVisualEffectMaterialMenu blending behind the panel, clipped by a rounded
// mask, and leaves its translucent tint to the tint view instead of painting
// its own layer behind the material.
func TestOverlayPanelUsesBehindWindowMenuMaterial(t *testing.T) {
	onMain(func() { overlayPanelUsesBehindWindowMenuMaterial(t) })
}

func overlayPanelUsesBehindWindowMenuMaterial(t *testing.T) {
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

	var (
		scope *core.Scope
		open  *core.Signal[bool]
	)
	ev := NewView(func(cx *core.Scope) core.Node {
		scope = cx
		open = core.NewSignal(cx, true)
		var trigger core.Ref
		return core.View{Style: core.Style{Width: core.Pt(300), Height: core.Pt(200)}, Children: []core.Node{
			core.View{Ref: &trigger, Style: core.Style{Position: core.Absolute, Left: core.Pt(20), Top: core.Pt(150),
				Width: core.Pt(80), Height: core.Pt(30)}},
			core.Show{When: open.Get, Then: func(*core.Scope) core.Node {
				return core.Overlay{Anchor: &trigger, Placement: core.PlaceBottom, Align: core.AlignStart, TestID: "menu",
					Style: core.Style{
						Width:            core.Pt(160),
						Height:           core.Pt(120),
						CornerRadius:     10,
						BorderWidth:      1,
						BorderColor:      core.RGBA(0x000000, 0.16),
						Background:       core.RGBA(0xffffff, 0.45),
						BackdropFilters:  []core.Filter{core.Blur(24)},
						BackdropMaterial: core.BackdropRegular,
					}}
			}},
		}}
	}, Options{Width: 300, Height: 200})
	defer ev.Close()
	window.Send(sel("setContentView:"), objc.ID(ev.Handle()))
	window.Send(sel("orderFrontRegardless"))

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
		t.Fatal("the overlay panel did not open")
	}
	menu := find("menu")
	if menu.backdrop == 0 || !objc.Send[bool](menu.backdrop, sel("isKindOfClass:"), classMaterial) {
		t.Fatalf("overlay backdrop = %v, want NSVisualEffectView", menu.backdrop)
	}
	if got := objc.Send[int](menu.backdrop, sel("material")); got != 5 {
		t.Errorf("overlay material = %d, want NSVisualEffectMaterialMenu (5)", got)
	}
	if got := objc.Send[int](menu.backdrop, sel("blendingMode")); got != blendingBehindWindow {
		t.Errorf("overlay blendingMode = %d, want behindWindow (%d)", got, blendingBehindWindow)
	}
	if got := objc.Send[int](menu.backdrop, sel("state")); got != effectStateActive {
		t.Errorf("overlay state = %d, want active (%d)", got, effectStateActive)
	}
	mask := menu.backdrop.Send(sel("maskImage"))
	if mask == 0 || objc.Send[apple.CGSize](mask, sel("size")).Width != 21 {
		t.Errorf("overlay maskImage = %v, want 21pt rounded mask for radius 10", mask)
	}
	if menu.native.Send(selLayer).Send(sel("backgroundColor")) != 0 {
		t.Error("overlay native layer painted a translucent background behind its behind-window material")
	}
	if menu.tint == 0 || menu.tint.Send(selLayer).Send(sel("backgroundColor")) == 0 {
		t.Error("overlay tint view did not paint the background above the material")
	}
	scope.Post(func() { open.Set(false) })
	if !pump(func() bool { return len(overlayPanels) == 0 }) {
		t.Fatal("the panel stayed after its overlay closed")
	}
}
