package apple

import (
	"math"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

const (
	// MaxFullTextContentPixels caps unclipped text CALayer backing stores at
	// 2048×2048 px (~16 MiB at RGBA8). Text layers larger than this, or wider
	// or taller than MaxFullTextContentDim px, render only a padded window
	// around their visible viewport slice.
	MaxFullTextContentPixels = 2048 * 2048
	MaxFullTextContentDim    = 4096
	TextContentClipMargin    = 128.0
)

// NeedsClippedContent reports whether a text content layer of full (in points)
// at raster scale exceeds the unclipped backing-store pixel budget.
func NeedsClippedContent(full driver.Bounds, scale float64) bool {
	if full.Size.Width <= 0 || full.Size.Height <= 0 {
		return false
	}
	if scale <= 0 {
		scale = 1
	}
	pw := float64(full.Size.Width) * scale
	ph := float64(full.Size.Height) * scale
	return pw*ph > MaxFullTextContentPixels || pw > MaxFullTextContentDim || ph > MaxFullTextContentDim
}

// PlanTextContentFrame picks the target CALayer frame for a text view whose
// full ink frame is full (in view points) at raster scale.
//
// When canClip is true and full exceeds NeedsClippedContent, it returns a
// padded whole-point window around visible clamped to full, keeping an
// existing laid frame while it still covers the visible slice without
// excessive slack. Otherwise it preserves the unclipped KeptContent policy
// while capping kept growth below the clipping budget.
func PlanTextContentFrame(
	full driver.Bounds,
	viewSize driver.Size,
	scale float64,
	canClip bool,
	visible driver.Bounds,
	hasVisible bool,
	laid driver.Bounds,
	hasLaid bool,
	keeps bool,
) (target driver.Bounds, clipped bool, ok bool) {
	if !canClip || !NeedsClippedContent(full, scale) {
		if hasLaid && keeps && laid.Size.Width > 0 && laid.Size.Height > 0 {
			kept := keptContentBounds(laid, full)
			if !canClip || !NeedsClippedContent(kept, scale) {
				return kept, false, true
			}
		}
		return full, false, true
	}

	if !hasVisible || visible.Size.Width <= 0 || visible.Size.Height <= 0 {
		return driver.Bounds{}, true, false
	}

	fx0, fy0 := float64(full.Origin.X), float64(full.Origin.Y)
	fx1, fy1 := fx0+float64(full.Size.Width), fy0+float64(full.Size.Height)
	vx0, vy0 := float64(visible.Origin.X), float64(visible.Origin.Y)
	vx1, vy1 := vx0+float64(visible.Size.Width), vy0+float64(visible.Size.Height)

	// Include text ink overhang (shadows, wavy underlines) on edges where the
	// visible slice reaches the text view's own bounds.
	if vx0 <= 0 && fx0 < vx0 {
		vx0 = fx0
	}
	if vy0 <= 0 && fy0 < vy0 {
		vy0 = fy0
	}
	if vx1 >= float64(viewSize.Width) && fx1 > vx1 {
		vx1 = fx1
	}
	if vy1 >= float64(viewSize.Height) && fy1 > vy1 {
		vy1 = fy1
	}

	mx0 := max(math.Floor(vx0), fx0)
	my0 := max(math.Floor(vy0), fy0)
	mx1 := min(math.Ceil(vx1), fx1)
	my1 := min(math.Ceil(vy1), fy1)
	if mx1 <= mx0 || my1 <= my0 {
		return driver.Bounds{}, true, false
	}

	px0 := max(math.Floor(mx0-TextContentClipMargin), fx0)
	py0 := max(math.Floor(my0-TextContentClipMargin), fy0)
	px1 := min(math.Ceil(mx1+TextContentClipMargin), fx1)
	py1 := min(math.Ceil(my1+TextContentClipMargin), fy1)
	padded := boundsFromEdges(px0, py0, px1, py1)

	if hasLaid && laid.Size.Width > 0 && laid.Size.Height > 0 {
		lx0, ly0 := float64(laid.Origin.X), float64(laid.Origin.Y)
		lx1, ly1 := lx0+float64(laid.Size.Width), ly0+float64(laid.Size.Height)
		insideFull := lx0 >= fx0 && ly0 >= fy0 && lx1 <= fx1 && ly1 <= fy1
		coversMust := lx0 <= mx0 && ly0 <= my0 && lx1 >= mx1 && ly1 >= my1
		laidArea := (lx1 - lx0) * (ly1 - ly0)
		paddedArea := (px1 - px0) * (py1 - py0)
		bloated := laidArea > 4*paddedArea || (NeedsClippedContent(laid, scale) && laidArea > 2*paddedArea)
		if insideFull && coversMust && !bloated {
			return laid, true, true
		}
	}

	return padded, true, true
}

func keptContentBounds(laid, need driver.Bounds) driver.Bounds {
	x0 := min(float64(laid.Origin.X), float64(need.Origin.X))
	y0 := min(float64(laid.Origin.Y), float64(need.Origin.Y))
	x1 := max(float64(laid.Origin.X+laid.Size.Width), float64(need.Origin.X+need.Size.Width))
	y1 := max(float64(laid.Origin.Y+laid.Size.Height), float64(need.Origin.Y+need.Size.Height))
	if (x1-x0)*(y1-y0) > 4*float64(need.Size.Width)*float64(need.Size.Height) {
		return need
	}
	return boundsFromEdges(x0, y0, x1, y1)
}

func boundsFromEdges(x0, y0, x1, y1 float64) driver.Bounds {
	return driver.Bounds{
		Origin: driver.Point{X: driver.Points(x0), Y: driver.Points(y0)},
		Size:   driver.Size{Width: driver.Points(x1 - x0), Height: driver.Points(y1 - y0)},
	}
}
