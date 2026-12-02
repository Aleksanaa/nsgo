//go:build darwin && !ios

package main

import (
	"fmt"
	"testing"
	"time"

	"github.com/ebitengine/purego/objc"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/internal/platform/apple"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

func TestMain(m *testing.M) { nsgotest.Main(m) }

func TestForeignClicksDoNotChangeTheScene(t *testing.T) {
	if nsgotest.Target() != "macos" {
		t.Skip("checks AppKit's native input queue")
	}
	app := nsgotest.Start(t, Root)
	postForeign(t, 5, 1, 2)
	app.Settle()
	app.Find("text:0")
	app.Press("id:add")
	app.Find("text:1")
}

func TestForeignKeysDoNotChangeTheScene(t *testing.T) {
	if nsgotest.Target() != "macos" {
		t.Skip("checks AppKit's native input queue")
	}
	app := nsgotest.Start(t, Root)
	postForeign(t, 10, 11)
	app.Settle()
	app.Find("text:0")
	app.Key("x")
	app.Find("text:1")
}

func TestScriptedKeysReachANonKeyWindow(t *testing.T) {
	if nsgotest.Target() != "macos" {
		t.Skip("checks AppKit's background key delivery")
	}
	app := nsgotest.Start(t, Root)
	postForeign(t, 1) // The user holds a mouse button while the test types.
	app.Settle()
	var key bool
	withTestWindow(t, func(window objc.ID) {
		window.Send(apple.Sel("makeFirstResponder:"), objc.ID(0))
		window.Send(apple.Sel("resignKeyWindow"))
		key = objc.Send[bool](window, apple.Sel("isKeyWindow"))
	})
	if key {
		t.Fatal("the test window did not resign its key status")
	}
	app.Key("tab")
	if !app.Find("id:add").Focused {
		t.Fatal("the scripted Tab did not reach the background window")
	}
	app.Key("space")
	app.Find("text:1")
	app.Key("x")
	app.Find("text:2")
	withTestWindow(t, func(window objc.ID) {
		window.Send(apple.Sel("makeFirstResponder:"), objc.ID(0))
	})
	app.Key("shift+tab")
	if !app.Find("id:add").Focused {
		t.Fatal("the scripted Shift+Tab did not reach the background window")
	}
	app.Key("space")
	app.Find("text:3")
	app.Key("mod+k")
	app.Find("text:4")
}

func TestHideOnBlurPanelIgnoresDesktopFocus(t *testing.T) {
	if nsgotest.Target() != "macos" {
		t.Skip("checks AppKit's native window notifications and capture")
	}
	t.Setenv("NSGO_TEST_ACTIVATE", "0")
	var panel *core.Window
	app := nsgotest.StartApp(t, func(cx *core.Scope) {
		panel = cx.OpenPanel(core.PanelOptions{Width: 120, Height: 80, HideOnBlur: true}, func(cx *core.Scope) core.Node {
			pressed := core.NewSignal(cx, false)
			cx.OnKey("x", func() { pressed.Set(true) })
			return core.View{
				TestID: "panel",
				Style:  core.Style{FlexGrow: 1, Background: core.RGB(0x336699)},
				Children: []core.Node{core.Text{TestID: "input", ContentFunc: func() string {
					return fmt.Sprintf("shift=%t mouse=%t pressed=%t", core.KeyHeld(cx, "shift"), core.MouseButtonHeld(cx, core.MouseButtonLeft), pressed.Get())
				}}},
			}
		})
	})
	var native core.NativeHandle
	app.Post(func() {
		panel.Focus()
		native, _ = panel.NativeHandle()
	})
	popup := app.Surface("id:panel")
	if state := popup.WindowState(); !state.Visible || state.Focused {
		t.Fatalf("showing the test panel changed native keyboard focus or left it hidden: %+v", state)
	}
	if native.Object == 0 {
		t.Fatal("the panel has no AppKit window")
	}
	onAppKit(t, func() error {
		// The same notification AppKit sends when the desktop takes focus back,
		// without activating another app or relying on the user's input.
		center := objc.ID(apple.Class("NSNotificationCenter")).Send(apple.Sel("defaultCenter"))
		center.Send(apple.Sel("postNotificationName:object:"), apple.NSString("NSWindowDidResignKeyNotification"), objc.ID(native.Object))
		return nil
	})
	if state := popup.WindowState(); !state.Visible {
		t.Fatalf("desktop focus loss hid the test panel: %+v", state)
	}
	img := popup.Capture()
	b := img.Bounds()
	r, g, blue, a := img.At(b.Min.X+b.Dx()/2, b.Min.Y+b.Dy()/2).RGBA()
	if !(blue > g && g > r && a == 0xffff) {
		t.Fatalf("panel capture after desktop focus loss: center RGBA = %04x %04x %04x %04x, want opaque blue", r, g, blue, a)
	}

	popup.MouseDown("id:panel", core.MouseButtonLeft)
	popup.KeyDown("shift")
	if got := popup.Find("id:input").Text; got != "shift=true mouse=true pressed=false" {
		t.Fatalf("panel input before BlurWindow: %q", got)
	}
	if state := popup.WindowState(); state.Focused {
		t.Fatalf("scripted input made the panel key without -activate: %+v", state)
	}
	popup.BlurWindow()
	var visible bool
	app.Post(func() { visible = panel.Visible() })
	if state := popup.WindowState(); state.Visible || state.Focused || visible {
		t.Fatalf("explicit blur left the panel showing: native=%+v app visible=%v", state, visible)
	}
	app.Post(panel.Show)
	popup.Key("x")
	if got := popup.Find("id:input").Text; got != "shift=false mouse=false pressed=true" {
		t.Fatalf("panel input after BlurWindow and reopening: %q", got)
	}
}

// postForeign posts an AppKit event without going through the test host, as an event from the user's hardware arrives. It targets only this test process's window and never posts a system-wide event.
func postForeign(t *testing.T, kinds ...uint) {
	t.Helper()
	withTestWindow(t, func(window objc.ID) {
		sel := apple.Sel
		app := objc.ID(apple.Class("NSApplication")).Send(sel("sharedApplication"))
		number := objc.Send[int](window, sel("windowNumber"))
		events := objc.ID(apple.Class("NSEvent"))
		now := func() float64 {
			return objc.Send[float64](objc.ID(apple.Class("NSProcessInfo")).Send(sel("processInfo")), sel("systemUptime"))
		}
		at := objc.Send[apple.CGPoint](window.Send(sel("contentView")), sel("convertPoint:toView:"),
			apple.CGPoint{X: 40, Y: 40}, objc.ID(0))
		for _, kind := range kinds {
			var event objc.ID
			if kind == 10 || kind == 11 {
				event = apple.KeyEvent(kind, 0, now(), number, "x", "x", false, 7)
			} else {
				event = events.Send(sel("mouseEventWithType:location:modifierFlags:timestamp:windowNumber:context:eventNumber:clickCount:pressure:"),
					kind, at, uint(0), now(), number, objc.ID(0), 0, 1, float32(1))
			}
			app.Send(sel("postEvent:atStart:"), event, false)
		}
	})
}

func withTestWindow(t *testing.T, fn func(objc.ID)) {
	t.Helper()
	onAppKit(t, func() error {
		sel := apple.Sel
		app := objc.ID(apple.Class("NSApplication")).Send(sel("sharedApplication"))
		windows := app.Send(sel("windows"))
		var window objc.ID
		for i := range objc.Send[int](windows, sel("count")) {
			candidate := windows.Send(sel("objectAtIndex:"), i)
			if apple.GoString(candidate.Send(sel("title"))) == "NSGo test" {
				window = candidate
				break
			}
		}
		if window == 0 {
			return fmt.Errorf("the test has no window")
		}
		fn(window)
		return nil
	})
}

func onAppKit(t *testing.T, fn func() error) {
	t.Helper()
	done := make(chan error, 1)
	apple.OnMain(func() { done <- fn() })
	select {
	case err := <-done:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("AppKit did not run the native input callback")
	}
}
