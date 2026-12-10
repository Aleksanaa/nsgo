//go:build darwin && !ios

package macos

import (
	"math"
	"sync"
	"time"

	"github.com/ebitengine/purego/objc"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/apple"
	"github.com/nsgo-dev/nsgo/internal/platform/objcblock"
)

// Global pointer observation on macOS uses AppKit's NSEvent global monitor
// (addGlobalMonitorForEventsMatchingMask:handler:). Mouse events require no
// Accessibility or Input Monitoring permission and carry NSEvent.timestamp in
// the system's monotonic uptime clock. While a non-activating panel is the key
// window and another app remains active (and briefly after the panel hides),
// AppKit can still deliver events to the global monitor with event.window set
// to that panel and locationInWindow in the panel's coordinates.

const (
	nsEventLeftMouseDown     uint = 1
	nsEventLeftMouseUp       uint = 2
	nsEventRightMouseDown    uint = 3
	nsEventRightMouseUp      uint = 4
	nsEventMouseMoved        uint = 5
	nsEventLeftMouseDragged  uint = 6
	nsEventRightMouseDragged uint = 7
	nsEventScrollWheel       uint = 22
	nsEventOtherMouseDown    uint = 25
	nsEventOtherMouseUp      uint = 26
	nsEventOtherMouseDragged uint = 27

	macPointerWatchMask uint64 = 1<<nsEventLeftMouseDown |
		1<<nsEventLeftMouseUp |
		1<<nsEventRightMouseDown |
		1<<nsEventRightMouseUp |
		1<<nsEventMouseMoved |
		1<<nsEventLeftMouseDragged |
		1<<nsEventRightMouseDragged |
		1<<nsEventScrollWheel |
		1<<nsEventOtherMouseDown |
		1<<nsEventOtherMouseUp |
		1<<nsEventOtherMouseDragged
)

var (
	selClickCount      = sel("clickCount")
	selButtonNumber    = sel("buttonNumber")
	selScrollingDeltaX = sel("scrollingDeltaX")
	selScrollingDeltaY = sel("scrollingDeltaY")
)

var macPointerWatch struct {
	mu        sync.RWMutex
	watchers  map[*surface]struct{}
	monitor   objc.ID
	coalescer *driver.PointerCoalescer
}

func (s *surface) setPointerWatch(on bool) {
	if on {
		s.startPointerWatch()
	} else {
		s.stopPointerWatch()
	}
}

func (s *surface) startPointerWatch() {
	macPointerWatch.mu.Lock()
	if macPointerWatch.watchers == nil {
		macPointerWatch.watchers = map[*surface]struct{}{}
	}
	macPointerWatch.watchers[s] = struct{}{}
	installed := macPointerWatch.monitor != 0
	if !installed {
		macPointerWatch.coalescer = driver.NewPointerCoalescer(macMaxDisplayRate(), dispatchMacPointerEvent)
	}
	macPointerWatch.mu.Unlock()
	if installed {
		return
	}

	global := objcblock.New(func(_ objc.Block, event objc.ID) {
		handleMacGlobalPointer(event)
	})
	nsEvent := objc.ID(apple.Class("NSEvent"))
	m := nsEvent.Send(sel("addGlobalMonitorForEventsMatchingMask:handler:"), macPointerWatchMask, global)
	if m != 0 {
		m = m.Send(sel("retain"))
	}
	global.Release()

	macPointerWatch.mu.Lock()
	if len(macPointerWatch.watchers) == 0 {
		c := macPointerWatch.coalescer
		macPointerWatch.coalescer = nil
		macPointerWatch.mu.Unlock()
		if c != nil {
			c.Stop()
		}
		if m != 0 {
			nsEvent.Send(sel("removeMonitor:"), m)
			m.Send(selRelease)
		}
		return
	}
	macPointerWatch.monitor = m
	macPointerWatch.mu.Unlock()
}

func (s *surface) stopPointerWatch() {
	macPointerWatch.mu.Lock()
	if _, ok := macPointerWatch.watchers[s]; !ok {
		macPointerWatch.mu.Unlock()
		return
	}
	delete(macPointerWatch.watchers, s)
	var m objc.ID
	var c *driver.PointerCoalescer
	if len(macPointerWatch.watchers) == 0 {
		m = macPointerWatch.monitor
		c = macPointerWatch.coalescer
		macPointerWatch.monitor = 0
		macPointerWatch.coalescer = nil
	}
	macPointerWatch.mu.Unlock()

	if c != nil {
		c.Stop()
	}
	if m != 0 {
		nsEvent := objc.ID(apple.Class("NSEvent"))
		nsEvent.Send(sel("removeMonitor:"), m)
		m.Send(selRelease)
	}
}

func handleMacGlobalPointer(event objc.ID) {
	if event == 0 {
		return
	}
	typ := objc.Send[uint](event, sel("type"))
	pt, ok := macEventScreenPoint(event)
	if !ok {
		return
	}
	var buttonNum, clicks int
	var delta driver.Point
	switch typ {
	case nsEventLeftMouseDown, nsEventLeftMouseUp, nsEventRightMouseDown, nsEventRightMouseUp:
		clicks = objc.Send[int](event, selClickCount)
	case nsEventOtherMouseDown, nsEventOtherMouseUp:
		buttonNum = objc.Send[int](event, selButtonNumber)
		clicks = objc.Send[int](event, selClickCount)
	case nsEventOtherMouseDragged:
		buttonNum = objc.Send[int](event, selButtonNumber)
	case nsEventScrollWheel:
		delta = driver.Point{
			X: driver.Points(objc.Send[float64](event, selScrollingDeltaX)),
			Y: driver.Points(objc.Send[float64](event, selScrollingDeltaY)),
		}
	}
	ts := objc.Send[float64](event, selTimestamp)
	ev, ok := decodeMacPointerEvent(typ, buttonNum, clicks, pt, delta, ts)
	if !ok {
		return
	}

	macPointerWatch.mu.RLock()
	c := macPointerWatch.coalescer
	macPointerWatch.mu.RUnlock()
	if c != nil {
		c.Push(ev)
	}
}

