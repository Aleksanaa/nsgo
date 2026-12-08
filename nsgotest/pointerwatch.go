package nsgotest

import (
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/internal/driver"
)

// WatchingPointer reports whether the app currently holds an active global
// pointer watch hook (desktop.WatchPointer).
func (a *App) WatchingPointer() bool {
	if a.owner != nil {
		return a.owner.WatchingPointer()
	}
	return a.watchingPointer
}

// PointerEvent injects a global pointer event (desktop.WatchPointer) as though
// the user moved, clicked, dragged or scrolled the pointer in another app, then
// settles. It does nothing when the app is not actively watching the pointer.
// Enable global pointer observation in headless tests with
// nsgotest.Environment(core.Environment{CanWatchPointer: true}).
func (a *App) PointerEvent(ev core.PointerEvent) {
	a.t.Helper()
	if a.owner != nil {
		a.owner.PointerEvent(ev)
		return
	}
	a.step("PointerEvent(%s)", ev.Kind)
	defer a.done()
	if !a.watchingPointer {
		return
	}
	e := driver.PointerEvent{
		Kind:   driver.PointerEventKind(ev.Kind),
		Button: ev.Button,
		Clicks: ev.Clicks,
		Point:  ev.Point,
		Delta:  ev.Delta,
		Time:   ev.Time,
	}
	a.dispatch(driver.Event{Kind: driver.EventPointerWatch, Data: &e})
}
