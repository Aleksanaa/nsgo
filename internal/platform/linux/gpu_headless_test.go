//go:build linux && !android

package linux

import (
	"errors"
	"slices"
	"testing"
)

// TestEGLLibrariesLoad holds the checks that keep libepoxy from aborting the process on a host with libepoxy but no libEGL, or no library for the API a headless context would use (#3659).
func TestEGLLibrariesLoad(t *testing.T) {
	for _, tc := range []struct {
		name                 string
		present              []string
		egl, desktopGL, gles bool
	}{
		{"nothing", nil, false, false, false},
		{"no libEGL", []string{"libGL.so.1", "libOpenGL.so.0", "libGLESv2.so.2"}, false, true, true},
		{"EGL alone", []string{"libEGL.so.1"}, true, false, false},
		{"libGL", []string{"libEGL.so.1", "libGL.so.1"}, true, true, false},
		{"libOpenGL", []string{"libEGL.so.1", "libOpenGL.so.0"}, true, true, false},
		{"GLES only", []string{"libEGL.so.1", "libGLESv2.so.2"}, true, false, true},
		{"all", []string{"libEGL.so.1", "libGL.so.1", "libGLESv2.so.2"}, true, true, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			open := func(name string, _ int) (uintptr, error) {
				if slices.Contains(tc.present, name) {
					return 1, nil
				}
				return 0, errors.New(name + ": cannot open shared object file")
			}
			if got := eglLibraryLoads(open); got != tc.egl {
				t.Errorf("eglLibraryLoads(%v) = %v, want %v", tc.present, got, tc.egl)
			}
			if desktopGL, gles := glLibrariesLoad(open); desktopGL != tc.desktopGL || gles != tc.gles {
				t.Errorf("glLibrariesLoad(%v) = %v, %v, want %v, %v", tc.present, desktopGL, gles, tc.desktopGL, tc.gles)
			}
		})
	}
}
