package windows

import (
	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/scrollbar"
)

// wheelScrollCandidate moves c on from the pending destination of motion
// (scrollbar.WheelBase), reporting a reversed turn.
func wheelScrollCandidate(c scrollCandidate, motion *scrollbar.OffsetAnimation, delta driver.Point, horizontalFallback bool) (candidate scrollCandidate, reversed bool) {
	c.offset, reversed = scrollbar.WheelBase(&c.scroll, c.frame, c.content, c.zoom, c.offset, motion, delta, horizontalFallback)
	return c, reversed
}
