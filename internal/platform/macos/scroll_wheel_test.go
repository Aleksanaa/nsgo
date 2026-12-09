//go:build darwin && !ios

package macos

import (
	"testing"

	"github.com/ebitengine/purego/objc"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/apple"
	"github.com/nsgo-dev/nsgo/internal/platform/scrollbar"
)

// TestAMouseWheelEasesWhereItsTurnsAddUp turns a mouse wheel over a
// scroll view in a window: the turns ease to where they add up, rows
// landing above carry that movement along, a reversed turn moves on from
// the shown offset, and the view rests once the wheel stops.
func TestAMouseWheelEasesWhereItsTurnsAddUp(t *testing.T) {
	onMain(func() {
		loadAppKit()
		window := objc.ID(apple.Class("NSWindow")).Send(selAlloc).Send(sel("initWithContentRect:styleMask:backing:defer:"),
			apple.Rect(40, 40, 100, 200), uint(0), uint(2), false)
		window.Send(sel("setReleasedWhenClosed:"), false)
		s := &surface{native: objc.ID(classView).Send(selNew), animator: driver.NewAnimator(nil)}
		window.Send(sel("setContentView:"), s.native)
		defer func() {
			window.Send(sel("close"))
			window.Send(selRelease)
			s.native.Send(selRelease)
		}()
		defer func() { s.closed = true }() // what the moves put off stays undone
		v := s.create(driver.KindScroll, 1)
		defer v.native.Send(selRelease)
		defer delete(views, v.native)
		s.native.Send(selAddSubview, v.native)
		s.views = []*view{nil, v}
		v.frame = driver.Bounds{Size: driver.Size{Width: 100, Height: 200}}
		v.sc.content = driver.Size{Width: 100, Height: 2000}
		v.sc.ticking = true // the test steps the frames
		v.moveTo(300)

		v.wheelBy(0, 40, mediaTime(), false)
		v.wheelBy(0, 40, mediaTime(), false)
		p := v.sc.phase
		if v.pos() != 300 || p.kind != wheeling || p.from != 300 || p.to != 380 || p.duration != scrollbar.Animation {
			t.Fatalf("two turns: offset %v, phase %+v; want 300 easing to 380", v.pos(), p)
		}
		v.tickScroll(p.start + scrollbar.Animation/3)
		mid := v.pos()
		if mid <= 300 || mid >= 380 {
			t.Fatalf("mid-ease offset = %v, want between 300 and 380", mid)
		}
		v.scrollBy(driver.Point{Y: 100})
		if v.pos() != mid+100 || v.sc.phase.to != 480 {
			t.Fatalf("after rows landed above: offset %v, easing to %v; want %v easing to 480", v.pos(), v.sc.phase.to, mid+100)
		}
		v.tickScroll(p.start + scrollbar.Animation)
		if v.pos() != 480 || v.sc.phase.kind != wheeling || v.sc.phase.duration != 0 {
			t.Fatalf("the ease ended at %v with phase %+v, want 480 still wheeling", v.pos(), v.sc.phase)
		}

		v.wheelBy(0, 40, mediaTime(), false)
		v.tickScroll(v.sc.phase.start + scrollbar.Animation/6)
		shown := v.pos()
		v.wheelBy(0, -40, mediaTime(), false)
		if p := v.sc.phase; p.from != shown || p.to != shown-40 {
			t.Fatalf("reversed turn = %+v, want %v easing to %v", p, shown, shown-40)
		}
		end := v.sc.phase.start + scrollbar.Animation
		v.tickScroll(end)
		v.tickScroll(end + scrollbar.WheelIdle + 1)
		if v.pos() != shown-40 || v.sc.phase.kind != atRest {
			t.Fatalf("after the wheel stopped: offset %v, phase %v; want %v at rest", v.pos(), v.sc.phase.kind, shown-40)
		}
	})
}

