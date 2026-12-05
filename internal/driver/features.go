package driver

import "sync/atomic"

// Feature enablers let each backend link its shader, canvas, video, web view, native-component and GPU-view code only into apps that use one (docs/architecture/layers.md, What an app links).
//
// Core's element mount methods type-assert the tree's TextEngine (unwrapping wrappers via PlatformUnwrapper) to the matching interface and call its method before the batch commits. When an app never uses that element, no reachable call site mentions the interface method, so Go's linker drops the backend's implementation and everything reachable only through it.

// PlatformUnwrapper returns the wrapped backend platform so core can reach its optional feature enablers without the wrapper referencing them.
type PlatformUnwrapper interface {
	UnwrapPlatform() any
}

// ShaderEnabler is implemented by backends whose shader handling links on demand.
type ShaderEnabler interface {
	EnableShaders()
}

// CanvasEnabler is implemented by backends whose canvas drawing links on demand.
type CanvasEnabler interface {
	EnableCanvas()
}

// CanvasShaderEnabler is implemented by backends whose canvases shade
// with programs (Drawing.DrawShader, Drawing.SetShader) through code that
// links on demand.
type CanvasShaderEnabler interface {
	EnableCanvasShaders()
}

// VideoEnabler is implemented by backends whose video player links on demand.
type VideoEnabler interface {
	EnableVideo()
}

// WebViewEnabler is implemented by backends whose web view links on demand.
type WebViewEnabler interface {
	EnableWebView()
}

// NativeEnabler is implemented by backends whose native-component bridge links on demand.
type NativeEnabler interface {
	EnableNative()
}

// GPUEnabler is implemented by backends whose GPU view handling links on demand.
type GPUEnabler interface {
	EnableGPU()
}

// Service enablers let a backend link a service's handling only into apps that ask for it, as the feature enablers do for elements: core's call that sends the service's first item type-asserts the platform to the enabler and calls it before the batch commits.

// Service holds the handler of a service an app asks for, which the backend's enabler stores as core first sends the service's item: until then the backend reaches none of the service's code, so an app that never asks links none of it.
type Service[F any] struct{ handle atomic.Pointer[F] }

// Enable stores f, unless an earlier call stored one.
func (s *Service[F]) Enable(f F) {
	if s.handle.Load() == nil {
		s.handle.Store(&f)
	}
}

// Get returns the handler, or false before the service is enabled.
func (s *Service[F]) Get() (F, bool) {
	if f := s.handle.Load(); f != nil {
		return *f, true
	}
	var zero F
	return zero, false
}

// AuthSessionEnabler is implemented by backends whose sign-in sessions (ItemAuthSession) link on demand.
type AuthSessionEnabler interface {
	EnableAuthSessions()
}

// ClipboardImageEnabler is implemented by backends whose image copying (ItemSetClipboardImage) links on demand.
type ClipboardImageEnabler interface {
	EnableClipboardImages()
}

// AudioEnabler is implemented by backends whose sounds and players (ItemAudio) link on demand.
type AudioEnabler interface {
	EnableAudio()
}

// PermissionEnabler is implemented by backends whose permission checks, prompts and guides (ItemPermission) link on demand.
type PermissionEnabler interface {
	EnablePermissions()
}

// SensorEnabler is implemented by backends whose motion and location sensors (ItemSensor) link on demand.
type SensorEnabler interface {
	EnableSensors()
}

// SpeechEnabler is implemented by backends whose speech recognition (ItemSpeech) links on demand.
type SpeechEnabler interface {
	EnableSpeech()
}

// CameraEnabler is implemented by backends whose camera, which takes photos (ItemTakePhoto) and scans codes (ItemScanCode), links on demand.
type CameraEnabler interface {
	EnableCamera()
}

// ImageEnabler is implemented by backends whose Image views, which load and decode their sources, link on demand.
type ImageEnabler interface {
	EnableImages()
}

// ImageSizeEnabler is implemented by backends whose image size reads (ItemImageInfo) link on demand.
type ImageSizeEnabler interface {
	EnableImageSizes()
}

// MenuIconEnabler is implemented by backends whose menu items' icons (MenuEntry.Icon) decode through code that links on demand.
type MenuIconEnabler interface {
	EnableMenuIcons()
}

// GPUSubmitter is implemented by backends that run a GPU view's frames off the commit. Core connects it when an app mounts a GPU view, so the frame path links only then.
type GPUSubmitter interface {
	SubmitGPU(GPUFrame)
}

// AppRestarter is set by nsgo.Run (internal/backend) to a value implementing Restarter on desktops. Only core's Scope.Restart type-asserts it and takes its method, so, as with the feature enablers, an app that never restarts links none of what starting a process takes (os/exec).
var AppRestarter any

// Restarter starts the program again with args once this process has exited.
type Restarter interface {
	RestartApp(args []string) error
}
