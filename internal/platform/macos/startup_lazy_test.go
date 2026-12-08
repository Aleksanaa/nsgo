//go:build darwin && !ios

package macos

import (
	"slices"
	"testing"

	"github.com/ebitengine/purego/objc"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/apple"
)

// TestEnvironmentLazyDefersCameraUntilFirstProbe checks that environmentLazy
// avoids running AVFoundation camera discovery on startup and that probing
// EnvLazyCamera resolves it once and publishes the result to later snapshots.
func TestEnvironmentLazyDefersCameraUntilFirstProbe(t *testing.T) {
	probes, lists := 0, 0
	devices := []driver.CameraDevice{{ID: "built-in", Name: "FaceTime HD Camera"}}
	savedProbe, savedList, savedWatch := cameraProbe, cameraList, camera
	cameraProbe = func() bool { probes++; return true }
	cameraList = func() []driver.CameraDevice { lists++; return devices }
	camera = &cameraWatch{observe: func(func()) {}}
	defer func() { cameraProbe, cameraList, camera = savedProbe, savedList, savedWatch }()

	var lazyEnv, probedEnv, afterEnv driver.Environment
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
		lazyEnv = s.environmentLazy()
	})
	if probes != 0 || lists != 0 {
		t.Fatalf("environmentLazy probed camera %d times and listed %d times, want 0", probes, lists)
	}
	if lazyEnv.Lazy&driver.EnvLazyCamera == 0 {
		t.Fatalf("environmentLazy Lazy = %#x, want EnvLazyCamera bit set", uint32(lazyEnv.Lazy))
	}

	probedEnv = lazyEnv
	macEnvProbe{}.ProbeEnv(0, driver.EnvLazyCamera, &probedEnv)
	if probes != 1 || lists != 1 {
		t.Fatalf("ProbeEnv probed camera %d times and listed %d times, want 1 each", probes, lists)
	}
	if !probedEnv.Camera || !probedEnv.ScanCode || !probedEnv.CameraPreview || !slices.Equal(probedEnv.Cameras, devices) {
		t.Fatalf("probed camera env = (cam=%v scan=%v preview=%v devs=%+v)", probedEnv.Camera, probedEnv.ScanCode, probedEnv.CameraPreview, probedEnv.Cameras)
	}

	onMain(func() {
		pool := objc.ID(apple.Class("NSAutoreleasePool")).Send(selNew)
		defer pool.Send(sel("drain"))
		s := newSurface(Options{Width: 160, Height: 100}, false)
		defer func() {
			delete(surfaces, s)
			delete(views, s.native)
			s.native.Send(selRelease)
		}()
		afterEnv = s.environmentLazy()
	})
	if afterEnv.Lazy&driver.EnvLazyCamera != 0 {
		t.Fatalf("after probe, environmentLazy still marks EnvLazyCamera")
	}
	if !afterEnv.CameraPreview || !slices.Equal(afterEnv.Cameras, devices) {
		t.Fatalf("after probe, environmentLazy = (preview=%v devs=%+v)", afterEnv.CameraPreview, afterEnv.Cameras)
	}
	if probes != 1 || lists != 1 {
		t.Fatalf("subsequent environmentLazy re-probed camera: probes=%d lists=%d", probes, lists)
	}
}
