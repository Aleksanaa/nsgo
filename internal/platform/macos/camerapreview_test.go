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

// TestCameraPreviewRefusedShowsNothingAndFollowsDevices drives the permission and device paths with a stubbed request and observer: a refusal reports "denied" with no session and is not retried as devices come and go, an answer for a device the preview no longer shows or after it closed is dropped, a granted camera that is not connected reports "not-found", a device change reopens only when the camera to show changed, and another session's runtime error is ignored.
func TestCameraPreviewRefusedShowsNothingAndFollowsDevices(t *testing.T) {
	savedDeclared, savedRequest, savedObserve := cameraPreviewDeclared, cameraPreviewRequest, cameraPreviewObserve
	defer func() {
		cameraPreviewDeclared, cameraPreviewRequest, cameraPreviewObserve = savedDeclared, savedRequest, savedObserve
	}()
	cameraPreviewDeclared = func() bool { return true }
	requests := make(chan func(int), 4)
	cameraPreviewRequest = func(answer func(int)) { requests <- answer }
	var devices func()
	var failed func(objc.ID)
	unobserved := false
	cameraPreviewObserve = func(d func(), f func(objc.ID)) func() {
		devices, failed = d, f
		return func() { unobserved = true }
	}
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
		p.SetProp("device", "no such camera")
	})
	request := func() func(int) {
		t.Helper()
		done := make(chan struct{})
		var answer func(int)
		go func() { answer = <-requests; close(done) }()
		pumpMainUntil(t, done)
		return answer
	}
	wait := func() driver.CameraPreviewError {
		t.Helper()
		done := make(chan struct{})
		var e driver.CameraPreviewError
		go func() { e = <-errs; close(done) }()
		pumpMainUntil(t, done)
		return e
	}

	request()(driver.PermissionDenied)
	if e := wait(); e.Reason != "denied" {
		t.Fatalf("refused: error %+v, want denied", e)
	}
	onMain(func() {
		if p.stop != nil || p.layer.Send(sel("session")) != 0 {
			t.Error("a refused preview has a session")
		}
		devices()
		if p.pending || p.opened != 1 {
			t.Errorf("a device change reopened a refused preview: pending %v, opened %d", p.pending, p.opened)
		}
		p.SetProp("device", "another missing camera")
	})
	stale := request()
	onMain(func() { p.SetProp("device", "no such camera") })
	current := request()
	stale(driver.PermissionGranted)
	current(driver.PermissionGranted)
	if e := wait(); e.Reason != "not-found" {
		t.Fatalf("granted, missing camera: error %+v, want not-found", e)
	}
	onMain(func() {
		if p.opened != 3 || p.shown != 0 || p.stop != nil {
			t.Errorf("opened %d, shows %v, session %v; want 3 opens and nothing shown", p.opened, p.shown, p.stop != nil)
		}
		// The camera to show is still missing, so a device coming or going leaves the preview as it is.
		devices()
		if p.pending {
			t.Error("a device change reopened a preview whose camera is still missing")
		}
		other := objc.ID(apple.Class("NSObject")).Send(selNew)
		failed(other)
		other.Send(selRelease)
		// Shown as if a camera that is now unplugged: a device change reopens.
		p.shown = objc.ID(apple.Class("NSObject")).Send(selNew)
		devices()
		if !p.pending {
			t.Error("a device change did not reopen a preview whose camera went away")
		}
	})
	late := request()
	onMain(func() { p.Close() })
	late(driver.PermissionGranted)
	onMain(func() {
		until := objc.ID(apple.Class("NSDate")).Send(sel("dateWithTimeIntervalSinceNow:"), 0.2)
		objc.ID(apple.Class("NSRunLoop")).Send(sel("mainRunLoop")).Send(sel("runUntilDate:"), until)
	})
	select {
	case e := <-errs:
		t.Errorf("unexpected error %+v", e)
	default:
	}
	if !unobserved {
		t.Error("Close did not stop observing devices")
	}
}
