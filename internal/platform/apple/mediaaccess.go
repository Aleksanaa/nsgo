//go:build darwin

package apple

import (
	"sync"

	"github.com/ebitengine/purego"
	"github.com/ebitengine/purego/objc"
)

const (
	mediaAccessibilityPath = "/System/Library/Frameworks/MediaAccessibility.framework/MediaAccessibility"

	maCaptionDomainUser        = 1 // kMACaptionAppearanceDomainUser
	maCaptionDisplayTypeAlways = 2 // kMACaptionAppearanceDisplayTypeAlwaysOn
)

var (
	mediaAccessOnce          sync.Once
	maCaptionDisplayType     func(domain int) int
	maDimFlashingLightsCheck func() bool
)

func loadMediaAccessibility() {
	mediaAccessOnce.Do(func() {
		lib, err := loadOptional(mediaAccessibilityPath)
		if err != nil {
			return
		}
		if addr, err := purego.Dlsym(lib, "MACaptionAppearanceGetDisplayType"); err == nil && addr != 0 {
			purego.RegisterFunc(&maCaptionDisplayType, addr)
		}
		if addr, err := purego.Dlsym(lib, "MADimFlashingLightsEnabled"); err == nil && addr != 0 {
			purego.RegisterFunc(&maDimFlashingLightsCheck, addr)
		}
	})
}

// CaptionsEnabled reports whether the user asked MediaAccessibility to always show captions or subtitles.
func CaptionsEnabled() bool {
	loadMediaAccessibility()
	if maCaptionDisplayType == nil {
		return false
	}
	return maCaptionDisplayType(maCaptionDomainUser) == maCaptionDisplayTypeAlways
}

// DimFlashingLightsEnabled reports whether the user asked MediaAccessibility to dim flashing or strobing lights (macOS 13.3+, iOS/tvOS 16.4+).
func DimFlashingLightsEnabled() bool {
	loadMediaAccessibility()
	if maDimFlashingLightsCheck == nil {
		return false
	}
	return maDimFlashingLightsCheck()
}

// ObserveMediaAccessibility calls changed on the main thread whenever MediaAccessibility reports caption or flashing-light preference changes, until the returned function stops it.
func ObserveMediaAccessibility(changed func()) func() {
	loadMediaAccessibility()
	center := objc.ID(Class("NSNotificationCenter")).Send(sel("defaultCenter"))
	refresh := func(objc.ID) { changed() }
	stopCaptions := Observe(center, Global(mediaAccessibilityPath, "kMACaptionAppearanceSettingsChangedNotification"), refresh)
	stopFlashing := Observe(center, Global(mediaAccessibilityPath, "kMADimFlashingLightsChangedNotification"), refresh)
	return func() {
		stopCaptions()
		stopFlashing()
	}
}
