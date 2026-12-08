package desktop_test

import (
	"slices"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/desktop"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

func TestWatchPointerInjectsEventsAndStops(t *testing.T) {
	var events []desktop.PointerEvent
	var stop func()
	var can bool
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		can = desktop.CanWatchPointer(cx)
		stop = desktop.WatchPointer(cx, func(ev desktop.PointerEvent) {
			events = append(events, ev)
		})
		return core.Text{Content: "Watch"}
	}, nsgotest.Environment(core.Environment{OS: core.OSMacOS, CanWatchPointer: true}))

	if !can {
		t.Fatal("CanWatchPointer = false, want true")
	}
	if !app.WatchingPointer() {
		t.Fatal("WatchingPointer = false after WatchPointer")
	}

	want := []desktop.PointerEvent{
		{Kind: desktop.PointerMove, Point: core.Point{X: 120, Y: 240}, Time: 100 * time.Millisecond},
		{Kind: desktop.PointerDown, Button: core.MouseButtonLeft, Clicks: 1, Point: core.Point{X: 120, Y: 240}, Time: 120 * time.Millisecond},
		{Kind: desktop.PointerDrag, Button: core.MouseButtonLeft, Point: core.Point{X: 160, Y: 260}, Time: 136 * time.Millisecond},
		{Kind: desktop.PointerUp, Button: core.MouseButtonLeft, Clicks: 1, Point: core.Point{X: 160, Y: 260}, Time: 150 * time.Millisecond},
		{Kind: desktop.PointerScroll, Point: core.Point{X: 160, Y: 260}, Delta: core.Point{Y: -3}, Time: 200 * time.Millisecond},
	}
	for _, ev := range want {
		app.PointerEvent(ev)
	}
	if !slices.Equal(events, want) {
		t.Fatalf("events = %+v, want %+v", events, want)
	}

	app.Post(stop)
	app.Settle()
	if app.WatchingPointer() {
		t.Fatal("WatchingPointer = true after stop")
	}
	app.PointerEvent(desktop.PointerEvent{Kind: desktop.PointerDown, Button: core.MouseButtonRight, Clicks: 1, Point: core.Point{X: 10, Y: 20}, Time: 300 * time.Millisecond})
	if len(events) != len(want) {
		t.Fatalf("received event after stop: %+v", events)
	}
}

func TestWatchPointerUnavailableOnWaylandAndDefaultHeadless(t *testing.T) {
	var can bool
	var got []desktop.PointerEvent
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		can = desktop.CanWatchPointer(cx)
		desktop.WatchPointer(cx, func(ev desktop.PointerEvent) { got = append(got, ev) })
		return core.Text{Content: "Wayland"}
	}, nsgotest.Environment(core.Environment{OS: core.OSLinux, CanWatchPointer: false}))

	if can {
		t.Fatal("CanWatchPointer = true when unsupported")
	}
	if app.WatchingPointer() {
		t.Fatal("WatchingPointer = true when unsupported")
	}
	app.PointerEvent(desktop.PointerEvent{Kind: desktop.PointerDown, Button: core.MouseButtonLeft, Clicks: 1})
	if len(got) != 0 {
		t.Fatalf("received events when unsupported: %+v", got)
	}
}
