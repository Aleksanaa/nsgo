package web

import (
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

func TestScreenOrientationMapping(t *testing.T) {
	cases := []struct {
		typ  string
		want driver.Orientation
	}{
		{"portrait-primary", driver.OrientationPortrait},
		{"portrait-secondary", driver.OrientationPortraitUpsideDown},
		{"landscape-primary", driver.OrientationLandscapeRight},
		{"landscape-secondary", driver.OrientationLandscapeLeft},
		{"", 0},
		{"natural", 0},
	}
	for _, tc := range cases {
		if got := parseScreenOrientation(tc.typ); got != tc.want {
			t.Errorf("parseScreenOrientation(%q) = %v, want %v", tc.typ, got, tc.want)
		}
		if tc.want != 0 {
			if lock := browserOrientation(tc.want, ""); lock != tc.typ {
				t.Errorf("browserOrientation(%v) = %q, want %q", tc.want, lock, tc.typ)
			}
		}
	}

	if got := browserOrientation(driver.OrientationLandscape, ""); got != "landscape" {
		t.Errorf("browserOrientation(OrientationLandscape) = %q, want landscape", got)
	}
	if got := browserOrientation(driver.OrientationPortrait|driver.OrientationPortraitUpsideDown, ""); got != "portrait" {
		t.Errorf("browserOrientation(both portraits) = %q, want portrait", got)
	}
	if got := browserOrientation(driver.OrientationPortrait|driver.OrientationPortraitUpsideDown|driver.OrientationLandscape, ""); got != "any" {
		t.Errorf("browserOrientation(all) = %q, want any", got)
	}
	// Mixed mask prefers the current orientation when allowed.
	if got := browserOrientation(driver.OrientationPortrait|driver.OrientationLandscapeLeft, "landscape-secondary"); got != "landscape-secondary" {
		t.Errorf("mixed mask with matching current = %q, want landscape-secondary", got)
	}
}
