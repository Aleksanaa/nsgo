//go:build linux && !android

package linux

import (
	"os"
	"testing"
	"time"

	"github.com/ebitengine/purego"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/caption"
)

// TestWindowConstraintsHiddenTitleBarButtons opens a window with its title bar hidden: it keeps GTK's client-side frame with a titlebar that never shows, reports the bar and NSGo's caption buttons, lights the button under the pointer, leaves a button its constraints disable alone, maximizes and restores from the maximize button where a window manager runs, takes the buttons away when the app hides them, and closes from the close button.
func TestWindowConstraintsHiddenTitleBarButtons(t *testing.T) {
	if testing.Short() {
		t.Skip("opens a window")
	}
	if err := openLibs(); err != nil {
		t.Skip(err)
	}
	var (
		getDecorated func(uintptr) int32
		getTitlebar  func(uintptr) uintptr
		hasCSSClass  func(uintptr, *byte) int32
	)
	purego.RegisterLibFunc(&getDecorated, gtkLib, "gtk_window_get_decorated")
	purego.RegisterLibFunc(&getTitlebar, gtkLib, "gtk_window_get_titlebar")
	purego.RegisterLibFunc(&hasCSSClass, gtkLib, "gtk_widget_has_css_class")
	app := func(*core.Scope) core.Node {
		return core.View{Style: core.Style{Width: core.Pt(360), Height: core.Pt(240), Background: driver.RGB(0xffffff)}}
	}
	w := startTestWindow(t, app, Options{Title: "nsgo-caption-buttons", Width: 360, Height: 240, TitleBar: driver.TitleBarHidden})

	var width driver.Points
	for end := time.Now().Add(5 * time.Second); width < 200; time.Sleep(10 * time.Millisecond) {
		w.onLoop(t, func() { width = driver.Points(gtkWidgetGetWidth(w.surface)) })
		if time.Now().After(end) {
			t.Fatalf("the surface is %v wide", width)
		}
	}
	// center is b's center in the surface as wide as it is now, called on the loop.
	center := func(b caption.Button) driver.Point {
		width := driver.Points(gtkWidgetGetWidth(w.surface))
		for i, c := range caption.Buttons {
			if c == b {
				return driver.Point{X: width - caption.Margin - driver.Points(i)*(caption.ButtonSize+caption.ButtonGap) - caption.ButtonSize/2, Y: caption.DefaultHeight / 2}
			}
		}
		return driver.Point{}
	}
	w.onLoop(t, func() {
		if getDecorated(w.win) == 0 {
			t.Error("a hidden title bar undecorates the window")
		}
		if bar := getTitlebar(w.win); bar == 0 || gtkWidgetGetVisible(bar) != 0 {
			t.Error("a hidden title bar has no titlebar of its own, or shows it")
		}
		if hasCSSClass(w.win, cstr("csd")) == 0 && hasCSSClass(w.win, cstr("solid-csd")) == 0 {
			t.Error("a hidden title bar's window has no client-side frame")
		}
		want := driver.Edges{Top: caption.DefaultHeight, Right: caption.Right(driver.WindowControlsDefault)}
		if got := w.environment().TitleBar; got != want {
			t.Errorf("TitleBar=%+v, want %+v", got, want)
		}
	})

	// hover moves the pointer to b, or to the bar's left end for None.
	hover := func(b caption.Button) caption.Button {
		var got caption.Button
		w.onLoop(t, func() {
			p := driver.Point{X: 40, Y: 16}
			if b != caption.None {
				p = center(b)
			}
			motionCallback(0, float64(p.X), float64(p.Y), w.handle)
			got = w.caption.hover
		})
		return got
	}
	if got := hover(caption.Close); got != caption.Close {
		t.Errorf("over the close button lights %v", got)
	}
	if got := hover(caption.None); got != caption.None {
		t.Errorf("away from the buttons lights %v", got)
	}

	press := func(b caption.Button) {
		var p driver.Point
		w.onLoop(t, func() { p = center(b); w.pointerDown(p, 1, 0, 0, 1) })
		w.onLoop(t, func() { w.pointerUp(p) })
	}
	w.onLoop(t, func() { w.setConstraints(driver.WindowConstraints{NoMinimize: true}) })
	if got := hover(caption.Minimize); got != caption.None {
		t.Errorf("a disabled minimize button lights as %v", got)
	}
	w.onLoop(t, func() { w.setConstraints(driver.WindowConstraints{}) })

	maximized := func(want bool) bool {
		var got bool
		for end := time.Now().Add(3 * time.Second); time.Now().Before(end); time.Sleep(20 * time.Millisecond) {
			w.onLoop(t, func() { got = gtkWindowIsMaximized(w.win) != 0 })
			if got == want {
				return true
			}
		}
		return false
	}
	press(caption.Maximize)
	switch {
	case maximized(true):
		w.onLoop(t, func() {
			if !w.environment().Maximized {
				t.Error("the maximize button maximized the window, which does not say so")
			}
		})
		press(caption.Maximize)
		if !maximized(false) {
			t.Error("the maximize button did not restore the window")
		}
	case os.Getenv("NSGO_REQUIRE_WINDOW_MANAGER") == "1":
		t.Error("the maximize button did not maximize the window")
	default:
		t.Log("no window manager maximized the window")
	}

	w.onLoop(t, func() {
		w.windowCommand(&driver.WindowCommand{Action: driver.WindowSetControls, Controls: driver.WindowControls{Hidden: true}})
		if got := w.environment().TitleBar; got.Right != 0 {
			t.Errorf("TitleBar with the buttons hidden=%+v", got)
		}
	})
	if got := hover(caption.Close); got != caption.None {
		t.Errorf("hidden buttons light %v", got)
	}
	w.onLoop(t, func() {
		w.windowCommand(&driver.WindowCommand{Action: driver.WindowSetControls, Controls: driver.WindowControls{}})
	})

	press(caption.Close)
	// The loop stops as the window closes, so its state is read as the test's cleanup reads it.
	for end := time.Now().Add(3 * time.Second); !w.closing.Load(); time.Sleep(20 * time.Millisecond) {
		if time.Now().After(end) {
			t.Fatal("the close button did not close the window")
		}
	}
}
