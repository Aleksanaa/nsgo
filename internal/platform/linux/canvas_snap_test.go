package linux

import (
	"math"
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

func TestCanvasSnapOffsetScales(t *testing.T) {
	scales := []struct {
		name  string
		ratio float64
	}{
		{"1.0x", 1.0},
		{"1.25x", 1.25},
		{"1.3333x-160/120", 160.0 / 120.0},
		{"1.3333x-float32", float64(float32(160.0 / 120.0))},
		{"1.5x", 1.5},
		{"1.75x", 1.75},
		{"2.0x", 2.0},
	}
	origins := [][2]float64{
		{0, 0},
		{1, 1},
		{13, 25},
		{20, 80},
		{80.25, 19},
		{100, 300},
		{-13, -25},
		{10.5, 20.25},
	}

	for _, sc := range scales {
		t.Run(sc.name, func(t *testing.T) {
			for _, o := range origins {
				dx, dy, snapped := canvasSnapOffset(o[0], o[1], sc.ratio)
				dpx := dx * sc.ratio
				dpy := dy * sc.ratio
				if math.Abs(dpx) > 0.5+1e-9 || math.Abs(dpy) > 0.5+1e-9 {
					t.Fatalf("origin=%v scale=%v: snap delta=(%.6f, %.6f) dev px exceeds ±0.5", o, sc.ratio, dpx, dpy)
				}
				gotPx := (o[0] + dx) * sc.ratio
				gotPy := (o[1] + dy) * sc.ratio
				wantPx := math.Round(o[0] * sc.ratio)
				wantPy := math.Round(o[1] * sc.ratio)
				if math.Abs(gotPx-wantPx) > 1e-4 || math.Abs(gotPy-wantPy) > 1e-4 {
					t.Fatalf("origin=%v scale=%v: snapped=(%.6f, %.6f), want=(%.0f, %.0f)", o, sc.ratio, gotPx, gotPy, wantPx, wantPy)
				}
				// Exact integer device coordinates must not emit a snap translation.
				if math.Abs(o[0]*sc.ratio-wantPx) < canvasSnapEpsilon && math.Abs(o[1]*sc.ratio-wantPy) < canvasSnapEpsilon {
					if snapped || dx != 0 || dy != 0 {
						t.Fatalf("origin=%v scale=%v: aligned point snapped=(%v, %v, %v), want no-op", o, sc.ratio, dx, dy, snapped)
					}
				}
			}
		})
	}

	// Specific regression checks from issue #3747.
	dx, dy, snapped := canvasSnapOffset(0, 25, 1.5)
	if !snapped || dx != 0 || math.Abs(dy-1.0/3.0) > 1e-9 {
		t.Fatalf("(0, 25) @ 1.5x = (%v, %v, %v), want (0, 1/3, true)", dx, dy, snapped)
	}
	dx, dy, snapped = canvasSnapOffset(0, 80, 160.0/120.0)
	if !snapped || dx != 0 || math.Abs(dy-0.25) > 1e-9 {
		t.Fatalf("(0, 80) @ 4/3x = (%v, %v, %v), want (0, 0.25, true)", dx, dy, snapped)
	}
	dx, dy, snapped = canvasSnapOffset(0, 80.25, 160.0/120.0)
	if snapped || dx != 0 || dy != 0 {
		t.Fatalf("(0, 80.25) @ 4/3x = (%v, %v, %v), want aligned no-op", dx, dy, snapped)
	}

	// Invalid inputs must safely no-op.
	for _, tc := range [][3]float64{
		{10, 20, 0},
		{10, 20, -1.5},
		{10, 20, math.NaN()},
		{10, 20, math.Inf(1)},
		{math.NaN(), 20, 1.5},
		{10, math.Inf(-1), 1.5},
	} {
		if dx, dy, snapped := canvasSnapOffset(tc[0], tc[1], tc[2]); snapped || dx != 0 || dy != 0 {
			t.Fatalf("invalid input %v = (%v, %v, %v), want (0, 0, false)", tc, dx, dy, snapped)
		}
	}
}

func TestCanvasPureTranslation(t *testing.T) {
	if tx, ty, ok := canvasPureTranslation(driver.Identity3D); !ok || tx != 0 || ty != 0 {
		t.Fatalf("identity = (%v, %v, %v), want (0, 0, true)", tx, ty, ok)
	}
	if tx, ty, ok := canvasPureTranslation(driver.Translate3D(12.5, -7.25, 0)); !ok || tx != 12.5 || ty != -7.25 {
		t.Fatalf("translate2d = (%v, %v, %v), want (12.5, -7.25, true)", tx, ty, ok)
	}

	origin := driver.Point{X: 50, Y: 25}
	pure := (driver.Transform{TranslateX: 13, TranslateY: 25}).Matrix(origin)
	if tx, ty, ok := canvasPureTranslation(pure); !ok || math.Abs(tx-13) > 1e-6 || math.Abs(ty-25) > 1e-6 {
		t.Fatalf("pure Transform = (%v, %v, %v), want (13, 25, true)", tx, ty, ok)
	}

	nonPure := []struct {
		name string
		m    driver.Matrix3D
	}{
		{"rotate", (driver.Transform{Rotate: 15}).Matrix(origin)},
		{"rotate90", (driver.Transform{Rotate: 90}).Matrix(origin)},
		{"scale", (driver.Transform{Scale: 1.5}).Matrix(origin)},
		{"scaleX", (driver.Transform{ScaleX: 2, ScaleY: 1}).Matrix(origin)},
		{"skew", (driver.Transform{SkewX: 10}).Matrix(origin)},
		{"translateZ", driver.Translate3D(10, 20, 5)},
		{"perspective", driver.Perspective3D(500)},
		{"nan", driver.Translate3D(math.NaN(), 0, 0)},
	}
	for _, tc := range nonPure {
		t.Run(tc.name, func(t *testing.T) {
			if _, _, ok := canvasPureTranslation(tc.m); ok {
				t.Fatalf("%s unexpectedly accepted as pure translation", tc.name)
			}
		})
	}
}

func TestAccumulateCanvasOriginNestedAndScrolled(t *testing.T) {
	// Nested views with a scrolled parent (fractional scroll offset rounded as allocateView does).
	steps := []canvasOriginStep{
		// Canvas inside card
		{frameX: 5, frameY: 11},
		// Card inside scrolled viewport (parent scroll offset 0, 14.4 -> rounds to 14)
		{frameX: 8, frameY: 40, scrollX: 0, scrollY: 14.4, scrollZoom: 1},
		// Scrolled viewport inside root with a pure translation transform
		{hasTransform: true, matrix: driver.Translate3D(0, 12, 0)},
		// Root
		{frameX: 0, frameY: 0},
	}
	ox, oy, ok := accumulateCanvasOrigin(steps)
	if !ok {
		t.Fatal("accumulateCanvasOrigin returned ok=false, want true")
	}
	// X = 5 + 8 + 0 = 13; Y = 11 + (40 - 14) + 12 = 49.
	if ox != 13 || oy != 49 {
		t.Fatalf("origin = (%v, %v), want (13, 49)", ox, oy)
	}
	// At 1.5x, (13, 49) -> (19.5, 73.5) device pixels -> snaps to (20, 74).
	dx, dy, snapped := canvasSnapOffset(ox, oy, 1.5)
	if !snapped {
		t.Fatal("expected snap for (13, 49) @ 1.5x")
	}
	if math.Abs((ox+dx)*1.5-20) > 1e-6 || math.Abs((oy+dy)*1.5-74) > 1e-6 {
		t.Fatalf("snapped device coords = (%v, %v), want (20, 74)", (ox+dx)*1.5, (oy+dy)*1.5)
	}

	// Zoomed scroll ancestor disables snapping.
	zoomed := append([]canvasOriginStep(nil), steps...)
	zoomed[1].scrollZoom = 2.0
	if _, _, ok := accumulateCanvasOrigin(zoomed); ok {
		t.Fatal("zoomed scroll ancestor should disable snapping")
	}

	// Rotated ancestor disables snapping.
	rotated := append([]canvasOriginStep(nil), steps...)
	rotated[2].matrix = (driver.Transform{Rotate: 30}).Matrix(driver.Point{X: 100, Y: 100})
	if _, _, ok := accumulateCanvasOrigin(rotated); ok {
		t.Fatal("rotated ancestor should disable snapping")
	}
}

func TestCanvasTiledAlignmentUnderFractionalScales(t *testing.T) {
	const tileSidePx = 256
	scales := []float64{1.0, 1.25, 160.0 / 120.0, 1.5, 1.75, 2.0}
	for _, scale := range scales {
		originX, originY := 13.0, 25.0
		width, height := 420.0, 360.0
		pw, ph := int(math.Ceil(width*scale)), int(math.Ceil(height*scale))
		dx, dy, _ := canvasSnapOffset(originX, originY, scale)
		snappedX := float32(dx)
		snappedY := float32(dy)

		tileCount := 0
		for y := 0; y < ph; y += tileSidePx {
			for x := 0; x < pw; x += tileSidePx {
				tw, th := min(tileSidePx, pw-x), min(tileSidePx, ph-y)
				rx, ry, rw, rh := canvasTileBounds(x, y, tw, th, scale)

				devX := (originX + float64(snappedX) + float64(rx)) * scale
				devY := (originY + float64(snappedY) + float64(ry)) * scale
				devW := float64(rw) * scale
				devH := float64(rh) * scale

				if math.Abs(devX-math.Round(devX)) > 1e-3 || math.Abs(devY-math.Round(devY)) > 1e-3 {
					t.Fatalf("scale=%v tile(%d,%d): device origin (%.6f, %.6f) is not integer-aligned", scale, x, y, devX, devY)
				}
				if math.Abs(devW-float64(tw)) > 1e-3 || math.Abs(devH-float64(th)) > 1e-3 {
					t.Fatalf("scale=%v tile(%d,%d): device size (%.6f, %.6f) != texels (%d, %d)", scale, x, y, devW, devH, tw, th)
				}
				tileCount++
			}
		}
		if tileCount < 2 {
			t.Fatalf("scale=%v expected tiled canvas (>=2 tiles), got %d", scale, tileCount)
		}
	}
}
