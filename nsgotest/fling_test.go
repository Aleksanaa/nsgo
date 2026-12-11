package nsgotest

import (
	"testing"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/testhost"
)

type swipeTestSurface struct {
	noSurface
	paths [][]driver.Point
	steps []driver.Points
}

func (s *swipeTestSurface) Swipe(path []driver.Point, step driver.Points) error {
	s.paths = append(s.paths, path)
	s.steps = append(s.steps, step)
	return nil
}

var _ testhost.SwipeSurface = (*swipeTestSurface)(nil)

func TestAppFlingHeadlessAndSwipeSurface(t *testing.T) {
	var momentumStarts, momentumEnds int
	app := Start(t, func(*core.Scope) core.Node {
		return core.Scroll{
			TestID:          "list",
			Style:           core.Style{Width: core.Pt(300), Height: core.Pt(600)},
			OnMomentumStart: func(core.ScrollEvent) { momentumStarts++ },
			OnMomentumEnd:   func(core.ScrollEvent) { momentumEnds++ },
			Children: []core.Node{
				core.View{Style: core.Style{Width: core.Pt(300), Height: core.Pt(5000)}},
			},
		}
	}, Size(300, 600))

	app.Fling("id:list", 1200)
	afterDown := app.Find("id:list").Offset.Y
	if afterDown <= 0 {
		t.Fatalf("offset after downward fling = %v, want > 0", afterDown)
	}
	if momentumStarts == 0 || momentumEnds == 0 {
		t.Fatalf("expected momentum events on headless fling: starts=%d ends=%d", momentumStarts, momentumEnds)
	}

	app.Fling("id:list", -1200)
	afterUp := app.Find("id:list").Offset.Y
	if afterUp >= afterDown {
		t.Fatalf("offset after upward reversal fling = %v, want < %v", afterUp, afterDown)
	}

	// Verify SwipeSurface target path directions and high-velocity step.
	v := app.Find("id:list")
	surf := &swipeTestSurface{}
	tg := &target{a: app, surface: surf}
	if !tg.fling(v, 1800) {
		t.Fatal("target.fling returned false for SwipeSurface")
	}
	if !tg.fling(v, -1800) {
		t.Fatal("target.fling reverse returned false for SwipeSurface")
	}
	if len(surf.paths) != 2 {
		t.Fatalf("got %d swipes, want 2", len(surf.paths))
	}
	// Downward scroll (positive distance) swipes finger upward (from.Y > to.Y).
	if surf.paths[0][0].Y <= surf.paths[0][1].Y {
		t.Fatalf("downward fling swipe did not move finger upward: %v -> %v", surf.paths[0][0], surf.paths[0][1])
	}
	// Upward scroll (negative distance) swipes finger downward (from.Y < to.Y).
	if surf.paths[1][0].Y >= surf.paths[1][1].Y {
		t.Fatalf("upward fling swipe did not move finger downward: %v -> %v", surf.paths[1][0], surf.paths[1][1])
	}
	if surf.steps[0] < 30 || surf.steps[1] < 30 {
		t.Fatalf("expected fast fling step >= 30 pt/frame, got %v", surf.steps)
	}
}
