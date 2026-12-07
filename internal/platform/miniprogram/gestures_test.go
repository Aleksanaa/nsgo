package miniprogram

import (
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

func kinds(events []driver.Event) []driver.EventKind {
	var out []driver.EventKind
	for _, e := range events {
		out = append(out, e.Kind)
	}
	return out
}

func at(id int, x, y driver.Points) []finger {
	return []finger{{id: id, page: driver.Point{X: x, Y: y}}}
}

func pressable() (*mounter, *fakeHost, *screenInput) {
	m, h := mounted()
	m.mount(&driver.MountBatch{Items: []driver.MountItem{
		{Kind: driver.ItemEvents, ID: 2, Events: 1<<driver.EventPress | 1<<driver.EventPressDown | 1<<driver.EventPressUp | 1<<driver.EventLongPress},
	}})
	return m, h, newScreenInput(m)
}

func TestScreenTapsPressInAndOut(t *testing.T) {
	_, h, in := pressable()
	in.touch(driver.GestureBegan, at(1, 30, 50), at(1, 30, 50), 0)
	in.touch(driver.GestureChanged, at(1, 33, 52), at(1, 33, 52), 50*time.Millisecond)
	in.touch(driver.GestureEnded, at(1, 33, 52), nil, 100*time.Millisecond)
	if got, want := kinds(h.events), []driver.EventKind{driver.EventPressDown, driver.EventPressUp, driver.EventPress}; !slices.Equal(got, want) {
		t.Fatalf("events = %v, want %v", got, want)
	}
	if h.events[2].ID != 2 || h.events[2].Point != (driver.Point{X: 23, Y: 32}) {
		t.Fatalf("tap = %+v", h.events[2])
	}
}

func TestScreenDragIsNoTap(t *testing.T) {
	_, h, in := pressable()
	in.touch(driver.GestureBegan, at(1, 30, 50), at(1, 30, 50), 0)
	in.touch(driver.GestureChanged, at(1, 60, 50), at(1, 60, 50), 50*time.Millisecond)
	in.touch(driver.GestureEnded, at(1, 60, 50), nil, 100*time.Millisecond)
	if got, want := kinds(h.events), []driver.EventKind{driver.EventPressDown, driver.EventPressUp}; !slices.Equal(got, want) {
		t.Fatalf("events = %v, want %v", got, want)
	}
}

func TestScreenLongPress(t *testing.T) {
	_, h, in := pressable()
	in.touch(driver.GestureBegan, at(1, 30, 50), at(1, 30, 50), 0)
	if !in.step(400 * time.Millisecond) {
		t.Fatal("a press waiting to be long asks for no frame")
	}
	if in.step(longPressDelay) {
		t.Fatal("a long press asks for more frames")
	}
	in.touch(driver.GestureEnded, at(1, 30, 50), nil, 700*time.Millisecond)
	if got, want := kinds(h.events), []driver.EventKind{driver.EventPressDown, driver.EventPressUp, driver.EventLongPress}; !slices.Equal(got, want) {
		t.Fatalf("events = %v, want %v", got, want)
	}
}

func TestScreenTapsFocusFields(t *testing.T) {
	h := &fakeHost{}
	m := newMounter(h)
	m.mount(&driver.MountBatch{Root: 1, Items: []driver.MountItem{
		{Kind: driver.ItemCreate, ID: 1, View: driver.KindInput},
		frame(1, 0, 0, 200, 40),
		{Kind: driver.ItemInput, ID: 1, Payload: &driver.InputConfig{}},
	}})
	in := newScreenInput(m)
	var tapped []driver.NodeID
	in.tapField = func(v *view) { tapped = append(tapped, v.id) }
	in.touch(driver.GestureBegan, at(1, 10, 10), at(1, 10, 10), 0)
	in.touch(driver.GestureEnded, at(1, 10, 10), nil, 10*time.Millisecond)
	if !slices.Equal(tapped, []driver.NodeID{1}) {
		t.Fatalf("tapped fields = %v", tapped)
	}
}

// scrolling is a vertical scroll view 1, 600 points tall over 2000, holding pressable view 2.
func scrolling(behavior driver.ScrollBehavior) (*mounter, *fakeHost, *screenInput) {
	h := &fakeHost{}
	m := newMounter(h)
	m.mount(&driver.MountBatch{Root: 1, Items: []driver.MountItem{
		{Kind: driver.ItemCreate, ID: 1, View: driver.KindScroll},
		{Kind: driver.ItemCreate, ID: 2, View: driver.KindView},
		{Kind: driver.ItemInsert, ID: 2, Parent: 1},
		frame(1, 0, 0, 375, 600), frame(2, 0, 0, 375, 2000),
		{Kind: driver.ItemScrollConfig, ID: 1, Payload: &driver.ScrollConfig{Behavior: behavior}},
		{Kind: driver.ItemScrollContent, ID: 1, Size: driver.Size{Width: 375, Height: 2000}},
		{Kind: driver.ItemEvents, ID: 1, Events: 1<<driver.EventScroll | 1<<driver.EventScrollDragStart | 1<<driver.EventScrollDragEnd | 1<<driver.EventScrollEnd | 1<<driver.EventRefresh},
		{Kind: driver.ItemEvents, ID: 2, Events: 1<<driver.EventPress | 1<<driver.EventPressDown | 1<<driver.EventPressUp},
	}})
	in := newScreenInput(m)
	m.scrollTo = in.scrollTo
	m.scrollBy = in.scrollBy
	m.scrollChanged = in.scrollChanged
	return m, h, in
}

// settle steps frames 16 ms apart from now until nothing moves, at most 10 s.
func settle(in *screenInput, now time.Duration) time.Duration {
	for end := now + 10*time.Second; now < end; {
		now += 16 * time.Millisecond
		if !in.step(now) {
			break
		}
	}
	return now
}

func TestScreenScrollsWithInertia(t *testing.T) {
	m, h, in := scrolling(driver.ScrollBehavior{})
	v := m.view(1)
	now := time.Duration(0)
	in.touch(driver.GestureBegan, at(1, 100, 500), at(1, 100, 500), now)
	for y := driver.Points(480); y >= 300; y -= 20 {
		now += 16 * time.Millisecond
		in.touch(driver.GestureChanged, at(1, 100, y), at(1, 100, y), now)
	}
	if v.offset.Y < 150 || v.offset.Y > 200 {
		t.Fatalf("offset after a 200-point drag = %v", v.offset.Y)
	}
	in.touch(driver.GestureEnded, at(1, 100, 300), nil, now)
	let := v.offset.Y
	settle(in, now)
	if v.offset.Y <= let+50 {
		t.Fatalf("the fling did not glide on: %v after let go at %v", v.offset.Y, let)
	}
	if v.offset.Y > 1400 || v.offset.Y < 0 {
		t.Fatalf("the glide ended past the edge at %v", v.offset.Y)
	}
	got := kinds(h.events)
	want := []driver.EventKind{driver.EventPressDown, driver.EventPressUp, driver.EventScrollDragStart}
	if !slices.Equal(got[:3], want) || got[len(got)-1] != driver.EventScrollEnd || slices.Contains(got, driver.EventPress) {
		t.Fatalf("events = %v", got)
	}
	if !slices.Contains(got, driver.EventScrollDragEnd) {
		t.Fatalf("no drag end in %v", got)
	}
}

func TestScreenScrollSpringsBackFromTheEdge(t *testing.T) {
	m, _, in := scrolling(driver.ScrollBehavior{})
	v := m.view(1)
	in.touch(driver.GestureBegan, at(1, 100, 100), at(1, 100, 100), 0)
	in.touch(driver.GestureChanged, at(1, 100, 300), at(1, 100, 300), 500*time.Millisecond)
	if v.offset.Y >= 0 || v.offset.Y < -190 {
		t.Fatalf("pulled past the top: offset %v, want a damped negative", v.offset.Y)
	}
	in.touch(driver.GestureEnded, at(1, 100, 300), nil, time.Second)
	settle(in, time.Second)
	if v.offset.Y != 0 {
		t.Fatalf("offset after letting go = %v, want 0", v.offset.Y)
	}

	m, _, in = scrolling(driver.ScrollBehavior{NoBounces: true})
	v = m.view(1)
	in.touch(driver.GestureBegan, at(1, 100, 100), at(1, 100, 100), 0)
	in.touch(driver.GestureChanged, at(1, 100, 300), at(1, 100, 300), 500*time.Millisecond)
	if v.offset.Y != 0 {
		t.Fatalf("a view that does not bounce went past its top: %v", v.offset.Y)
	}
}

func TestScreenScrollsWhereTheAppAsks(t *testing.T) {
	m, h, in := scrolling(driver.ScrollBehavior{})
	v := m.view(1)
	m.mount(&driver.MountBatch{Items: []driver.MountItem{{Kind: driver.ItemScrollTo, ID: 1, Point: driver.Point{Y: 300}}}})
	in.step(0)
	if v.offset.Y != 300 {
		t.Fatalf("offset = %v, want 300 at once", v.offset.Y)
	}
	m.mount(&driver.MountBatch{Items: []driver.MountItem{{Kind: driver.ItemScrollTo, ID: 1, Point: driver.Point{Y: 5000}, Animated: true}}})
	in.step(time.Second)
	if mid := in.moving[v]; mid == nil {
		t.Fatal("an animated scroll ended at once")
	}
	settle(in, time.Second)
	if v.offset.Y != 1400 {
		t.Fatalf("offset = %v, want the end, 1400", v.offset.Y)
	}
	if e := h.events[len(h.events)-1]; e.Kind != driver.EventScroll || e.Count != 2 {
		t.Fatalf("last event = %+v, want a scroll counting both requests", e)
	}
}

func TestScreenPagesSnap(t *testing.T) {
	m, _, in := scrolling(driver.ScrollBehavior{Paging: true})
	v := m.view(1)
	in.touch(driver.GestureBegan, at(1, 100, 500), at(1, 100, 500), 0)
	in.touch(driver.GestureChanged, at(1, 100, 300), at(1, 100, 300), time.Second)
	in.touch(driver.GestureEnded, at(1, 100, 300), nil, 2*time.Second)
	settle(in, 2*time.Second)
	if v.offset.Y != 0 {
		t.Fatalf("a slow third of a page settled at %v, want 0", v.offset.Y)
	}
}

func TestScreenSecondFingerLetsTheDragGoNow(t *testing.T) {
	m, _, in := scrolling(driver.ScrollBehavior{})
	v := m.view(1)
	// A minute into the game, as a drag's let go at time 0 would glide on for the whole minute at once.
	now := time.Minute
	in.touch(driver.GestureBegan, at(1, 100, 500), at(1, 100, 500), now)
	for y := driver.Points(480); y >= 300; y -= 20 {
		now += 16 * time.Millisecond
		in.touch(driver.GestureChanged, at(1, 100, y), at(1, 100, y), now)
	}
	second := []finger{{id: 2, page: driver.Point{X: 200, Y: 200}}}
	in.touch(driver.GestureBegan, second, append(at(1, 100, 300), second...), now)
	let := v.offset.Y
	in.step(now + 16*time.Millisecond)
	if moved := v.offset.Y - let; moved < 0 || moved > 100 {
		t.Fatalf("the first frame after a second finger moved the view %v points", moved)
	}
	settle(in, now+16*time.Millisecond)
	if v.offset.Y < 0 || v.offset.Y > 1400 {
		t.Fatalf("the glide ended at %v, past an edge", v.offset.Y)
	}
}

func TestScreenKeepsTheOffsetWithinShrunkContent(t *testing.T) {
	m, h, in := scrolling(driver.ScrollBehavior{})
	v := m.view(1)
	m.mount(&driver.MountBatch{Items: []driver.MountItem{{Kind: driver.ItemScrollTo, ID: 1, Point: driver.Point{Y: 1300}}}})
	in.step(0)
	m.mount(&driver.MountBatch{Items: []driver.MountItem{{Kind: driver.ItemScrollContent, ID: 1, Size: driver.Size{Width: 375, Height: 1000}}}})
	in.step(16 * time.Millisecond)
	if v.offset.Y != 400 {
		t.Fatalf("offset = %v, want the new end, 400", v.offset.Y)
	}
	if e := h.events[len(h.events)-1]; e.Kind != driver.EventScroll || e.Point.Y != 400 {
		t.Fatalf("last event = %+v, want a scroll to 400", e)
	}
	m.mount(&driver.MountBatch{Items: []driver.MountItem{frame(1, 0, 0, 375, 1200)}})
	in.step(32 * time.Millisecond)
	if v.offset.Y != 0 {
		t.Fatalf("offset = %v once the view holds all its content, want 0", v.offset.Y)
	}
}

func TestScreenPullsToRefresh(t *testing.T) {
	m, h, in := scrolling(driver.ScrollBehavior{})
	v := m.view(1)
	m.mount(&driver.MountBatch{Items: []driver.MountItem{{Kind: driver.ItemScrollConfig, ID: 1, Payload: &driver.ScrollConfig{Refreshable: true}}}})
	in.touch(driver.GestureBegan, at(1, 100, 100), at(1, 100, 100), 0)
	in.touch(driver.GestureChanged, at(1, 100, 400), at(1, 100, 400), 500*time.Millisecond)
	in.touch(driver.GestureEnded, at(1, 100, 400), nil, time.Second)
	if !slices.Contains(kinds(h.events), driver.EventRefresh) {
		t.Fatalf("a pull past the top sent no refresh: %v", kinds(h.events))
	}
	m.mount(&driver.MountBatch{Items: []driver.MountItem{{Kind: driver.ItemScrollConfig, ID: 1, Payload: &driver.ScrollConfig{Refreshable: true, Refreshing: true}}}})
	now := settle(in, time.Second)
	if v.offset.Y != -refreshHold {
		t.Fatalf("offset while refreshing = %v, want %v", v.offset.Y, -refreshHold)
	}
	p, r := painted(m)
	if !p.animating || !slices.ContainsFunc(r.log, func(s string) bool { return strings.HasPrefix(s, "arc(") }) {
		t.Fatalf("no turning indicator while refreshing:\n%s", strings.Join(r.log, "\n"))
	}
	m.mount(&driver.MountBatch{Items: []driver.MountItem{{Kind: driver.ItemScrollConfig, ID: 1, Payload: &driver.ScrollConfig{Refreshable: true}}}})
	settle(in, now)
	if v.offset.Y != 0 {
		t.Fatalf("offset after refreshing = %v, want 0", v.offset.Y)
	}

	// A short pull only springs back.
	m, h, in = scrolling(driver.ScrollBehavior{})
	m.mount(&driver.MountBatch{Items: []driver.MountItem{{Kind: driver.ItemScrollConfig, ID: 1, Payload: &driver.ScrollConfig{Refreshable: true}}}})
	in.touch(driver.GestureBegan, at(1, 100, 100), at(1, 100, 100), 0)
	in.touch(driver.GestureChanged, at(1, 100, 160), at(1, 100, 160), 500*time.Millisecond)
	in.touch(driver.GestureEnded, at(1, 100, 160), nil, time.Second)
	if slices.Contains(kinds(h.events), driver.EventRefresh) {
		t.Fatal("a short pull refreshed")
	}
}

// fling flings scrolling view 1 up from 500 to 300 and lets go at now's end.
func fling(in *screenInput) time.Duration {
	now := time.Duration(0)
	in.touch(driver.GestureBegan, at(1, 100, 500), at(1, 100, 500), now)
	for y := driver.Points(480); y >= 300; y -= 20 {
		now += 16 * time.Millisecond
		in.touch(driver.GestureChanged, at(1, 100, y), at(1, 100, y), now)
	}
	in.touch(driver.GestureEnded, at(1, 100, 300), nil, now)
	now += 16 * time.Millisecond
	in.step(now)
	return now
}

// The engine's ItemScrollBy moves a gliding view and leaves it gliding, where ItemScrollTo stops the glide.
func TestScreenScrollByKeepsGlide(t *testing.T) {
	m, _, in := scrolling(driver.ScrollBehavior{})
	v := m.view(1)
	now := fling(in)
	before := v.offset.Y
	m.mount(&driver.MountBatch{Items: []driver.MountItem{{Kind: driver.ItemScrollBy, ID: 1, Point: driver.Point{Y: 1}}}})
	if v.offset.Y != before+1 || v.applied != 1 {
		t.Fatalf("offset %v applied %d after ScrollBy from %v", v.offset.Y, v.applied, before)
	}
	if mv := in.moving[v]; mv == nil || mv.timed {
		t.Fatalf("ScrollBy stopped the glide: %+v", mv)
	}
	now += 16 * time.Millisecond
	in.step(now)
	if v.offset.Y <= before+1 {
		t.Fatalf("the glide did not go on after ScrollBy: %v", v.offset.Y)
	}

	m, _, in = scrolling(driver.ScrollBehavior{})
	v = m.view(1)
	fling(in)
	m.mount(&driver.MountBatch{Items: []driver.MountItem{{Kind: driver.ItemScrollTo, ID: 1, Point: driver.Point{Y: v.offset.Y + 1}}}})
	if mv := in.moving[v]; mv == nil || !mv.timed {
		t.Fatalf("ScrollTo left the glide on: %+v", mv)
	}
}

// ItemScrollBy carries a finger's drag along: the content under it moves with the finger from where it was put.
func TestScreenScrollByCarriesDrag(t *testing.T) {
	m, _, in := scrolling(driver.ScrollBehavior{})
	v := m.view(1)
	in.touch(driver.GestureBegan, at(1, 100, 500), at(1, 100, 500), 0)
	in.touch(driver.GestureChanged, at(1, 100, 400), at(1, 100, 400), 16*time.Millisecond)
	at400 := v.offset.Y
	m.mount(&driver.MountBatch{Items: []driver.MountItem{{Kind: driver.ItemScrollBy, ID: 1, Point: driver.Point{Y: 40}}}})
	in.touch(driver.GestureChanged, at(1, 100, 380), at(1, 100, 380), 32*time.Millisecond)
	if got := v.offset.Y; got != at400+60 {
		t.Fatalf("offset %v, want %v: the drag's 20 points after the 40 scrolled", got, at400+60)
	}
}
