package scrollbar

import (
	"math"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

func TestTouchDragClaimsAlongTheAxisAndGlides(t *testing.T) {
	c := &driver.ScrollConfig{Behavior: driver.ScrollBehavior{}}
	frame, content := driver.Size{Width: 100, Height: 100}, driver.Size{Width: 100, Height: 1000}
	now := time.Unix(0, 0)
	d := NewTouchDrag(driver.Point{X: 50, Y: 80}, 0, now)
	if d.Claims(c, driver.Point{X: 70, Y: 75}) {
		t.Error("a sideways move claims a vertical view")
	}
	if !d.Claims(c, driver.Point{X: 50, Y: 60}) {
		t.Fatal("a move past the slop does not claim")
	}
	for i := range 6 {
		now = now.Add(10 * time.Millisecond)
		raw := d.Move(c, driver.Point{X: 50, Y: 60 - driver.Points(i+1)*10}, now)
		if want := driver.Points(i+1) * 10; raw != want {
			t.Fatalf("move %d: offset %v, want %v", i, raw, want)
		}
	}
	v := d.Velocity(c)
	if v < 0.9 || v > 1.1 {
		t.Fatalf("velocity %v, want 1 point/ms", v)
	}
	lo, hi := Limits(c, frame, content, false)
	m := Release(c, frame, content, driver.Point{Y: 60}, v, lo, hi, now)
	if !m.glide || m.to <= 60 {
		t.Fatalf("release = %+v, want a glide down the content", m)
	}
	at, done := m.At(now.Add(m.duration))
	if !done || at != min(m.to, hi) {
		t.Errorf("glide ends at %v (%v), want %v", at, done, m.to)
	}
}

func TestTouchRefreshUsesThePullBeforeRubberBanding(t *testing.T) {
	for _, tc := range []struct {
		name     string
		behavior driver.ScrollBehavior
	}{
		{name: "spinner"},
		{name: "inset", behavior: driver.ScrollBehavior{ContentInset: driver.Edges{Top: 24}}},
		{name: "custom indicator", behavior: driver.ScrollBehavior{RefreshIndicator: 96}},
		{name: "no bounces", behavior: driver.ScrollBehavior{NoBounces: true}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c := &driver.ScrollConfig{Refreshable: true, Behavior: tc.behavior}
			now := time.Unix(0, 0)
			top := -c.Behavior.ContentInset.Top
			d := NewTouchDrag(driver.Point{Y: 50}, top, now)
			if !d.Claims(c, driver.Point{Y: 70}) {
				t.Fatal("the finger did not claim the scroll view")
			}
			threshold := c.Behavior.RefreshThreshold()
			raw := d.Move(c, driver.Point{Y: 70 + threshold}, now.Add(10*time.Millisecond))
			shown := Dragged(raw, top, 900, 200, !c.Behavior.NoBounces)
			if Refreshes(c, driver.Point{Y: shown}, false) {
				t.Fatal("the displayed offset must remain below the threshold in this regression")
			}
			if !d.Refreshes(c, false) {
				t.Error("releasing at the finger's pull threshold did not refresh")
			}
			if d.Refreshes(c, true) {
				t.Error("an active refresh restarted")
			}
			c.Refreshable = false
			if d.Refreshes(c, false) {
				t.Error("a view without a refresh handler refreshed")
			}
			c.Refreshable = true
			d.Move(c, driver.Point{Y: 70 + threshold - 1}, now.Add(20*time.Millisecond))
			if d.Refreshes(c, false) {
				t.Error("pulling back below the threshold still refreshed")
			}
		})
	}
}

func TestHorizontalTouchDragDoesNotRefresh(t *testing.T) {
	c := &driver.ScrollConfig{Horizontal: true, Refreshable: true}
	now := time.Unix(0, 0)
	d := NewTouchDrag(driver.Point{X: 50}, 0, now)
	d.Claims(c, driver.Point{X: 70})
	d.Move(c, driver.Point{X: 270}, now.Add(10*time.Millisecond))
	if d.Refreshes(c, false) {
		t.Error("a horizontal pull refreshed")
	}
}

func TestReleasePastTheTopSpringsBackOrRefreshes(t *testing.T) {
	c := &driver.ScrollConfig{Refreshable: true}
	frame, content := driver.Size{Width: 100, Height: 100}, driver.Size{Width: 100, Height: 1000}
	at := driver.Point{Y: -80}
	if !Refreshes(c, at, false) || Refreshes(c, driver.Point{Y: -20}, false) || Refreshes(c, at, true) {
		t.Error("Refreshes decides wrongly")
	}
	if p := Pulled(c, at); p != 80 {
		t.Errorf("pulled %v, want 80", p)
	}
	lo, hi := Limits(c, frame, content, true)
	if lo != -c.Behavior.RefreshInset() || hi != 900 {
		t.Errorf("refreshing limits %v..%v", lo, hi)
	}
	m := Release(c, frame, content, at, 0, lo, hi, time.Unix(0, 0))
	if m.to != lo || m.duration != Animation {
		t.Errorf("release past the top = %+v, want to the refresh room", m)
	}
	if got := Dragged(-80, 0, 900, 100, true); got >= 0 || got <= -80 {
		t.Errorf("rubber band %v", got)
	}
}

