//go:build darwin && !ios

package macos

import (
	"fmt"
	"log"
	"sync"

	"github.com/ebitengine/purego/objc"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/apple"
	"github.com/nsgo-dev/nsgo/internal/platform/privacy"
)

// cameraPreview is core.CameraPreview's component, which the backend registers itself: a layer-hosting view whose layer is an AVCaptureVideoPreviewLayer, showing a capture session of the camera its "device" prop names once the user allowed the camera. Its methods and callbacks run on the main thread; AVFoundation starts and stops the session on a worker.
type cameraPreview struct {
	cx          *driver.NativeContext
	view, layer objc.ID
	device      string
	mirrored    bool
	// opened counts the sessions asked for, so a permission answer or a failure that comes after the device changed or the preview closed is dropped.
	opened  int
	pending bool // a session opens on the main queue's next turn
	denied  bool // the last open was refused, which a device coming or going does not change
	// session and shown are the running session and the camera it shows (retained), so a device coming or going reopens only when the camera to show changed, and a runtime error is matched to this preview's session.
	session, shown objc.ID
	stop           func()
	unobserve      func()
	closed         bool
}

// cameraPreviewDeclared reports whether the app declares the camera's usage, without which macOS aborts the app as it asks; a test sets it.
var cameraPreviewDeclared = func() bool { return privacy.DeclaresUsage("NSCameraUsageDescription") }

// cameraPreviewRequest asks for the camera permission and answers with its status on any thread; a test sets it.
var cameraPreviewRequest = func(answer func(status int)) { privacy.Request(driver.PermissionCamera, answer) }

// cameraPreviewObserve calls devices on the main thread whenever a capture device connects or disconnects, and failed with the session of every capture session runtime error, until stop; a test sets it.
var cameraPreviewObserve = func(devices func(), failed func(session objc.ID)) (stop func()) {
	const avFoundation = "/System/Library/Frameworks/AVFoundation.framework/AVFoundation"
	center := objc.ID(apple.Class("NSNotificationCenter")).Send(sel("defaultCenter"))
	stops := []func(){apple.Observe(center, apple.Global(avFoundation, "AVCaptureSessionRuntimeErrorNotification"), func(note objc.ID) { failed(note.Send(sel("object"))) })}
	for _, name := range []string{"AVCaptureDeviceWasConnectedNotification", "AVCaptureDeviceWasDisconnectedNotification"} {
		stops = append(stops, apple.Observe(center, apple.Global(avFoundation, name), func(objc.ID) { devices() }))
	}
	return func() {
		for _, stop := range stops {
			stop()
		}
	}
}

// warnUndeclaredCamera logs once per process that the app lacks NSCameraUsageDescription, however many previews open.
var warnUndeclaredCameraOnce sync.Once

func warnUndeclaredCamera() {
	warnUndeclaredCameraOnce.Do(func() {
		log.Printf("nsgo: a camera preview needs NSCameraUsageDescription in the app's Info.plist (nsgo.yaml's apple.info)")
	})
}

func newCameraPreview(cx *driver.NativeContext) driver.NativeComponent {
	if !apple.CaptureLoaded() {
		return nil
	}
	p := &cameraPreview{cx: cx, view: objc.ID(apple.Class("NSView")).Send(selNew),
		layer: objc.ID(apple.Class("AVCaptureVideoPreviewLayer")).Send(selNew)}
	p.layer.Send(sel("setVideoGravity:"), apple.NSString("AVLayerVideoGravityResizeAspectFill"))
	// Set before wantsLayer, the view hosts the layer, which then follows its bounds.
	p.view.Send(sel("setLayer:"), p.layer)
	p.view.Send(sel("setWantsLayer:"), true)
	p.unobserve = cameraPreviewObserve(p.devicesChanged, p.sessionFailed)
	// The first props reach SetProp before the main queue's next turn, so the session opens on the device they name.
	p.reopen()
	return p
}

func (p *cameraPreview) View() any { return p.view }

