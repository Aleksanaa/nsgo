//go:build windows && !nsgo_noglass

package windows

import (
	"math"
	"testing"
	"time"
	"unsafe"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/internal/driver"
)

// TestGlassClippedNotGray verifies issue #4062: a Liquid Glass view mostly
// clipped by a scroll view (leaving ~10 points visible) or sliding in from
// outside the window edges keeps the color of what lies behind its visible
// slice instead of turning gray, while unclipped glass stays unchanged.
func TestGlassClippedNotGray(t *testing.T) {
	g, err := devices()
	if err != nil {
		t.Skip(err)
	}

	renderWithScale := func(w *window, root *view, width, height int, scale float32) []byte {
		t.Helper()
		pw := uint32(math.Round(float64(width) * float64(scale)))
		ph := uint32(math.Round(float64(height) * float64(scale)))
		props := bitmapProperties1{
			format: dxgiFormatBGRA, alphaMode: d2dAlphaPremultiplied,
			dpiX: 96 * scale, dpiY: 96 * scale, options: d2dBitmapTarget,
		}
		var target *comObject
		if failed(g.dc.callSize(dcCreateBitmap, pw, ph, 0, 0, uintptr(unsafe.Pointer(&props)), uintptr(unsafe.Pointer(&target)))) {
			t.Fatal("no premultiplied target bitmap")
		}
		defer target.release()

		g.dc.call(dcSetTarget, target.ptr())
		g.dc.callF(rtSetDpi, 0b11, f32(96*scale), f32(96*scale))
		g.dc.call(rtBeginDraw)
		p := newPainter(w, g)
		p.targetWidth, p.targetHeight, p.targetAlpha = pw, ph, true
		p.setTransform(identity)
		clear := colorF{}
		g.dc.call(rtClear, uintptr(unsafe.Pointer(&clear)))
		p.draw(root, identity, 0, 0)
		p.release()
		if hr := g.dc.call(rtEndDraw, 0, 0); failed(hr) {
			t.Fatal(hresultError("EndDraw", hr))
		}
		g.dc.call(dcSetTarget, 0)
		return bitmapPixels(g.dc, target, pw, ph, scale)
	}

	pixelAt := func(pix []byte, stridePx, x, y int) (r, g, b, a uint8) {
		i := (y*stridePx + x) * 4
		return pix[i+2], pix[i+1], pix[i], pix[i+3]
	}

	const width, height = 320, 260

	for _, tc := range []struct {
		name      string
		dark      bool
		scale     float32
		minChroma int
	}{
		{name: "light_1x", dark: false, scale: 1, minChroma: 60},
		{name: "dark_1x", dark: true, scale: 1, minChroma: 40},
		{name: "light_1.5x", dark: false, scale: 1.5, minChroma: 60},
	} {
		t.Run(tc.name, func(t *testing.T) {
			stride := int(math.Round(float64(width) * float64(tc.scale)))
			px := func(v float64) int { return int(math.Round(v * float64(tc.scale))) }

			makeTree := func(scrollY float64, cardX float64, translateX float64, withScroll bool, headerColor driver.Color) (*window, *view, *view) {
				w := &window{
					scale:        float64(tc.scale),
					animator:     driver.NewAnimator(nil),
					transparent:  true,
					baseComposed: true,
					env:          driver.Environment{Dark: tc.dark},
				}
				root := &view{
					id: 1, kind: driver.KindView,
					frame: driver.Bounds{Size: driver.Size{Width: width, Height: height}},
					style: driver.ViewStyle{Opacity: 1},
				}
				card := &view{
					id: 3, kind: driver.KindView,
					frame: driver.Bounds{
						Origin: driver.Point{X: driver.Points(cardX), Y: 0},
						Size:   driver.Size{Width: 200, Height: 160},
					},
					style: driver.ViewStyle{
						Opacity:      1,
						Clip:         true,
						CornerRadius: 16,
						Background:   driver.RGB(0xf05010),
						Transform:    driver.Transform{TranslateX: driver.Points(translateX)},
					},
				}
				glass := &view{
					id: 4, kind: driver.KindView, parent: card,
					frame: driver.Bounds{Size: driver.Size{Width: 200, Height: 160}},
					style: driver.ViewStyle{
						Opacity:      1,
						Glass:        driver.GlassRegular,
						CornerRadius: 16,
					},
				}
				card.children = []*view{glass}
				views := []*view{nil, root, nil, card, glass}
				if headerColor != 0 {
					header := &view{
						id: 5, kind: driver.KindView, parent: root,
						frame: driver.Bounds{Size: driver.Size{Width: width, Height: 40}},
						style: driver.ViewStyle{Opacity: 1, Background: headerColor},
					}
					root.children = append(root.children, header)
					views = append(views, header)
				}
				if withScroll {
					scroll := &view{
						id: 2, kind: driver.KindScroll, parent: root,
						frame: driver.Bounds{
							Origin: driver.Point{X: 20, Y: 40},
							Size:   driver.Size{Width: 260, Height: 200},
						},
						style:  driver.ViewStyle{Opacity: 1},
						offset: driver.Point{Y: driver.Points(scrollY)},
					}
					card.parent = scroll
					scroll.children = []*view{card}
					root.children = append(root.children, scroll)
					views[2] = scroll
				} else {
					card.parent = root
					card.frame.Origin.Y = 40
					root.children = append(root.children, card)
				}
				w.root = root.id
				w.views = views
				return w, root, glass
			}

			checkStrip := func(label string, pix []byte, x0, x1, y0, y1 int) {
				t.Helper()
				for y := y0; y <= y1; y++ {
					for x := x0; x <= x1; x += 4 {
						r, g, b, a := pixelAt(pix, stride, x, y)
						if a != 255 || int(r)-int(b) < tc.minChroma {
							t.Fatalf("%s at (%d,%d): rgba=(%d,%d,%d,%d) chroma=%d, want opaque vivid orange (>=%d)",
								label, x, y, r, g, b, a, int(r)-int(b), tc.minChroma)
						}
					}
				}
			}

			// 1. Unclipped baseline.
			w0, root0, glass0 := makeTree(0, 0, 0, true, 0)
			defer func() { glass0.glass.release() }()
			pix0 := renderWithScale(w0, root0, width, height, tc.scale)
			if glass0.glass == nil {
				t.Skip("Direct3D Liquid Glass shaders unavailable")
			}
			r0, g0, b0, a0 := pixelAt(pix0, stride, px(120), px(40+155))
			t.Logf("unclipped bottom (5pt from bottom): rgba=(%d,%d,%d,%d) chroma=%d", r0, g0, b0, a0, int(r0)-int(b0))
			if int(r0)-int(b0) < tc.minChroma {
				t.Fatalf("unexpectedly gray baseline: rgba=(%d,%d,%d,%d)", r0, g0, b0, a0)
			}

			// Unclipped glass inside a scroll view matches unclipped glass directly under root.
			wPlain, rootPlain, glassPlain := makeTree(0, 20, 0, false, 0)
			defer func() { glassPlain.glass.release() }()
			pixPlain := renderWithScale(wPlain, rootPlain, width, height, tc.scale)
			for i := range pix0 {
				if pix0[i] != pixPlain[i] {
					t.Fatalf("unclipped glass inside scroll differs from unclipped glass at byte %d: %d vs %d", i, pix0[i], pixPlain[i])
				}
			}

			// 2. Scrolled to top of scroll view leaving ~10pt visible (y=40..50) over transparent panel.
			w1, root1, glass1 := makeTree(150, 0, 0, true, 0)
			defer func() { glass1.glass.release() }()
			pix1 := renderWithScale(w1, root1, width, height, tc.scale)
			r1, g1, b1, a1 := pixelAt(pix1, stride, px(120), px(45))
			t.Logf("scroll-top clipped 10pt (transparent): rgba=(%d,%d,%d,%d) chroma=%d", r1, g1, b1, a1, int(r1)-int(b1))
			checkStrip("scroll-top clipped 10pt (transparent)", pix1, px(40), px(200), px(41), px(48))

			// 3. Same scroll-top clip with a vivid blue header bar above the scroll view:
			// neither the blur nor the lens should pull blue from outside the scroll clip.
			w1h, root1h, glass1h := makeTree(150, 0, 0, true, driver.RGB(0x0040ff))
			defer func() { glass1h.glass.release() }()
			pix1h := renderWithScale(w1h, root1h, width, height, tc.scale)
			r1h, g1h, b1h, a1h := pixelAt(pix1h, stride, px(120), px(45))
			t.Logf("scroll-top clipped 10pt (blue header): rgba=(%d,%d,%d,%d) chroma=%d", r1h, g1h, b1h, a1h, int(r1h)-int(b1h))
			checkStrip("scroll-top clipped 10pt (blue header)", pix1h, px(40), px(200), px(41), px(48))

			// 4. Scrolled near bottom of scroll view leaving ~10pt visible (y=230..240).
			wBot, rootBot, glassBot := makeTree(-190, 0, 0, true, 0)
			defer func() { glassBot.glass.release() }()
			pixBot := renderWithScale(wBot, rootBot, width, height, tc.scale)
			rBot, gBot, bBot, aBot := pixelAt(pixBot, stride, px(120), px(235))
			t.Logf("scroll-bottom clipped 10pt:          rgba=(%d,%d,%d,%d) chroma=%d", rBot, gBot, bBot, aBot, int(rBot)-int(bBot))
			checkStrip("scroll-bottom clipped 10pt", pixBot, px(40), px(200), px(231), px(238))

			// 5. Sliding in from left window edge with animated TranslateX (-190 and fractional -190.4).
			for _, tx := range []float64{-190, -190.4} {
				w2, root2, glass2 := makeTree(0, 0, tx, false, 0)
				defer func() { glass2.glass.release() }()
				pix2 := renderWithScale(w2, root2, width, height, tc.scale)
				r2, g2, b2, a2 := pixelAt(pix2, stride, px(5), px(120))
				t.Logf("left-edge TranslateX=%.1f:            rgba=(%d,%d,%d,%d) chroma=%d", tx, r2, g2, b2, a2, int(r2)-int(b2))
				checkStrip("left-edge clipped", pix2, px(1), px(8), px(60), px(180))
			}

			// 6. Sliding in from right window edge with animated TranslateX (width-10).
			w3, root3, glass3 := makeTree(0, 0, float64(width-10), false, 0)
			defer func() { glass3.glass.release() }()
			pix3 := renderWithScale(w3, root3, width, height, tc.scale)
			r3, g3, b3, a3 := pixelAt(pix3, stride, px(float64(width-5)), px(120))
			t.Logf("right-edge TranslateX=%d:           rgba=(%d,%d,%d,%d) chroma=%d", width-10, r3, g3, b3, a3, int(r3)-int(b3))
			checkStrip("right-edge clipped", pix3, px(float64(width-8)), px(float64(width-2)), px(60), px(180))

			// 7. Completely clipped outside scroll view draws nothing and stays transparent.
			wOut, rootOut, glassOut := makeTree(200, 0, 0, true, 0)
			defer func() { glassOut.glass.release() }()
			pixOut := renderWithScale(wOut, rootOut, width, height, tc.scale)
			_, _, _, aOut := pixelAt(pixOut, stride, px(120), px(45))
			if aOut != 0 {
				t.Errorf("completely clipped glass drew alpha=%d, want 0", aOut)
			}
		})
	}
}

