package caption

import (
	"slices"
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

func TestParsePlacement(t *testing.T) {
	for _, tc := range []struct {
		layout    string
		wantLeft  []Button
		wantRight []Button
	}{
		{"", nil, []Button{Minimize, Maximize, Close}},
		{"   ", nil, []Button{Minimize, Maximize, Close}},
		{":minimize,maximize,close", nil, []Button{Minimize, Maximize, Close}},
		{"menu:minimize,maximize,close", nil, []Button{Minimize, Maximize, Close}},
		{"appmenu:close", nil, []Button{Close}},
		{"close:", []Button{Close}, nil},
		{"close,minimize,maximize:", []Button{Close, Minimize, Maximize}, nil},
		{"close:minimize,maximize", []Button{Close}, []Button{Minimize, Maximize}},
		{"appmenu,close:minimize,menu,maximize,icon", []Button{Close}, []Button{Minimize, Maximize}},
		{"  Close , SPACER : Minimize , MAXIMIZE ", []Button{Close}, []Button{Minimize, Maximize}},
		{":", nil, nil},
		{"appmenu:menu,icon", nil, nil},
		{"close", []Button{Close}, nil},
		{"close,close:close,minimize", []Button{Close}, []Button{Minimize}},
	} {
		p := ParsePlacement(tc.layout)
		if !p.Set {
			t.Errorf("ParsePlacement(%q).Set = false, want true", tc.layout)
		}
		if !slices.Equal(p.LeftButtons(), tc.wantLeft) || !slices.Equal(p.RightButtons(), tc.wantRight) {
			t.Errorf("ParsePlacement(%q) = left %v right %v, want left %v right %v",
				tc.layout, p.LeftButtons(), p.RightButtons(), tc.wantLeft, tc.wantRight)
		}
	}
}

func TestLayoutWithLeftAndRightPlacement(t *testing.T) {
	const width driver.Points = 400
	// Close on left, Minimize and Maximize on right.
	p := ParsePlacement("close:minimize,maximize")
	g := LayoutWith(driver.WindowControlsDefault, 40, points, p)

	// Left side: Close at [8, 40).
	if got := g.LeftSideX(0); got != 8 {
		t.Errorf("LeftSideX(0) = %v, want 8", got)
	}
	if x, ok := g.ButtonX(Close, width); !ok || x != 8 {
		t.Errorf("ButtonX(Close) = (%v, %v), want (8, true)", x, ok)
	}
	// Right side: Maximize is rightmost at [width-8-32, width-8) = [360, 392),
	// Minimize is to its left at [360-4-32, 360-4) = [324, 356).
	if got := g.RightSideX(1, width); got != 360 {
		t.Errorf("RightSideX(1) = %v, want 360", got)
	}
	if got := g.RightSideX(0, width); got != 324 {
		t.Errorf("RightSideX(0) = %v, want 324", got)
	}
	if x, ok := g.ButtonX(Maximize, width); !ok || x != 360 {
		t.Errorf("ButtonX(Maximize) = (%v, %v), want (360, true)", x, ok)
	}
	if x, ok := g.ButtonX(Minimize, width); !ok || x != 324 {
		t.Errorf("ButtonX(Minimize) = (%v, %v), want (324, true)", x, ok)
	}

	// Hit tests across left, right, margins, gaps, and out-of-band Y.
	for _, tc := range []struct {
		x, y driver.Points
		want Button
	}{
		{7, 20, None},
		{8, 20, Close},
		{39, 20, Close},
		{40, 20, None},
		{200, 20, None},
		{323, 20, None},
		{324, 20, Minimize},
		{355, 20, Minimize},
		{357, 20, None},
		{360, 20, Maximize},
		{391, 20, Maximize},
		{392, 20, None},
		{20, 3, None},
		{20, 36, None},
	} {
		if got := g.At(tc.x, tc.y, width); got != tc.want {
			t.Errorf("At(%v,%v) = %v, want %v", tc.x, tc.y, got, tc.want)
		}
	}

	// Insets match both sides.
	left, right := Insets(driver.WindowControlsDefault, p)
	if left != 40 || right != 76 {
		t.Errorf("Insets = (%v, %v), want (40, 76)", left, right)
	}
	if g.LeftInset() != left || g.RightInset() != right {
		t.Errorf("Geometry insets = (%v, %v), want (%v, %v)", g.LeftInset(), g.RightInset(), left, right)
	}

	// ForEach visits left side then right side in visual order.
	var order []Button
	var xs []driver.Points
	g.ForEach(width, func(b Button, left driver.Points) {
		order = append(order, b)
		xs = append(xs, left)
	})
	if !slices.Equal(order, []Button{Close, Minimize, Maximize}) || !slices.Equal(xs, []driver.Points{8, 324, 360}) {
		t.Errorf("ForEach = (%v, %v), want ([Close Minimize Maximize], [8 324 360])", order, xs)
	}
}

func TestLayoutWithSingleSideAndEmpty(t *testing.T) {
	const width driver.Points = 300
	// Close alone on left.
	leftOnly := LayoutWith(driver.WindowControlsDefault, 32, points, ParsePlacement("close:"))
	if leftOnly.LeftInset() != 40 || leftOnly.RightInset() != 0 {
		t.Errorf("close: insets = (%v, %v), want (40, 0)", leftOnly.LeftInset(), leftOnly.RightInset())
	}
	if got := leftOnly.At(20, 16, width); got != Close {
		t.Errorf("close: At(20,16) = %v, want Close", got)
	}
	if got := leftOnly.At(width-20, 16, width); got != None {
		t.Errorf("close: At(right) = %v, want None", got)
	}
	if _, ok := leftOnly.ButtonX(Minimize, width); ok {
		t.Error("close: reports Minimize present")
	}

	// System style with two buttons on left and one on right.
	sys := LayoutWith(driver.WindowControlsSystem, 32, points, ParsePlacement("close,minimize:maximize"))
	if l, r := Insets(driver.WindowControlsSystem, sys.Placement); l != 2*SystemWidth || r != SystemWidth {
		t.Errorf("system insets = (%v, %v), want (%v, %v)", l, r, 2*SystemWidth, SystemWidth)
	}
	if got := sys.At(0, 16, width); got != Close {
		t.Errorf("system left[0] = %v, want Close", got)
	}
	if got := sys.At(SystemWidth, 16, width); got != Minimize {
		t.Errorf("system left[1] = %v, want Minimize", got)
	}
	if got := sys.At(width-1, 16, width); got != Maximize {
		t.Errorf("system right[0] = %v, want Maximize", got)
	}

	// Explicit empty placement ":" draws nothing and reserves zero insets.
	empty := LayoutWith(driver.WindowControlsDefault, 32, points, ParsePlacement(":"))
	if empty.LeftInset() != 0 || empty.RightInset() != 0 {
		t.Errorf("empty insets = (%v, %v), want (0, 0)", empty.LeftInset(), empty.RightInset())
	}
	if got := empty.At(20, 16, width); got != None {
		t.Errorf("empty At(left) = %v, want None", got)
	}
	if got := empty.At(width-20, 16, width); got != None {
		t.Errorf("empty At(right) = %v, want None", got)
	}
}

func TestWindowsDefaultInvariance(t *testing.T) {
	// Windows calls Layout (zero Placement) and indexes caption.Buttons with Left(i, width).
	px := func(p driver.Points) int32 { return int32(p) }
	for _, style := range []driver.WindowControlsStyle{driver.WindowControlsDefault, driver.WindowControlsSystem} {
		const width int32 = 500
		g := Layout(style, px(Height(0)), px)
		if g.LeftInset() != 0 {
			t.Errorf("style %v: default LeftInset = %v, want 0", style, g.LeftInset())
		}
		if g.RightInset() != px(Right(style)) {
			t.Errorf("style %v: default RightInset = %v, want %v", style, g.RightInset(), Right(style))
		}
		for i, b := range Buttons {
			wantX := g.Left(i, width)
			gotX, ok := g.ButtonX(b, width)
			if !ok || gotX != wantX {
				t.Errorf("style %v button %v: ButtonX=(%v,%v), Left(%d)=%v", style, b, gotX, ok, i, wantX)
			}
			if got := g.At(wantX+g.Width/2, g.Top+g.Height/2, width); got != b {
				t.Errorf("style %v button %v: At center = %v", style, b, got)
			}
		}
	}
}
