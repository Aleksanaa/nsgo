//go:build windows

package microphone

import (
	"errors"
	"testing"
	"time"
)

func TestWindowsGUIDsAndConsent(t *testing.T) {
	if clsidMMDeviceEnumerator.a != 0xBCDE0395 || clsidMMDeviceEnumerator.b != 0xE52F || clsidMMDeviceEnumerator.c != 0x467C {
		t.Errorf("CLSID_MMDeviceEnumerator = %+x", clsidMMDeviceEnumerator)
	}
	if iidIAudioCaptureClient.a != 0xC8ADBD64 || iidIAudioCaptureClient.b != 0xE71E || iidIAudioCaptureClient.c != 0x48A0 {
		t.Errorf("IID_IAudioCaptureClient = %+x", iidIAudioCaptureClient)
	}
	if !windowsConsentDenied("Deny", "Allow", "Allow") || !windowsConsentDenied("Allow", "deny", "Allow") || !windowsConsentDenied("Allow", "Allow", "DENY") {
		t.Error("windowsConsentDenied missed a Deny entry")
	}
	if windowsConsentDenied("Allow", "Allow", "") {
		t.Error("windowsConsentDenied rejected allowed entries")
	}
	if !errors.Is(mapWASAPIError("test", hrAccessDenied), ErrDenied) {
		t.Error("hrAccessDenied did not map to ErrDenied")
	}
	if !errors.Is(mapWASAPIError("test", hrDeviceInUse), ErrBusy) {
		t.Error("hrDeviceInUse did not map to ErrBusy")
	}
	if !errors.Is(mapWASAPIError("test", hrNotFound), ErrUnavailable) {
		t.Error("hrNotFound did not map to ErrUnavailable")
	}
	if !isNoSpaceError(errDiskFull) || !isNoSpaceError(errHandleDiskFull) {
		t.Error("isNoSpaceError did not recognize disk full errnos")
	}
	if !Supported() {
		t.Error("Supported() = false on Windows")
	}
	if _, err := Capture(0, func([]int16) {}); err == nil {
		t.Error("Capture(0) succeeded, want error")
	}
	// No devices are listed here yet, so naming one fails before the system is asked.
	if _, err := CaptureFrom("headset", 16000, func([]int16) {}); !errors.Is(err, ErrNoDevice) {
		t.Errorf("CaptureFrom(headset) = %v, want ErrNoDevice", err)
	}
}

func TestWASAPIEndpointInvalidationEndsPauseOnInterruption(t *testing.T) {
	for _, tc := range []struct {
		name string
		hr   uintptr
	}{
		{"device_invalidated", hrDeviceInvalidated},
		{"service_not_running", hrServiceNotRunning},
		{"resources_invalid", hrResourcesInvalid},
	} {
		t.Run(tc.name, func(t *testing.T) {
			err := wasapiRuntimeError(tc.hr)
			if !errors.Is(err, ErrInterrupted) {
				t.Fatalf("wasapiRuntimeError(0x%08x) = %v, want ErrInterrupted", tc.hr, err)
			}

			fc := &fakeLocalCapture{rate: 16000, channels: 1}
			withLocalRecorder(t, localRecorderHooks{open: fakeOpener(fc)})

			r, err := RecordWAV(tc.name+".wav", RecordOptions{PauseOnInterruption: true})
			if err != nil {
				t.Fatal(err)
			}
			fc.emit(make([]int16, 400))
			fc.mu.Lock()
			onErr := fc.onError
			fc.mu.Unlock()
			onErr(wasapiRuntimeError(tc.hr))

			select {
			case <-r.Ended():
			case <-time.After(2 * time.Second):
				t.Fatalf("RecordWAV with PauseOnInterruption hung on 0x%08x", tc.hr)
			}
			if !errors.Is(r.Err(), ErrInterrupted) {
				t.Errorf("Err = %v, want ErrInterrupted", r.Err())
			}
			if r.Interrupted() {
				t.Error("Interrupted = true after endpoint invalidation ended recording")
			}

			// A subsequent recording must succeed without ErrBusy.
			r2, err := RecordWAV(tc.name+"-next.wav", RecordOptions{PauseOnInterruption: true})
			if err != nil {
				t.Fatalf("subsequent RecordWAV failed: %v", err)
			}
			r2.Stop()
		})
	}
	if !errors.Is(wasapiRuntimeError(hrAccessDenied), ErrDenied) {
		t.Error("wasapiRuntimeError(hrAccessDenied) did not map to ErrDenied")
	}
}
