//go:build ios && nsgotest

package ios

import (
	"strings"
	"testing"

	"github.com/ebitengine/purego/objc"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/apple"
)

func TestScrolledOutCanvasReleasesItsContentsAndDrawsAgain(t *testing.T) {
	onMainSync(func() {
		host := objc.ID(apple.Class("UIView")).Send(selNew)
		defer host.Send(selRelease)
		s := &surface{native: host, animator: driver.NewAnimator(nil), accessories: map[driver.NodeID]*view{}}
		s.env.PixelRatio = 3
		s.EnableCanvas()

		scroll := s.create(driver.KindScroll, 1)
		v := s.create(driver.KindCanvas, 2)
		s.views, s.root = []*view{nil, scroll, v}, 1
		defer s.delete(scroll, false)
		defer s.delete(v, false)
		v.up = scroll
		scroll.children().Send(selAddSubview, v.native)
		scroll.frame.Size = driver.Size{Width: 40, Height: 40}
		v.frame = driver.Bounds{Origin: driver.Point{Y: 200}, Size: driver.Size{Width: 20, Height: 20}}

		// Offscreen canvas defers layer allocation and backing store.
		canvases.Load().apply(s, v, driver.NewDrawing(nil).FillRect(0, 0, 20, 20))
		if v.contentLayer != 0 || !s.content.IsStale(v) {
			t.Fatalf("offscreen canvas: contentLayer=%v stale=%v, want 0 and true", v.contentLayer, s.content.IsStale(v))
		}

		// Scroll into view: creates layer, stays synchronous, populates contents.
		scroll.sc.at.Y = 180
		s.revisit()
		layer := v.contentLayer
		if layer == 0 {
			t.Fatal("entering viewport did not create contentLayer")
		}
		if apple.MsgBool(layer, sel("drawsAsynchronously")) {
			t.Fatal("static canvas enabled drawsAsynchronously on first display")
		}
		layer.Send(sel("displayIfNeeded"))
		if layer.Send(sel("contents")) == 0 {
			t.Fatal("visible canvas did not draw")
		}

		// Scroll out of view: evicts backing store and disables bounds-change redraw.
		scroll.sc.at.Y = 0
		s.revisit()
		if layer.Send(sel("contents")) != 0 {
			t.Fatal("offscreen canvas kept its backing store")
		}
		v.frame.Size.Height = 25
		v.sizeContent()
		layer.Send(sel("displayIfNeeded"))
		if layer.Send(sel("contents")) != 0 {
			t.Fatal("resizing redrew an offscreen canvas")
		}

		// Scroll back into view: restores backing store.
		scroll.sc.at.Y = 180
		s.revisit()
		layer.Send(sel("displayIfNeeded"))
		if layer.Send(sel("contents")) == 0 {
			t.Fatal("canvas did not redraw on returning to the viewport")
		}
	})
}

func TestLargeTextAt3xClipsBackingStoreAndFollowsScroll(t *testing.T) {
	onMainSync(func() {
		host := objc.ID(apple.Class("UIView")).Send(selNew)
		defer host.Send(selRelease)
		s := &surface{native: host, animator: driver.NewAnimator(nil), accessories: map[driver.NodeID]*view{}}
		s.env.PixelRatio = 3

		scroll := s.create(driver.KindScroll, 1)
		v := s.create(driver.KindText, 2)
		s.views, s.root = []*view{nil, scroll, v}, 1
		defer s.delete(scroll, false)
		defer s.delete(v, false)
		v.up = scroll
		scroll.children().Send(selAddSubview, v.native)
		scroll.frame.Size = driver.Size{Width: 390, Height: 600}

		text := strings.Repeat("Tall iOS 3x Retina line of text to exceed 4096px height.\n", 320)
		prepared := apple.TextEngine{}.Prepare(&driver.AttributedText{
			Text:  text,
			Style: driver.TextStyle{Font: driver.Font{Size: 16}, Color: driver.RGB(0)},
		})
		size := prepared.Measure(390)
		v.layout = prepared.Layout(size).(*apple.Layout)
		prepared.Release()
		v.box = driver.Bounds{Size: size}
		v.frame.Size = size
		if !apple.NeedsClippedContent(driver.Bounds{Size: size}, 3) {
			t.Fatalf("fixture size %+v did not exceed 3x clipping budget", size)
		}

		v.display()
		layer := v.contentLayer
		layer.Send(sel("displayIfNeeded"))
		if !s.content.IsClipped(v) {
			t.Fatal("oversized 3x text view did not enter clipped mode")
		}
		if layer.Send(sel("contents")) == 0 {
			t.Fatal("clipped 3x text did not draw")
		}
		f0 := objc.Send[apple.CGRect](layer, sel("frame"))
		if f0.Size.Height >= float64(size.Height) || f0.Size.Height > 600+apple.TextContentClipMargin+2 {
			t.Fatalf("initial 3x clipped height = %v (full %v)", f0.Size.Height, size.Height)
		}

		// Scroll past the clip margin: layer shifts to cover the new visible slice.
		scroll.sc.at.Y = 1500
		s.revisit()
		f1 := objc.Send[apple.CGRect](layer, sel("frame"))
		if f1.Origin.Y > 1500 || f1.Origin.Y+f1.Size.Height < 2100 {
			t.Fatalf("scrolled 3x clipped frame %+v does not cover [1500, 2100]", f1)
		}
		layer.Send(sel("displayIfNeeded"))
		if layer.Send(sel("contents")) == 0 {
			t.Fatal("shifted 3x clipped text did not draw")
		}

		// Scroll completely offscreen: backing store is evicted.
		scroll.sc.at.Y = size.Height + 200
		s.revisit()
		if layer.Send(sel("contents")) != 0 {
			t.Fatal("offscreen 3x clipped text kept its backing store")
		}
	})
}

func TestAdaptiveCanvasDrawsAsynchronously(t *testing.T) {
	onMainSync(func() {
		host := objc.ID(apple.Class("UIView")).Send(selNew)
		defer host.Send(selRelease)
		s := &surface{native: host, animator: driver.NewAnimator(nil), accessories: map[driver.NodeID]*view{}}
		s.env.PixelRatio = 3
		s.EnableCanvas()

		v := s.create(driver.KindCanvas, 1)
		s.views, s.root = []*view{nil, v}, 1
		defer s.delete(v, false)
		v.frame.Size = driver.Size{Width: 40, Height: 40}
		canvases.Load().apply(s, v, driver.NewDrawing(nil).FillRect(0, 0, 40, 40))

		layer := v.contentLayer
		for i := range apple.FrequentCanvasPaints - 1 {
			v.display()
			layer.Send(sel("displayIfNeeded"))
			if apple.MsgBool(layer, sel("drawsAsynchronously")) {
				t.Fatalf("paint %d enabled drawsAsynchronously below threshold", i+1)
			}
		}

		// 10th paint within one second flips drawsAsynchronously on.
		v.display()
		layer.Send(sel("displayIfNeeded"))
		if !apple.MsgBool(layer, sel("drawsAsynchronously")) {
			t.Fatal("frequent canvas did not enable drawsAsynchronously at 10 paints/sec")
		}
	})
}
