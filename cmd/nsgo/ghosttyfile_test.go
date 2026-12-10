package main

import "testing"

func TestBundlesGhosttyFile(t *testing.T) {
	linked := []licensePackage{{ImportPath: ghosttyPackage}}
	unlinked := []licensePackage{{ImportPath: "example.com/app"}}
	for _, tc := range []struct {
		target string
		listed []licensePackage
		want   bool
	}{
		{"linux_x64", linked, true},
		{"linux_arm64", linked, true},
		{"macos_arm64", linked, true},
		{"windows_x64", linked, true},
		{"linux_x64", unlinked, false},
		{"tui_linux_x64", linked, false},
		{"android_arm64", linked, false},
		{"web", linked, false},
	} {
		if got := bundlesGhosttyFile(tc.target, tc.listed); got != tc.want {
			t.Errorf("bundlesGhosttyFile(%q) = %t, want %t", tc.target, got, tc.want)
		}
	}
}
