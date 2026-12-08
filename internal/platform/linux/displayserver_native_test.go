//go:build linux && !android

package linux

import (
	"os"
	"os/exec"
	"strings"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/core"
)

// TestDisplayServerReportsGDKBackend checks that Environment.DisplayServer and Env.DisplayServer match the display GDK opened (X11 or Wayland).
func TestDisplayServerReportsGDKBackend(t *testing.T) {
	if testing.Short() {
		t.Skip("opens a window")
	}
	scopes := make(chan *core.Scope, 1)
	w := startTestWindow(t, func(cx *core.Scope) core.Node {
		scopes <- cx
		return core.View{}
	}, Options{Title: "nsgo-display-server", Width: 200, Height: 120})
	cx := <-scopes

	var want, envServer string
	w.onLoop(t, func() {
		display := gdkDisplayGetDefault()
		switch {
		case gdkX11DisplayType != nil && gTypeIsA(display, gdkX11DisplayType()) != 0:
			want = "x11"
		case gdkWaylandDisplayType != nil && gTypeIsA(display, gdkWaylandDisplayType()) != 0:
			want = "wayland"
		}
		envServer = w.env.DisplayServer
	})
	if backend := os.Getenv("GDK_BACKEND"); backend == "x11" || backend == "wayland" {
		if want != backend {
			t.Fatalf("GDK_BACKEND=%s opened display %q", backend, want)
		}
	}
	if want == "" {
		t.Skip("requires an X11 or Wayland GDK display")
	}
	if envServer != want {
		t.Errorf("w.env.DisplayServer = %q, want %q", envServer, want)
	}
	gotCh := make(chan string, 1)
	cx.Post(func() { gotCh <- cx.Env().DisplayServer() })
	select {
	case got := <-gotCh:
		if got != want {
			t.Errorf("cx.Env().DisplayServer() = %q, want %q", got, want)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("timed out reading cx.Env().DisplayServer()")
	}
}

// TestDisplayServerGDKBackendX11InWaylandSession checks that GDK_BACKEND=x11 reports "x11" even when WAYLAND_DISPLAY and XDG_SESSION_TYPE=wayland are set.
func TestDisplayServerGDKBackendX11InWaylandSession(t *testing.T) {
	if testing.Short() {
		t.Skip("opens a window")
	}
	if os.Getenv("DISPLAY") == "" {
		t.Skip("requires an X11 display")
	}
	if os.Getenv("NSGO_DISPLAY_SERVER_SUBPROCESS") != "1" {
		cmd := exec.Command(os.Args[0], "-test.run=^TestDisplayServerGDKBackendX11InWaylandSession$", "-test.v")
		env := make([]string, 0, len(os.Environ())+4)
		for _, entry := range os.Environ() {
			if strings.HasPrefix(entry, "GDK_BACKEND=") ||
				strings.HasPrefix(entry, "WAYLAND_DISPLAY=") ||
				strings.HasPrefix(entry, "XDG_SESSION_TYPE=") ||
				strings.HasPrefix(entry, "NSGO_DISPLAY_SERVER_SUBPROCESS=") {
				continue
			}
			env = append(env, entry)
		}
		cmd.Env = append(env,
			"NSGO_DISPLAY_SERVER_SUBPROCESS=1",
			"GDK_BACKEND=x11",
			"WAYLAND_DISPLAY=wayland-0",
			"XDG_SESSION_TYPE=wayland",
		)
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("%v\n%s", err, out)
		}
		return
	}

	scopes := make(chan *core.Scope, 1)
	w := startTestWindow(t, func(cx *core.Scope) core.Node {
		scopes <- cx
		return core.View{}
	}, Options{Title: "nsgo-display-server-x11-in-wayland", Width: 200, Height: 120})
	cx := <-scopes

	var envServer string
	w.onLoop(t, func() { envServer = w.env.DisplayServer })
	if envServer != "x11" {
		t.Errorf("w.env.DisplayServer = %q, want %q", envServer, "x11")
	}
	gotCh := make(chan string, 1)
	cx.Post(func() { gotCh <- cx.Env().DisplayServer() })
	select {
	case got := <-gotCh:
		if got != "x11" {
			t.Errorf("cx.Env().DisplayServer() = %q, want %q", got, "x11")
		}
	case <-time.After(5 * time.Second):
		t.Fatal("timed out reading cx.Env().DisplayServer()")
	}
}