// TestPartialRedrawClippedGlassMatchesWholeFrame checks that partially
// redrawing a child inside a scroll-clipped Liquid Glass view produces the
// same pixels as a fresh whole frame.
func TestPartialRedrawClippedGlassMatchesWholeFrame(t *testing.T) {
	g, err := devices()
	if err != nil {
		t.Skip(err)
	}
	const width, height = 320, 260
	const scale = float32(1)
	const pw, ph = uint32(width), uint32(height)
	client := rect{0, 0, width, height}

	props := bitmapProperties1{
		format: dxgiFormatBGRA, alphaMode: d2dAlphaPremultiplied,
		dpiX: 96 * scale, dpiY: 96 * scale, options: d2dBitmapTarget,
	}
	makeTarget := func() *comObject {
		var bmp *comObject
		if failed(g.dc.callSize(dcCreateBitmap, pw, ph, 0, 0, uintptr(unsafe.Pointer(&props)), uintptr(unsafe.Pointer(&bmp)))) {
			t.Fatal("no premultiplied target bitmap")
		}
		return bmp
	}

	buffers := [2]*comObject{makeTarget(), makeTarget()}
	defer buffers[0].release()
	defer buffers[1].release()
	reference := makeTarget()
	defer reference.release()

	w := &window{
		scale:        float64(scale),
		animator:     driver.NewAnimator(nil),
		transparent:  true,
		baseComposed: true,
	}
	root := &view{
		id: 1, kind: driver.KindView,
		frame: driver.Bounds{Size: driver.Size{Width: width, Height: height}},
		style: driver.ViewStyle{Opacity: 1},
	}
	scroll := &view{
		id: 2, kind: driver.KindScroll, parent: root,
		frame:  driver.Bounds{Origin: driver.Point{X: 20, Y: 40}, Size: driver.Size{Width: 260, Height: 200}},
		style:  driver.ViewStyle{Opacity: 1},
		offset: driver.Point{Y: 150},
	}
	card := &view{
		id: 3, kind: driver.KindView, parent: scroll,
		frame: driver.Bounds{Size: driver.Size{Width: 200, Height: 160}},
		style: driver.ViewStyle{Opacity: 1, Clip: true, CornerRadius: 16, Background: driver.RGB(0xf05010)},
	}
	glass := &view{
		id: 4, kind: driver.KindView, parent: card,
		frame: driver.Bounds{Size: driver.Size{Width: 200, Height: 160}},
		style: driver.ViewStyle{Opacity: 1, Glass: driver.GlassRegular, CornerRadius: 16},
	}
	defer func() { glass.glass.release() }()
	dot := &view{
		id: 5, kind: driver.KindView, parent: glass,
		frame: driver.Bounds{Origin: driver.Point{X: 80, Y: 152}, Size: driver.Size{Width: 24, Height: 6}},
		style: driver.ViewStyle{Opacity: 1, Background: driver.RGB(0x2266cc)},
	}
	glass.children = []*view{dot}
	card.children = []*view{glass}
	scroll.children = []*view{card}
	root.children = []*view{scroll}
	w.root = root.id
	w.views = []*view{nil, root, scroll, card, glass, dot}

	render := func(target *comObject, areas []rect) []byte {
		t.Helper()
		g.dc.call(dcSetTarget, target.ptr())
		g.dc.callF(rtSetDpi, 0b11, f32(96*scale), f32(96*scale))
		g.dc.call(rtBeginDraw)
		p := newPainter(w, g)
		p.targetWidth, p.targetHeight, p.targetAlpha = pw, ph, true
		clear := colorF{}
		if areas == nil {
			p.setTransform(identity)
			g.dc.call(rtClear, uintptr(unsafe.Pointer(&clear)))
		} else {
			p.pushAreas(areas, clear)
		}
		p.draw(root, identity, 0, 0)
		p.release()
		if hr := g.dc.call(rtEndDraw, 0, 0); failed(hr) {
			t.Fatal(hresultError("EndDraw", hr))
		}
		g.dc.call(dcSetTarget, 0)
		return bitmapPixels(g.dc, target, pw, ph, scale)
	}

	// Frame 0 and 1 populate both swap-chain buffers.
	_, _, _, _ = w.frameDamage(client, true)
	render(buffers[0], nil)
	if glass.glass == nil {
		t.Skip("Direct3D Liquid Glass shaders unavailable")
	}
	dot.style.Background = driver.RGB(0x22aa66)
	w.redrawView(dot)
	_, _, _, _ = w.frameDamage(client, false)
	render(buffers[1], nil)

	// Frame 2: partial redraw of dot inside scroll-clipped glass.
	dot.style.Background = driver.RGB(0x8833cc)
	w.redrawView(dot)
	_, drawn, changedAll, drawAll := w.frameDamage(client, false)
	if changedAll || drawAll {
		t.Fatalf("expected partial frame, got changedAll=%v drawAll=%v", changedAll, drawAll)
	}
	got := render(buffers[0], drawn)
	want := render(reference, nil)
	diff := 0
	for i := range got {
		d := int(got[i]) - int(want[i])
		if d < 0 {
			d = -d
		}
		if d > 2 {
			diff++
		}
	}
	if diff > 0 {
		t.Errorf("partial redraw of scroll-clipped glass differed from whole frame in %d BGRA bytes", diff)
	}
}

