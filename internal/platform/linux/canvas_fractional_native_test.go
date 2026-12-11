//go:build linux && !android

package linux

import (
	"image"
	"math"
	"testing"
	"unsafe"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

// midGrayInkRatio returns the share of ink pixels (luma < 245 on a white
// background) that fall in the anti-aliased mid-gray band (64 <= luma < 245),
// along with the total ink pixel count. Lower values indicate sharper glyphs.
func midGrayInkRatio(img *image.RGBA, area image.Rectangle) (ratio float64, ink int) {
	b := area.Intersect(img.Bounds())
	midGray := 0
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			off := y*img.Stride + x*4
			r, g, bl := int(img.Pix[off]), int(img.Pix[off+1]), int(img.Pix[off+2])
			luma := (299*r + 587*g + 114*bl) / 1000
			if luma < 245 {
				ink++
				if luma >= 64 {
					midGray++
				}
			}
		}
	}
	if ink == 0 {
		return 0, 0
	}
	return float64(midGray) / float64(ink), ink
}

// cairoSurfaceRGBA reads a Cairo ARGB32 (premultiplied BGRA) image surface
// into an RGBA image.
func cairoSurfaceRGBA(surface uintptr, w, h int) *image.RGBA {
	data := cairoImageSurfaceGetData(surface)
	stride := int(cairoImageSurfaceGetStride(surface))
	rows := unsafe.Slice((*byte)(cPointer(data)), stride*h)
	return bgraSliceToRGBA(rows, stride, w, h)
}

func bgraSliceToRGBA(rows []byte, stride, w, h int) *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := range h {
		for x := range w {
			p := rows[y*stride+x*4:]
			dst := img.Pix[y*img.Stride+x*4:]
			dst[0], dst[1], dst[2], dst[3] = p[2], p[1], p[0], p[3]
		}
	}
	return img
}

// renderNodeCairo rasterizes a GskRenderNode at fractional scale into a
// pw × ph RGBA image through GSK's Cairo draw path.
func renderNodeCairo(node uintptr, scale float64, pw, ph int) *image.RGBA {
	surf := cairoImageSurfaceCreate(0, int32(pw), int32(ph))
	defer cairoSurfaceDestroy(surf)
	cr := cairoCreate(surf)
	defer cairoDestroy(cr)
	cairoScale(cr, scale, scale)
	gskRenderNodeDraw(node, cr)
	cairoSurfaceFlush(surf)
	return cairoSurfaceRGBA(surf, pw, ph)
}

// renderNodeGSK rasterizes a GskRenderNode at fractional scale through a
// realized GskRenderer when a display is available, returning nil otherwise.
func renderNodeGSK(node uintptr, scale float64, pw, ph int) *image.RGBA {
	if !gtkDisplayReady() {
		return nil
	}
	renderer := trayRenderer()
	if renderer == 0 {
		return nil
	}
	bindEffects()
	snap := gtkSnapshotNew()
	gtkSnapshotScale(snap, float32(scale), float32(scale))
	gtkSnapshotAppendNode(snap, node)
	scaled := gtkSnapshotFreeToNode(snap)
	if scaled == 0 {
		return nil
	}
	defer gskRenderNodeUnref(scaled)
	tex := gskRendererRenderTexture(renderer, scaled, &grapheneRect{0, 0, float32(pw), float32(ph)})
	if tex == 0 {
		return nil
	}
	defer gObjectUnref(tex)
	w, h := int(gdkTextureGetWidth(tex)), int(gdkTextureGetHeight(tex))
	if w <= 0 || h <= 0 {
		return nil
	}
	pix := make([]byte, w*h*4)
	gdkTextureDownload(tex, unsafe.Pointer(&pix[0]), uintptr(w*4))
	return bgraSliceToRGBA(pix, w*4, w, h)
}

