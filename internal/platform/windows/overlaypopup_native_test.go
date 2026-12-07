//go:build windows

package windows

import (
	"sync/atomic"
	"testing"
	"time"
	"unsafe"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/internal/driver"
)

var isWindow = user32.NewProc("IsWindow")

// TestOverlayShowsPastItsWindow opens a menu below a trigger near the
// bottom of a 300 by 200 window: it shows in a popup window of its own
// that reaches below the window, drawn there, and a press on its row there
// goes to the row, which closes it, and its popup with it.
func TestOverlayShowsPastItsWindow(t *testing.T) {
	if testing.Short() {
		t.Skip("opens a window")
	}
	var pressed atomic.Int32
	app := func(cx *core.Scope) core.Node {
		open := core.NewSignal(cx, true)
		var trigger core.Ref
		return core.View{Style: core.Style{Width: core.Pct(100), Height: core.Pct(100), Background: driver.RGB(0xffffff)}, Children: []core.Node{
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
	hwnd := startApp(t, "nsgo-overlay-past-window", app, 300, 200)
	setForegroundWindow.Call(hwnd)

	var popup uintptr
	var r rect
	var scale float64
	var client rect
	var origin point
	for deadline := time.Now().Add(5 * time.Second); popup == 0; time.Sleep(20 * time.Millisecond) {
		onMain(t, hwnd, func(w *window) {
			if len(w.overlayPopups) == 1 && w.overlayPopups[0].shown {
				p := w.overlayPopups[0]
				popup, r, scale = p.hwnd, p.rect, w.scale
				getClientRect.Call(w.hwnd, uintptr(unsafe.Pointer(&client)))
				clientToScreen.Call(w.hwnd, uintptr(unsafe.Pointer(&origin)))
			}
		})
		if time.Now().After(deadline) {
			onMain(t, hwnd, func(w *window) {
				visible, _, _ := isWindowVisible.Call(w.hwnd)
				t.Fatalf("no popup showed: %d popups, area %v sent %v, window visible %d (an interactive session shows it)",
					len(w.overlayPopups), w.overlayArea, w.overlayAreaSent, visible)
			})
		}
	}
	if bottom := origin.Y + client.Bottom; r.Bottom <= bottom {
		t.Fatalf("the popup %v does not reach below the window's client area, which ends at %d", r, bottom)
	}

	// The menu's own color shows in the popup, past the window's bottom.
	px := func(x, y driver.Points) (int32, int32) {
		return int32(float64(x)*scale) + origin.X - r.Left, int32(float64(y)*scale) + origin.Y - r.Top
	}
	x, y := px(80, 240)
	var got uint32
	for deadline := time.Now().Add(3 * time.Second); ; time.Sleep(50 * time.Millisecond) {
		if pix, w, h, ok := screenPixels(popup); ok && x < w && y < h {
			at := (int(y)*int(w) + int(x)) * 4
			got = uint32(pix[at+2])<<16 | uint32(pix[at+1])<<8 | uint32(pix[at])
			if got == 0x2244aa {
				break
			}
		}
		if time.Now().After(deadline) {
			t.Fatalf("the popup shows #%06x at the menu, want #2244aa", got)
		}
	}

	// A press on the row, below the window, in the popup.
	rx, ry := px(80, 295)
	click(t, popup, rx, ry)
	for deadline := time.Now().Add(3 * time.Second); pressed.Load() == 0; time.Sleep(20 * time.Millisecond) {
		if time.Now().After(deadline) {
			t.Fatal("the row past the window did not take the press")
		}
	}
	for deadline := time.Now().Add(3 * time.Second); ; time.Sleep(20 * time.Millisecond) {
		n := -1
		onMain(t, hwnd, func(w *window) { n = len(w.overlayPopups) })
		if n == 0 {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("the popup stayed after its overlay closed")
		}
	}
	if r, _, _ := isWindow.Call(popup); r != 0 {
		t.Error("the popup window was not destroyed")
	}
}