// TestPrecisePhaselessWheelMovesDirectly sends phaseless pixel-continuous
// scroll events (hasPreciseScrollingDeltas true, as smooth-scrolling utilities
// like Mos and smooth wheels emit) through wheelEvent: each moves the scroll
// view directly without adding another ease on top, cancels any in-flight
// discrete wheel ease from the shown offset, and settles once idle.
func TestPrecisePhaselessWheelMovesDirectly(t *testing.T) {
	onMain(func() {
		loadAppKit()
		loadTestScrollCG()
		window := objc.ID(apple.Class("NSWindow")).Send(selAlloc).Send(sel("initWithContentRect:styleMask:backing:defer:"),
			apple.Rect(40, 40, 100, 200), uint(0), uint(2), false)
		window.Send(sel("setReleasedWhenClosed:"), false)
		s := &surface{native: objc.ID(classView).Send(selNew), animator: driver.NewAnimator(nil)}
		window.Send(sel("setContentView:"), s.native)
		defer func() {
			window.Send(sel("close"))
			window.Send(selRelease)
			s.native.Send(selRelease)
		}()
		defer func() { s.closed = true }()
		v := s.create(driver.KindScroll, 1)
		defer v.native.Send(selRelease)
		defer delete(views, v.native)
		s.native.Send(selAddSubview, v.native)
		s.views = []*view{nil, v}
		s.wheels.chain = []*view{v}
		v.frame = driver.Bounds{Size: driver.Size{Width: 100, Height: 200}}
		v.sc.content = driver.Size{Width: 100, Height: 2000}
		v.sc.ticking = true
		v.moveTo(300)

		makePhaseless := func(dy int32, continuous bool) objc.ID {
			const unitPixel, unitLine = 0, 1
			const fieldContinuous = 88
			unit := uint32(unitLine)
			if continuous {
				unit = unitPixel
			}
			cg := testCGCreateScrollWheel2(0, unit, 2, dy, 0, 0)
			defer apple.Release(cg)
			if continuous {
				testCGSetIntField(cg, fieldContinuous, 1)
			}
			return objc.ID(apple.Class("NSEvent")).Send(sel("eventWithCGEvent:"), cg)
		}

		// Precise phaseless events (negative CG dy scrolls down) move directly.
		for _, step := range []struct {
			dy   int32
			want driver.Points
		}{
			{-12, 312},
			{-10, 322},
			{-8, 330},
			{6, 324},
		} {
			ev := makePhaseless(step.dy, true)
			if !objc.Send[bool](ev, sel("hasPreciseScrollingDeltas")) {
				t.Fatal("pixel scroll event reported hasPreciseScrollingDeltas = false")
			}
			if !s.wheelEvent(ev) {
				t.Fatalf("wheelEvent(precise dy=%d) = false, want true", step.dy)
			}
			if p := v.sc.phase; v.pos() != step.want || p.kind != wheeling || p.duration != 0 {
				t.Fatalf("after precise dy=%d: offset %v, phase %+v; want %v direct (duration 0)", step.dy, v.pos(), p, step.want)
			}
		}

		// A discrete line event still eases over scrollbar.Animation.
		lineEv := makePhaseless(-1, false)
		if objc.Send[bool](lineEv, sel("hasPreciseScrollingDeltas")) {
			t.Fatal("line scroll event reported hasPreciseScrollingDeltas = true")
		}
		if !s.wheelEvent(lineEv) {
			t.Fatal("wheelEvent(discrete line) = false, want true")
		}
		if p := v.sc.phase; v.pos() != 324 || p.duration != scrollbar.Animation || p.to != 364 {
			t.Fatalf("after discrete line: offset %v, phase %+v; want 324 easing to 364", v.pos(), p)
		}

		// A precise event mid-ease cancels the ease from the shown offset and does not drift afterward.
		v.tickScroll(v.sc.phase.start + scrollbar.Animation/4)
		shown := v.pos()
		if !s.wheelEvent(makePhaseless(-10, true)) {
			t.Fatal("wheelEvent(precise mid-ease) = false, want true")
		}
		if p := v.sc.phase; v.pos() != shown+10 || p.duration != 0 {
			t.Fatalf("precise mid-ease: offset %v, phase %+v; want %v direct (duration 0)", v.pos(), p, shown+10)
		}
		last := v.sc.phase.last
		v.tickScroll(last + scrollbar.WheelIdle/2)
		if v.pos() != shown+10 || v.sc.phase.kind != wheeling {
			t.Fatalf("drifted after precise event: offset %v, phase %v; want %v still wheeling", v.pos(), v.sc.phase.kind, shown+10)
		}
		v.tickScroll(last + scrollbar.WheelIdle + 1)
		if v.pos() != shown+10 || v.sc.phase.kind != atRest {
			t.Fatalf("after precise idle: offset %v, phase %v; want %v atRest", v.pos(), v.sc.phase.kind, shown+10)
		}
	})
}