func TestAGlideIntoTheEndBouncesUnlessTheViewDoesNot(t *testing.T) {
	c := &driver.ScrollConfig{}
	frame, content := driver.Size{Width: 100, Height: 100}, driver.Size{Width: 100, Height: 1000}
	lo, hi := Limits(c, frame, content, false)
	now := time.Unix(0, 0)
	m := Release(c, frame, content, driver.Point{Y: 850}, 2, lo, hi, now)
	if !m.bounces || m.edge != hi || m.hitSpeed <= 0 || m.hitSpeed >= 2 {
		t.Fatalf("release = %+v, want a bounce at the end", m)
	}
	if at, done := m.At(now.Add(m.hits + bounceTime)); done || at <= hi {
		t.Fatalf("after the hit it is at %v (%v), want past the end", at, done)
	}
	if at, done := m.At(now.Add(m.duration)); !done || at != hi {
		t.Fatalf("it ends at %v (%v), want the end", at, done)
	}
	c.Behavior.NoBounces = true
	m = Release(c, frame, content, driver.Point{Y: 850}, 2, lo, hi, now)
	if at, done := m.At(now.Add(m.hits + bounceTime)); m.bounces || !done || at != hi {
		t.Fatalf("without bounces it is at %v (%v), want stopped at the end", at, done)
	}
}

func TestAShiftedGlideGoesOnFromTheShiftAndStopsAtTheNewEdges(t *testing.T) {
	c := &driver.ScrollConfig{}
	frame, content := driver.Size{Width: 100, Height: 400}, driver.Size{Width: 100, Height: 3000}
	lo, hi := Limits(c, frame, content, false)
	now := time.Unix(0, 0)
	down := Release(c, frame, content, driver.Point{Y: 1300}, 3, lo, hi, now)
	up := Release(c, frame, content, driver.Point{Y: 1300}, -3, lo, hi, now)
	if !down.bounces || !up.bounces {
		t.Fatalf("releases = %+v, %+v, want glides that bounce at both ends", down, up)
	}
	// 100 points of rows land above the viewport 50 ms in: the glide up
	// still reaches the top, which stays at 0.
	content.Height += 100
	lo, hi = Limits(c, frame, content, false)
	shifted := now.Add(50 * time.Millisecond)
	for _, m := range []*Motion{&down, &up} {
		before, _ := m.At(shifted)
		m.Shift(100)
		m.Fit(c, frame, content, false, shifted)
		if after, _ := m.At(shifted); math.Abs(float64(after-before-100)) > 0.01 {
			t.Fatalf("shifted by 100 at %v, want %v", after, before+100)
		}
		next, _ := m.At(shifted.Add(16 * time.Millisecond))
		if step := next - before - 100; step*driver.Points(m.speed) <= 0 || math.Abs(float64(step)) > 60 {
			t.Fatalf("the next frame moved %v from the shifted offset", step)
		}
	}
	if down.edge != hi {
		t.Errorf("the glide down bounces at %v, want the new end %v", down.edge, hi)
	}
	if up.edge != lo {
		t.Errorf("the glide up bounces at %v, want the top %v", up.edge, lo)
	}
	for _, m := range []*Motion{&down, &up} {
		if at, done := m.At(now.Add(m.duration)); !done || at != m.edge {
			t.Errorf("it ends at %v (%v), want %v", at, done, m.edge)
		}
	}
}

func TestAShiftedBouncingGlideKeepsItsEdge(t *testing.T) {
	c := &driver.ScrollConfig{}
	frame, content := driver.Size{Width: 100, Height: 100}, driver.Size{Width: 100, Height: 1000}
	lo, hi := Limits(c, frame, content, false)
	now := time.Unix(0, 0)
	m := Release(c, frame, content, driver.Point{Y: 850}, 2, lo, hi, now)
	bouncing := now.Add(m.hits + bounceTime)
	before, _ := m.At(bouncing)
	m.Shift(100)
	content.Height += 100
	m.Fit(c, frame, content, false, bouncing)
	if after, _ := m.At(bouncing); math.Abs(float64(after-before-100)) > 0.01 || m.edge != hi+100 {
		t.Fatalf("shifted while bouncing to %v at edge %v, want %v at %v", after, m.edge, before+100, hi+100)
	}
}

func TestAShiftedMoveKeepsItsEnds(t *testing.T) {
	c := &driver.ScrollConfig{}
	frame, content := driver.Size{Width: 100, Height: 100}, driver.Size{Width: 100, Height: 1000}
	now := time.Unix(0, 0)
	m := Release(c, frame, content, driver.Point{Y: -50}, 0, 0, 900, now)
	m.Shift(40)
	content.Height += 40
	m.Fit(c, frame, content, false, now)
	if m.from != -10 || m.to != 40 {
		t.Fatalf("shifted move = %v to %v, want -10 to 40", m.from, m.to)
	}
}

func TestAShiftedTouchDragGoesOnFromTheShift(t *testing.T) {
	c := &driver.ScrollConfig{}
	now := time.Unix(0, 0)
	d := NewTouchDrag(driver.Point{Y: 300}, 2500, now)
	if !d.Claims(c, driver.Point{Y: 250}) {
		t.Fatal("the move does not claim")
	}
	if got := d.Move(c, driver.Point{Y: 240}, now); got != 2510 {
		t.Fatalf("the drag asks %v, want 2510", got)
	}
	d.Shift(960)
	if got := d.Move(c, driver.Point{Y: 230}, now); got != 3480 {
		t.Fatalf("after a shift of 960 the drag asks %v, want 3480", got)
	}
}
