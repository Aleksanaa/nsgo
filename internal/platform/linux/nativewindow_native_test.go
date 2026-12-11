//go:build linux && !android

package linux

import (
	"strings"
	"testing"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/internal/driver"
)

// A window the app opens reports, once it shows on X11, the XID of its X window, which the X server places on its screen, and reports it to the engine; the app's hidden primary reports none (#2827).
func TestNativeWindowHandleOnX11(t *testing.T) {
	if testing.Short() {
		t.Skip("opens windows")
	}
	app := core.AppRoot(func(cx *core.Scope) {
		cx.SetShutdownMode(core.ShutdownOnExplicit)
		cx.OpenWindow(core.WindowOptions{Title: "nsgo-native-handle2827-window", Width: 200, Height: 120}, func(*core.Scope) core.Node { return core.View{} })
	})
	host := startTestWindow(t, app, Options{Title: "nsgo-native-handle2827", Width: 100, Height: 80, Hidden: true})
	defer host.onLoop(t, host.close)
	var x11 bool
	host.onLoop(t, func() { x11 = drawsOnX11() })
	if !x11 || xTranslateCoordinates() == nil {
		t.Skip("an X11 window ID needs X11")
	}
	var w *window
	waitPanel(t, "the window to show", func() bool {
		var mapped bool
		host.onLoop(t, func() {
			windowHandles.Range(func(_, v any) bool {
				c := v.(*window)
				// Only this test's window: an earlier test's may not have gone yet.
				if c.opener == host && c.kind == driver.SurfaceWindow && !c.closing.Load() {
					w = c
				}
				return w == nil
			})
			mapped = w != nil && w.win != 0 && gtkWidgetGetMapped(w.win) != 0
		})
		return mapped
	})
	host.onLoop(t, func() {
		if got := host.environment().NativeWindow; got != (driver.NativeHandle{}) {
			t.Errorf("the hidden primary reports %+v, want none", got)
		}
		if got := host.environment().PortalParent; got != "" {
			t.Errorf("the hidden primary reports portal parent %q, want empty", got)
		}
		display, xid, ok := w.x11Window()
		if !ok {
			t.Fatal("the window has no X11 window")
		}
		want := driver.NativeHandle{Kind: driver.NativeHandleX11, Handle: xid}
		wantParent := formatX11ParentWindow(uint64(xid))
		if got := w.environment().NativeWindow; got != want {
			t.Errorf("the window reports %+v, want %+v", got, want)
		}
		if w.env.NativeWindow != want {
			t.Errorf("the engine was told %+v, want %+v", w.env.NativeWindow, want)
		}
		if got := w.environment().PortalParent; got != wantParent {
			t.Errorf("the window reports portal parent %q, want %q", got, wantParent)
		}
		if w.env.PortalParent != wantParent {
			t.Errorf("the engine was told portal parent %q, want %q", w.env.PortalParent, wantParent)
		}
		var x, y int32
		var child uintptr
		if xTranslateCoordinates()(display, xid, x11LevelRoot(display), 0, 0, &x, &y, &child) == 0 {
			t.Errorf("the X server does not place XID %#x on the root window's screen", xid)
		}
	})
}

// On Wayland, a mapped window exports an xdg-foreign handle and reports it as "wayland:<handle>" in PortalParent; hiding it clears the handle and showing it again exports a fresh one (#2869).
func TestPortalParentOnWayland(t *testing.T) {
	if testing.Short() {
		t.Skip("opens windows")
	}
	app := core.AppRoot(func(cx *core.Scope) {
		cx.SetShutdownMode(core.ShutdownOnExplicit)
		cx.OpenWindow(core.WindowOptions{Title: "nsgo-portal-parent2869-window", Width: 200, Height: 120}, func(*core.Scope) core.Node { return core.View{} })
	})
	host := startTestWindow(t, app, Options{Title: "nsgo-portal-parent2869", Width: 100, Height: 80, Hidden: true})
	defer host.onLoop(t, host.close)
	var onWayland bool
	host.onLoop(t, func() {
		display := gdkDisplayGetDefault()
		onWayland = display != 0 && bindWaylandExport() && gTypeIsA(display, wlClient.getDisplayType()) != 0
	})
	if !onWayland {
		t.Skip("a Wayland portal parent needs a Wayland display")
	}
	var w *window
	waitPanel(t, "the Wayland window to map", func() bool {
		var mapped bool
		host.onLoop(t, func() {
			windowHandles.Range(func(_, v any) bool {
				c := v.(*window)
				if c.opener == host && c.kind == driver.SurfaceWindow && !c.closing.Load() {
					w = c
				}
				return w == nil
			})
			mapped = w != nil && w.win != 0 && gtkWidgetGetMapped(w.win) != 0
		})
		return mapped
	})
	var first string
	waitPanel(t, "the Wayland compositor to export an xdg-foreign handle", func() bool {
		var done bool
		host.onLoop(t, func() {
			first = w.env.PortalParent
			done = first != ""
		})
		return done
	})
	if !strings.HasPrefix(first, "wayland:") || len(first) <= len("wayland:") {
		t.Fatalf("PortalParent = %q, want wayland:<handle>", first)
	}
	host.onLoop(t, func() {
		if got := host.environment().PortalParent; got != "" {
			t.Errorf("the hidden primary reports portal parent %q, want empty", got)
		}
		if got := w.environment().NativeWindow; got != (driver.NativeHandle{}) {
			t.Errorf("Wayland window reports NativeWindow %+v, want none", got)
		}
		gtkWidgetSetVisible(w.win, 0)
	})
	waitPanel(t, "hiding the window to clear PortalParent", func() bool {
		var cleared bool
		host.onLoop(t, func() { cleared = w.env.PortalParent == "" })
		return cleared
	})
	host.onLoop(t, func() {
		gtkWidgetSetVisible(w.win, 1)
		gtkWindowPresent(w.win)
	})
	var second string
	waitPanel(t, "re-showing the window to export a fresh handle", func() bool {
		var done bool
		host.onLoop(t, func() {
			second = w.env.PortalParent
			done = second != ""
		})
		return done
	})
	if !strings.HasPrefix(second, "wayland:") || len(second) <= len("wayland:") {
		t.Fatalf("re-exported PortalParent = %q, want wayland:<handle>", second)
	}
}
