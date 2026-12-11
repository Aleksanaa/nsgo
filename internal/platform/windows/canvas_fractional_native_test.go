//go:build windows

package windows

import (
	"image"
	"math"
	"testing"
	"unsafe"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

func drawImageAtScale(t *testing.T, g *gfx, width, height int, scale float32, draw func(p *painter), w *window) *image.RGBA {
	t.Helper()
	pw := uint32(math.Ceil(float64(width) * float64(scale)))
	ph := uint32(math.Ceil(float64(height) * float64(scale)))
	props := bitmapProperties1{format: dxgiFormatBGRA, alphaMode: d2dAlphaPremultiplied, dpiX: 96 * scale,
		dpiY: 96 * scale, options: d2dBitmapTarget}
	var target, readable *comObject
	if failed(g.dc.callSize(dcCreateBitmap, pw, ph, 0, 0, uintptr(unsafe.Pointer(&props)), uintptr(unsafe.Pointer(&target)))) {
		t.Fatal("no target bitmap")
	}
	defer target.release()
	props.options = d2dBitmapCPURead | d2dBitmapCannotDraw
	if failed(g.dc.callSize(dcCreateBitmap, pw, ph, 0, 0, uintptr(unsafe.Pointer(&props)), uintptr(unsafe.Pointer(&readable)))) {
		t.Fatal("no readable bitmap")
	}
	defer readable.release()
	g.dc.call(dcSetTarget, target.ptr())
	g.dc.callF(rtSetDpi, 0b11, f32(96*scale), f32(96*scale))
	g.dc.call(rtBeginDraw)
	white := colorF{1, 1, 1, 1}
	g.dc.call(rtClear, uintptr(unsafe.Pointer(&white)))
	p := newPainter(w, g)
	p.setTransform(identity)
	draw(p)
	p.release()
	if hr := g.dc.call(rtEndDraw, 0, 0); failed(hr) {
		t.Fatal(hresultError("EndDraw", hr))
	}
	g.dc.call(dcSetTarget, 0)
	readable.call(bitmapCopyFromBitmap, 0, target.ptr(), 0)
	var mapped struct {
		pitch uint32
		bits  *byte
	}
	if failed(readable.call(bitmapMap, d2dMapRead, uintptr(unsafe.Pointer(&mapped)))) {
		t.Fatal("cannot map the pixels")
	}
	img := image.NewRGBA(image.Rect(0, 0, int(pw), int(ph)))
	rows := unsafe.Slice(mapped.bits, int(mapped.pitch)*int(ph))
	for y := range int(ph) {
		for x := range int(pw) {
			b := rows[y*int(mapped.pitch)+x*4:]
			img.Pix[y*img.Stride+x*4+0] = b[2] + 255 - b[3]
			img.Pix[y*img.Stride+x*4+1] = b[1] + 255 - b[3]
			img.Pix[y*img.Stride+x*4+2] = b[0] + 255 - b[3]
			img.Pix[y*img.Stride+x*4+3] = 255
		}
	}
	readable.call(bitmapUnmap)
	return img
}

// TestCanvasOffscreenSharpUnderFractionalScale verifies that an offscreen-backed
// canvas (DrawClear / non-SourceOver composite) placed at a fractional device
// pixel under 1.5x scaling snaps to the device pixel grid and preserves 1:1
// texel mapping without bilinear blur (#3747).
func TestCanvasOffscreenSharpUnderFractionalScale(t *testing.T) {
	g, err := devices()
	if err != nil {
		t.Skip(err)
	}
	const scale = 1.5
	const ox, oy = 13, 25  // 19.5px, 37.5px at 1.5x
	const cw, ch = 101, 60 // 151.5px -> 152px offscreen width, 90px height

	d := driver.NewDrawing(nil)
	d.Clear(0, 0, cw, ch)
	d.SetFillColor(driver.RGB(0xffffff)).FillRect(0, 0, cw, ch)
	// 20*1.5 = 30px, 10*1.5 = 15px, 2*1.5 = 3px wide, 30*1.5 = 45px tall.
	d.SetFillColor(driver.RGB(0x000000)).FillRect(20, 10, 2, 30)

	w := &window{scale: scale, animator: driver.NewAnimator(nil)}
	canvas := &view{
		id:      2,
		kind:    driver.KindCanvas,
		frame:   driver.Bounds{Origin: driver.Point{X: ox, Y: oy}, Size: driver.Size{Width: cw, Height: ch}},
		style:   driver.ViewStyle{Opacity: 1},
		drawing: d,
	}
	root := &view{
		id:       1,
		kind:     driver.KindView,
		frame:    driver.Bounds{Size: driver.Size{Width: 160, Height: 120}},
		style:    driver.ViewStyle{Opacity: 1},
		children: []*view{canvas},
	}
	canvas.parent = root
	defer canvas.canvasCache.release()

	img := drawImageAtScale(t, g, 160, 120, scale, func(p *painter) {
		p.draw(root, identity, 0, 0)
	}, w)

	// Snapped origin is (20, 38), so the bar spans x in [50, 53) and y in [53, 98).
	b := img.Bounds()
	rowY := 38 + 30
	blackH, grayH := 0, 0
	for x := b.Min.X; x < b.Max.X; x++ {
		r, _, _, _ := img.At(x, rowY).RGBA()
		switch {
		case r < 0x2000:
			blackH++
		case r < 0xe000:
			grayH++
		}
	}
	if blackH != 3 || grayH != 0 {
		t.Errorf("horizontal scan at y=%d: %d black and %d gray pixels, want 3 black and 0 gray", rowY, blackH, grayH)
	}

	colX := 20 + 31
	blackV, grayV := 0, 0
	for y := b.Min.Y; y < b.Max.Y; y++ {
		r, _, _, _ := img.At(colX, y).RGBA()
		switch {
		case r < 0x2000:
			blackV++
		case r < 0xe000:
			grayV++
		}
	}
	if blackV != 45 || grayV != 0 {
		t.Errorf("vertical scan at x=%d: %d black and %d gray pixels, want 45 black and 0 gray", colX, blackV, grayV)
	}
}
