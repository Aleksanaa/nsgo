package ios

import (
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

func TestMapInterfaceOrientation(t *testing.T) {
	cases := []struct {
		raw  int
		want driver.Orientation
	}{
		{0, 0},
		{1, driver.OrientationPortrait},
		{2, driver.OrientationPortraitUpsideDown},
		{3, driver.OrientationLandscapeRight},
		{4, driver.OrientationLandscapeLeft},
		{5, 0},
		{-1, 0},
	}
	for _, tc := range cases {
		if got := mapInterfaceOrientation(tc.raw); got != tc.want {
			t.Errorf("mapInterfaceOrientation(%d) = %v, want %v", tc.raw, got, tc.want)
		}
	}
}
