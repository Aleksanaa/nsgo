package windows

import (
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/scrollbar"
)

func TestWheelScrollAccumulatesAndReverses(t *testing.T) {
	c := scrollCandidate{frame: driver.Size{Height: 100}, content: driver.Size{Height: 500}}
	motion := &scrollbar.OffsetAnimation{To: driver.Point{Y: 48}, Start: time.Unix(0, 0)}
	c.offset, _ = scrollbar.WheelOffset(motion, motion.Start.Add(16*time.Millisecond))
	if c.offset.Y <= 0 || c.offset.Y >= 48 {
		t.Fatalf("first frame offset = %v, want an intermediate offset", c.offset)
	}
	next, reversed := wheelScrollCandidate(c, motion, driver.Point{Y: 48}, false)
	to, moved := scrollCandidateOffset(next, driver.Point{Y: 48}, false)
	if reversed || !moved || to.Y != 96 {
		t.Fatalf("second notch = (%v, %v, reversed %v), want 96", to, moved, reversed)
	}
	next, reversed = wheelScrollCandidate(c, motion, driver.Point{Y: -48}, false)
	to, moved = scrollCandidateOffset(next, driver.Point{Y: -48}, false)
	if !reversed || !moved || to.Y != 0 {
		t.Fatalf("reverse = (%v, %v, reversed %v), want movement toward zero", to, moved, reversed)
	}
	// Reversing before the first frame still cancels the forward destination.
	c.offset = driver.Point{}
	next, reversed = wheelScrollCandidate(c, motion, driver.Point{Y: -48}, false)
	if !reversed || next.offset != c.offset {
		t.Fatalf("reverse at start = (%v, %v)", next.offset, reversed)
	}
}

func TestWheelScrollChainsAtPendingEdge(t *testing.T) {
	outer := scrollCandidate{frame: driver.Size{Height: 100}, content: driver.Size{Height: 500}}
	inner := scrollCandidate{frame: driver.Size{Height: 100}, content: driver.Size{Height: 150}, offset: driver.Point{Y: 10}}
	inner, _ = wheelScrollCandidate(inner, &scrollbar.OffsetAnimation{To: driver.Point{Y: 50}}, driver.Point{Y: 48}, false)
	i, to, _ := pickScrollCandidate([]scrollCandidate{outer, inner}, driver.Point{Y: 48})
	if i != 0 || to.Y != 48 {
		t.Fatalf("pending inner edge = (%d, %v), want outer at 48", i, to)
	}
	inner.content.Height = 120
	inner, _ = wheelScrollCandidate(inner, &scrollbar.OffsetAnimation{To: driver.Point{Y: 100}}, driver.Point{Y: 48}, false)
	if inner.offset.Y != 20 {
		t.Fatalf("resized pending offset = %v, want 20", inner.offset)
	}
}

func TestWheelScrollHorizontalAndZoom(t *testing.T) {
	horizontal := scrollCandidate{
		scroll: driver.ScrollConfig{Horizontal: true}, frame: driver.Size{Width: 100},
		content: driver.Size{Width: 500}, offset: driver.Point{X: 20},
	}
	motion := &scrollbar.OffsetAnimation{To: driver.Point{X: 48}}
	for _, delta := range []driver.Point{{X: -48}, {Y: -48}} {
		c, reversed := wheelScrollCandidate(horizontal, motion, delta, true)
		if !reversed || c.offset != horizontal.offset {
			t.Fatalf("horizontal reverse %v = (%v, %v)", delta, c.offset, reversed)
		}
	}
	c, _ := wheelScrollCandidate(horizontal, motion, driver.Point{Y: 48}, true)
	i, to, fallback := pickScrollCandidate([]scrollCandidate{c}, driver.Point{Y: 48})
	if i != 0 || to.X != 96 || !fallback {
		t.Fatalf("horizontal fallback = (%d, %v, %v)", i, to, fallback)
	}
	vertical := scrollCandidate{frame: driver.Size{Height: 100}, content: driver.Size{Height: 500}, offset: driver.Point{Y: 48}}
	delta := driver.Point{Y: -48}
	fallback = !hasScrollOnAxis([]scrollCandidate{vertical, horizontal}, false)
	c, reversed := wheelScrollCandidate(horizontal, motion, delta, fallback)
	i, to, _ = pickScrollCandidate([]scrollCandidate{vertical, c}, delta)
	if reversed || c.offset != motion.To || i != 0 || to.Y != 0 {
		t.Fatalf("vertical wheel disturbed horizontal motion: horizontal=%v reversed=%v target=(%d, %v)", c.offset, reversed, i, to)
	}
	zoom := scrollCandidate{
		scroll: driver.ScrollConfig{MinZoomScale: 1, MaxZoomScale: 4}, zoom: 2,
		frame: driver.Size{Width: 100, Height: 100}, content: driver.Size{Width: 100, Height: 100},
		offset: driver.Point{X: 10, Y: 15},
	}
	c, reversed = wheelScrollCandidate(zoom, &scrollbar.OffsetAnimation{To: driver.Point{X: 30, Y: 200}}, driver.Point{X: 48}, false)
	i, to, fallback = pickScrollCandidate([]scrollCandidate{c}, driver.Point{X: 48})
	if reversed || i != 0 || to != (driver.Point{X: 78, Y: 100}) || fallback {
		t.Fatalf("zoom pending pan = (%d, %v, %v, reversed %v)", i, to, fallback, reversed)
	}
}
