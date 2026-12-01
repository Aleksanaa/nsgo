//go:build darwin && !ios

package macos

import (
	"slices"
	"testing"

	"github.com/ebitengine/purego/objc"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/apple"
)

// TestEnvironmentDoesNotProbeTheCameraPerCall checks that environment reads the camera's availability and the cameras from what was probed once, not from AVFoundation's device discovery on every refresh (#2813).
func TestEnvironmentDoesNotProbeTheCameraPerCall(t *testing.T) {
	probes, lists := 0, 0
	devices := []driver.CameraDevice{{ID: "built-in", Name: "FaceTime HD Camera"}}
	savedProbe, savedList, savedWatch := cameraProbe, cameraList, camera
	cameraProbe = func() bool { probes++; return true }
	cameraList = func() []driver.CameraDevice { lists++; return devices }
	camera = &cameraWatch{observe: func(func()) {}}
	defer func() { cameraProbe, cameraList, camera = savedProbe, savedList, savedWatch }()
	var env driver.Environment
	onMain(func() {
		loadAppKit()
		pool := objc.ID(apple.Class("NSAutoreleasePool")).Send(selNew)
		defer pool.Send(sel("drain"))
		s := newSurface(Options{Width: 160, Height: 100}, false)
		defer func() {
			delete(surfaces, s)
			delete(views, s.native)
			s.native.Send(selRelease)
		}()
		for range 10 {
			env = s.environment()
		}
	})
	if probes != 1 || lists != 1 {
		t.Errorf("10 environments probed the camera %d times and listed the cameras %d times, want once each", probes, lists)
	}
	if !env.CameraPreview || !slices.Equal(env.Cameras, devices) {
		t.Errorf("environment: camera preview %v, cameras %+v, want true and %+v", env.CameraPreview, env.Cameras, devices)
	}
}

// TestCameraWatchProbesOnceAndFollowsDevices checks that the camera's availability is probed on first use and again only when AVFoundation reports a device connected or disconnected, and that only a change tells the listeners.
func TestCameraWatchProbesOnceAndFollowsDevices(t *testing.T) {
	probes, connected, observed := 0, true, 0
	devices := []driver.CameraDevice{{ID: "built-in", Name: "FaceTime HD Camera"}}
	var update func()
	c := &cameraWatch{
		probe:   func() bool { probes++; return connected },
		list:    func() []driver.CameraDevice { return devices },
		observe: func(fn func()) { observed++; update = fn },
	}
	changes := 0
	c.OnChange(func() { changes++ })
	for range 5 {
		if !c.Available() {
			t.Fatal("camera unavailable, want available")
		}
	}
	if probes != 1 || observed != 1 {
		t.Fatalf("5 reads probed %d times and observed %d times, want once each", probes, observed)
	}
	update() // a microphone connected; the cameras are unchanged
	if changes != 0 || probes != 2 {
		t.Fatalf("unchanged device: %d changes, %d probes, want 0 and 2", changes, probes)
	}
	devices = append(slices.Clone(devices), driver.CameraDevice{ID: "usb", Name: "USB Camera"})
	update() // a camera connected; the default one is unchanged
	if changes != 1 || !slices.Equal(c.Devices(), devices) {
		t.Fatalf("camera connected: %d changes, cameras %+v, want 1 and %+v", changes, c.Devices(), devices)
	}
	connected, devices = false, nil
	update()
	if c.Available() || changes != 2 || len(c.Devices()) != 0 {
		t.Fatalf("disconnected: available %v with %d cameras after %d changes, want false with none after 2", c.Available(), len(c.Devices()), changes)
	}
	if probes != 4 {
		t.Fatalf("probed %d times, want 4", probes)
	}
}
