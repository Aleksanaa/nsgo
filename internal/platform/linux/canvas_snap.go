package linux

import (
	"math"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

// canvasSnapEpsilon is the subpixel threshold, in device pixels, below which a
// canvas origin is already aligned to the device pixel grid and needs no snap
// translation.
const canvasSnapEpsilon = 1e-4

// canvasOriginStep describes one ancestor link along a canvas view's parent
// chain, matching how allocateView and place position widgets in GTK.
type canvasOriginStep struct {
	frameX, frameY   float64
	scrollX, scrollY float64
	scrollZoom       float64
	hasTransform     bool
	matrix           driver.Matrix3D
}

// canvasPureTranslation reports whether m is a pure 2D translation (no scale,
// rotation, skew, reflection, or 3D/perspective terms) and returns its logical
// point translation (tx, ty).
func canvasPureTranslation(m driver.Matrix3D) (tx, ty float64, ok bool) {
	a, b, c, d, e, f, affine := m.Affine()
	if !affine {
		return 0, 0, false
	}
	const tol = 1e-6
	if math.Abs(a-1) > tol || math.Abs(b) > tol || math.Abs(c) > tol || math.Abs(d-1) > tol {
		return 0, 0, false
	}
	if math.IsNaN(e) || math.IsNaN(f) || math.IsInf(e, 0) || math.IsInf(f, 0) {
		return 0, 0, false
	}
	return e, f, true
}

// accumulateCanvasOrigin sums the logical-point translation from a canvas view
// up through its ancestor chain. It returns ok == false if any ancestor applies
// a scroll zoom or non-translation transform (rotation, scale, skew, or 3D
// perspective), where pixel-grid snapping would distort the transform.
func accumulateCanvasOrigin(steps []canvasOriginStep) (originX, originY float64, ok bool) {
	for i := range steps {
		s := &steps[i]
		if s.scrollZoom != 0 && math.Abs(s.scrollZoom-1) > 1e-6 {
			return 0, 0, false
		}
		if s.hasTransform {
			tx, ty, pure := canvasPureTranslation(s.matrix)
			if !pure {
				return 0, 0, false
			}
			originX += tx
			originY += ty
			continue
		}
		ox := float32(math.Round(s.scrollX))
		oy := float32(math.Round(s.scrollY))
		originX += float64(float32(s.frameX) - ox)
		originY += float64(float32(s.frameY) - oy)
	}
	return originX, originY, true
}

// canvasSnapOffset returns the logical-point translation (dx, dy) that aligns a
// canvas at (originX, originY) in logical points onto the nearest integer
// device pixel at pixelRatio pixels per point. Each axis moves by at most 0.5
// device pixels (±0.5/pixelRatio points), ensuring GSK maps canvas texture
// texels 1:1 to device pixels without bilinear resampling.
func canvasSnapOffset(originX, originY, pixelRatio float64) (dx, dy float64, snapped bool) {
	if !(pixelRatio > 0) || math.IsNaN(pixelRatio) || math.IsInf(pixelRatio, 0) ||
		math.IsNaN(originX) || math.IsNaN(originY) || math.IsInf(originX, 0) || math.IsInf(originY, 0) {
		return 0, 0, false
	}
	px := originX * pixelRatio
	py := originY * pixelRatio
	dpx := math.Round(px) - px
	dpy := math.Round(py) - py
	if math.Abs(dpx) < canvasSnapEpsilon {
		dpx = 0
	}
	if math.Abs(dpy) < canvasSnapEpsilon {
		dpy = 0
	}
	if dpx == 0 && dpy == 0 {
		return 0, 0, false
	}
	return dpx / pixelRatio, dpy / pixelRatio, true
}

// canvasTileBounds returns the logical-point rectangle (rx, ry, rw, rh) for a
// canvas tile covering device pixels [x, x+tw) × [y, y+th) at scale pixels per
// point.
func canvasTileBounds(x, y, tw, th int, scale float64) (rx, ry, rw, rh float32) {
	return float32(float64(x) / scale), float32(float64(y) / scale),
		float32(float64(tw) / scale), float32(float64(th) / scale)
}
