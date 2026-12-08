//go:build js && wasm

package web

import (
	"image/color"
	"math"
	"syscall/js"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

// TestWebSVGRendersIconsFlagsAndPreserveAspectRatio verifies that driver.SVG on
// js/wasm renders Lucide-style currentColor icons, multi-color flags,
// preserveAspectRatio modes, scaled vectors, and DrawSVGIn through the browser
// accurately and keeps SVG entries out of canvasImages cache eviction.
func TestWebSVGRendersIconsFlagsAndPreserveAspectRatio(t *testing.T) {
	doc := js.Global().Get("document")
	if !doc.Truthy() {
		t.Skip("run with nsgo test -target web")
	}
	s := &surface{
		doc:      doc,
		env:      driver.Environment{PixelRatio: 2},
		animator: driver.NewAnimator(nil),
	}
	s.EnableCanvas()
	s.EnableCanvasImages()
	v := s.create(1, driver.KindCanvas)
	v.size = driver.Size{Width: 96, Height: 96}
	doc.Get("body").Call("appendChild", v.el)
	t.Cleanup(func() {
		s.canvasImages.clear()
		s.svgImages.clear()
		v.listeners.release()
		v.el.Call("remove")
	})

	paintAndWait := func(d *driver.Drawing) {
		t.Helper()
		s.setDrawing(v, d)
		deadline := time.Now().Add(5 * time.Second)
		for s.svgImages.hasPending() {
			if time.Now().After(deadline) {
				t.Fatal("timed out waiting for browser SVG image decode")
			}
			time.Sleep(time.Millisecond)
		}
	}

	// 1. Multi-color country flag (no currentColor): red/white/blue vertical stripes
	//    drawn at 96x64 centered inside a 96x96 canvas (192x192 backing pixels at 2x DPR).
	flag, err := driver.ParseSVG([]byte(`<svg viewBox="0 0 30 20">
		<rect x="0" y="0" width="10" height="20" fill="#0055a4"/>
		<rect x="10" y="0" width="10" height="20" fill="#ffffff"/>
		<rect x="20" y="0" width="10" height="20" fill="#ef4135"/>
	</svg>`))
	if err != nil {
		t.Fatalf("ParseSVG(flag): %v", err)
	}
	d := driver.NewDrawing(nil)
	flag.Draw(d, driver.Size{Width: 96, Height: 96}, driver.RGB(0x00ff00))
	paintAndWait(d)

	// Top letterbox margin (y=8 in 192px canvas, which is y=4pt < 16pt top margin) must be transparent.
	assertColorNear(t, "flag top margin", rgbaAt(v.inner, 96, 8), color.RGBA{}, 2)
	// Left stripe (blue #0055a4), middle stripe (white #ffffff), right stripe (red #ef4135).
	assertColorNear(t, "flag left stripe", rgbaAt(v.inner, 32, 96), color.RGBA{R: 0x00, G: 0x55, B: 0xa4, A: 0xff}, 2)
	assertColorNear(t, "flag center stripe", rgbaAt(v.inner, 96, 96), color.RGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff}, 2)
	assertColorNear(t, "flag right stripe", rgbaAt(v.inner, 160, 96), color.RGBA{R: 0xef, G: 0x41, B: 0x35, A: 0xff}, 2)

	// 2. Lucide-style currentColor icon scaled 4x (24pt viewBox -> 96pt -> 192px at 2x DPR).
	//    Verify both color substitution (opaque + translucent) and crisp vector edges.
	icon, err := driver.ParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
		<rect x="4" y="4" width="16" height="16"/>
	</svg>`))
	if err != nil {
		t.Fatalf("ParseSVG(icon): %v", err)
	}
	d = driver.NewDrawing(nil)
	icon.Draw(d, driver.Size{Width: 96, Height: 96}, driver.RGB(0x11aa44))
	paintAndWait(d)

	// In 24x24 scaled to 192x192 (8px per SVG unit):
	// Stroke is centered on x=4 (32px) with width 2 (16px: x in [24..40]), so x=32,y=96 is solid stroke,
	// x=96,y=96 is hollow interior, x=12,y=96 is outside.
	// Also check crispness across the x=24px stroke boundary: x=22 must be transparent and x=26 opaque
	// (if the browser rasterized at 24x24 and upscaled 8x, both would be blurred).
	assertColorNear(t, "icon stroke opaque", rgbaAt(v.inner, 32, 96), color.RGBA{R: 0x11, G: 0xaa, B: 0x44, A: 0xff}, 2)
	assertColorNear(t, "icon stroke crisp outside edge", rgbaAt(v.inner, 22, 96), color.RGBA{}, 2)
	assertColorNear(t, "icon stroke crisp inside edge", rgbaAt(v.inner, 26, 96), color.RGBA{R: 0x11, G: 0xaa, B: 0x44, A: 0xff}, 2)
	assertColorNear(t, "icon hollow center", rgbaAt(v.inner, 96, 96), color.RGBA{}, 2)
	assertColorNear(t, "icon outside", rgbaAt(v.inner, 12, 96), color.RGBA{}, 2)

	// Re-draw same icon with translucent currentColor.
	d = driver.NewDrawing(nil)
	icon.Draw(d, driver.Size{Width: 96, Height: 96}, driver.RGBA(0xff4400, 0.5))
	paintAndWait(d)
	assertColorNear(t, "icon stroke translucent", rgbaAt(v.inner, 32, 96), color.RGBA{R: 0xff, G: 0x44, B: 0x00, A: 0x80}, 4)

	// 3. Mixed fixed + currentColor SVG drawn via Drawing.DrawSVGIn with SetFillColor.
	mixed, err := driver.ParseSVG([]byte(`<svg viewBox="0 0 20 20">
		<rect x="0" y="0" width="10" height="20" fill="currentColor"/>
		<rect x="10" y="0" width="10" height="20" fill="#2244cc"/>
	</svg>`))
	if err != nil {
		t.Fatalf("ParseSVG(mixed): %v", err)
	}
	d = driver.NewDrawing(nil)
	d.SetFillColor(driver.RGB(0xee8800)).DrawSVGIn(mixed, 8, 8, 80, 80)
	paintAndWait(d)
	assertColorNear(t, "mixed currentColor half", rgbaAt(v.inner, 56, 96), color.RGBA{R: 0xee, G: 0x88, B: 0x00, A: 0xff}, 2)
	assertColorNear(t, "mixed fixed half", rgbaAt(v.inner, 136, 96), color.RGBA{R: 0x22, G: 0x44, B: 0xcc, A: 0xff}, 2)

	// 4. preserveAspectRatio="xMinYMin slice" clips overflow to the target rectangle.
	sliced, err := driver.ParseSVG([]byte(`<svg viewBox="0 0 40 20" preserveAspectRatio="xMinYMin slice">
		<rect x="0" y="0" width="20" height="20" fill="#00aa00"/>
		<rect x="20" y="0" width="20" height="20" fill="#aa0000"/>
	</svg>`))
	if err != nil {
		t.Fatalf("ParseSVG(sliced): %v", err)
	}
	d = driver.NewDrawing(nil)
	d.DrawSVGIn(sliced, 10, 10, 40, 40)
	paintAndWait(d)
	// Inside target [10..50]pt -> [20..100]px: only the left green half fits, right red half is clipped outside x=50pt (100px).
	assertColorNear(t, "sliced inside", rgbaAt(v.inner, 60, 60), color.RGBA{R: 0x00, G: 0xaa, B: 0x00, A: 0xff}, 2)
	assertColorNear(t, "sliced clipped right", rgbaAt(v.inner, 130, 60), color.RGBA{}, 2)

	// 5. Mismatched width/height vs viewBox (width=30 height=30 viewBox="0 0 3 1"):
	//    must NOT double-letterbox when drawn into 96x32.
	wide, err := driver.ParseSVG([]byte(`<svg width="30" height="30" viewBox="0 0 3 1">
		<rect x="0" y="0" width="3" height="1" fill="#9900cc"/>
	</svg>`))
	if err != nil {
		t.Fatalf("ParseSVG(wide): %v", err)
	}
	d = driver.NewDrawing(nil)
	d.DrawSVGIn(wide, 0, 0, 96, 32)
	paintAndWait(d)
	// Full 96x32pt (192x64px) must be purple, including top and bottom rows (y=4px, y=60px).
	assertColorNear(t, "wide top", rgbaAt(v.inner, 96, 4), color.RGBA{R: 0x99, G: 0x00, B: 0xcc, A: 0xff}, 2)
	assertColorNear(t, "wide bottom", rgbaAt(v.inner, 96, 60), color.RGBA{R: 0x99, G: 0x00, B: 0xcc, A: 0xff}, 2)

	// 6. SVG cache isolation: SetImageCacheLimit(0) must not evict cached SVG icons.
	s.setImageCacheLimit(0)
	if s.svgImages.len() == 0 {
		t.Fatal("SetImageCacheLimit(0) evicted cached SVG documents")
	}
}

func assertColorNear(t *testing.T, label string, got, want color.RGBA, tol int) {
	t.Helper()
	diff := func(a, b uint8) int { return int(math.Abs(float64(int(a) - int(b)))) }
	if diff(got.R, want.R) > tol || diff(got.G, want.G) > tol || diff(got.B, want.B) > tol || diff(got.A, want.A) > tol {
		t.Errorf("%s: got %+v, want %+v (tol %d)", label, got, want, tol)
	}
}
