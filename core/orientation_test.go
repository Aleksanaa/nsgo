package core

import (
	"slices"
	"testing"
)

func TestEnvInterfaceOrientationUpdatesReactively(t *testing.T) {
	var seen []Orientation
	h := newHost(t, Size{Width: 390, Height: 844}, func(cx *Scope) Node {
		cx.Effect(func() {
			seen = append(seen, cx.Env().InterfaceOrientation())
		})
		return View{}
	})
	h.commit()
	if !slices.Equal(seen, []Orientation{0}) {
		t.Fatalf("initial orientations = %v, want [0]", seen)
	}

	for _, next := range []Orientation{
		OrientationPortrait,
		OrientationLandscapeLeft,
		OrientationLandscapeRight,
		OrientationPortraitUpsideDown,
		0,
	} {
		h.tree.SetEnvironment(Environment{InterfaceOrientation: next})
		h.commit()
	}
	want := []Orientation{
		0,
		OrientationPortrait,
		OrientationLandscapeLeft,
		OrientationLandscapeRight,
		OrientationPortraitUpsideDown,
		0,
	}
	if !slices.Equal(seen, want) {
		t.Fatalf("orientations = %v, want %v", seen, want)
	}

	// Non-single masks normalize to 0 without spurious changes.
	h.tree.SetEnvironment(Environment{InterfaceOrientation: OrientationLandscape})
	h.commit()
	if !slices.Equal(seen, want) {
		t.Fatalf("multi-bit mask triggered update: %v", seen)
	}
}

func TestSensorVectorInOrientationMapsGravityDown(t *testing.T) {
	const g = 9.80665
	// Device-frame gravity pointing downward in physical space maps to (0, -g, 0)
	// in interface coordinates across all four orientations.
	cases := []struct {
		orientation Orientation
		deviceDown  SensorVector
	}{
		{OrientationPortrait, SensorVector{Y: -g}},
		{OrientationPortraitUpsideDown, SensorVector{Y: g}},
		{OrientationLandscapeLeft, SensorVector{X: g}},
		{OrientationLandscapeRight, SensorVector{X: -g}},
	}
	for _, tc := range cases {
		if got := tc.deviceDown.InOrientation(tc.orientation); got != (SensorVector{Y: -g}) {
			t.Errorf("%v: deviceDown %+v -> %+v, want {0 %v 0}", tc.orientation, tc.deviceDown, got, -g)
		}
	}
}
