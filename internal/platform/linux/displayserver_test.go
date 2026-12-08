//go:build linux && !android

package linux

import "testing"

func TestDisplayServerFor(t *testing.T) {
	const (
		x11TypeID     uintptr = 101
		waylandTypeID uintptr = 202
		x11Display    uintptr = 1
		waylandDisp   uintptr = 2
		broadwayDisp  uintptr = 3
	)
	isA := func(inst, typ uintptr) int32 {
		if inst == x11Display && typ == x11TypeID {
			return 1
		}
		if inst == waylandDisp && typ == waylandTypeID {
			return 1
		}
		return 0
	}
	x11Type := func() uintptr { return x11TypeID }
	waylandType := func() uintptr { return waylandTypeID }
	zeroType := func() uintptr { return 0 }

	for _, tc := range []struct {
		name        string
		display     uintptr
		isA         func(uintptr, uintptr) int32
		x11Type     func() uintptr
		waylandType func() uintptr
		want        string
	}{
		{"x11 display", x11Display, isA, x11Type, waylandType, "x11"},
		{"wayland display", waylandDisp, isA, x11Type, waylandType, "wayland"},
		{"x11 only build", x11Display, isA, x11Type, nil, "x11"},
		{"wayland only build", waylandDisp, isA, nil, waylandType, "wayland"},
		{"other display", broadwayDisp, isA, x11Type, waylandType, ""},
		{"zero display", 0, isA, x11Type, waylandType, ""},
		{"nil isA", x11Display, nil, x11Type, waylandType, ""},
		{"nil types", x11Display, isA, nil, nil, ""},
		{"zero type IDs", x11Display, isA, zeroType, zeroType, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := displayServerFor(tc.display, tc.isA, tc.x11Type, tc.waylandType); got != tc.want {
				t.Errorf("displayServerFor() = %q, want %q", got, tc.want)
			}
		})
	}
}
