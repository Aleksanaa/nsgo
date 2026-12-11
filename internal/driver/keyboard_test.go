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

func TestClampMarkedSelection(t *testing.T) {
	cases := []struct {
		name    string
		text    string
		loc     int
		length  int
		wantLoc int
		wantLen int
	}{
		{"empty", "", 0, 0, 0, 0},
		{"empty negative", "", -1, 0, 0, 0},
		{"ascii end negative", "hello", -1, 0, 5, 0},
		{"emoji caret after emoji", "😀ni", 2, 0, 2, 0},
		{"emoji negative places at utf16 end", "😀ni", -1, 0, 4, 0},
		{"clamp past end", "😀ni", 99, 5, 4, 0},
		{"clamp length", "😀ni", 2, 10, 2, 2},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			loc, length := ClampMarkedSelection(tc.text, tc.loc, tc.length)
			if loc != tc.wantLoc || length != tc.wantLen {
				t.Fatalf("ClampMarkedSelection(%q, %d, %d) = (%d, %d), want (%d, %d)",
					tc.text, tc.loc, tc.length, loc, length, tc.wantLoc, tc.wantLen)
			}
		})
	}
}

func TestUTF16ToRuneOffset(t *testing.T) {
	cases := []struct {
		name        string
		text        string
		utf16Offset int
		want        int
	}{
		{"empty zero", "", 0, 0},
		{"empty positive", "", 4, 0},
		{"empty negative", "", -1, 0},
		{"ascii start", "hello", 0, 0},
		{"ascii middle", "hello", 3, 3},
		{"ascii end", "hello", 5, 5},
		{"ascii past end", "hello", 10, 5},
		{"bmp cjk", "你好世界", 2, 2},
		{"bmp cjk end", "你好世界", 4, 4},
		{"surrogate start", "😀ni", 0, 0},
		{"surrogate mid rounds down", "😀ni", 1, 0},
		{"surrogate after emoji", "😀ni", 2, 1},
		{"surrogate after n", "😀ni", 3, 2},
		{"surrogate end", "😀ni", 4, 3},
		{"surrogate past end", "😀ni", 99, 3},
		{"multi surrogate", "😀🎉a", 4, 2},
		{"multi surrogate end", "😀🎉a", 5, 3},
		{"negative offset", "😀ni", -3, 0},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := UTF16ToRuneOffset(tc.text, tc.utf16Offset); got != tc.want {
				t.Fatalf("UTF16ToRuneOffset(%q, %d) = %d, want %d", tc.text, tc.utf16Offset, got, tc.want)
			}
		})
	}
}