// TestCanvasFractionalScaleSharpness verifies that under fractional scaling
// (1.5x and 133% / 160/120), a core.Canvas positioned on a fractional device
// pixel snaps onto the device pixel grid so its rendered glyphs match the
// sharpness of its own Cairo raster surface and of a sibling core.Text node
// (#3747).
func TestCanvasFractionalScaleSharpness(t *testing.T) {
	if err := openLibs(); err != nil {
		t.Skip(err)
	}

	const sample = "Hamburgefonstiv 0123456789"
	const fontSize = 15

	scales := []struct {
		name  string
		ratio float64
	}{
		{"1.5x", 1.5},
		{"1.3333x", 160.0 / 120.0},
	}

	for _, sc := range scales {
		t.Run(sc.name, func(t *testing.T) {
			const sceneW, sceneH = 420.0, 96.0
			const canvasY, canvasH = 25.0, 56.0

			w := &window{
				animator: driver.NewAnimator(nil),
				env:      driver.Environment{PixelRatio: float32(sc.ratio)},
			}
			root := &view{
				id:    1,
				kind:  driver.KindView,
				frame: driver.Bounds{Size: driver.Size{Width: sceneW, Height: sceneH}},
				style: driver.ViewStyle{Opacity: 1, Background: driver.RGB(0xffffff)},
			}
			layout := layoutText(t, w, &driver.AttributedText{
				Text:  sample,
				Style: driver.TextStyle{Font: driver.Font{Size: fontSize}, Color: driver.RGB(0x111111)},
			}, sceneW)
			t.Cleanup(layout.Release)

			textView := &view{
				id:      2,
				kind:    driver.KindText,
				parent:  root,
				frame:   driver.Bounds{Origin: driver.Point{X: 0, Y: 0}, Size: driver.Size{Width: sceneW, Height: canvasY}},
				content: driver.Bounds{Size: driver.Size{Width: sceneW, Height: canvasY}},
				style:   driver.ViewStyle{Opacity: 1},
				text:    layout,
			}

			d := driver.NewDrawing(nil)
			d.SetFillColor(driver.RGB(0xffffff)).FillRect(0, 0, sceneW, canvasH)
			d.SetFillColor(driver.RGB(0x111111)).FillText(sample, 0, 17, driver.Font{Size: fontSize})

			canvasView := &view{
				id:     3,
				kind:   driver.KindCanvas,
				parent: root,
				frame:  driver.Bounds{Origin: driver.Point{X: 0, Y: canvasY}, Size: driver.Size{Width: sceneW, Height: canvasH}},
				style:  driver.ViewStyle{Opacity: 1},
			}
			w.views = []*view{nil, root, textView, canvasView}
			w.setCanvas(canvasView, d)

			pw, ph, scale := w.canvasPixels(canvasView, sceneW, canvasH)
			w.rasterize(canvasView, pw, ph, scale)
			canvasView.canvas.whole = false
			t.Cleanup(func() { canvasView.canvas.raster.release() })

			dx, dy, snapped := w.canvasSnap(canvasView, scale, false)
			if !snapped {
				t.Fatalf("expected canvas at y=%v under scale=%v to snap", canvasY, sc.ratio)
			}
			snappedDevY := (canvasY + float64(dy)) * scale
			if math.Abs(snappedDevY-math.Round(snappedDevY)) > 1e-3 || dx != 0 {
				t.Fatalf("snap offset (%v, %v) yielded devY=%.6f, want integer", dx, dy, snappedDevY)
			}

			snap := gtkSnapshotNew()
			bg := rgba(driver.RGB(0xffffff))
			gtkSnapshotAppendColor(snap, &bg, &grapheneRect{0, 0, sceneW, sceneH})

			gtkSnapshotSave(snap)
			gtkSnapshotTranslate(snap, &graphenePoint{float32(textView.frame.Origin.X), float32(textView.frame.Origin.Y)})
			w.snapshotContent(textView, &textView.style, snap)
			gtkSnapshotRestore(snap)

			gtkSnapshotSave(snap)
			gtkSnapshotTranslate(snap, &graphenePoint{float32(canvasView.frame.Origin.X), float32(canvasView.frame.Origin.Y)})
			w.snapshotCanvas(canvasView, snap, sceneW, canvasH)
			gtkSnapshotRestore(snap)

			node := gtkSnapshotFreeToNode(snap)
			if node == 0 {
				t.Fatal("snapshot produced no render node")
			}
			t.Cleanup(func() { gskRenderNodeUnref(node) })

			dumpImg := rasterImage(canvasView.canvas.raster)
			dumpRatio, dumpInk := midGrayInkRatio(dumpImg, dumpImg.Bounds())
			if dumpInk == 0 {
				t.Fatal("canvas Cairo dump contains no ink pixels")
			}

			outW := int(math.Ceil(sceneW * scale))
			outH := int(math.Ceil(sceneH * scale))
			textRect := image.Rect(0, 0, outW, int(math.Floor(canvasY*scale)))
			canvasRect := image.Rect(0, int(math.Floor(canvasY*scale)), outW, outH)

			checkRender := func(label string, rendered *image.RGBA) {
				t.Helper()
				textRatio, textInk := midGrayInkRatio(rendered, textRect)
				canvasRatio, canvasInk := midGrayInkRatio(rendered, canvasRect)
				if textInk == 0 || canvasInk == 0 {
					t.Fatalf("%s: missing ink pixels (text=%d, canvas=%d)", label, textInk, canvasInk)
				}
				if diff := math.Abs(canvasRatio - dumpRatio); diff > 0.02 {
					t.Errorf("%s: rendered canvas mid-gray ratio %.4f diverges from its Cairo dump %.4f (diff=%.4f > 0.02)",
						label, canvasRatio, dumpRatio, diff)
				}
				if canvasRatio > textRatio+0.05 {
					t.Errorf("%s: rendered canvas mid-gray ratio %.4f is blurrier than core.Text %.4f (dump=%.4f)",
						label, canvasRatio, textRatio, dumpRatio)
				}
			}

			checkRender("cairo-node-draw", renderNodeCairo(node, scale, outW, outH))
			if gskImg := renderNodeGSK(node, scale, outW, outH); gskImg != nil {
				checkRender("gsk-renderer", gskImg)
			}
		})
	}

	// Tiled 2D canvas crossing multiple 256×256 tile seams at fractional (x, y).
	t.Run("tiled-1.5x", func(t *testing.T) {
		const scaleRatio = 1.5
		const ox, oy = 13.0, 25.0 // 19.5px, 37.5px in device pixels
		const cw, ch = 420.0, 240.0
		const sceneW, sceneH = ox + cw + 8, oy + ch + 8

		w := &window{
			animator: driver.NewAnimator(nil),
			env:      driver.Environment{PixelRatio: scaleRatio},
		}
		root := &view{
			id:    1,
			kind:  driver.KindView,
			frame: driver.Bounds{Size: driver.Size{Width: sceneW, Height: sceneH}},
			style: driver.ViewStyle{Opacity: 1, Background: driver.RGB(0xffffff)},
		}
		d := driver.NewDrawing(nil)
		d.SetFillColor(driver.RGB(0xffffff)).FillRect(0, 0, cw, ch)
		// Text in the first tile and across the x=256 / y=256 device-pixel tile boundaries.
		d.SetFillColor(driver.RGB(0x111111)).FillText(sample, 4, 20, driver.Font{Size: fontSize})
		d.SetFillColor(driver.RGB(0x111111)).FillText(sample, 160, 175, driver.Font{Size: fontSize})

		canvasView := &view{
			id:     2,
			kind:   driver.KindCanvas,
			parent: root,
			frame:  driver.Bounds{Origin: driver.Point{X: ox, Y: oy}, Size: driver.Size{Width: cw, Height: ch}},
			style:  driver.ViewStyle{Opacity: 1},
		}
		w.views = []*view{nil, root, canvasView}
		w.setCanvas(canvasView, d)

		pw, ph, scale := w.canvasPixels(canvasView, cw, ch)
		if tiles(pw, ph, tile) < 6 {
			t.Fatalf("expected >=6 tiles for %dx%d raster, got %d", pw, ph, tiles(pw, ph, tile))
		}
		w.rasterize(canvasView, pw, ph, scale)
		canvasView.canvas.whole = false
		t.Cleanup(func() { canvasView.canvas.raster.release() })

		snap := gtkSnapshotNew()
		bg := rgba(driver.RGB(0xffffff))
		gtkSnapshotAppendColor(snap, &bg, &grapheneRect{0, 0, sceneW, sceneH})
		gtkSnapshotSave(snap)
		gtkSnapshotTranslate(snap, &graphenePoint{ox, oy})
		w.snapshotCanvas(canvasView, snap, cw, ch)
		gtkSnapshotRestore(snap)

		node := gtkSnapshotFreeToNode(snap)
		if node == 0 {
			t.Fatal("snapshot produced no render node")
		}
		t.Cleanup(func() { gskRenderNodeUnref(node) })

		dumpImg := rasterImage(canvasView.canvas.raster)
		dumpRatio, dumpInk := midGrayInkRatio(dumpImg, dumpImg.Bounds())
		if dumpInk == 0 {
			t.Fatal("tiled canvas dump has no ink")
		}

		outW, outH := int(math.Ceil(sceneW*scale)), int(math.Ceil(sceneH*scale))
		rendered := renderNodeCairo(node, scale, outW, outH)
		screenRatio, screenInk := midGrayInkRatio(rendered, rendered.Bounds())
		if screenInk == 0 {
			t.Fatal("tiled canvas render has no ink")
		}
		if diff := math.Abs(screenRatio - dumpRatio); diff > 0.02 {
			t.Errorf("tiled rendered mid-gray ratio %.4f diverges from dump %.4f (diff=%.4f)", screenRatio, dumpRatio, diff)
		}
	})
}
