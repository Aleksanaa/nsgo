//go:build ios

package ios

import (
	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/apple"
)

// imageView is what a view showing an image holds, an apple.ImageView, which only EnableImages makes: a view's image is an interface, so an app that shows no Image links none of its loading and decoding.
type imageView interface {
	Configure(*driver.ImageConfig)
	SetStyle(*driver.ViewStyle)
	Layout(apple.CGSize)
	Start(ratio float64)
	Close()
}

// The services an app asks for, which their enablers store as core first sends their items (driver.Service).
var (
	images          driver.Service[func(*surface, *view) imageView]
	authSessions    driver.Service[func(*surface, *driver.MountItem)]
	clipboardImages driver.Service[func([]byte)]
	audios          driver.Service[func(*surface, *driver.MountItem)]
	permissions     driver.Service[func(*surface, uint32, driver.PermissionRequest)]
	sensorRuns      driver.Service[func(*surface, *driver.MountItem)]
	speeches        driver.Service[func(*surface, *driver.MountItem)]
	cameras         driver.Service[func(*surface, *driver.MountItem)]
	imageSizes      driver.Service[func(*surface, *driver.MountItem)]
)

// EnableImages implements driver.ImageEnabler.
func (*surface) EnableImages() {
	images.Enable(func(s *surface, v *view) imageView {
		iv := apple.NewImageView(v.native.Send(selLayer))
		iv.Dispatch = v.report
		iv.Changed = s.dirtyPictureInPictures
		return iv
	})
}

// EnableImageSizes implements driver.ImageSizeEnabler.
func (*surface) EnableImageSizes() {
	imageSizes.Enable(func(s *surface, it *driver.MountItem) { apple.ImageInfo(it, s.engine.Dispatch) })
}

// EnableAuthSessions implements driver.AuthSessionEnabler.
func (*surface) EnableAuthSessions() {
	authSessions.Enable(func(s *surface, it *driver.MountItem) {
		if onTV() {
			if ev, ok := driver.NoAuthSession(it); ok {
				s.engine.Dispatch(ev)
			}
		} else if it.Auth() != nil {
			apple.HandleAuthSession(it.Count, *it.Auth(), s.uiWindow, s.engine.Dispatch)
		}
	})
}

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
	sensorRuns.Enable(func(s *surface, it *driver.MountItem) { s.sensors.Handle(it, s.engine.Dispatch, !onTV(), !onTV()) })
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
