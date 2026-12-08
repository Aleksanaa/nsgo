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

		v.wheelBy(0, 40, mediaTime())
		v.wheelBy(0, 40, mediaTime())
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

		v.wheelBy(0, 40, mediaTime())
		v.tickScroll(v.sc.phase.start + scrollbar.Animation/6)
		shown := v.pos()
		v.wheelBy(0, -40, mediaTime())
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
