//go:build darwin && !ios

package macos

import (
	"github.com/ebitengine/purego/objc"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/apple"
)

// imageView is what a view showing an image holds, an apple.ImageView, which only EnableImages makes: a view's image is an interface, so an app that shows no Image links none of its loading and decoding.
type imageView interface {
	Configure(*driver.ImageConfig)
	SetStyle(*driver.ViewStyle)
	Layout(apple.CGSize)
	Start(ratio float64)
	HitTest(driver.Point) (hit, animated bool)
	Close()
}

var (
	images          driver.Service[func(*view) imageView]
	authSessions    driver.Service[func(*surface, uint32, driver.AuthRequest)]
	clipboardImages driver.Service[func([]byte)]
	audios          driver.Service[func(*surface, *driver.MountItem)]
	permissions     driver.Service[func(*surface, uint32, driver.PermissionRequest)]
	sensorRuns      driver.Service[func(*surface, *driver.MountItem)]
	speeches        driver.Service[func(*surface, *driver.MountItem)]
	cameras         driver.Service[func(*surface, *driver.MountItem)]
	imageSizes      driver.Service[func(*surface, *driver.MountItem)]
	menuIcons       driver.Service[func(objc.ID, driver.MenuIcon)]
)

// EnableImageSizes implements driver.ImageSizeEnabler.
func (*surface) EnableImageSizes() {
	imageSizes.Enable(func(s *surface, it *driver.MountItem) { apple.ImageInfo(it, s.engine.Dispatch) })
}

// EnableImages implements driver.ImageEnabler.
func (*surface) EnableImages() {
	images.Enable(func(v *view) imageView {
		iv := apple.NewImageView(v.native.Send(selLayer))
		iv.Dispatch = v.report
		iv.AlphaChanged = func() { v.surface.pointer.tested = false }
		return iv
	})
}

// EnableAuthSessions implements driver.AuthSessionEnabler.
func (*surface) EnableAuthSessions() { authSessions.Enable((*surface).authSession) }

// EnableClipboardImages implements driver.ClipboardImageEnabler.
func (*surface) EnableClipboardImages() { clipboardImages.Enable(setClipboardImage) }

// EnableAudio implements driver.AudioEnabler.
func (*surface) EnableAudio() {
	audios.Enable(func(s *surface, it *driver.MountItem) {
		if s.audio == nil {
			s.audio = apple.NewAudio(s.engine.Dispatch)
		}
		s.audio.Handle(it.Count, it.Audio())
	})
}

// EnablePermissions implements driver.PermissionEnabler.
func (*surface) EnablePermissions() { permissions.Enable((*surface).permission) }

// EnableSensors implements driver.SensorEnabler.
func (*surface) EnableSensors() {
	sensorRuns.Enable(func(s *surface, it *driver.MountItem) { s.sensors.Handle(it, s.engine.Dispatch, false, true) })
}

// EnableSpeech implements driver.SpeechEnabler.
func (*surface) EnableSpeech() {
	speeches.Enable(func(s *surface, it *driver.MountItem) { apple.HandleSpeech(it.Count, *it.Speech(), s.engine.Dispatch) })
}

// EnableCamera implements driver.CameraEnabler.
func (*surface) EnableCamera() {
	cameras.Enable(func(s *surface, it *driver.MountItem) {
		if it.Kind == driver.ItemScanCode {
			s.scanCode(*it.Scan(), it.Count)
		} else {
			s.takePhoto(*it.Pick(), it.Count)
		}
	})
}

// EnableMenuIcons implements driver.MenuIconEnabler.
func (*surface) EnableMenuIcons() { menuIcons.Enable(setMenuIcon) }

// applyMenuIcon attaches icon to an NSMenuItem once an app has given a menu item an icon (EnableMenuIcons): until then no menu has one, and the decoders stay unlinked.
func applyMenuIcon(it objc.ID, icon driver.MenuIcon) {
	if set, ok := menuIcons.Get(); ok && !icon.Empty() {
		set(it, icon)
	}
}
