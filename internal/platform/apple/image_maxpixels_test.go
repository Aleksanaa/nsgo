//go:build darwin

package apple

import (
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

func TestRequestMaxPixelsRespectsCap(t *testing.T) {
	r := request{mode: driver.Contain, ratio: 2, cap: 320}
	if got := r.maxPixels(4000, 3000); got != 320 {
		t.Fatalf("maxPixels with 0x0 view and cap=320 = %v, want 320", got)
	}
	r.view = CGSize{Width: 800, Height: 450}
	if got := r.maxPixels(4000, 3000); got != 320 {
		t.Fatalf("maxPixels with large view and cap=320 = %v, want 320", got)
	}
	r.view = CGSize{Width: 100, Height: 75}
	if got := r.maxPixels(4000, 3000); got != 200 {
		t.Fatalf("maxPixels with small view = %v, want 200", got)
	}
	r.cap = 0
	r.view = CGSize{}
	if got := r.maxPixels(4000, 3000); got != 0 {
		t.Fatalf("maxPixels with 0x0 view and cap=0 = %v, want 0", got)
	}
}
