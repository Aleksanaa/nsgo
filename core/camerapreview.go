package core

import (
	"errors"
	"io/fs"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

// CameraPreview shows a camera's live picture inside the app's own view, a native component macOS registers: an AVCaptureVideoPreviewLayer. It clips the picture to its box and corners, so a CornerRadius of half its size shows a round feed. Where Env.CanPreviewCamera is false it shows an empty box of its style.
//
// The first time it shows, it asks for PermissionCamera, which needs NSCameraUsageDescription in apple.info; refused, it shows nothing and reports OnError, an *Error whose Code is CodeDenied.
type CameraPreview struct {
	// Device is the ID of one of Env.Cameras; "" shows the system's default camera. A device that is not connected shows nothing and reports OnError, an *Error whose Code is CodeNotFound.
	Device     string
	DeviceFunc func() string
	// Mirrored flips the picture left to right, as a mirror shows the user facing the camera.
	Mirrored     bool
	MirroredFunc func() bool
	// ResizeMode fits the picture into the view: Cover by default, Contain or Stretch. ScaleDown shows as Contain and Center as Cover, as a camera's picture is always scaled to the view.
	ResizeMode     ResizeMode
	ResizeModeFunc func() ResizeMode
	Style          Style
	StyleFunc      func() Style
	// OnError receives why the preview shows nothing: the camera refused (CodeDenied), the device missing (CodeNotFound), or the capture session failing to start.
	OnError   func(error)
	OnPress   func(PressEvent)
	OnLayout  func(Bounds)
	Ref       *Ref
	Label     string
	LabelFunc func() string
	TestID    string
}

// Render implements Node.
func (p CameraPreview) Render(cx *Scope) Node {
	return Show{When: cx.Env().CanPreviewCamera, Then: p.native,
		Else: func(*Scope) Node {
			return View{Style: p.Style, StyleFunc: p.StyleFunc, OnPress: p.OnPress, OnLayout: p.OnLayout, Ref: p.Ref, Label: p.Label, LabelFunc: p.LabelFunc, TestID: p.TestID}
		}}
}

func (p CameraPreview) native(*Scope) Node {
	style, styleFunc := cameraClip(p.Style), p.StyleFunc
	if styleFunc != nil {
		styleFunc = func() Style { return cameraClip(p.StyleFunc()) }
	}
	return Native{Component: driver.CameraPreviewComponent, Style: style, StyleFunc: styleFunc,
		OnPress: p.OnPress, OnLayout: p.OnLayout, Ref: p.Ref, Label: p.Label, LabelFunc: p.LabelFunc, TestID: p.TestID,
		PropsFunc: func() map[string]any {
			device, mirrored, mode := p.Device, p.Mirrored, p.ResizeMode
			if p.DeviceFunc != nil {
				device = p.DeviceFunc()
			}
			if p.MirroredFunc != nil {
				mirrored = p.MirroredFunc()
			}
			if p.ResizeModeFunc != nil {
				mode = p.ResizeModeFunc()
			}
			return map[string]any{"device": device, "mirrored": mirrored, "resizeMode": cameraResizeMode(mode)}
		},
		OnEvent: func(name string, data any) {
			if name == "error" && p.OnError != nil {
				p.OnError(cameraPreviewError(data))
			}
		}}
}

// cameraClip clips the picture to the preview's box and corners, which a filling picture overflows, unless the style says otherwise.
func cameraClip(s Style) Style {
	if s.Overflow == 0 {
		s.Overflow = Hidden
	}
	return s
}

// cameraResizeMode names the component's "resizeMode": Cover unless Contain, ScaleDown or Stretch.
func cameraResizeMode(m ResizeMode) string {
	switch m {
	case Contain, ScaleDown:
		return "contain"
	case Stretch:
		return "stretch"
	default:
		return "cover"
	}
}

// cameraPreviewError is the error OnError receives for the component's "error".
func cameraPreviewError(data any) error {
	e, _ := data.(CameraPreviewError)
	msg := e.Message
	if msg == "" {
		msg = "the camera preview shows nothing"
	}
	switch e.Reason {
	case "denied":
		return &Error{Code: CodeDenied, Message: msg, Err: fs.ErrPermission}
	case "not-found":
		return &Error{Code: CodeNotFound, Message: msg, Err: fs.ErrNotExist}
	default:
		return errors.New(msg)
	}
}