func (p *cameraPreview) SetProp(name string, value any) {
	switch name {
	case "device":
		device, _ := value.(string)
		if device != p.device {
			p.device = device
			p.reopen()
		}
	case "mirrored":
		p.mirrored, _ = value.(bool)
		p.mirror()
	case "resizeMode":
		gravity := "AVLayerVideoGravityResizeAspectFill"
		switch value {
		case "contain":
			gravity = "AVLayerVideoGravityResizeAspect"
		case "stretch":
			gravity = "AVLayerVideoGravityResize"
		}
		p.layer.Send(sel("setVideoGravity:"), apple.NSString(gravity))
	}
}

func (*cameraPreview) Command(string, any) {}

func (p *cameraPreview) Close() {
	p.closed = true
	p.unobserve()
	p.end()
	p.view.Send(selRelease)
	p.layer.Send(selRelease)
}

// reopen opens the session again on the main queue's next turn, once however many props change before then.
func (p *cameraPreview) reopen() {
	if p.pending {
		return
	}
	p.pending = true
	apple.OnMain(func() {
		p.pending = false
		p.open()
	})
}

// open asks for the camera, which prompts the user the first time, and starts the session once allowed.
func (p *cameraPreview) open() {
	if p.closed {
		return
	}
	p.end()
	p.opened++
	opened := p.opened
	p.denied = false
	if !cameraPreviewDeclared() {
		warnUndeclaredCamera()
		p.denied = true
		p.fail("denied", "the app declares no NSCameraUsageDescription")
		return
	}
	cameraPreviewRequest(func(status int) {
		apple.OnMain(func() {
			if p.closed || p.opened != opened {
				return
			}
			if status != driver.PermissionGranted {
				p.denied = true
				p.fail("denied", "camera access denied")
				return
			}
			p.start()
		})
	})
}

// devicesChanged reopens the session when a camera came or went and the camera to show is another than the one shown: the open camera was unplugged, which then reports "not-found", a missing one came back, or the system's default changed for Device "".
func (p *cameraPreview) devicesChanged() {
	if p.closed || p.pending || p.denied {
		return
	}
	if apple.CameraDevice(p.device) != p.shown {
		p.reopen()
	}
}

// sessionFailed reports a runtime error of this preview's session, such as its camera failing while it runs, and shows nothing until a device comes or goes or the props change.
func (p *cameraPreview) sessionFailed(session objc.ID) {
	if p.closed || session == 0 || session != p.session {
		return
	}
	p.end()
	p.fail("failed", "the camera stopped")
}

func (p *cameraPreview) start() {
	device := apple.CameraDevice(p.device)
	if device == 0 {
		why := "no camera is connected"
		if p.device != "" {
			why = fmt.Sprintf("the camera %q is not connected", p.device)
		}
		p.fail("not-found", why)
		return
	}
	session, why := apple.NewPreviewCapture(device)
	if why != "" {
		p.fail("failed", why)
		return
	}
	p.layer.Send(sel("setSession:"), session)
	p.session, p.shown = session, device.Send(sel("retain"))
	p.mirror()
	opened := p.opened
	p.stop = apple.StartCapture(session, nil, func() {
		if p.opened == opened && !p.closed {
			p.fail("failed", "the camera cannot be used")
		}
	})
}

// mirror flips the picture as "mirrored" says, through the layer's connection, which a session with the camera's input has.
func (p *cameraPreview) mirror() {
	conn := p.layer.Send(sel("connection"))
	if conn == 0 || !objc.Send[bool](conn, sel("isVideoMirroringSupported")) {
		return
	}
	conn.Send(sel("setAutomaticallyAdjustsVideoMirroring:"), false)
	conn.Send(sel("setVideoMirrored:"), p.mirrored)
}

// end takes the session off the layer and stops it.
func (p *cameraPreview) end() {
	if p.shown != 0 {
		p.shown.Send(selRelease)
		p.shown = 0
	}
	p.session = 0
	if p.stop == nil {
		return
	}
	p.layer.Send(sel("setSession:"), objc.ID(0))
	p.stop()
	p.stop = nil
}

func (p *cameraPreview) fail(reason, message string) {
	p.cx.Emit("error", driver.CameraPreviewError{Reason: reason, Message: message})
}
