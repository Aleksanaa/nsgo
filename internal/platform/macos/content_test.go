//go:build darwin && !ios

package macos

import (
	"strings"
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

func TestLargeTextClipsBackingStoreAndFollowsScroll(t *testing.T) {
	onMain(func() {
		loadAppKit()
		pool := objc.ID(apple.Class("NSAutoreleasePool")).Send(selNew)
		defer pool.Send(sel("drain"))
		s := &surface{native: objc.ID(classView).Send(selNew), animator: driver.NewAnimator(nil)}
		defer s.native.Send(selRelease)
		s.env.PixelRatio = 2

		scroll := s.create(driver.KindScroll, 1)
		v := s.create(driver.KindText, 2)
		s.views, s.root = []*view{nil, scroll, v}, 1
		defer s.delete(scroll, false)
		defer s.delete(v, false)
		v.up = scroll
		scroll.childHost().Send(selAddSubview, v.native)
		scroll.frame.Size = driver.Size{Width: 680, Height: 320}

		longLine := strings.Repeat("abcdefghij", 90)
		text := strings.Repeat(longLine+"\n", 45)
		prepared := apple.TextEngine{}.Prepare(&driver.AttributedText{
			Text:  text,
			Style: driver.TextStyle{Font: driver.Font{Family: driver.FontMonospace, Size: 12}, Color: driver.RGB(0)},
		})
		size := prepared.Measure(driver.Auto)
		v.layout = prepared.Layout(size).(*apple.Layout)
		prepared.Release()
		v.box = driver.Bounds{Size: size}
		v.frame.Size = size
		if !apple.NeedsClippedContent(driver.Bounds{Size: size}, 2) {
			t.Fatalf("test fixture size %+v did not exceed clipping threshold", size)
		}

		v.display()
		layer := v.contentLayer
		layer.Send(sel("displayIfNeeded"))
		if !v.clippedContent {
			t.Fatal("oversized text view did not enter clippedContent mode")
		}
		if layer.Send(sel("contents")) == 0 {
			t.Fatal("clipped large text did not draw")
		}
		f0 := objc.Send[apple.CGRect](layer, sel("frame"))
		if f0.Size.Width >= float64(size.Width) || f0.Size.Width > 680+apple.TextContentClipMargin+2 {
			t.Fatalf("initial clipped width = %v (full %v)", f0.Size.Width, size.Width)
		}

		// Scroll within the 128pt margin: frame and display stay untouched.
		scroll.sc.at.X = 60
		s.revisit()
		if objc.Send[bool](layer, sel("needsDisplay")) {
			t.Fatal("within-margin scroll dirtied clipped text layer")
		}
		if f1 := objc.Send[apple.CGRect](layer, sel("frame")); f1 != f0 {
			t.Fatalf("within-margin scroll moved frame from %+v to %+v", f0, f1)
		}

		// Scroll past the margin: layer shifts to cover the new visible slice and redraws.
		scroll.sc.at.X = 1000
		s.revisit()
		f2 := objc.Send[apple.CGRect](layer, sel("frame"))
		if f2.Origin.X > 1000 || f2.Origin.X+f2.Size.Width < 1680 {
			t.Fatalf("scrolled clipped frame %+v does not cover [1000, 1680]", f2)
		}
		if !objc.Send[bool](layer, sel("needsDisplay")) {
			t.Fatal("crossing clip margin did not schedule redraw")
		}
		layer.Send(sel("displayIfNeeded"))
		if layer.Send(sel("contents")) == 0 {
			t.Fatal("shifted clipped text did not draw")
		}

		// Scroll offscreen: backing store is discarded.
		scroll.sc.at.Y = size.Height + 200
		s.revisit()
		if layer.Send(sel("contents")) != 0 {
			t.Fatal("offscreen clipped text kept its backing store")
		}

		// Return onscreen at a different horizontal offset: immediately targets new slice.
		scroll.sc.at = driver.Point{X: 2000, Y: 0}
		s.revisit()
		f3 := objc.Send[apple.CGRect](layer, sel("frame"))
		if f3.Origin.X > 2000 || f3.Origin.X+f3.Size.Width < 2680 {
			t.Fatalf("returned clipped frame %+v does not cover [2000, 2680]", f3)
		}
		layer.Send(sel("displayIfNeeded"))
		if layer.Send(sel("contents")) == 0 {
			t.Fatal("returned clipped text did not draw")
		}

		// Enabling zoom on the enclosing scroll view restores the full unclipped frame even at 1x.
		scroll.sc.config.MinZoomScale = 0.5
		scroll.sc.config.MaxZoomScale = 2
		scroll.sc.zoom = 1
		s.revisit()
		if v.clippedContent {
			t.Fatal("oversized text under zoomable scroll view remained clipped at 1x")
		}
		f4 := objc.Send[apple.CGRect](layer, sel("frame"))
		if f4.Size.Width < float64(size.Width) || f4.Size.Height < float64(size.Height) {
			t.Fatalf("zoomable scroll frame = %+v, want full %+v", f4, size)
		}
	})
}
