//go:build linux && !android

package linux

import "testing"

func TestGTKUsesPortal(t *testing.T) {
	yes := func() bool { return true }
	no := func() bool { return false }
	v := func(n uint32) func() uint32 { return func() uint32 { return n } }
	for _, c := range []struct {
		name        string
		debug       string
		sandboxed   bool
		activatable func() bool
		version     uint32
		want        bool
	}{
		{"portal v3", "", false, yes, 3, true},
		{"portal too old", "", false, yes, 2, false},
		{"no portal frontend", "", false, no, 3, false},
		{"no-portals wins", "portals,no-portals", true, yes, 3, false},
		{"portals forced", "PORTALS", false, no, 0, true},
		{"flatpak", "", true, no, 0, true},
		{"all minus no-portals", "all:no-portals", false, no, 0, true},
	} {
		if got := gtkUsesPortal(c.debug, c.sandboxed, c.activatable, v(c.version), fileChooserPortalVersion); got != c.want {
			t.Errorf("%s: got %v, want %v", c.name, got, c.want)
		}
	}
}
