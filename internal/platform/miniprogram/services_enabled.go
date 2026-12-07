//go:build js && wasm

package miniprogram

import (
	"syscall/js"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/canvas2d"
	"github.com/nsgo-dev/nsgo/internal/platform/canvasmesh"
)

// Optional services linked only when core calls their enablers.
var (
	mpCanvasImages   driver.Service[func(*surface, driver.NodeID, *bool) func(driver.ImageSource, bool) (js.Value, float64, bool)]
	mpCanvasTextures driver.Service[func(*surface, driver.NodeID, *bool) func(driver.ImageSource) canvasmesh.Texture]
	mpImageKeep      driver.Service[func(*surface, string)]
	mpImageRelease   driver.Service[func(*surface, string)]
	mpImageLimit     driver.Service[func(*surface, int64)]
	mpImageSizes     driver.Service[func(*surface, *driver.MountItem)]
	mpFilePickers    driver.Service[func(*surface, *driver.MountItem)]
	mpCameras        driver.Service[func(*surface, *driver.MountItem)]
	mpPermissions    driver.Service[func(*surface, uint32, driver.PermissionRequest)]
	mpSpeaks         driver.Service[func(*surface, *driver.MountItem)]
)

// EnableImages implements driver.ImageEnabler.
func (*surface) EnableImages() {
	mpImageKeep.Enable(func(s *surface, key string) { s.images.keep(key) })
	mpImageRelease.Enable(func(s *surface, key string) { s.images.release(key) })
	mpImageLimit.Enable(func(s *surface, n int64) { s.images.setLimit(n) })
}

// EnableCanvasImages implements driver.CanvasImageEnabler.
func (*surface) EnableCanvasImages() {
	canvas2d.EnableImages()
	mpCanvasImages.Enable((*surface).canvasImageResolver)
	mpImageKeep.Enable(func(s *surface, key string) { s.images.keep(key) })
	mpImageRelease.Enable(func(s *surface, key string) { s.images.release(key) })
	mpImageLimit.Enable(func(s *surface, n int64) { s.images.setLimit(n) })
}

// EnableCanvasVertices implements driver.CanvasVerticesEnabler.
func (*surface) EnableCanvasVertices() {
	canvas2d.EnableVertices()
	mpCanvasTextures.Enable((*surface).canvasTextureResolver)
}

// EnableImageSizes implements driver.ImageSizeEnabler.
func (*surface) EnableImageSizes() { mpImageSizes.Enable((*surface).imageInfo) }

// EnableFilePickers implements driver.FilePickerEnabler.
func (*surface) EnableFilePickers() {
	mpFilePickers.Enable(func(s *surface, it *driver.MountItem) {
		switch it.Kind {
		case driver.ItemPickImages:
			s.pickImages(*it.Pick(), it.Count, "album")
		case driver.ItemPickFiles:
			s.pickFiles(*it.Files(), it.Count)
		case driver.ItemOpenFile:
			s.openFile(it.Open(), it.Count)
		}
	})
}

// EnableCamera implements driver.CameraEnabler.
func (*surface) EnableCamera() {
	mpCameras.Enable(func(s *surface, it *driver.MountItem) {
		s.pickImages(*it.Pick(), it.Count, "camera")
	})
}

// EnablePermissions implements driver.PermissionEnabler.
func (*surface) EnablePermissions() { mpPermissions.Enable((*surface).permission) }

// EnableSpeak implements driver.SpeakEnabler.
func (*surface) EnableSpeak() { mpSpeaks.Enable((*surface).speak) }
