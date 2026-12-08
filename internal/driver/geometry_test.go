package driver

import "testing"

func TestPlaceWindow(t *testing.T) {
	area := Bounds{Origin: Point{X: 0, Y: 25}, Size: Size{Width: 400, Height: 300}}
	panel := Size{Width: 100, Height: 80}
	for _, c := range []struct {
		name   string
		anchor Bounds
		side   WindowPlacement
		align  WindowAlign
		want   Point
		took   WindowPlacement
	}{
		{"below by default", Bounds{Origin: Point{X: 100, Y: 60}, Size: Size{Width: 40, Height: 20}}, WindowPlaceDefault, WindowAlignCenter, Point{X: 70, Y: 86}, WindowPlaceBottom},
		{"above", Bounds{Origin: Point{X: 100, Y: 200}, Size: Size{Width: 40, Height: 20}}, WindowPlaceTop, WindowAlignCenter, Point{X: 70, Y: 114}, WindowPlaceTop},
		{"left", Bounds{Origin: Point{X: 200, Y: 100}, Size: Size{Width: 2, Height: 20}}, WindowPlaceLeft, WindowAlignCenter, Point{X: 94, Y: 70}, WindowPlaceLeft},
		{"right", Bounds{Origin: Point{X: 100, Y: 100}, Size: Size{Width: 2, Height: 20}}, WindowPlaceRight, WindowAlignCenter, Point{X: 108, Y: 70}, WindowPlaceRight},
		{"below start", Bounds{Origin: Point{X: 100, Y: 60}, Size: Size{Width: 40, Height: 20}}, WindowPlaceBottom, WindowAlignStart, Point{X: 100, Y: 86}, WindowPlaceBottom},
		{"below end", Bounds{Origin: Point{X: 100, Y: 60}, Size: Size{Width: 40, Height: 20}}, WindowPlaceBottom, WindowAlignEnd, Point{X: 40, Y: 86}, WindowPlaceBottom},
		{"above start", Bounds{Origin: Point{X: 100, Y: 200}, Size: Size{Width: 40, Height: 20}}, WindowPlaceTop, WindowAlignStart, Point{X: 100, Y: 114}, WindowPlaceTop},
		{"above end", Bounds{Origin: Point{X: 100, Y: 200}, Size: Size{Width: 40, Height: 20}}, WindowPlaceTop, WindowAlignEnd, Point{X: 40, Y: 114}, WindowPlaceTop},
		{"left start", Bounds{Origin: Point{X: 200, Y: 100}, Size: Size{Width: 2, Height: 20}}, WindowPlaceLeft, WindowAlignStart, Point{X: 94, Y: 100}, WindowPlaceLeft},
		{"left end", Bounds{Origin: Point{X: 200, Y: 140}, Size: Size{Width: 2, Height: 20}}, WindowPlaceLeft, WindowAlignEnd, Point{X: 94, Y: 80}, WindowPlaceLeft},
		{"right start", Bounds{Origin: Point{X: 100, Y: 100}, Size: Size{Width: 2, Height: 20}}, WindowPlaceRight, WindowAlignStart, Point{X: 108, Y: 100}, WindowPlaceRight},
		{"right end", Bounds{Origin: Point{X: 100, Y: 140}, Size: Size{Width: 2, Height: 20}}, WindowPlaceRight, WindowAlignEnd, Point{X: 108, Y: 80}, WindowPlaceRight},
		{"a point", Bounds{Origin: Point{X: 200, Y: 100}}, WindowPlaceBottom, WindowAlignCenter, Point{X: 150, Y: 106}, WindowPlaceBottom},
		{"flipped above at the bottom", Bounds{Origin: Point{X: 100, Y: 285}, Size: Size{Width: 40, Height: 20}}, WindowPlaceBottom, WindowAlignCenter, Point{X: 70, Y: 199}, WindowPlaceTop},
		{"flipped above keeps end align", Bounds{Origin: Point{X: 100, Y: 285}, Size: Size{Width: 40, Height: 20}}, WindowPlaceBottom, WindowAlignEnd, Point{X: 40, Y: 199}, WindowPlaceTop},
		{"flipped below at the top", Bounds{Origin: Point{X: 100, Y: 40}, Size: Size{Width: 40, Height: 20}}, WindowPlaceTop, WindowAlignCenter, Point{X: 70, Y: 66}, WindowPlaceBottom},
		{"flipped right at the left edge", Bounds{Origin: Point{X: 20, Y: 100}, Size: Size{Width: 2, Height: 20}}, WindowPlaceLeft, WindowAlignCenter, Point{X: 28, Y: 70}, WindowPlaceRight},
		{"flipped right keeps start align", Bounds{Origin: Point{X: 20, Y: 100}, Size: Size{Width: 2, Height: 20}}, WindowPlaceLeft, WindowAlignStart, Point{X: 28, Y: 100}, WindowPlaceRight},
		// In a corner the side flips across and is clamped along: the panel must not cover the caret.
		{"flipped left in the top-right corner", Bounds{Origin: Point{X: 360, Y: 30}, Size: Size{Width: 2, Height: 20}}, WindowPlaceRight, WindowAlignCenter, Point{X: 254, Y: 25}, WindowPlaceLeft},
		{"clamped along the side", Bounds{Origin: Point{X: 380, Y: 100}, Size: Size{Width: 10, Height: 10}}, WindowPlaceBottom, WindowAlignCenter, Point{X: 300, Y: 116}, WindowPlaceBottom},
		{"clamped when neither side fits", Bounds{Origin: Point{X: -20, Y: 20}, Size: Size{Width: 10, Height: 10}}, WindowPlaceLeft, WindowAlignCenter, Point{X: 0, Y: 25}, WindowPlaceLeft},
		{"an unknown side is below", Bounds{Origin: Point{X: 100, Y: 60}, Size: Size{Width: 40, Height: 20}}, WindowPlacement(9), WindowAlignCenter, Point{X: 70, Y: 86}, WindowPlaceBottom},
		{"an unknown align centers", Bounds{Origin: Point{X: 100, Y: 60}, Size: Size{Width: 40, Height: 20}}, WindowPlaceBottom, WindowAlign(9), Point{X: 70, Y: 86}, WindowPlaceBottom},
	} {
		if got, took := PlaceWindow(c.anchor, panel, area, c.side, c.align); got != c.want || took != c.took {
			t.Errorf("%s: placed at %v on side %d, want %v on side %d", c.name, got, took, c.want, c.took)
		}
	}
	// Issue #2874 acceptance: 340pt panel end-aligned under a 24pt menu bar icon near the right screen edge.
	desktop := Bounds{Origin: Point{X: 0, Y: 25}, Size: Size{Width: 1440, Height: 875}}
	menuPanel := Size{Width: 340, Height: 220}
	icon := Bounds{Origin: Point{X: 1380, Y: 0}, Size: Size{Width: 24, Height: 24}}
	if got, side := PlaceWindow(icon, menuPanel, desktop, WindowPlaceBottom, WindowAlignEnd); got != (Point{X: 1064, Y: 30}) || side != WindowPlaceBottom {
		t.Errorf("end-aligned menu panel = %v on %d, want {1064 30} on bottom", got, side)
	}
	// Right edge past display clamps the panel's right edge to the display's right edge.
	edgeIcon := Bounds{Origin: Point{X: 1424, Y: 0}, Size: Size{Width: 24, Height: 24}}
	if got, _ := PlaceWindow(edgeIcon, menuPanel, desktop, WindowPlaceBottom, WindowAlignEnd); got != (Point{X: 1100, Y: 30}) {
		t.Errorf("clamped end-aligned menu panel = %v, want {1100 30}", got)
	}
	// Left edge past display clamps the panel's left edge to the display's left edge.
	leftIcon := Bounds{Origin: Point{X: 100, Y: 0}, Size: Size{Width: 24, Height: 24}}
	if got, _ := PlaceWindow(leftIcon, menuPanel, desktop, WindowPlaceBottom, WindowAlignEnd); got != (Point{X: 0, Y: 30}) {
		t.Errorf("left-clamped end-aligned menu panel = %v, want {0 30}", got)
	}
	// A panel larger than the area keeps its top-left corner in it.
	if got, _ := PlaceWindow(Bounds{Origin: Point{X: 100, Y: 100}}, Size{Width: 500, Height: 400}, area, WindowPlaceBottom, WindowAlignCenter); got != area.Origin {
		t.Errorf("a panel larger than the area is at %v, want %v", got, area.Origin)
	}
}
