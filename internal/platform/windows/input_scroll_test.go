//go:build windows

package windows

import (
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

func TestInputScrollbarHitUsesPaddingBox(t *testing.T) {
	for _, rtl := range []bool{false, true} {
		name := "ltr"
		if rtl {
			name = "rtl"
		}
		t.Run(name, func(t *testing.T) {
			w := &window{rtl: rtl}
			v := &view{kind: driver.KindInput, window: w,
				frame: driver.Bounds{Size: driver.Size{Width: 300, Height: 200}},
				style: driver.ViewStyle{Opacity: 1}}
			in := &textInput{w: w, v: v,
				config: driver.InputConfig{Multiline: true,
					Padding: driver.Edges{Top: 18, Right: 20, Bottom: 20, Left: 12},
					Content: driver.Bounds{Origin: driver.Point{X: 14, Y: 20}, Size: driver.Size{Width: 264, Height: 158}}},
				width: 264, height: 158, contentHeight: 400}
			v.field = in
			thumb, _, ok := in.bar().Indicator()
			if !ok {
				t.Fatal("expected an overflowing input scrollbar")
			}
			box := in.paddingBox()
			at := driver.Point{
				X: driver.Points(box.left) + thumb.Origin.X + thumb.Size.Width/2,
				Y: driver.Points(box.top) + thumb.Origin.Y + thumb.Size.Height/2,
			}
			if !v.ScrollbarContains(at) {
				t.Errorf("visible input thumb did not contain %+v", at)
			}
			if got, local := barAt(v, at); got != v || local != at {
				t.Errorf("barAt(%+v) = %p, %+v; want %p, %+v", at, got, local, v, at)
			}
			border := at
			border.Y = driver.Points(box.top) / 2
			if v.ScrollbarContains(border) {
				t.Error("input border outside the padding box took a scrollbar hit")
			}
			in.config.HideIndicator = true
			if v.ScrollbarContains(at) {
				t.Error("hidden input scrollbar took a hit")
			}
			in.config.HideIndicator = false
			in.config.Multiline = false
			if v.ScrollbarContains(at) {
				t.Error("single-line input took a scrollbar hit")
			}
		})
	}
}

func TestFallbackInputAbsoluteScrollPreservesCommandCount(t *testing.T) {
	in := &textInput{config: driver.InputConfig{Multiline: true}, height: 100, contentHeight: 400, scrollApplied: 7}
	for _, tc := range []struct {
		y, want float32
		moved   bool
	}{
		{100, 100, true},
		{100, 100, false},
		{-100, 0, true},
		{1000, 300, true},
	} {
		if moved := in.setScroll(tc.y); moved != tc.moved || in.scroll != tc.want {
			t.Errorf("setScroll(%.1f) = %v, offset %.1f; want %v, %.1f", tc.y, moved, in.scroll, tc.moved, tc.want)
		}
		if in.scrollApplied != 7 {
			t.Errorf("user scrolling changed app command count to %d", in.scrollApplied)
		}
	}
	in.config.Multiline = false
	if in.setScroll(0) || in.scroll != 300 {
		t.Error("absolute scrolling changed a single-line input")
	}
}
