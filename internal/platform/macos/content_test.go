//go:build darwin && !ios

package macos

import (
	"testing"

	"github.com/ebitengine/purego/objc"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/apple"
)

func TestTextContentLayerUsesRGBA8Format(t *testing.T) {
	onMain(func() {
		loadAppKit()
		pool := objc.ID(apple.Class("NSAutoreleasePool")).Send(selNew)
		defer pool.Send(sel("drain"))
		s := &surface{native: objc.ID(classView).Send(selNew), animator: driver.NewAnimator(nil)}
		defer s.native.Send(selRelease)
		s.env.PixelRatio = 2

		const qc = "/System/Library/Frameworks/QuartzCore.framework/QuartzCore"
		wantID := apple.Global(qc, "kCAContentsFormatRGBA8Uint")
		want := apple.GoString(wantID)
		if want == "" {
			t.Fatal("kCAContentsFormatRGBA8Uint symbol missing")
		}

		// Verify SetContentsFormatRGBA8 switches a layer back from RGBA16Float
		// even on non-XDR displays where CALayer already defaults to RGBA8Uint.
		if f16 := apple.Global(qc, "kCAContentsFormatRGBA16Float"); f16 != 0 {
			probe := objc.ID(apple.Class("CALayer")).Send(selNew)
			defer probe.Send(selRelease)
			apple.Msg(probe, sel("setContentsFormat:"), uintptr(f16))
			if got := apple.GoString(probe.Send(sel("contentsFormat"))); got == want {
				t.Fatalf("probe layer did not accept RGBA16Float, stayed %q", got)
			}
			apple.SetContentsFormatRGBA8(probe)
			if got := apple.GoString(probe.Send(sel("contentsFormat"))); got != want {
				t.Fatalf("SetContentsFormatRGBA8 left contentsFormat = %q, want %q", got, want)
			}
		}

		v := s.create(driver.KindText, 1)
		s.views, s.root = []*view{nil, v}, 1
		defer s.delete(v, false)
		prepared := apple.TextEngine{}.Prepare(&driver.AttributedText{
			Text:  "rgba8 text",
			Style: driver.TextStyle{Font: driver.Font{Size: 14}, Color: driver.RGB(0)},
		})
		size := prepared.Measure(driver.Auto)
		v.layout = prepared.Layout(size).(*apple.Layout)
		prepared.Release()
		v.box = driver.Bounds{Size: size}
		v.frame.Size = size
		v.display()
		if got := apple.GoString(v.contentLayer.Send(sel("contentsFormat"))); got != want {
			t.Fatalf("text contentLayer contentsFormat = %q, want %q", got, want)
		}
	})
}

func TestScrolledOutCanvasReleasesItsContentsAndDrawsAgain(t *testing.T) {
	onMain(func() {
		loadAppKit()
		pool := objc.ID(apple.Class("NSAutoreleasePool")).Send(selNew)
		defer pool.Send(sel("drain"))
		s := &surface{native: objc.ID(classView).Send(selNew), animator: driver.NewAnimator(nil)}
		defer s.native.Send(selRelease)
		s.env.PixelRatio = 2
		s.EnableCanvas()
		scroll := s.create(driver.KindScroll, 1)
		v := s.create(driver.KindCanvas, 2)
		s.views, s.root = []*view{nil, scroll, v}, 1
		defer s.delete(scroll, false)
		defer s.delete(v, false)
		v.up = scroll
		scroll.childHost().Send(selAddSubview, v.native)
		scroll.frame.Size = driver.Size{Width: 40, Height: 40}
		v.frame.Size = driver.Size{Width: 20, Height: 20}
		canvases.Load().apply(s, v, driver.NewDrawing(nil).FillRect(0, 0, 20, 20))
		layer := v.contentLayer
		layer.Send(sel("displayIfNeeded"))
		if layer.Send(sel("contents")) == 0 {
			t.Fatal("the visible canvas did not draw")
		}

		scroll.sc.at.Y = 40
		s.revisit()
		if layer.Send(sel("contents")) != 0 {
			t.Fatal("the offscreen canvas kept its backing store")
		}
		v.frame.Size.Height = 25
		v.sizeContent()
		layer.Send(sel("displayIfNeeded"))
		if layer.Send(sel("contents")) != 0 {
			t.Fatal("resizing redrew an offscreen canvas")
		}

		scroll.sc.at.Y = 0
		s.revisit()
		layer.Send(sel("displayIfNeeded"))
		if layer.Send(sel("contents")) == 0 {
			t.Fatal("the canvas did not redraw on returning to the viewport")
		}
	})
}

