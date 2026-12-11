package windows

import (
	"errors"
	"strconv"
	"time"
)

const (
	// deviceLostBaseDelay is the initial timer-backed retry delay after
	// consecutive D3D/D2D device-loss failures within deviceLostResetWindow.
	deviceLostBaseDelay = 50 * time.Millisecond
	// deviceLostMaxDelay caps exponential retry backoff so persistent device
	// failures stay bounded instead of spinning WM_PAINT.
	deviceLostMaxDelay = 2 * time.Second
	// deviceLostResetWindow is the quiet interval after which a new device loss
	// restarts from immediate retry (strictly larger than deviceLostMaxDelay).
	deviceLostResetWindow = 10 * time.Second
)

// hrError wraps a Win32/COM HRESULT so callers can inspect the underlying code
// while keeping the formatted error text unchanged.
type hrError struct {
	what string
	hr   uint32
}

func (e hrError) Error() string {
	return e.what + ": HRESULT 0x" + strconv.FormatUint(uint64(e.hr), 16)
}

// errHR extracts the HRESULT from an hrError, or 0 if err carries none.
func errHR(err error) uint32 {
	var he hrError
	if errors.As(err, &he) {
		return he.hr
	}
	return 0
}

// isDeviceLostHR reports whether a COM/DXGI/D2D HRESULT (including sign-extended
// 64-bit uintptr values) indicates D3D/D2D device loss or target recreation.
func isDeviceLostHR(hr uintptr) bool {
	return d3dIsDeviceLostHR(uint32(hr))
}

// isDeviceLostErr reports whether err carries a D3D/D2D device-loss HRESULT.
func isDeviceLostErr(err error) bool {
	return d3dIsDeviceLostHR(errHR(err))
}

// deviceLostBackoff tracks process-wide consecutive D3D/D2D device-loss
// recoveries on the main thread. A single transient loss recovers immediately;
// consecutive losses within deviceLostResetWindow throttle via bounded
// exponential backoff until a frame paints cleanly or the quiet window elapses.
type deviceLostBackoff struct {
	consecutive int
	lastLost    time.Time
	pending     bool
	timerHwnd   uintptr
	delay       time.Duration
}

// recordLoss records a device-loss recovery at now and returns the delay before
// the next retry: 0 for the first loss (immediate redraw), then exponential
// backoff starting at deviceLostBaseDelay and capped at deviceLostMaxDelay.
func (b *deviceLostBackoff) recordLoss(now time.Time) time.Duration {
	if !b.lastLost.IsZero() && now.Sub(b.lastLost) > deviceLostResetWindow {
		b.consecutive = 0
	}
	b.lastLost = now
	b.consecutive++
	if b.consecutive <= 1 {
		b.delay = 0
		return 0
	}
	shift := min(b.consecutive-2, 16)
	d := deviceLostBaseDelay << shift
	if d <= 0 || d > deviceLostMaxDelay {
		d = deviceLostMaxDelay
	}
	b.delay = d
	return d
}

// reset clears all consecutive failure and timer state after a successful paint
// or full window teardown.
func (b *deviceLostBackoff) reset() {
	*b = deviceLostBackoff{}
}
