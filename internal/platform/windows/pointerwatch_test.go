//go:build windows

package windows

import (
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

func TestQPCToDuration(t *testing.T) {
	if got := qpcToDuration(10_000_000, 0); got != 0 {
		t.Fatalf("zero freq = %v, want 0", got)
	}
	// 10 MHz counter at 1.2345678 seconds.
	if got, want := qpcToDuration(12_345_678, 10_000_000), 1234567800*time.Nanosecond; got != want {
		t.Fatalf("qpcToDuration = %v, want %v", got, want)
	}
	// Large counter and high frequency do not overflow 64-bit multiplication.
	const freq = uint64(3_500_000_000) // 3.5 GHz
	const secs = uint64(86400 * 30)    // 30 days uptime
	counter := secs*freq + freq/4
	want := time.Duration(secs)*time.Second + 250*time.Millisecond
	if got := qpcToDuration(counter, freq); got != want {
		t.Fatalf("large qpcToDuration = %v, want %v", got, want)
	}
}

func TestDecodeWinPointerMessage(t *testing.T) {
	var st driver.PointerWatchState
	pt := driver.Point{X: 200, Y: 300}

	// External click, drag, release.
	ev, ok := decodeWinPointerMessage(&st, wmLButtonDown, 0, pt, 100*time.Millisecond, false)
	if !ok || ev.Kind != driver.PointerDown || ev.Button != driver.MouseButtonLeft || ev.Clicks != 1 || ev.Time != 100*time.Millisecond {
		t.Fatalf("left down = %+v, %v", ev, ok)
	}
	ev, ok = decodeWinPointerMessage(&st, wmMouseMove, 0, driver.Point{X: 210, Y: 305}, 116*time.Millisecond, true)
	if !ok || ev.Kind != driver.PointerDrag || ev.Button != driver.MouseButtonLeft {
		t.Fatalf("drag = %+v, %v", ev, ok)
	}
	ev, ok = decodeWinPointerMessage(&st, wmLButtonUp, 0, driver.Point{X: 210, Y: 305}, 130*time.Millisecond, true)
	if !ok || ev.Kind != driver.PointerUp || ev.Button != driver.MouseButtonLeft || ev.Clicks != 1 {
		t.Fatalf("left up = %+v, %v", ev, ok)
	}

	// XBUTTON1 (back) and XBUTTON2 (forward).
	ev, ok = decodeWinPointerMessage(&st, wmXButtonDown, 1<<16, pt, 200*time.Millisecond, false)
	if !ok || ev.Kind != driver.PointerDown || ev.Button != driver.MouseButtonBack {
		t.Fatalf("xbutton1 down = %+v, %v", ev, ok)
	}
	ev, ok = decodeWinPointerMessage(&st, wmXButtonUp, 1<<16, pt, 220*time.Millisecond, false)
	if !ok || ev.Kind != driver.PointerUp || ev.Button != driver.MouseButtonBack {
		t.Fatalf("xbutton1 up = %+v, %v", ev, ok)
	}
	ev, ok = decodeWinPointerMessage(&st, wmXButtonDown, 2<<16, pt, 250*time.Millisecond, false)
	if !ok || ev.Kind != driver.PointerDown || ev.Button != driver.MouseButtonForward {
		t.Fatalf("xbutton2 down = %+v, %v", ev, ok)
	}
	_, _ = decodeWinPointerMessage(&st, wmXButtonUp, 2<<16, pt, 260*time.Millisecond, false)

	// Vertical and horizontal wheel.
	vDelta := int16(-120)
	hDelta := int16(240)
	ev, ok = decodeWinPointerMessage(&st, wmMouseWheel, uint32(uint16(vDelta))<<16, pt, 300*time.Millisecond, false)
	if !ok || ev.Kind != driver.PointerScroll || ev.Delta != (driver.Point{Y: -1}) {
		t.Fatalf("vwheel = %+v, %v", ev, ok)
	}
	ev, ok = decodeWinPointerMessage(&st, wmMouseHWheel, uint32(uint16(hDelta))<<16, pt, 320*time.Millisecond, false)
	if !ok || ev.Kind != driver.PointerScroll || ev.Delta != (driver.Point{X: 2}) {
		t.Fatalf("hwheel = %+v, %v", ev, ok)
	}

	// Events targeting own windows are excluded.
	if _, ok := decodeWinPointerMessage(&st, wmRButtonDown, 0, pt, 400*time.Millisecond, true); ok {
		t.Fatal("own-window right down was not excluded")
	}
	if _, ok := decodeWinPointerMessage(&st, wmRButtonUp, 0, pt, 420*time.Millisecond, true); ok {
		t.Fatal("own-window right up was not excluded")
	}
}
