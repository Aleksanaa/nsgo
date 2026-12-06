//go:build darwin

package apple

import (
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

func TestRequestMaxPixelsRespectsCap(t *testing.T) {
	r := request{mode: driver.Contain, ratio: 2, limit: 320}
	if got := r.maxPixels(4000, 3000); got != 320 {
		t.Fatalf("maxPixels with 0x0 view and limit=320 = %v, want 320", got)
	}
	r.view = CGSize{Width: 800, Height: 450}
	if got := r.maxPixels(4000, 3000); got != 320 {
		t.Fatalf("maxPixels with large view and limit=320 = %v, want 320", got)
	}
	r.view = CGSize{Width: 100, Height: 75}
	if got := r.maxPixels(4000, 3000); got != 200 {
		t.Fatalf("maxPixels with small view = %v, want 200", got)
	}
	r.limit = 0
	r.view = CGSize{}
	if got := r.maxPixels(4000, 3000); got != 0 {
		t.Fatalf("maxPixels with 0x0 view and limit=0 = %v, want 0", got)
	}
}

func TestRedecodeFollowsTheView(t *testing.T) {
	for _, c := range []struct {
		name             string
		reduced, shrinks bool
		m, have          float64
		want             bool
	}{
		{"outgrows a reduced decode", true, true, 1300, 1000, true},
		{"needs all of a reduced source", true, true, 0, 1000, true},
		{"grows a little", true, true, 1200, 1000, false},
		{"shrinks well below", false, true, 700, 1000, true},
		{"shrinks a little", false, true, 800, 1000, false},
		{"a drawn frame never shrinks", false, false, 100, 1000, false},
	} {
		if got := redecode(c.reduced, c.shrinks, c.m, c.have); got != c.want {
			t.Errorf("%s: redecode = %v, want %v", c.name, got, c.want)
		}
	}
}
