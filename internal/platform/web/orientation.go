package web

import "github.com/nsgo-dev/nsgo/internal/driver"

// This file builds on every system so tests check browser ScreenOrientation.type
// parsing and lock-mode mapping on any host.

// parseScreenOrientation maps W3C ScreenOrientation.type to driver.Orientation
// using UIKit's UIInterfaceOrientation convention:
//   - "portrait-primary"    -> OrientationPortrait
//   - "portrait-secondary"  -> OrientationPortraitUpsideDown
//   - "landscape-primary"   -> OrientationLandscapeRight (device turned 90° CCW; natural bottom on right, top on left)
//   - "landscape-secondary" -> OrientationLandscapeLeft (device turned 90° CW; natural bottom on left, top on right)
func parseScreenOrientation(typ string) driver.Orientation {
	switch typ {
	case "portrait-primary":
		return driver.OrientationPortrait
	case "portrait-secondary":
		return driver.OrientationPortraitUpsideDown
	case "landscape-primary":
		return driver.OrientationLandscapeRight
	case "landscape-secondary":
		return driver.OrientationLandscapeLeft
	default:
		return 0
	}
}

func browserOrientation(mask driver.Orientation, current string) string {
	const portrait = driver.OrientationPortrait | driver.OrientationPortraitUpsideDown
	switch mask {
	case portrait | driver.OrientationLandscape:
		return "any"
	case portrait:
		return "portrait"
	case driver.OrientationLandscape:
		return "landscape"
	}
	first := ""
	for _, direction := range []struct {
		flag driver.Orientation
		name string
	}{
		{driver.OrientationPortrait, "portrait-primary"},
		{driver.OrientationPortraitUpsideDown, "portrait-secondary"},
		{driver.OrientationLandscapeRight, "landscape-primary"},
		{driver.OrientationLandscapeLeft, "landscape-secondary"},
	} {
		if mask&direction.flag != 0 {
			if direction.name == current {
				return current
			}
			if first == "" {
				first = direction.name
			}
		}
	}
	return first
}