func dispatchMacPointerEvent(ev driver.PointerEvent) {
	macPointerWatch.mu.RLock()
	if len(macPointerWatch.watchers) == 0 {
		macPointerWatch.mu.RUnlock()
		return
	}
	targets := make([]*surface, 0, len(macPointerWatch.watchers))
	for s := range macPointerWatch.watchers {
		if !s.closed && s.engine != nil {
			targets = append(targets, s)
		}
	}
	macPointerWatch.mu.RUnlock()

	for _, s := range targets {
		cp := ev
		s.engine.Dispatch(driver.Event{Kind: driver.EventPointerWatch, Data: &cp})
	}
}

// macEventScreenPoint returns event's pointer location in desktop screen points
// (primary screen's top left, y growing down, matching displays and cursorPoint).
// Reading CGEventGetLocation when event carries a CoreGraphics event avoids
// window-local locationInWindow coordinates and stale frames when a panel moves
// or closes; otherwise it converts window-associated events to screen points.
func macEventScreenPoint(event objc.ID) (driver.Point, bool) {
	if event == 0 {
		return driver.Point{}, false
	}
	if cg := objc.Send[uintptr](event, selCGEvent); cg != 0 {
		if loc := loadPointerLock().location; loc != nil {
			p := loc(cg)
			return driver.Point{X: driver.Points(p.X), Y: driver.Points(p.Y)}, true
		}
	}
	return macEventWindowScreenPoint(event)
}

func macEventWindowScreenPoint(event objc.ID) (driver.Point, bool) {
	screens := objc.ID(apple.Class("NSScreen")).Send(sel("screens"))
	if objc.Send[uint](screens, sel("count")) == 0 {
		return driver.Point{}, false
	}
	primary := objc.Send[apple.CGRect](screens.Send(sel("objectAtIndex:"), uint(0)), sel("frame"))
	loc := objc.Send[apple.CGPoint](event, selLocationInWindow)
	if w := event.Send(selWindow); w != 0 {
		loc = objc.Send[apple.CGPoint](w, sel("convertPointToScreen:"), loc)
	}
	return macScreenPoint(primary, loc), true
}

func macScreenPoint(primary apple.CGRect, loc apple.CGPoint) driver.Point {
	return driver.Point{
		X: driver.Points(loc.X - primary.Origin.X),
		Y: driver.Points(primary.Origin.Y + primary.Size.Height - loc.Y),
	}
}

func macMaxDisplayRate() float64 {
	screens := objc.ID(apple.Class("NSScreen")).Send(sel("screens"))
	count := objc.Send[uint](screens, sel("count"))
	var rate float64
	selMaxFPS := sel("maximumFramesPerSecond")
	selResponds := sel("respondsToSelector:")
	for i := range count {
		screen := screens.Send(sel("objectAtIndex:"), i)
		if screen != 0 && objc.Send[bool](screen, selResponds, selMaxFPS) {
			rate = max(rate, float64(objc.Send[int](screen, selMaxFPS)))
		}
	}
	if rate <= 0 {
		return driver.DefaultPointerRate
	}
	return rate
}

func decodeMacPointerEvent(typ uint, buttonNumber, clicks int, pt, delta driver.Point, timestampSec float64) (driver.PointerEvent, bool) {
	var t time.Duration
	if !math.IsNaN(timestampSec) && !math.IsInf(timestampSec, 0) && timestampSec > 0 {
		t = time.Duration(timestampSec * float64(time.Second))
	}
	ev := driver.PointerEvent{Point: pt, Time: t}
	switch typ {
	case nsEventMouseMoved:
		ev.Kind = driver.PointerMove
	case nsEventLeftMouseDown:
		ev.Kind, ev.Button, ev.Clicks = driver.PointerDown, driver.MouseButtonLeft, clicks
	case nsEventLeftMouseUp:
		ev.Kind, ev.Button, ev.Clicks = driver.PointerUp, driver.MouseButtonLeft, clicks
	case nsEventRightMouseDown:
		ev.Kind, ev.Button, ev.Clicks = driver.PointerDown, driver.MouseButtonRight, clicks
	case nsEventRightMouseUp:
		ev.Kind, ev.Button, ev.Clicks = driver.PointerUp, driver.MouseButtonRight, clicks
	case nsEventOtherMouseDown:
		ev.Kind, ev.Button, ev.Clicks = driver.PointerDown, macMouseButton(buttonNumber), clicks
	case nsEventOtherMouseUp:
		ev.Kind, ev.Button, ev.Clicks = driver.PointerUp, macMouseButton(buttonNumber), clicks
	case nsEventLeftMouseDragged:
		ev.Kind, ev.Button = driver.PointerDrag, driver.MouseButtonLeft
	case nsEventRightMouseDragged:
		ev.Kind, ev.Button = driver.PointerDrag, driver.MouseButtonRight
	case nsEventOtherMouseDragged:
		ev.Kind, ev.Button = driver.PointerDrag, macMouseButton(buttonNumber)
	case nsEventScrollWheel:
		ev.Kind, ev.Delta = driver.PointerScroll, delta
	default:
		return driver.PointerEvent{}, false
	}
	return ev, true
}
