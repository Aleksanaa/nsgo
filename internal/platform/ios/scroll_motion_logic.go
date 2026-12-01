package ios

import "github.com/nsgo-dev/nsgo/internal/driver"

// scrollResizeFollow carries an unclamped non-animated ItemScrollTo across a shrinking layout motion. While UIScrollView's bounds are still animating smaller, scrollLimits clamps to the in-flight bounds; holding the requested target until the viewport reaches it lets a list pinned to its end track a rising keyboard frame by frame instead of stopping at the old end. This file builds on every system, so its tests run on any host.
type scrollResizeFollow struct {
	active  bool
	target  [2]float64
	pending uint32
}

func clampScrollTarget(target, start, end [2]float64) [2]float64 {
	return [2]float64{
		min(max(target[0], start[0]), end[0]),
		min(max(target[1], start[1]), end[1]),
	}
}

func scrollMotionShrinking(motionActive bool, currentSize, targetSize [2]float64) (x, y bool) {
	if !motionActive {
		return false, false
	}
	return targetSize[0] < currentSize[0], targetSize[1] < currentSize[1]
}

// scrollTo records an ItemScrollTo command. It returns the immediate clamped offset, how many commands to add to scrollState.applied right away, and whether follow stays active to finish on later motion frames.
func (f *scrollResizeFollow) scrollTo(
	target driver.Point,
	animated bool,
	start, end [2]float64,
	motionActive bool,
	currentSize, targetSize [2]float64,
) (applyTo [2]float64, appliedDelta uint32, active bool) {
	t := [2]float64{float64(target.X), float64(target.Y)}
	applyTo = clampScrollTarget(t, start, end)
	shrinkX, shrinkY := scrollMotionShrinking(motionActive, currentSize, targetSize)
	if !animated && ((shrinkX && t[0] > end[0]) || (shrinkY && t[1] > end[1])) {
		f.active = true
		f.target = t
		f.pending++
		return applyTo, 0, true
	}
	appliedDelta = f.pending + 1
	*f = scrollResizeFollow{}
	return applyTo, appliedDelta, false
}

// scrollBy shifts an active follow target by d and defers its applied count behind the pending ItemScrollTo so scrollTracker stays ordered. It reports whether follow absorbed the applied count.
func (f *scrollResizeFollow) scrollBy(d driver.Point) bool {
	if !f.active {
		return false
	}
	f.target[0] += float64(d.X)
	f.target[1] += float64(d.Y)
	f.pending++
	return true
}

// step advances an active follow after the layout motion steps. It returns the clamped offset for this frame, any settled command count to add to scrollState.applied, and whether follow stays active.
func (f *scrollResizeFollow) step(
	start, end [2]float64,
	motionActive bool,
	currentSize, targetSize [2]float64,
) (applyTo [2]float64, appliedDelta uint32, active bool) {
	if !f.active {
		return [2]float64{}, 0, false
	}
	applyTo = clampScrollTarget(f.target, start, end)
	shrinkX, shrinkY := scrollMotionShrinking(motionActive, currentSize, targetSize)
	if (shrinkX && f.target[0] > end[0]) || (shrinkY && f.target[1] > end[1]) {
		return applyTo, 0, true
	}
	appliedDelta = f.pending
	*f = scrollResizeFollow{}
	return applyTo, appliedDelta, false
}

// cancel aborts any active follow and returns the deferred command count to flush into scrollState.applied.
func (f *scrollResizeFollow) cancel() uint32 {
	if !f.active {
		return 0
	}
	n := f.pending
	*f = scrollResizeFollow{}
	return n
}
