//go:build darwin && !ios

package macos

import (
	"testing"

	"github.com/ebitengine/purego/objc"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/apple"
)

// TestCameraPreviewWithoutUsageDescriptionShowsNothing mounts core.CameraPreview's component as the backend does: its view hosts an AVCaptureVideoPreviewLayer that fits the picture as "resizeMode" says, and an app that declares no NSCameraUsageDescription, as a test binary, is never prompted, as macOS would abort it, but shows no session and reports "denied", again for each device it is given, opening once for the props of one turn.
func TestCameraPreviewWithoutUsageDescriptionShowsNothing(t *testing.T) {
	saved := cameraPreviewDeclared
	cameraPreviewDeclared = func() bool { return false }
	defer func() { cameraPreviewDeclared = saved }()
	errs := make(chan driver.CameraPreviewError, 4)
	cx := driver.NewNativeContext(func(name string, data any) {
		if e, ok := data.(driver.CameraPreviewError); ok && name == "error" {
			errs <- e
		}
	}, func(driver.Size) {})
	var p *cameraPreview
	onMain(func() {
		loadAppKit()
		c := newCameraPreview(cx)
		if c == nil {
			t.Skip("AVFoundation's capture classes are missing")
		}
		p = c.(*cameraPreview)
		p.SetProp("device", "")
		p.SetProp("mirrored", true)
		p.SetProp("resizeMode", "contain")
		view := nativeView(p.View())
		if view.Send(sel("layer")) != p.layer || !objc.Send[bool](p.layer, sel("isKindOfClass:"), objc.ID(apple.Class("AVCaptureVideoPreviewLayer"))) {
			t.Fatal("the view does not host an AVCaptureVideoPreviewLayer")
		}
		if got := apple.GoString(p.layer.Send(sel("videoGravity"))); got != "AVLayerVideoGravityResizeAspect" {
			t.Errorf("contain: gravity %s", got)
		}
		p.SetProp("resizeMode", "cover")
		if got := apple.GoString(p.layer.Send(sel("videoGravity"))); got != "AVLayerVideoGravityResizeAspectFill" {
			t.Errorf("cover: gravity %s", got)
		}
	})
	defer onMain(func() { p.Close() })

	wait := func() driver.CameraPreviewError {
		t.Helper()
		done := make(chan struct{})
		var e driver.CameraPreviewError
		go func() { e = <-errs; close(done) }()
		pumpMainUntil(t, done)
		return e
	}
	if e := wait(); e.Reason != "denied" {
		t.Fatalf("error %+v, want denied", e)
	}
	onMain(func() {
		if p.opened != 1 || p.stop != nil || p.layer.Send(sel("session")) != 0 {
			t.Errorf("opened %d times with a session %v, want once with none", p.opened, p.stop != nil)
		}
		p.SetProp("device", "elsewhere")
		p.SetProp("device", "another")
	})
	if e := wait(); e.Reason != "denied" {
		t.Fatalf("another device: error %+v, want denied", e)
	}
	onMain(func() {
		if p.opened != 2 {
			t.Errorf("opened %d times after one turn's device changes, want 2", p.opened)
		}
	})
}

// TestCamerasListTheDefaultCamera checks AVFoundation's discovery against its default device: a Mac with a camera lists it, by the ID CameraPreview's "device" opens, and one without lists none.
func TestCamerasListTheDefaultCamera(t *testing.T) {
	onMain(func() {
		pool := objc.ID(apple.Class("NSAutoreleasePool")).Send(selNew)
		defer pool.Send(sel("drain"))
		cameras := apple.Cameras()
		def := apple.ScanCamera()
		if def == 0 {
			if len(cameras) != 0 {
				t.Errorf("no default camera, but listed %+v", cameras)
			}
			return
		}
		id := apple.GoString(def.Send(sel("uniqueID")))
		found := false
		for _, c := range cameras {
			found = found || c.ID == id && c.Name != ""
		}
		if !found {
			t.Errorf("the default camera %q is not among %+v", id, cameras)
		}
		if apple.CameraDevice(id) != def || apple.CameraDevice("") != def || apple.CameraDevice("no such camera") != 0 {
			t.Error("CameraDevice does not find the cameras by their IDs")
		}
	})
}
