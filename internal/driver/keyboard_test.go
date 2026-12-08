package driver

import "testing"

func TestPlaceKeyboardPanel(t *testing.T) {
	screen := Bounds{
		Origin: Point{X: 0, Y: 24},
		Size:   Size{Width: 1440, Height: 876},
	}
	panel := Size{Width: 320, Height: 48}

	t.Run("below cursor", func(t *testing.T) {
		cursor := Bounds{Origin: Point{X: 200, Y: 100}, Size: Size{Width: 2, Height: 20}}
		got := PlaceKeyboardPanel(cursor, screen, panel, 6)
		want := Bounds{Origin: Point{X: 200, Y: 126}, Size: panel}
		if got != want {
			t.Fatalf("PlaceKeyboardPanel = %+v, want %+v", got, want)
		}
	})

	t.Run("flips above near bottom edge", func(t *testing.T) {
		cursor := Bounds{Origin: Point{X: 200, Y: 860}, Size: Size{Width: 2, Height: 20}}
		got := PlaceKeyboardPanel(cursor, screen, panel, 6)
		want := Bounds{Origin: Point{X: 200, Y: 806}, Size: panel}
		if got != want {
			t.Fatalf("PlaceKeyboardPanel = %+v, want %+v", got, want)
		}
	})

	t.Run("clamps right edge", func(t *testing.T) {
		cursor := Bounds{Origin: Point{X: 1300, Y: 100}, Size: Size{Width: 2, Height: 20}}
		got := PlaceKeyboardPanel(cursor, screen, panel, 6)
		want := Bounds{Origin: Point{X: 1120, Y: 126}, Size: panel}
		if got != want {
			t.Fatalf("PlaceKeyboardPanel = %+v, want %+v", got, want)
		}
	})

	t.Run("clamps left edge", func(t *testing.T) {
		cursor := Bounds{Origin: Point{X: -40, Y: 100}, Size: Size{Width: 2, Height: 20}}
		got := PlaceKeyboardPanel(cursor, screen, panel, 6)
		want := Bounds{Origin: Point{X: 0, Y: 126}, Size: panel}
		if got != want {
			t.Fatalf("PlaceKeyboardPanel = %+v, want %+v", got, want)
		}
	})

	t.Run("no screen fallback", func(t *testing.T) {
		cursor := Bounds{Origin: Point{X: 50, Y: 60}, Size: Size{Width: 2, Height: 18}}
		got := PlaceKeyboardPanel(cursor, Bounds{}, panel, 4)
		want := Bounds{Origin: Point{X: 50, Y: 82}, Size: panel}
		if got != want {
			t.Fatalf("PlaceKeyboardPanel = %+v, want %+v", got, want)
		}
	})
}
