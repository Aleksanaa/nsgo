//go:build linux && !android

package linux

import (
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

func TestDecodeX11RawPointer(t *testing.T) {
	var st driver.PointerWatchState
	pt := driver.Point{X: 320, Y: 180}

	// Left click, drag across own window, release.
	ev, ok := decodeX11RawPointer(&st, xiRawButtonPress, 1, pt, 100*time.Millisecond, false, 0)
	if !ok || ev.Kind != driver.PointerDown || ev.Button != driver.MouseButtonLeft || ev.Clicks != 1 || ev.Time != 100*time.Millisecond {
		t.Fatalf("left down = %+v, %v", ev, ok)
	}
	ev, ok = decodeX11RawPointer(&st, xiRawMotion, 0, driver.Point{X: 340, Y: 190}, 116*time.Millisecond, true, x11Button1Mask)
	if !ok || ev.Kind != driver.PointerDrag || ev.Button != driver.MouseButtonLeft {
		t.Fatalf("drag = %+v, %v", ev, ok)
	}
	ev, ok = decodeX11RawPointer(&st, xiRawButtonRelease, 1, driver.Point{X: 340, Y: 190}, 130*time.Millisecond, true, 0)
	if !ok || ev.Kind != driver.PointerUp || ev.Button != driver.MouseButtonLeft || ev.Clicks != 1 {
		t.Fatalf("left up = %+v, %v", ev, ok)
	}

	// Middle (2), right (3), back (8), forward (9).
	for _, tc := range []struct {
		detail int32
		want   driver.MouseButton
	}{
		{2, driver.MouseButtonMiddle},
		{3, driver.MouseButtonRight},
		{8, driver.MouseButtonBack},
		{9, driver.MouseButtonForward},
	} {
		ev, ok := decodeX11RawPointer(&st, xiRawButtonPress, tc.detail, pt, 200*time.Millisecond, false, 0)
		if !ok || ev.Kind != driver.PointerDown || ev.Button != tc.want {
			t.Fatalf("detail %d down = %+v, %v", tc.detail, ev, ok)
		}
		ev, ok = decodeX11RawPointer(&st, xiRawButtonRelease, tc.detail, pt, 210*time.Millisecond, false, 0)
		if !ok || ev.Kind != driver.PointerUp || ev.Button != tc.want {
			t.Fatalf("detail %d up = %+v, %v", tc.detail, ev, ok)
		}
	}

	// Scroll buttons 4/5/6/7 emit PointerScroll on press and are ignored on release.
	for _, tc := range []struct {
		detail int32
		delta  driver.Point
	}{
		{4, driver.Point{Y: 1}},
		{5, driver.Point{Y: -1}},
		{6, driver.Point{X: -1}},
		{7, driver.Point{X: 1}},
	} {
		ev, ok := decodeX11RawPointer(&st, xiRawButtonPress, tc.detail, pt, 300*time.Millisecond, false, 0)
		if !ok || ev.Kind != driver.PointerScroll || ev.Delta != tc.delta {
			t.Fatalf("scroll detail %d = %+v, %v", tc.detail, ev, ok)
		}
		if _, ok := decodeX11RawPointer(&st, xiRawButtonRelease, tc.detail, pt, 305*time.Millisecond, false, 0); ok {
			t.Fatalf("scroll detail %d release should be ignored", tc.detail)
		}
	}

	// Own-window events are excluded.
	if _, ok := decodeX11RawPointer(&st, xiRawButtonPress, 1, pt, 400*time.Millisecond, true, 0); ok {
		t.Fatal("own-window down was not excluded")
	}
	if _, ok := decodeX11RawPointer(&st, xiRawButtonRelease, 1, pt, 410*time.Millisecond, true, 0); ok {
		t.Fatal("own-window up was not excluded")
	}
	if _, ok := decodeX11RawPointer(&st, xiRawMotion, 0, pt, 420*time.Millisecond, true, 0); ok {
		t.Fatal("own-window move was not excluded")
	}
}

func TestCanWatchPointerFalseOnWayland(t *testing.T) {
	t.Setenv("WAYLAND_DISPLAY", "wayland-0")
	if canWatchPointer() {
		t.Fatal("canWatchPointer = true when WAYLAND_DISPLAY is set")
	}
}