func TestZoomableScrollKeepsOffscreenCanvasBackingStore(t *testing.T) {
	onMain(func() {
		loadAppKit()
		pool := objc.ID(apple.Class("NSAutoreleasePool")).Send(selNew)
		defer pool.Send(sel("drain"))
		s := &surface{native: objc.ID(classView).Send(selNew), animator: driver.NewAnimator(nil)}
		defer s.native.Send(selRelease)
		s.env.PixelRatio = 2
		s.EnableCanvas()
		scroll := s.create(driver.KindScroll, 1)
		v := s.create(driver.KindCanvas, 2)
		s.views, s.root = []*view{nil, scroll, v}, 1
		defer s.delete(scroll, false)
		defer s.delete(v, false)
		v.up = scroll
		scroll.childHost().Send(selAddSubview, v.native)
		scroll.frame.Size = driver.Size{Width: 40, Height: 40}
		scroll.sc.config.MinZoomScale = 0.5
		scroll.sc.config.MaxZoomScale = 2
		scroll.sc.zoom = 1
		scroll.sc.at.Y = 50
		v.frame = driver.Bounds{Origin: driver.Point{Y: 50}, Size: driver.Size{Width: 20, Height: 20}}
		canvases.Load().apply(s, v, driver.NewDrawing(nil).FillRect(0, 0, 20, 20))
		layer := v.contentLayer
		layer.Send(sel("displayIfNeeded"))
		if layer.Send(sel("contents")) == 0 {
			t.Fatal("the visible canvas did not draw")
		}

		// Scroll away at 1x, then zoom out to 0.5x so y=50..70 re-enters the 40pt viewport ([0, 80)).
		scroll.sc.at.Y = 0
		s.revisit()
		scroll.sc.zoom = 0.5
		s.revisit()
		layer.Send(sel("displayIfNeeded"))
		if layer.Send(sel("contents")) == 0 {
			t.Fatal("zooming out revealed a canvas whose backing store was discarded at 1x")
		}
	})
}

func TestDiscardedAnimatedCanvasFullRedrawsOnReturn(t *testing.T) {
	onMain(func() {
		loadAppKit()
		pool := objc.ID(apple.Class("NSAutoreleasePool")).Send(selNew)
		defer pool.Send(sel("drain"))
		s := &surface{native: objc.ID(classView).Send(selNew), animator: driver.NewAnimator(nil)}
		defer s.native.Send(selRelease)
		s.env.PixelRatio = 2
		s.EnableCanvas()
		scroll := s.create(driver.KindScroll, 1)
		v := s.create(driver.KindCanvas, 2)
		s.views, s.root = []*view{nil, scroll, v}, 1
		defer s.delete(scroll, false)
		defer s.delete(v, false)
		v.up = scroll
		scroll.childHost().Send(selAddSubview, v.native)
		scroll.frame.Size = driver.Size{Width: 40, Height: 40}
		v.frame.Size = driver.Size{Width: 20, Height: 20}
		canvases.Load().apply(s, v, driver.NewDrawing(nil).FillRect(0, 0, 10, 10))
		layer := v.contentLayer
		layer.Send(sel("displayIfNeeded"))
		if layer.Send(sel("contents")) == 0 || len(v.played) == 0 {
			t.Fatal("the visible canvas did not draw")
		}

		// Scroll offscreen: backing store is discarded and v becomes stale while v.played stays populated.
		scroll.sc.at.Y = 40
		s.revisit()
		if layer.Send(sel("contents")) != 0 || !v.stale {
			t.Fatalf("offscreen canvas: contents=%v stale=%v, want 0 and true", layer.Send(sel("contents")), v.stale)
		}

		// Scroll back into view and invoke redrawAnimated before revisit() runs:
		// must fall through to a full display, re-enabling needsDisplayOnBoundsChange and re-registering v.
		scroll.sc.at.Y = 0
		v.redrawAnimated()
		if _, tracked := s.displayedContent[v]; !tracked {
			t.Fatal("redrawAnimated did not re-register canvas in displayedContent")
		}
		if !apple.MsgBool(layer, sel("needsDisplayOnBoundsChange")) {
			t.Fatal("redrawAnimated left needsDisplayOnBoundsChange false")
		}
		layer.Send(sel("displayIfNeeded"))
		if layer.Send(sel("contents")) == 0 {
			t.Fatal("redrawAnimated did not restore backing store")
		}
		s.revisit()
		if v.stale {
			t.Fatal("revisit did not clear stale on visible canvas")
		}
	})
}
