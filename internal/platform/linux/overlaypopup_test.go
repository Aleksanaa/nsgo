//go:build linux && !android

package linux

import (
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

func TestPopupLayoutShadowMargins(t *testing.T) {
	const mx, my float32 = 39, 45

	t.Run("bottom with shadow margin larger than offset", func(t *testing.T) {
		box := driver.Bounds{Origin: driver.Point{X: 150, Y: 200}, Size: driver.Size{Width: 220, Height: 4}}
		f := driver.Bounds{Origin: driver.Point{X: 150, Y: 204}, Size: driver.Size{Width: 220, Height: 300}}
		rect, ox, oy := popupLayout(box, driver.OverlaySideBottom, f, mx, my)
		// GTK places popover top-left at (rect.x + ox, rect.y + rect.height + oy).
		// Visible frame top-left is (+mx, +my) inside the painter.
		gotLeft := float32(rect.x+ox) + mx
		gotTop := float32(rect.y+rect.h+oy) + my
		if gotLeft != float32(f.Origin.X) || gotTop != float32(f.Origin.Y) {
			t.Fatalf("bottom frame origin = (%.0f, %.0f), want (%.0f, %.0f) (rect=%+v ox=%d oy=%d)",
				gotLeft, gotTop, f.Origin.X, f.Origin.Y, rect, ox, oy)
		}
		if rect.y != 200 {
			t.Fatalf("rect.y = %d, want 200 (stay inside anchor box)", rect.y)
		}
	})

	t.Run("top with shadow margin larger than anchor height", func(t *testing.T) {
		box := driver.Bounds{Origin: driver.Point{X: 200, Y: 500}, Size: driver.Size{Width: 300, Height: 40}}
		f := driver.Bounds{Origin: driver.Point{X: 200, Y: 140}, Size: driver.Size{Width: 300, Height: 360}}
		rect, ox, oy := popupLayout(box, driver.OverlaySideTop, f, mx, my)
		// GTK places popover bottom-left at (rect.x + ox, rect.y + oy).
		// Visible frame bottom is (-my) inside the painter.
		gotLeft := float32(rect.x+ox) + mx
		gotBottom := float32(rect.y+oy) - my
		wantBottom := float32(f.Origin.Y + f.Size.Height)
		if gotLeft != float32(f.Origin.X) || gotBottom != wantBottom {
			t.Fatalf("top frame (left, bottom) = (%.0f, %.0f), want (%.0f, %.0f) (rect=%+v ox=%d oy=%d)",
				gotLeft, gotBottom, f.Origin.X, wantBottom, rect, ox, oy)
		}
		if rect.y != 500 {
			t.Fatalf("rect.y = %d, want 500 (must not push past anchor bottom)", rect.y)
		}
	})

	t.Run("left with shadow margin larger than anchor width", func(t *testing.T) {
		box := driver.Bounds{Origin: driver.Point{X: 300, Y: 100}, Size: driver.Size{Width: 20, Height: 40}}
		f := driver.Bounds{Origin: driver.Point{X: 100, Y: 100}, Size: driver.Size{Width: 200, Height: 40}}
		rect, ox, oy := popupLayout(box, driver.OverlaySideLeft, f, mx, my)
		gotRight := float32(rect.x+ox) - mx
		gotTop := float32(rect.y+oy) + my
		wantRight := float32(f.Origin.X + f.Size.Width)
		if gotRight != wantRight || gotTop != float32(f.Origin.Y) {
			t.Fatalf("left frame (right, top) = (%.0f, %.0f), want (%.0f, %.0f) (rect=%+v ox=%d oy=%d)",
				gotRight, gotTop, wantRight, f.Origin.Y, rect, ox, oy)
		}
		if rect.x != 300 {
			t.Fatalf("rect.x = %d, want 300", rect.x)
		}
	})

	t.Run("right with shadow margin larger than anchor width", func(t *testing.T) {
		box := driver.Bounds{Origin: driver.Point{X: 100, Y: 100}, Size: driver.Size{Width: 20, Height: 40}}
		f := driver.Bounds{Origin: driver.Point{X: 120, Y: 100}, Size: driver.Size{Width: 200, Height: 40}}
		rect, ox, oy := popupLayout(box, driver.OverlaySideRight, f, mx, my)
		gotLeft := float32(rect.x+rect.w+ox) + mx
		gotTop := float32(rect.y+oy) + my
		if gotLeft != float32(f.Origin.X) || gotTop != float32(f.Origin.Y) {
			t.Fatalf("right frame (left, top) = (%.0f, %.0f), want (%.0f, %.0f) (rect=%+v ox=%d oy=%d)",
				gotLeft, gotTop, f.Origin.X, f.Origin.Y, rect, ox, oy)
		}
		if rect.x != 100 {
			t.Fatalf("rect.x = %d, want 100", rect.x)
		}
	})

	t.Run("flipped bottom to top keeps frame flush above anchor", func(t *testing.T) {
		box := driver.Bounds{Origin: driver.Point{X: 150, Y: 440}, Size: driver.Size{Width: 220, Height: 4}}
		f := driver.Bounds{Origin: driver.Point{X: 150, Y: 444}, Size: driver.Size{Width: 220, Height: 360}}
		ff := flippedPopupFrame(box, driver.OverlaySideBottom, driver.OverlaySideTop, f)
		rect, ox, oy := popupLayout(box, driver.OverlaySideTop, ff, mx, my)
		gotBottom := float32(rect.y+oy) - my
		if gotBottom != float32(box.Origin.Y) {
			t.Fatalf("flipped top frame bottom = %.0f, want %.0f (rect=%+v ox=%d oy=%d)",
				gotBottom, box.Origin.Y, rect, ox, oy)
		}
	})

	t.Run("flipped top to bottom preserves gap below anchor", func(t *testing.T) {
		box := driver.Bounds{Origin: driver.Point{X: 150, Y: 200}, Size: driver.Size{Width: 220, Height: 30}}
		f := driver.Bounds{Origin: driver.Point{X: 150, Y: 94}, Size: driver.Size{Width: 220, Height: 100}}
		ff := flippedPopupFrame(box, driver.OverlaySideTop, driver.OverlaySideBottom, f)
		rect, ox, oy := popupLayout(box, driver.OverlaySideBottom, ff, mx, my)
		gotTop := float32(rect.y+rect.h+oy) + my
		wantTop := float32(box.Origin.Y + box.Size.Height + 6)
		if gotTop != wantTop {
			t.Fatalf("flipped bottom frame top = %.0f, want %.0f (rect=%+v ox=%d oy=%d)",
				gotTop, wantTop, rect, ox, oy)
		}
	})

	t.Run("flipped right to left preserves gap left of anchor", func(t *testing.T) {
		box := driver.Bounds{Origin: driver.Point{X: 300, Y: 100}, Size: driver.Size{Width: 20, Height: 40}}
		f := driver.Bounds{Origin: driver.Point{X: 326, Y: 100}, Size: driver.Size{Width: 200, Height: 40}}
		ff := flippedPopupFrame(box, driver.OverlaySideRight, driver.OverlaySideLeft, f)
		rect, ox, oy := popupLayout(box, driver.OverlaySideLeft, ff, mx, my)
		gotRight := float32(rect.x+ox) - mx
		wantRight := float32(box.Origin.X - 6)
		if gotRight != wantRight {
			t.Fatalf("flipped left frame right = %.0f, want %.0f (rect=%+v ox=%d oy=%d)",
				gotRight, wantRight, rect, ox, oy)
		}
	})

	t.Run("flipped left to right preserves gap right of anchor", func(t *testing.T) {
		box := driver.Bounds{Origin: driver.Point{X: 300, Y: 100}, Size: driver.Size{Width: 20, Height: 40}}
		f := driver.Bounds{Origin: driver.Point{X: 94, Y: 100}, Size: driver.Size{Width: 200, Height: 40}}
		ff := flippedPopupFrame(box, driver.OverlaySideLeft, driver.OverlaySideRight, f)
		rect, ox, oy := popupLayout(box, driver.OverlaySideRight, ff, mx, my)
		gotLeft := float32(rect.x+rect.w+ox) + mx
		wantLeft := float32(box.Origin.X + box.Size.Width + 6)
		if gotLeft != wantLeft {
			t.Fatalf("flipped right frame left = %.0f, want %.0f (rect=%+v ox=%d oy=%d)",
				gotLeft, wantLeft, rect, ox, oy)
		}
	})
}
