package main

import (
	"testing"

	"github.com/nsgo-dev/nsgo/core"
)

func TestStatsTag(t *testing.T) {
	tests := []struct {
		os   core.OS
		want string
	}{
		{core.OSWeb, "nsgo-gallery-web"},
		{core.OSMacOS, "nsgo-gallery"},
		{core.OSWindows, "nsgo-gallery"},
		{core.OSLinux, "nsgo-gallery"},
		{core.OSIOS, "nsgo-gallery"},
		{core.OSAndroid, "nsgo-gallery"},
	}
	for _, tc := range tests {
		if got := statsTag(tc.os); got != tc.want {
			t.Errorf("statsTag(%v) = %q, want %q", tc.os, got, tc.want)
		}
	}
}
