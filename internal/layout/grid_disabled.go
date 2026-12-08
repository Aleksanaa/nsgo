//go:build nsgo_nogrid

package layout

import "sync"

type gridInfo struct{}

func (*gridInfo) resolveAbsoluteGridArea(_, _ Line[GridPlacement], _ Direction, area Rect[float32]) Rect[float32] {
	return area
}

var gridMatrixPool sync.Pool

// computeGridLayout falls back to flexbox layout in release builds that omit
// CSS Grid (nsgo_nogrid).
func computeGridLayout(n Node, in layoutInput) layoutOutput {
	return computeFlexboxLayout(n, in)
}
