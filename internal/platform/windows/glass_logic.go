package windows

import "math"

// rectU is D2D1_RECT_U: pixel bounds inside a bitmap.
type rectU struct{ left, top, right, bottom uint32 }

// glassClip describes the render-target pixel copy and shader texel clamp for
// a Liquid Glass view. When the view is unclipped, cropped and clipped are
// false, src spans the full target, and sample is [0, 0, pw-1, ph-1].
type glassClip struct {
	src     rectU
	cropped bool
	clipped bool
	sample  [4]float32 // minX, minY, maxX, maxY in texture pixels
}

func clampInt32(v, lo, hi int32) int32 {
	return min(max(v, lo), hi)
}

// computeGlassClip computes the render-target pixel rectangle to copy and the
// clamped texel bounds in the glass texture for a glass box of boxW by boxH
// DIPs (pw by ph pixels) placed by an upright affine transform
// (x' = wa*x + we, y' = wd*y + wf, wa > 0, wd > 0) under clip (in target DIPs)
// inside a tw by th pixel render target at scale pixels per DIP.
// It reports false when no part of the box is visible inside clip and the target.
func computeGlassClip(boxW, boxH float32, pw, ph uint32, wa, wd, we, wf float64, clipL, clipT, clipR, clipB float32, tw, th uint32, scale float32) (glassClip, bool) {
	if pw == 0 || ph == 0 || tw == 0 || th == 0 || scale <= 0 || wa <= 0 || wd <= 0 {
		return glassClip{}, false
	}
	sc := float64(scale)
	targetW := float32(float64(tw) / sc)
	targetH := float32(float64(th) / sc)

	// Effective clip in target DIPs: active clips intersected with target bounds.
	cL := max(clipL, 0)
	cT := max(clipT, 0)
	cR := min(clipR, targetW)
	cB := min(clipB, targetH)
	if cR <= cL || cB <= cT {
		return glassClip{}, false
	}

	// Box in target DIPs.
	bL := float32(we)
	bT := float32(wf)
	bR := float32(wa*float64(boxW) + we)
	bB := float32(wd*float64(boxH) + wf)

	// Visible box in target DIPs.
	vL := max(bL, cL)
	vT := max(bT, cT)
	vR := min(bR, cR)
	vB := min(bB, cB)
	if vR <= vL || vB <= vT {
		return glassClip{}, false
	}

	clipLeft := cL > bL
	clipTop := cT > bT
	clipRight := cR < bR
	clipBottom := cB < bB
	clipped := clipLeft || clipTop || clipRight || clipBottom

	srcL, srcT, srcR, srcB := int32(0), int32(0), int32(tw), int32(th)
	if clipLeft {
		srcL = clampInt32(int32(math.Ceil(float64(cL)*sc)), 0, int32(tw))
	}
	if clipTop {
		srcT = clampInt32(int32(math.Ceil(float64(cT)*sc)), 0, int32(th))
	}
	if clipRight {
		srcR = clampInt32(int32(math.Floor(float64(cR)*sc)), 0, int32(tw))
	}
	if clipBottom {
		srcB = clampInt32(int32(math.Floor(float64(cB)*sc)), 0, int32(th))
	}
	// If a sub-pixel clip collapsed the inward-rounded range, fall back to
	// outward rounding around the visible sliver so we still copy at least
	// one pixel inside the target.
	if srcL >= srcR {
		srcL = clampInt32(int32(math.Floor(float64(vL)*sc)), 0, int32(tw)-1)
		srcR = clampInt32(int32(math.Ceil(float64(vR)*sc)), srcL+1, int32(tw))
	}
	if srcT >= srcB {
		srcT = clampInt32(int32(math.Floor(float64(vT)*sc)), 0, int32(th)-1)
		srcB = clampInt32(int32(math.Ceil(float64(vB)*sc)), srcT+1, int32(th))
	}

	cropped := srcL > 0 || srcT > 0 || srcR < int32(tw) || srcB < int32(th)

	// Map clipped edges into local glass texture pixels [0..pw-1] x [0..ph-1].
	minX, minY := int32(0), int32(0)
	maxX, maxY := int32(pw)-1, int32(ph)-1
	if clipLeft {
		lx := (float64(srcL)/sc - we) / wa * sc
		minX = clampInt32(int32(math.Ceil(lx)), 0, int32(pw)-1)
	}
	if clipTop {
		ly := (float64(srcT)/sc - wf) / wd * sc
		minY = clampInt32(int32(math.Ceil(ly)), 0, int32(ph)-1)
	}
	if clipRight {
		rx := (float64(srcR)/sc - we) / wa * sc
		maxX = clampInt32(int32(math.Floor(rx))-1, 0, int32(pw)-1)
	}
	if clipBottom {
		ry := (float64(srcB)/sc - wf) / wd * sc
		maxY = clampInt32(int32(math.Floor(ry))-1, 0, int32(ph)-1)
	}
	if minX > maxX {
		mid := ((float64(vL)+float64(vR))*0.5 - we) / wa * sc
		m := clampInt32(int32(math.Floor(mid)), 0, int32(pw)-1)
		minX, maxX = m, m
	}
	if minY > maxY {
		mid := ((float64(vT)+float64(vB))*0.5 - wf) / wd * sc
		m := clampInt32(int32(math.Floor(mid)), 0, int32(ph)-1)
		minY, maxY = m, m
	}

	return glassClip{
		src:     rectU{uint32(srcL), uint32(srcT), uint32(srcR), uint32(srcB)},
		cropped: cropped,
		clipped: clipped,
		sample:  [4]float32{float32(minX), float32(minY), float32(maxX), float32(maxY)},
	}, true
}
