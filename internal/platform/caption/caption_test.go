package caption

import (
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

func points(p driver.Points) driver.Points { return p }

func TestLayoutPlacesButtonsFromTheRight(t *testing.T) {
	const width = 400
	for _, tc := range []struct {
		name   string
		style  driver.WindowControlsStyle
		height driver.Points
		at     map[Button]driver.Point
		none   []driver.Point
	}{
		{
			name: "default", style: driver.WindowControlsDefault, height: 40,
			// 32-point squares 4 apart, 8 in from the right, centered in the bar.
			at: map[Button]driver.Point{
				Close:    {X: width - 8 - 16, Y: 20},
				Maximize: {X: width - 8 - 32 - 4 - 16, Y: 20},
				Minimize: {X: width - 8 - 2*(32+4) - 16, Y: 20},
			},
			none: []driver.Point{{X: width - 4, Y: 20}, {X: width - 8 - 32 - 2, Y: 20}, {X: width - 24, Y: 2}, {X: width - Right(driver.WindowControlsDefault) - 1, Y: 20}},
		},
		{
			name: "system", style: driver.WindowControlsSystem, height: 40,
			// Full-height rectangles 46 wide, flush with the edge.
			at: map[Button]driver.Point{
				Close:    {X: width - 1, Y: 0},
				Maximize: {X: width - 46 - 1, Y: 39},
				Minimize: {X: width - 3*46, Y: 20},
			},
			none: []driver.Point{{X: width - 3*46 - 1, Y: 20}, {X: width - 1, Y: 40}},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g := Layout(tc.style, tc.height, points)
			for want, p := range tc.at {
				if got := g.At(p.X, p.Y, width); got != want {
					t.Errorf("At(%v)=%v, want %v", p, got, want)
				}
			}
			for _, p := range tc.none {
				if got := g.At(p.X, p.Y, width); got != None {
					t.Errorf("At(%v)=%v, want none", p, got)
				}
			}
			if left := g.Left(len(Buttons)-1, width); width-left != Right(tc.style) {
				t.Errorf("the buttons reach %v in, Right says %v", width-left, Right(tc.style))
			}
		})
	}
}

func TestLayoutScalesToPixels(t *testing.T) {
	px := func(p driver.Points) int32 { return int32(p * 2) }
	g := Layout(driver.WindowControlsDefault, px(Height(0)), px)
	if g != (Geometry[int32]{Width: 64, Height: 64, Top: 0, Gap: 8, Margin: 16}) {
		t.Errorf("Layout at 2x=%+v", g)
	}
	if got := g.At(799, 10, 800); got != None {
		t.Errorf("the margin at 2x is %v", got)
	}
	if got := g.At(800-16-1, 10, 800); got != Close {
		t.Errorf("the close button's right edge at 2x is %v", got)
	}
}

func TestColors(t *testing.T) {
	if Background(Close, driver.WindowControlsDefault, false, false, false) != 0 {
		t.Error("a button the pointer is not over has a fill")
	}
	if Background(Close, driver.WindowControlsDefault, true, false, true) != 0xe81123ff {
		t.Error("a hovered close button is not red")
	}
	if Foreground(Close, true, true, true, false) != 0xffffffff {
		t.Error("a hovered close button's glyph is not white")
	}
	enabled, disabled, inactive := Foreground(Minimize, false, true, false, false), Foreground(Minimize, false, false, false, false), Foreground(Minimize, false, true, true, false)
	if disabled&0xff >= inactive&0xff || inactive&0xff >= enabled&0xff {
		t.Errorf("alphas enabled %#x, inactive %#x, disabled %#x do not dim in turn", enabled&0xff, inactive&0xff, disabled&0xff)
	}
	if Enabled(Minimize, driver.WindowConstraints{NoMinimize: true}) || Enabled(Maximize, driver.WindowConstraints{NoMaximize: true}) || !Enabled(Close, driver.WindowConstraints{NoMinimize: true, NoMaximize: true}) {
		t.Error("constraints disable the wrong buttons")
	}
	if Height(20) != DefaultHeight || Height(48) != 48 {
		t.Error("Height does not keep at least the default bar")
	}
}
