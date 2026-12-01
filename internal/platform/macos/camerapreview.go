//go:build darwin && !ios

package macos

import (
	"fmt"
	"log"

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
	running bool // the session started
	stop    func()
	closed  bool
}

// cameraPreviewDeclared reports whether the app declares the camera's usage, without which macOS aborts the app as it asks; a test sets it.
var cameraPreviewDeclared = func() bool { return privacy.DeclaresUsage("NSCameraUsageDescription") }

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
	if !cameraPreviewDeclared() {
		log.Printf("nsgo: a camera preview needs NSCameraUsageDescription in the app's Info.plist (nsgo.yaml's apple.info)")
		p.fail("denied", "the app declares no NSCameraUsageDescription")
		return
	}
	privacy.Request(driver.PermissionCamera, func(status int) {
		apple.OnMain(func() {
			if p.closed || p.opened != opened {
				return
			}
			if status != driver.PermissionGranted {
				p.fail("denied", "camera access denied")
				return
			}
			p.start()
		})
	})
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
	p.mirror()
	opened := p.opened
	p.stop = apple.StartCapture(session, func() {
		if p.opened == opened && !p.closed {
			p.running = true
		}
	}, func() {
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
	p.running = false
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
