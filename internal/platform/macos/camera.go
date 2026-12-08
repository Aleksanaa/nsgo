//go:build darwin && !ios

package macos

import (
	"slices"
	"sync"

	"github.com/ebitengine/purego/objc"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/apple"
)

// cameraProbe asks AVFoundation for the default video device, which runs its device discovery.
var cameraProbe = func() bool { return apple.ScanCamera() != 0 }

// cameraList lists the video capture devices CameraPreview can show, which runs device discovery too.
var cameraList = apple.Cameras

// camera is Environment.Camera, ScanCode, CameraPreview and Cameras, which every environment refresh reads.
var camera = &cameraWatch{}

// cameraWatch keeps whether the Mac has a camera, and its cameras: probed once, on first use, and again only when AVFoundation reports a device connected or disconnected, as device discovery is slow and logs on every call, and a refresh can run every frame (#2813).
type cameraWatch struct {
	mu        sync.Mutex
	started   bool
	available bool
	devices   []driver.CameraDevice
	changed   []func()
	// probe, list and observe are cameraProbe, cameraList and observeCameraDevices unless a test sets them; observe calls its function on the main thread whenever a device comes or goes.
	probe   func() bool
	list    func() []driver.CameraDevice
	observe func(func())
}

// Started reports whether the camera has been probed at least once.
func (c *cameraWatch) Started() bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.started
}

// Available reports whether a camera is available.
func (c *cameraWatch) Available() bool {
	c.mu.Lock()
	if c.started {
		defer c.mu.Unlock()
		return c.available
	}
	c.started = true
	observe := c.observe
	if observe == nil {
		observe = observeCameraDevices
	}
	c.mu.Unlock()
	// Observed before the probe, so a device that comes in between is not missed.
	observe(c.update)
	available, devices := c.probeNow()
	c.mu.Lock()
	defer c.mu.Unlock()
	c.available, c.devices = available, devices
	return available
}

// Devices returns the cameras, as probed with Available.
func (c *cameraWatch) Devices() []driver.CameraDevice {
	c.Available()
	c.mu.Lock()
	defer c.mu.Unlock()
	return slices.Clone(c.devices)
}

// OnChange calls fn on the main thread whenever the camera's availability or the cameras change.
func (c *cameraWatch) OnChange(fn func()) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.changed = append(c.changed, fn)
}

// update probes again after a device came or went, and tells the listeners when availability or the cameras changed.
func (c *cameraWatch) update() {
	available, devices := c.probeNow()
	c.mu.Lock()
	changed := available != c.available || !slices.Equal(devices, c.devices)
	c.available, c.devices = available, devices
	listeners := c.changed
	c.mu.Unlock()
	if changed {
		for _, fn := range listeners {
			fn()
		}
	}
}

func (c *cameraWatch) probeNow() (bool, []driver.CameraDevice) {
	probe, list := c.probe, c.list
	if probe == nil {
		probe = cameraProbe
	}
	if list == nil {
		list = cameraList
	}
	var ok bool
	var devs []driver.CameraDevice
	apple.WithPool(func() {
		ok, devs = probe(), list()
	})
	return ok, devs
}

// observeCameraDevices calls fn on the main thread when AVFoundation reports a capture device connected or disconnected, for the app's life.
func observeCameraDevices(fn func()) {
	apple.WithPool(func() {
		const avFoundation = "/System/Library/Frameworks/AVFoundation.framework/AVFoundation"
		center := objc.ID(apple.Class("NSNotificationCenter")).Send(sel("defaultCenter"))
		for _, name := range []string{"AVCaptureDeviceWasConnectedNotification", "AVCaptureDeviceWasDisconnectedNotification"} {
			apple.Observe(center, apple.Global(avFoundation, name), func(objc.ID) { fn() })
		}
	})
}
