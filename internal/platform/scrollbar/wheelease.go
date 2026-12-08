package scrollbar

import (
	"time"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

// WheelBase returns the offset a wheel turn of delta moves on from while
// motion, the wheel's eased movement of the view, is pending: its
// destination clamped to the view's current limits, so fast turns keep
// their distance and pass on to an outer view once it reaches an edge.
// A turn against motion is reversed and moves on from the displayed
// offset, even when it cannot move this view at all. A horizontal view
// takes a vertical turn only with horizontalFallback.
func WheelBase(c *driver.ScrollConfig, frame, content driver.Size, zoom float64, offset driver.Point, motion *OffsetAnimation, delta driver.Point, horizontalFallback bool) (base driver.Point, reversed bool) {
	if motion == nil {
		return offset, false
	}
	dx, dy := delta.X, delta.Y
	if !c.Zooms() {
		if c.Horizontal {
			if dx == 0 && horizontalFallback {
				dx = dy
			}
			dy = 0
		} else {
			dx = 0
		}
	}
	if (motion.To.X-offset.X)*dx < 0 || (motion.To.Y-offset.Y)*dy < 0 {
		return offset, true
	}
	if c.Zooms() {
		return ClampZoomOffset(c, frame, content, motion.To, zoom), false
	}
	return Clamp(c, frame, content, motion.To), false
}

// WheelOffset returns where motion shows the offset at now, easing out
// over Animation so a notch responds on the first frame, and whether it
// arrived.
func WheelOffset(motion *OffsetAnimation, now time.Time) (driver.Point, bool) {
	x := min(max(float64(now.Sub(motion.Start))/float64(Animation), 0), 1)
	e := driver.Points(EaseOut(x))
	return driver.Point{
		X: motion.From.X + (motion.To.X-motion.From.X)*e,
		Y: motion.From.Y + (motion.To.Y-motion.From.Y)*e,
	}, x >= 1
}
