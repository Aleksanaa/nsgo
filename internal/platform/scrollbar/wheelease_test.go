package scrollbar

import (
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

func TestWheelBaseAccumulatesAndReverses(t *testing.T) {
	var c driver.ScrollConfig
	frame, content := driver.Size{Height: 100}, driver.Size{Height: 500}
	motion := &OffsetAnimation{To: driver.Point{Y: 48}, Start: time.Unix(0, 0)}
	shown, _ := WheelOffset(motion, motion.Start.Add(16*time.Millisecond))
	if shown.Y <= 0 || shown.Y >= 48 {
		t.Fatalf("first frame offset = %v, want an intermediate offset", shown)
	}
	if base, reversed := WheelBase(&c, frame, content, 1, shown, motion, driver.Point{Y: 48}, false); reversed || base.Y != 48 {
		t.Fatalf("second notch = (%v, reversed %v), want the pending 48", base, reversed)
	}
	if base, reversed := WheelBase(&c, frame, content, 1, shown, motion, driver.Point{Y: -48}, false); !reversed || base != shown {
		t.Fatalf("reverse = (%v, reversed %v), want the displayed %v", base, reversed, shown)
	}
	// Reversing before the first frame still cancels the forward destination.
	if base, reversed := WheelBase(&c, frame, content, 1, driver.Point{}, motion, driver.Point{Y: -48}, false); !reversed || base != (driver.Point{}) {
		t.Fatalf("reverse at start = (%v, %v)", base, reversed)
	}
	// The pending destination is clamped to the limits the content has now.
	if base, _ := WheelBase(&c, frame, driver.Size{Height: 120}, 1, driver.Point{Y: 10}, &OffsetAnimation{To: driver.Point{Y: 100}}, driver.Point{Y: 48}, false); base.Y != 20 {
		t.Fatalf("resized pending offset = %v, want 20", base)
	}
	if base, reversed := WheelBase(&c, frame, content, 1, driver.Point{Y: 7}, nil, driver.Point{Y: 48}, false); reversed || base.Y != 7 {
		t.Fatalf("no pending motion = (%v, %v), want the displayed offset", base, reversed)
	}
}

func TestWheelBaseAxes(t *testing.T) {
	horizontal := driver.ScrollConfig{Horizontal: true}
	frame, content := driver.Size{Width: 100}, driver.Size{Width: 500}
	shown := driver.Point{X: 20}
	motion := &OffsetAnimation{To: driver.Point{X: 48}}
	for _, delta := range []driver.Point{{X: -48}, {Y: -48}} {
		if base, reversed := WheelBase(&horizontal, frame, content, 1, shown, motion, delta, true); !reversed || base != shown {
			t.Fatalf("horizontal reverse %v = (%v, %v)", delta, base, reversed)
		}
	}
	if base, reversed := WheelBase(&horizontal, frame, content, 1, shown, motion, driver.Point{Y: -48}, false); reversed || base != motion.To {
		t.Fatalf("vertical turn without fallback disturbed horizontal motion: (%v, %v)", base, reversed)
	}
	zoom := driver.ScrollConfig{MinZoomScale: 1, MaxZoomScale: 4}
	square := driver.Size{Width: 100, Height: 100}
	base, reversed := WheelBase(&zoom, square, square, 2, driver.Point{X: 10, Y: 15}, &OffsetAnimation{To: driver.Point{X: 30, Y: 200}}, driver.Point{X: 48}, false)
	if reversed || base != (driver.Point{X: 30, Y: 100}) {
		t.Fatalf("zoom pending pan = (%v, reversed %v), want {30 100}", base, reversed)
	}
}

func TestWheelOffsetFramesAndRebase(t *testing.T) {
	motion := &OffsetAnimation{From: driver.Point{X: 10, Y: 20}, To: driver.Point{X: 58, Y: 116}, Start: time.Unix(0, 0)}
	last := motion.From
	for elapsed := time.Duration(0); elapsed < Animation; elapsed += 16 * time.Millisecond {
		at, done := WheelOffset(motion, motion.Start.Add(elapsed))
		if done || at.X < last.X || at.Y < last.Y || at.X >= motion.To.X || at.Y >= motion.To.Y {
			t.Fatalf("frame at %v = (%v, %v), previous %v", elapsed, at, done, last)
		}
		last = at
	}
	at, done := WheelOffset(motion, motion.Start.Add(Animation))
	if !done || at != motion.To {
		t.Fatalf("final frame = (%v, %v), want %v", at, done, motion.To)
	}
	before, _ := WheelOffset(motion, motion.Start.Add(100*time.Millisecond))
	RebaseOffset(&driver.ScrollConfig{}, before, driver.Point{Y: 30}, motion, nil)
	after, _ := WheelOffset(motion, motion.Start.Add(100*time.Millisecond))
	if d := after.Y - before.Y - 30; after.X != before.X || d > 1e-4 || d < -1e-4 {
		t.Fatalf("rebase moved %v to %v, want +30 Y", before, after)
	}
}
