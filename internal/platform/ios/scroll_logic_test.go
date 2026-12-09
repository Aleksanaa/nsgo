package ios

import "testing"

func TestPanYieldsToAncestor(t *testing.T) {
	type limits struct{ offset, start, end float64 }
	right := limits{240, 0, 240}
	left := limits{0, 0, 240}
	middle := limits{120, 0, 240}
	for _, tc := range []struct {
		name            string
		dx, dy          float64
		childX, parentX limits
		childY, parentY limits
		ordinaryScroll  bool
		want            bool
	}{
		{name: "no direction yet", parentX: middle},
		{name: "equal viewport and content", dx: -12, parentX: left, want: true},
		{name: "toward left edge", dx: 12, childX: left, parentX: middle, want: true},
		{name: "toward right edge", dx: -12, childX: right, parentX: middle, want: true},
		{name: "away from left edge", dx: -12, childX: left, parentX: middle},
		{name: "away from right edge", dx: 12, childX: right, parentX: middle},
		{name: "within zoomed content", dx: -12, childX: middle, parentX: middle},
		{name: "both views at the edge", dx: -12, childX: right, parentX: right},
		{name: "within half a point of trailing inset", dx: -12, childX: limits{244.75, -4, 245}, parentX: middle, want: true},
		{name: "diagonal horizontal wins", dx: -12, dy: 10, childX: right, childY: middle, parentX: middle, want: true},
		{name: "vertical pull is not gated", dy: 12, parentY: middle},
		{name: "ordinary vertical edge yields", dy: 12, parentY: middle, ordinaryScroll: true, want: true},
		{name: "ordinary vertical child keeps drag", dy: 12, childY: middle, parentY: middle, ordinaryScroll: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			canMove := func(x, y limits) func(bool, float64) bool {
				return func(horizontal bool, delta float64) bool {
					l := y
					if horizontal {
						l = x
					}
					return scrollAxisCanMove(l.offset, l.start, l.end, delta)
				}
			}
			if got := panYieldsToAncestor(tc.dx, tc.dy, !tc.ordinaryScroll, canMove(tc.childX, tc.childY), canMove(tc.parentX, tc.parentY)); got != tc.want {
				t.Errorf("yields to ancestor = %v, want %v", got, tc.want)
			}
		})
	}
}
