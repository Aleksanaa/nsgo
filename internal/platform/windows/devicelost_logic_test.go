package windows

import (
	"errors"
	"fmt"
	"testing"
	"time"
)

func TestDeviceLostHRClassification(t *testing.T) {
	lostCodes := []struct {
		name string
		hr   uint32
	}{
		{"DXGI_ERROR_DEVICE_REMOVED", dxgiHRErrDeviceRemoved},
		{"DXGI_ERROR_DEVICE_HUNG", dxgiHRErrDeviceHung},
		{"DXGI_ERROR_DEVICE_RESET", dxgiHRErrDeviceReset},
		{"DXGI_ERROR_DRIVER_INTERNAL_ERROR", dxgiHRErrDriverInternalError},
		{"D2DERR_RECREATE_TARGET", d2dHRErrRecreateTarget},
	}
	for _, tc := range lostCodes {
		if !d3dIsDeviceLostHR(tc.hr) {
			t.Errorf("d3dIsDeviceLostHR(%s = 0x%x) = false, want true", tc.name, tc.hr)
		}
		if !isDeviceLostHR(uintptr(tc.hr)) {
			t.Errorf("isDeviceLostHR(zero-extended %s) = false, want true", tc.name)
		}
		// Sign-extended 64-bit HRESULT returns must also classify as device loss.
		signExt := uintptr(int64(int32(tc.hr)))
		if !isDeviceLostHR(signExt) {
			t.Errorf("isDeviceLostHR(sign-extended %s = 0x%x) = false, want true", tc.name, signExt)
		}
		err := hrError{what: "present", hr: tc.hr}
		if errHR(err) != tc.hr {
			t.Errorf("errHR(%v) = 0x%x, want 0x%x", err, errHR(err), tc.hr)
		}
		if !isDeviceLostErr(err) {
			t.Errorf("isDeviceLostErr(%s) = false, want true", tc.name)
		}
		wrapped := fmt.Errorf("frame failed: %w", err)
		if !isDeviceLostErr(wrapped) || errHR(wrapped) != tc.hr {
			t.Errorf("wrapped isDeviceLostErr/errHR(%s) = (%v, 0x%x), want (true, 0x%x)", tc.name, isDeviceLostErr(wrapped), errHR(wrapped), tc.hr)
		}
	}

	nonLostCodes := []struct {
		name string
		hr   uint32
	}{
		{"S_OK", 0x00000000},
		{"S_FALSE", 0x00000001},
		{"DXGI_STATUS_OCCLUDED", 0x087A0001},
		{"E_FAIL", 0x80004005},
		{"E_INVALIDARG", 0x80070057},
		{"E_OUTOFMEMORY", winHRErrOutOfMemory},
		{"DXGI_ERROR_INVALID_CALL", 0x887A0001},
		{"DXGI_ERROR_WAS_STILL_DRAWING", 0x887A000A},
	}
	for _, tc := range nonLostCodes {
		if d3dIsDeviceLostHR(tc.hr) {
			t.Errorf("d3dIsDeviceLostHR(%s = 0x%x) = true, want false", tc.name, tc.hr)
		}
		if isDeviceLostHR(uintptr(tc.hr)) {
			t.Errorf("isDeviceLostHR(%s = 0x%x) = true, want false", tc.name, tc.hr)
		}
		if isDeviceLostErr(hrError{what: "present", hr: tc.hr}) {
			t.Errorf("isDeviceLostErr(%s = 0x%x) = true, want false", tc.name, tc.hr)
		}
	}

	if isDeviceLostErr(nil) || errHR(nil) != 0 {
		t.Errorf("nil error reported device loss: (%v, 0x%x)", isDeviceLostErr(nil), errHR(nil))
	}
	plain := errors.New("plain error")
	if isDeviceLostErr(plain) || errHR(plain) != 0 {
		t.Errorf("plain error reported device loss: (%v, 0x%x)", isDeviceLostErr(plain), errHR(plain))
	}
	if got := (hrError{what: "no swap chain", hr: dxgiHRErrDeviceHung}).Error(); got != "no swap chain: HRESULT 0x887a0006" {
		t.Errorf("hrError.Error() = %q, want %q", got, "no swap chain: HRESULT 0x887a0006")
	}
}

func TestDeviceLostBackoffProgressionAndReset(t *testing.T) {
	var b deviceLostBackoff
	now := time.Unix(1_700_000_000, 0)

	want := []time.Duration{
		0,
		50 * time.Millisecond,
		100 * time.Millisecond,
		200 * time.Millisecond,
		400 * time.Millisecond,
		800 * time.Millisecond,
		1600 * time.Millisecond,
		2000 * time.Millisecond, // capped at deviceLostMaxDelay
		2000 * time.Millisecond, // stays capped
	}
	for i, w := range want {
		got := b.recordLoss(now)
		if got != w {
			t.Fatalf("failure #%d: delay = %v, want %v", i+1, got, w)
		}
		now = now.Add(max(got, time.Millisecond))
	}

	// Many consecutive failures never overflow or exceed deviceLostMaxDelay.
	for range 30 {
		if got := b.recordLoss(now); got != deviceLostMaxDelay {
			t.Fatalf("high consecutive count delay = %v, want cap %v", got, deviceLostMaxDelay)
		}
		now = now.Add(deviceLostMaxDelay)
	}

	// A quiet interval longer than deviceLostResetWindow resets to immediate retry.
	now = now.Add(deviceLostResetWindow + time.Millisecond)
	if got := b.recordLoss(now); got != 0 {
		t.Fatalf("after quiet window: delay = %v, want 0", got)
	}
	if b.consecutive != 1 {
		t.Fatalf("consecutive after quiet window = %d, want 1", b.consecutive)
	}

	// Second failure inside window backs off again, then explicit reset() clears state.
	if got := b.recordLoss(now.Add(10 * time.Millisecond)); got != deviceLostBaseDelay {
		t.Fatalf("second failure delay = %v, want %v", got, deviceLostBaseDelay)
	}
	b.reset()
	if b.consecutive != 0 || b.pending || b.timerHwnd != 0 || b.delay != 0 {
		t.Fatalf("after reset: %+v, want zero value", b)
	}
	if got := b.recordLoss(now.Add(20 * time.Millisecond)); got != 0 {
		t.Fatalf("first failure after reset: delay = %v, want 0", got)
	}
}
