//go:build linux && !android

package linux

import (
	"errors"
	"slices"
	"testing"
)

// TestEGLLibrariesLoad holds the check that keeps libepoxy from aborting the process on a host with libepoxy but no libEGL or desktop OpenGL library (#3659).
func TestEGLLibrariesLoad(t *testing.T) {
	for _, tc := range []struct {
		name      string
		present   []string
		desktopGL bool
		want      bool
	}{
		{"nothing", nil, true, false},
		{"no libEGL", []string{"libGL.so.1", "libOpenGL.so.0"}, true, false},
		{"no desktop GL", []string{"libEGL.so.1"}, true, false},
		{"libGL", []string{"libEGL.so.1", "libGL.so.1"}, true, true},
		{"libOpenGL", []string{"libEGL.so.1", "libOpenGL.so.0"}, true, true},
		{"EGL alone", []string{"libEGL.so.1"}, false, true},
		{"EGL alone, missing", nil, false, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			open := func(name string, _ int) (uintptr, error) {
				if slices.Contains(tc.present, name) {
					return 1, nil
				}
				return 0, errors.New(name + ": cannot open shared object file")
			}
			if got := eglLibrariesLoad(open, tc.desktopGL); got != tc.want {
				t.Errorf("eglLibrariesLoad(%v, desktopGL %v) = %v, want %v", tc.present, tc.desktopGL, got, tc.want)
			}
		})
	}
}
