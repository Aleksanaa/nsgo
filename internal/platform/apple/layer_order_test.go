package apple

import "testing"

func TestSublayerInsertIndexOrdersByZPosition(t *testing.T) {
	const (
		zFill    = -1020e-5
		zInset   = -1000e-5
		zBg0     = -3e-5
		zBg1     = -3e-5 + 1e-9
		zSel     = -2e-5
		zContent = -1e-5
		zChild   = 0.0
		zOutline = 1000e-5
	)

	cases := []struct {
		name    string
		subs    []float64
		skipIdx int
		z       float64
		want    uint32
	}{
		{"empty", nil, -1, zContent, 0},
		{"bg before content", []float64{zContent}, -1, zBg0, 0},
		{"selection between bg and content", []float64{zBg0, zContent}, -1, zSel, 1},
		{"second bg group before selection", []float64{zBg0, zSel, zContent}, -1, zBg1, 1},
		{"bg after selection and content", []float64{zSel, zContent}, -1, zBg0, 0},
		{"between decor and children", []float64{zFill, zInset, zBg0, zContent, zChild, zOutline}, -1, zSel, 3},
		{"equal z preserves FIFO below child", []float64{zContent, zChild}, -1, zContent, 1},
		{"leading high-z decor still orders selection after bg", []float64{zChild, zFill, zBg0, zContent}, -1, zSel, 3},
		{"reinsert out-of-order sublayer", []float64{zSel, zBg0, zContent}, 0, zSel, 1},
		{"reinsert already-ordered sublayer", []float64{zBg0, zSel, zContent}, 1, zSel, 1},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := SublayerInsertIndex(tc.subs, tc.skipIdx, tc.z); got != tc.want {
				t.Fatalf("SublayerInsertIndex(%v, %d, %g) = %d, want %d", tc.subs, tc.skipIdx, tc.z, got, tc.want)
			}
		})
	}
}
