package webload

import (
	"math"
	"testing"
	"time"
)

func TestMillisToDuration(t *testing.T) {
	for _, tc := range []struct {
		in   float64
		want time.Duration
	}{
		{0, 0},
		{-1, 0},
		{math.NaN(), 0},
		{math.Inf(1), 0},
		{math.Inf(-1), 0},
		{1e30, 0},
		{12.5, 12500 * time.Microsecond},
		{0.1, 100 * time.Microsecond},
		{1000, time.Second},
	} {
		if got := millisToDuration(tc.in); got != tc.want {
			t.Errorf("millisToDuration(%v) = %v, want %v", tc.in, got, tc.want)
		}
	}
}
