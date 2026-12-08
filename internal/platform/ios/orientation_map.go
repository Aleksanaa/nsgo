package ios

import "github.com/nsgo-dev/nsgo/internal/driver"

// This file builds on every system so tests check UIKit's UIInterfaceOrientation
// raw-value mapping on any host.

// mapInterfaceOrientation maps UIKit's UIInterfaceOrientation raw value to
// driver.Orientation. UIKit defines Portrait=1, PortraitUpsideDown=2,
// LandscapeRight=3 (home on right, top on left) and LandscapeLeft=4 (home on
// left, top on right).
func mapInterfaceOrientation(raw int) driver.Orientation {
	const (
		portrait           = 1
		portraitUpsideDown = 2
		landscapeRight     = 3
		landscapeLeft      = 4
	)
	switch raw {
	case portrait:
		return driver.OrientationPortrait
	case portraitUpsideDown:
		return driver.OrientationPortraitUpsideDown
	case landscapeRight:
		return driver.OrientationLandscapeRight
	case landscapeLeft:
		return driver.OrientationLandscapeLeft
	default:
		return 0
	}
}
