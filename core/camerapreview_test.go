package core_test

import (
	"errors"
	"io/fs"
	"slices"
	"testing"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

// A camera preview mounts the platform's component with its device, mirroring and fit, clipped to its round corners, and follows what its functions read.
func TestCameraPreviewMountsTheComponent(t *testing.T) {
	var device, mode *core.Signal[string]
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		device, mode = core.NewSignal(cx, ""), core.NewSignal(cx, "")
		return core.CameraPreview{Mirrored: true, DeviceFunc: device.Get, TestID: "camera",
			ResizeModeFunc: func() core.ResizeMode {
				switch mode.Get() {
				case "contain":
					return core.Contain
				case "scale-down":
					return core.ScaleDown
				case "center":
					return core.Center
				}
				return 0
			},
			Style: core.Style{Width: core.Pt(120), Height: core.Pt(120), CornerRadius: 60}}
	}, nsgotest.Environment(driver.Environment{OS: driver.OSMacOS, CameraPreview: true}))
	v := app.FindMounted("id:camera")
	want := map[string]any{"device": "", "mirrored": true, "resizeMode": "cover"}
	if v.Component != driver.CameraPreviewComponent || !mapsEqual(v.NativeProps, want) {
		t.Fatalf("component %q, props %v, want %q and %v", v.Component, v.NativeProps, driver.CameraPreviewComponent, want)
	}
	if !v.Style.Clip || v.Style.CornerRadius != 60 {
		t.Errorf("style clips %v at radius %v, want the round corners clipped", v.Style.Clip, v.Style.CornerRadius)
	}
	device.Set("usb")
	mode.Set("contain")
	app.Settle()
	if props := app.FindMounted("id:camera").NativeProps; props["device"] != "usb" || props["resizeMode"] != "contain" {
		t.Fatalf("props %v after the device and fit changed", props)
	}
	for mode2, want := range map[string]string{"scale-down": "contain", "center": "cover"} {
		mode.Set(mode2)
		app.Settle()
		if got := app.FindMounted("id:camera").NativeProps["resizeMode"]; got != want {
			t.Errorf("%s: resizeMode %v, want %s", mode2, got, want)
		}
	}
}

func mapsEqual(a, b map[string]any) bool {
	if len(a) != len(b) {
		return false
	}
	for k, v := range b {
		if a[k] != v {
			return false
		}
	}
	return true
}

// The component's errors reach OnError as errors an app can tell apart.
func TestCameraPreviewReportsWhyItShowsNothing(t *testing.T) {
	var got []error
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		return core.CameraPreview{TestID: "camera", OnError: func(err error) { got = append(got, err) }}
	}, nsgotest.Environment(driver.Environment{OS: driver.OSMacOS, CameraPreview: true}))
	app.Emit("id:camera", "error", core.CameraPreviewError{Reason: "denied", Message: "camera access denied"})
	app.Emit("id:camera", "error", core.CameraPreviewError{Reason: "not-found", Message: "no camera is connected"})
	app.Emit("id:camera", "error", core.CameraPreviewError{Reason: "failed", Message: "the camera cannot be used"})
	if len(got) != 3 {
		t.Fatalf("got %d errors, want 3", len(got))
	}
	if core.ErrorCode(got[0]) != core.CodeDenied || !errors.Is(got[0], fs.ErrPermission) || got[0].Error() != "camera access denied" {
		t.Errorf("denied: %v (%s)", got[0], core.ErrorCode(got[0]))
	}
	if core.ErrorCode(got[1]) != core.CodeNotFound || !errors.Is(got[1], fs.ErrNotExist) {
		t.Errorf("not found: %v (%s)", got[1], core.ErrorCode(got[1]))
	}
	if got[2].Error() != "the camera cannot be used" {
		t.Errorf("failed: %v", got[2])
	}
}

// Where the platform shows no camera, the preview is an empty box of its style, which follows the camera as it comes and goes.
func TestCameraPreviewShowsAPlaceholderWithoutACamera(t *testing.T) {
	var cameras []core.CameraDevice
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		cx.Effect(func() { cameras = cx.Env().Cameras() })
		return core.CameraPreview{TestID: "camera", Style: core.Style{Width: core.Pt(80), Height: core.Pt(60)}}
	}, nsgotest.Environment(driver.Environment{OS: driver.OSMacOS}))
	v := app.FindMounted("id:camera")
	if v.Component != "" || v.Frame.Size.Width != 80 || v.Frame.Size.Height != 60 || len(cameras) != 0 {
		t.Fatalf("component %q in %v with cameras %+v, want an 80 by 60 box and none", v.Component, v.Frame, cameras)
	}
	list := []core.CameraDevice{{ID: "built-in", Name: "FaceTime HD Camera"}, {ID: "usb", Name: "USB Camera"}}
	app.SetEnvironment(driver.Environment{OS: driver.OSMacOS, CameraPreview: true, Cameras: list})
	if v := app.FindMounted("id:camera"); v.Component != driver.CameraPreviewComponent || !slices.Equal(cameras, list) {
		t.Fatalf("camera connected: component %q, cameras %+v", v.Component, cameras)
	}
}