// TestTransparentPanelClippedGlassLive opens a real transparent Windows panel
// containing a scrolled rounded card with GlassRegular (reproducing #4062
// end-to-end through DirectComposition) and verifies that scrolling the card
// until ~10 points remain visible at the top keeps its color instead of
// turning gray.
func TestTransparentPanelClippedGlassLive(t *testing.T) {
	if testing.Short() {
		t.Skip("opens a native panel")
	}
	type control struct {
		panel *core.Window
		scope *core.Scope
		ref   *core.Ref
	}
	ready := make(chan control, 1)
	app := core.AppRoot(func(cx *core.Scope) {
		cx.SetShutdownMode(core.ShutdownOnExplicit)
		scrollRef := &core.Ref{}
		p := cx.OpenPanel(core.PanelOptions{
			Width:       260,
			Height:      240,
			Transparent: true,
			NoActivate:  true,
		}, func(*core.Scope) core.Node {
			return core.View{
				Style: core.Style{Width: core.Pt(260), Height: core.Pt(240), Padding: core.Edges{Top: 30, Left: 20, Right: 20, Bottom: 10}},
				Children: []core.Node{
					core.Scroll{
						Ref:   scrollRef,
						Style: core.Style{Width: core.Pt(220), Height: core.Pt(200)},
						Children: []core.Node{
							core.View{
								Style: core.Style{Width: core.Pt(200), Height: core.Pt(460)},
								Children: []core.Node{
									core.View{
										Style: core.Style{
											Width:        core.Pt(200),
											Height:       core.Pt(160),
											Overflow:     core.Hidden,
											CornerRadius: 16,
											Background:   core.RGB(0xf05010),
										},
										Children: []core.Node{
											core.View{
												Style: core.Style{
													Width:        core.Pt(200),
													Height:       core.Pt(160),
													CornerRadius: 16,
													GlassEffect:  core.GlassRegular,
												},
											},
										},
									},
								},
							},
						},
					},
				},
			}
		})
		ready <- control{p, cx, scrollRef}
	})
	root := startAppWith(t, app, Options{Title: "nsgo-glass-clip-panel-host", Width: 100, Height: 80, Hidden: true})
	var ctl control
	select {
	case ctl = <-ready:
	case <-time.After(5 * time.Second):
		t.Fatal("the app did not open the panel")
	}
	defer ctl.scope.Post(ctl.panel.Close)

	var panel *window
	for deadline := time.Now().Add(5 * time.Second); ; time.Sleep(10 * time.Millisecond) {
		onMain(t, root, func(own *window) {
			for _, w := range windows {
				if w.hostWindow == own && w.kind == driver.SurfacePanel && w.root != 0 && !w.destroying {
					panel = w
				}
			}
		})
		if panel != nil {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("the transparent panel did not mount")
		}
	}

	shownDone := make(chan struct{}, 1)
	ctl.scope.Post(func() {
		ctl.panel.Show()
		shownDone <- struct{}{}
	})
	<-shownDone

	var pix []byte
	var swapW, swapH uint32
	var scale float64
	var hasGlass bool
	var lastScrolled bool
	var lastOffset float32
	for deadline := time.Now().Add(5 * time.Second); ; time.Sleep(20 * time.Millisecond) {
		ctl.scope.Post(func() {
			ctl.ref.ScrollTo(core.Point{Y: 150}, false)
		})
		var scrolled bool
		onMain(t, root, func(*window) {
			for _, v := range panel.views {
				if v != nil && v.kind == driver.KindScroll {
					lastOffset = float32(v.offset.Y)
					if v.offset.Y >= 149 {
						scrolled = true
					}
				}
			}
			lastScrolled = scrolled
			if !scrolled {
				return
			}
			panel.redrawAll()
			panel.frame()
			if panel.swap != nil && panel.swap.target != nil {
				swapW, swapH, scale = panel.swap.width, panel.swap.height, panel.scale
				if g, err := devices(); err == nil {
					pix = bitmapPixels(g.dc, panel.swap.target, swapW, swapH, float32(scale))
				}
			} else if g, err := devices(); err == nil {
				// On non-interactive sessions (SSH / headless CI), DirectComposition
				// has no desktop visual to bind; render the mounted panel tree into
				// a premultiplied target bitmap matching a transparent panel surface.
				scale = max(panel.scale, 1)
				swapW = uint32(math.Round(260 * scale))
				swapH = uint32(math.Round(240 * scale))
				props := bitmapProperties1{
					format: dxgiFormatBGRA, alphaMode: d2dAlphaPremultiplied,
					dpiX: 96 * float32(scale), dpiY: 96 * float32(scale), options: d2dBitmapTarget,
				}
				var bmp *comObject
				if !failed(g.dc.callSize(dcCreateBitmap, swapW, swapH, 0, 0, uintptr(unsafe.Pointer(&props)), uintptr(unsafe.Pointer(&bmp)))) {
					g.dc.call(dcSetTarget, bmp.ptr())
					g.dc.callF(rtSetDpi, 0b11, f32(96*float32(scale)), f32(96*float32(scale)))
					g.dc.call(rtBeginDraw)
					p := newPainter(panel, g)
					p.targetWidth, p.targetHeight, p.targetAlpha = swapW, swapH, true
					p.setTransform(identity)
					var clear colorF
					g.dc.call(rtClear, uintptr(unsafe.Pointer(&clear)))
					if rv := panel.view(panel.root); rv != nil {
						p.draw(rv, identity, 0, 0)
					}
					p.release()
					if !failed(g.dc.call(rtEndDraw, 0, 0)) {
						g.dc.call(dcSetTarget, 0)
						pix = bitmapPixels(g.dc, bmp, swapW, swapH, float32(scale))
					} else {
						g.dc.call(dcSetTarget, 0)
					}
					bmp.release()
				}
			}
			for _, v := range panel.views {
				if v != nil && v.glass != nil {
					hasGlass = true
				}
			}
		})
		if scrolled && len(pix) == int(swapW*swapH*4) && swapW > 0 {
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("the scrolled transparent panel did not render (scrolled=%v offset=%.1f swap=%dx%d)",
				lastScrolled, lastOffset, swapW, swapH)
		}
	}
	if !hasGlass {
		t.Skip("Direct3D Liquid Glass shaders unavailable on this adapter")
	}

	// Sample the center of the visible 10pt strip (x=120, y=35 in panel DIPs).
	sx := int(math.Round(120 * scale))
	sy := int(math.Round(35 * scale))
	i := (sy*int(swapW) + sx) * 4
	r, g, b, a := pix[i+2], pix[i+1], pix[i], pix[i+3]
	t.Logf("live transparent panel 10pt strip at (%d,%d): rgba=(%d,%d,%d,%d) chroma=%d", sx, sy, r, g, b, a, int(r)-int(b))
	if a != 255 || int(r)-int(b) < 40 {
		t.Errorf("live transparent panel clipped glass turned gray: rgba=(%d,%d,%d,%d)", r, g, b, a)
	}
}
