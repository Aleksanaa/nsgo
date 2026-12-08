package core

import (
	"slices"
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

type funcEnvProbe func(surface uint32, group driver.EnvLazy, env *driver.Environment)

func (f funcEnvProbe) ProbeEnv(surface uint32, group driver.EnvLazy, env *driver.Environment) {
	f(surface, group, env)
}

func TestEnvLazyProbesOnFirstReadAndUpdatesReactively(t *testing.T) {
	probed := map[driver.EnvLazy]int{}
	devices := []driver.CameraDevice{{ID: "cam1", Name: "Built-in"}}
	probe := funcEnvProbe(func(_ uint32, group driver.EnvLazy, env *driver.Environment) {
		probed[group]++
		switch group {
		case driver.EnvLazyCamera:
			env.Camera = true
			env.ScanCode = true
			env.CameraPreview = true
			env.Cameras = devices
		case driver.EnvLazyGPU:
			env.GPU = true
		case driver.EnvLazyBattery:
			env.Battery = driver.Battery{Level: 0.75, State: driver.BatteryUnplugged}
		case driver.EnvLazyDevice:
			env.DeviceName = "Ada's Mac"
			env.DeviceModel = "Mac16,1"
		case driver.EnvLazyStore:
			env.Purchases = true
			env.CanRequestReview = true
			env.CanUseGameServices = true
		case driver.EnvLazyQuickLook:
			env.CanQuickLook = true
		case driver.EnvLazyFrontmost:
			env.FrontmostApp = driver.FrontmostAppInfo{ID: "com.example.app", Name: "Example", PID: 42}
		}
	})

	root := NewRoot(RootOptions{EnvProbe: probe})
	tree := NewTree(root, ApproxTextEngine{})
	lazyMask := driver.EnvLazyCamera | driver.EnvLazyGPU | driver.EnvLazyBattery |
		driver.EnvLazyDevice | driver.EnvLazyStore | driver.EnvLazyQuickLook | driver.EnvLazyFrontmost
	tree.SetEnvironment(Environment{
		OS:                  OSMacOS,
		Idiom:               IdiomDesktop,
		CanReadFrontmostApp: true,
		Lazy:                lazyMask,
	})
	if len(probed) != 0 {
		t.Fatalf("SetEnvironment eagerly probed %v, want none", probed)
	}

	env := root.Env()
	// Reading eager fields must not probe any lazy group.
	if env.OS() != OSMacOS || !env.Desktop() {
		t.Fatalf("eager fields: OS=%v Desktop=%v", env.OS(), env.Desktop())
	}
	if len(probed) != 0 {
		t.Fatalf("reading eager fields probed %v, want none", probed)
	}

	// Reading camera probes only camera once.
	var seenCameras [][]CameraDevice
	root.Effect(func() {
		seenCameras = append(seenCameras, env.Cameras())
	})
	if !env.CanTakePhoto() || !env.CanScanCode() || !env.CanPreviewCamera() {
		t.Fatal("lazy camera capabilities were not resolved")
	}
	if probed[driver.EnvLazyCamera] != 1 || len(probed) != 1 {
		t.Fatalf("probed = %v, want only camera=1", probed)
	}
	if len(seenCameras) != 1 || !slices.Equal(seenCameras[0], devices) {
		t.Fatalf("seenCameras = %+v, want [%+v]", seenCameras, devices)
	}

	// A refresh that still marks camera lazy must not clobber resolved values or re-probe.
	tree.SetEnvironment(Environment{
		OS:                  OSMacOS,
		Idiom:               IdiomDesktop,
		Dark:                true,
		CanReadFrontmostApp: true,
		Lazy:                lazyMask,
	})
	if !env.CanTakePhoto() || !slices.Equal(env.Cameras(), devices) {
		t.Fatal("lazy refresh clobbered resolved camera state")
	}
	if probed[driver.EnvLazyCamera] != 1 {
		t.Fatalf("camera probed %d times, want 1", probed[driver.EnvLazyCamera])
	}

	// A live update clearing EnvLazyCamera updates reactive effects.
	updated := []driver.CameraDevice{{ID: "cam1", Name: "Built-in"}, {ID: "usb", Name: "USB Cam"}}
	tree.SetEnvironment(Environment{
		OS:                  OSMacOS,
		Idiom:               IdiomDesktop,
		Dark:                true,
		CanReadFrontmostApp: true,
		Camera:              true,
		ScanCode:            true,
		CameraPreview:       true,
		Cameras:             updated,
		Lazy:                lazyMask &^ driver.EnvLazyCamera,
	})
	if len(seenCameras) != 2 || !slices.Equal(seenCameras[1], updated) {
		t.Fatalf("live camera update: seenCameras = %+v, want second entry %+v", seenCameras, updated)
	}

	// OnBatteryChange resolves EnvLazyBattery on subscription and hears live updates.
	var batteryChanges []Battery
	root.OnBatteryChange(func(b Battery) {
		batteryChanges = append(batteryChanges, b)
	})
	if probed[driver.EnvLazyBattery] != 1 {
		t.Fatalf("OnBatteryChange probed battery %d times, want 1", probed[driver.EnvLazyBattery])
	}
	if got := env.Battery(); got.Level != 0.75 || got.State != BatteryUnplugged {
		t.Fatalf("initial lazy battery = %+v", got)
	}
	tree.SetEnvironment(Environment{
		OS:                  OSMacOS,
		Idiom:               IdiomDesktop,
		Dark:                true,
		CanReadFrontmostApp: true,
		Camera:              true,
		ScanCode:            true,
		CameraPreview:       true,
		Cameras:             updated,
		Battery:             Battery{Level: 0.80, State: BatteryCharging},
		Lazy:                lazyMask &^ (driver.EnvLazyCamera | driver.EnvLazyBattery),
	})
	if len(batteryChanges) != 1 || batteryChanges[0].State != BatteryCharging {
		t.Fatalf("batteryChanges = %+v, want one charging update", batteryChanges)
	}

	// Other lazy groups resolve independently on demand.
	if !env.SupportsGPU() || !env.CanPurchase() || !env.CanRequestReview() || !env.CanUseGameServices() || !env.CanQuickLook() {
		t.Fatal("lazy GPU/Store/QuickLook did not resolve")
	}
	if env.DeviceName() != "Ada's Mac" || env.DeviceModel() != "Mac16,1" {
		t.Fatalf("lazy device = (%q, %q)", env.DeviceName(), env.DeviceModel())
	}
	if front := root.FrontmostApp(); front.ID != "com.example.app" || front.PID != 42 {
		t.Fatalf("lazy frontmost = %+v", front)
	}
	for _, g := range []driver.EnvLazy{driver.EnvLazyGPU, driver.EnvLazyStore, driver.EnvLazyQuickLook, driver.EnvLazyDevice, driver.EnvLazyFrontmost} {
		if probed[g] != 1 {
			t.Errorf("group %v probed %d times, want 1", g, probed[g])
		}
	}
}
