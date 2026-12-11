//go:build linux && !android

package linux

import (
	"runtime"
	"testing"
	"unsafe"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

// The compositor's export answers every request that waited for it and stays for the surface's later ones; the timeout that follows changes nothing.
func TestWaylandExportAnswersWaitersOnce(t *testing.T) {
	w := &window{}
	w.handle = registerWindow(w)
	defer windowHandles.Delete(w.handle)
	var got []string
	for range 2 {
		w.wlParentWaiters = append(w.wlParentWaiters, func(parent string) { got = append(got, parent) })
	}
	const surface = 0x1234
	handle := cstr("abc-123")
	waylandExportedCallback(surface, uintptr(unsafe.Pointer(handle)), w.handle)
	runtime.KeepAlive(handle)
	w.finishWaylandParent("")
	if len(got) != 2 || got[0] != "wayland:abc-123" || got[1] != "wayland:abc-123" {
		t.Fatalf("waiters got %q, want the exported handle twice", got)
	}
	if w.wlParent != "wayland:abc-123" || w.wlParentSurface != surface || w.wlParentWaiters != nil {
		t.Fatalf("cached %q for %#x with %d waiting", w.wlParent, w.wlParentSurface, len(w.wlParentWaiters))
	}
}

// A window gone before the compositor answers, or an export with no handle, answers nothing.
func TestWaylandExportIgnoresGoneWindows(t *testing.T) {
	w := &window{}
	w.handle = registerWindow(w)
	called := false
	w.wlParentWaiters = []func(string){func(string) { called = true }}
	waylandExportedCallback(1, 0, w.handle)
	windowHandles.Delete(w.handle)
	late := cstr("late")
	waylandExportedCallback(1, uintptr(unsafe.Pointer(late)), w.handle)
	runtime.KeepAlive(late)
	if called || w.wlParent != "" {
		t.Fatalf("called %v, cached %q", called, w.wlParent)
	}
}

// Clearing the cached export on unmap or close drops the handle and surface, clears in-flight state, and answers any pending waiters with empty; an empty handle or a closing window is ignored (#2869).
func TestWaylandExportClearsOnUnmapAndIgnoresEmptyOrClosing(t *testing.T) {
	w := &window{wlParentExporting: 0x1234}
	w.handle = registerWindow(w)
	defer windowHandles.Delete(w.handle)

	// An empty C string handle does not cache a malformed "wayland:" prefix.
	empty := cstr("")
	waylandExportedCallback(0x1234, uintptr(unsafe.Pointer(empty)), w.handle)
	runtime.KeepAlive(empty)
	if w.wlParent != "" || w.wlParentSurface != 0 || w.wlParentExporting != 0 {
		t.Fatalf("empty handle cached %q surface %#x exporting %#x", w.wlParent, w.wlParentSurface, w.wlParentExporting)
	}

	// A valid handle caches and clears wlParentExporting.
	w.wlParentExporting = 0x1234
	valid := cstr("handle-1")
	waylandExportedCallback(0x1234, uintptr(unsafe.Pointer(valid)), w.handle)
	runtime.KeepAlive(valid)
	if w.wlParent != "wayland:handle-1" || w.wlParentSurface != 0x1234 || w.wlParentExporting != 0 {
		t.Fatalf("cached %q surface %#x exporting %#x", w.wlParent, w.wlParentSurface, w.wlParentExporting)
	}

	// Unmapping clears the cached handle and answers pending waiters with "".
	var got []string
	w.wlParentExporting = 0x1234
	w.wlParentWaiters = append(w.wlParentWaiters, func(parent string) { got = append(got, parent) })
	w.clearWaylandParent()
	if w.wlParent != "" || w.wlParentSurface != 0 || w.wlParentExporting != 0 || w.wlParentWaiters != nil {
		t.Fatalf("after clear: cached %q surface %#x exporting %#x waiters %d", w.wlParent, w.wlParentSurface, w.wlParentExporting, len(w.wlParentWaiters))
	}
	if len(got) != 1 || got[0] != "" {
		t.Fatalf("waiters after clear got %q, want [\"\"]", got)
	}

	// A late callback for a closing window is ignored.
	w.closing.Store(true)
	lateClosing := cstr("late-closing")
	waylandExportedCallback(0x1234, uintptr(unsafe.Pointer(lateClosing)), w.handle)
	runtime.KeepAlive(lateClosing)
	if w.wlParent != "" || w.wlParentSurface != 0 {
		t.Fatalf("closing window cached %q surface %#x", w.wlParent, w.wlParentSurface)
	}
}

// PortalParent follows the same ownership rules as NativeHandle, formatting X11 XIDs as "x11:<hex>" and excluding hidden primaries, embedded views, tray icons, layer-shell panels and closing windows (#2869).
func TestPortalParentEligibilityAndX11Format(t *testing.T) {
	x11 := driver.NativeHandle{Kind: driver.NativeHandleX11, Handle: 0x1a2b3c}
	closingWin := &window{win: 1, kind: driver.SurfaceWindow}
	closingWin.closing.Store(true)
	for _, tc := range []struct {
		name string
		w    *window
		want string
	}{
		{"window", &window{win: 1, kind: driver.SurfaceWindow}, "x11:1a2b3c"},
		{"panel", &window{win: 1, kind: driver.SurfacePanel}, "x11:1a2b3c"},
		{"platform main", &window{win: 1, primary: true, opts: Options{PlatformMain: true}, kind: driver.SurfaceWindow}, "x11:1a2b3c"},
		{"hidden primary", &window{win: 1, primary: true, opts: Options{Hidden: true}, kind: driver.SurfaceWindow}, ""},
		{"embedded", &window{win: 1, embedded: true, kind: driver.SurfaceWindow}, ""},
		{"tray icon", &window{win: 1, kind: driver.SurfaceTrayIcon}, ""},
		{"closing", closingWin, ""},
		{"no gtk window", &window{kind: driver.SurfaceWindow}, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := tc.w.portalParent(x11); got != tc.want {
				t.Fatalf("portalParent = %q, want %q", got, tc.want)
			}
		})
	}
	// A docked layer-shell panel has no xdg_toplevel role and must not attempt xdg-foreign export.
	docked := &window{win: 1, kind: driver.SurfacePanel, dockLayer: true}
	if got := docked.waylandToplevel(); got != 0 {
		t.Fatalf("layer-shell panel waylandToplevel = %#x, want 0", got)
	}
}
