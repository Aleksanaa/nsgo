package ui

import (
	"testing"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

// TestHandleThumbFollowsTouch verifies that a resize handle's thumb follows touch input (Env.Pointer) rather than the device idiom: a tablet with a coarse pointer gets the pill, a phone with a fine pointer only the hairline (#4093).
func TestHandleThumbFollowsTouch(t *testing.T) {
	headless(t)
	cases := []struct {
		name  string
		env   core.Environment
		thumb bool
	}{
		{"tablet-coarse-pointer", core.Environment{OS: core.OSIOS, Idiom: core.IdiomTablet, Pointer: core.PointerCoarse}, true},
		{"desktop-coarse-pointer", core.Environment{OS: core.OSLinux, Idiom: core.IdiomDesktop, Pointer: core.PointerCoarse}, true},
		{"phone-fine-pointer", core.Environment{OS: core.OSIOS, Idiom: core.IdiomPhone, Pointer: core.PointerFine}, false},
		{"desktop", core.Environment{OS: core.OSMacOS, Idiom: core.IdiomDesktop}, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var style core.Style
			var color func() core.Style
			nsgotest.Start(t, func(cx *core.Scope) core.Node {
				style, color = HandleThumb(cx), HandleThumbColor(cx)
				return core.View{}
			}, nsgotest.Environment(tc.env))
			if got := style.Height == core.Pt(44); got != tc.thumb {
				t.Fatalf("HandleThumb(%s).Height = %v, want a thumb: %v", tc.name, style.Height, tc.thumb)
			}
			if got := color != nil; got != tc.thumb {
				t.Fatalf("HandleThumbColor(%s) set = %v, want %v", tc.name, got, tc.thumb)
			}
		})
	}
}
