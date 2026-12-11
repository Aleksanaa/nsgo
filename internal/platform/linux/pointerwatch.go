//go:build linux && !android

package linux

import (
	"sync"
	"syscall"
	"time"
	"unsafe"

	"github.com/ebitengine/purego"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/engine"
)

// Global pointer observation on Linux uses XInput2 raw events (XI_RawMotion,
// XI_RawButtonPress, XI_RawButtonRelease) selected on the X11 root window
// through GdkX11Display's xevent signal, paired with XQueryPointer for desktop
// coordinates and CLOCK_MONOTONIC for event timestamps. GDK's error traps guard
// all Xlib queries so asynchronous BadWindow errors cannot terminate the
// process. Wayland (including Xwayland) does not allow global pointer
// observation and reports CanWatchPointer false.

const (
	linuxClockMonotonic = 1
	x11Button1Mask      = 1 << 8
	x11Button2Mask      = 1 << 9
	x11Button3Mask      = 1 << 10
)

var (
	gdkX11SurfaceLookup     func(display, xid uintptr) uintptr
	bindX11PointerWatchOnce sync.Once
	cbX11PointerWatch       uintptr
)

func bindX11PointerWatch() {
	bindX11PointerWatchOnce.Do(func() {
		bindX11HotKeys()
		if _, err := purego.Dlsym(gtkLib, "gdk_x11_surface_lookup_for_display"); err == nil {
			purego.RegisterLibFunc(&gdkX11SurfaceLookup, gtkLib, "gdk_x11_surface_lookup_for_display")
		}
		cbX11PointerWatch = newCallback(x11PointerWatchEvent)
	})
}

func canWatchPointer() bool {
	if waylandSession() || !drawsOnX11() {
		return false
	}
	return xPointerDisplay() != nil
}

func linuxMonotonicNow() time.Duration {
	var ts syscall.Timespec
	_, _, errno := syscall.Syscall(syscall.SYS_CLOCK_GETTIME, linuxClockMonotonic, uintptr(unsafe.Pointer(&ts)), 0)
	if errno != 0 {
		return 0
	}
	return time.Duration(ts.Sec)*time.Second + time.Duration(ts.Nsec)
}

var linuxPointerWatch struct {
	mu        sync.RWMutex
	watchers  map[*window]*engine.Engine
	server    *xPointerServer
	handler   uint64
	coalescer *driver.PointerCoalescer
	state     driver.PointerWatchState
}

func (w *window) setPointerWatch(on bool) {
	if on {
		w.startPointerWatch()
	} else {
		w.stopPointerWatch()
	}
}

func (w *window) startPointerWatch() {
	if !canWatchPointer() {
		return
	}
	s := xPointerDisplay()
	if s == nil {
		return
	}
	bindX11PointerWatch()

	linuxPointerWatch.mu.Lock()
	if linuxPointerWatch.watchers == nil {
		linuxPointerWatch.watchers = map[*window]*engine.Engine{}
	}
	linuxPointerWatch.watchers[w] = w.engine
	if linuxPointerWatch.handler != 0 {
		linuxPointerWatch.mu.Unlock()
		return
	}
	_, rate := x11DisplayScaleAndRate(s.gdk)
	linuxPointerWatch.server = s
	linuxPointerWatch.state = driver.PointerWatchState{
		Clicks: driver.PointerClickTracker{
			MaxInterval: 400 * time.Millisecond,
			MaxDistance: 5,
		},
	}
	linuxPointerWatch.coalescer = driver.NewPointerCoalescer(rate, dispatchLinuxPointerEvent)
	linuxPointerWatch.mu.Unlock()

	s.watchRaw = true
	if !s.syncRawMask() {
		s.watchRaw = false
		linuxPointerWatch.mu.Lock()
		delete(linuxPointerWatch.watchers, w)
		c := linuxPointerWatch.coalescer
		linuxPointerWatch.coalescer = nil
		linuxPointerWatch.server = nil
		linuxPointerWatch.mu.Unlock()
		if c != nil {
			c.Stop()
		}
		return
	}
	handler := gSignalConnect(s.gdk, "xevent", cbX11PointerWatch, 0)
	if handler == 0 {
		s.watchRaw = false
		s.syncRawMask()
		linuxPointerWatch.mu.Lock()
		delete(linuxPointerWatch.watchers, w)
		c := linuxPointerWatch.coalescer
		linuxPointerWatch.coalescer = nil
		linuxPointerWatch.server = nil
		linuxPointerWatch.mu.Unlock()
		if c != nil {
			c.Stop()
		}
		return
	}
	x11Flush(s.display)

	linuxPointerWatch.mu.Lock()
	linuxPointerWatch.handler = handler
	linuxPointerWatch.mu.Unlock()
}

func (w *window) stopPointerWatch() {
	linuxPointerWatch.mu.Lock()
	if _, ok := linuxPointerWatch.watchers[w]; !ok {
		linuxPointerWatch.mu.Unlock()
		return
	}
	delete(linuxPointerWatch.watchers, w)
	var s *xPointerServer
	var handler uint64
	var c *driver.PointerCoalescer
	if len(linuxPointerWatch.watchers) == 0 {
		s = linuxPointerWatch.server
		handler = linuxPointerWatch.handler
		c = linuxPointerWatch.coalescer
		linuxPointerWatch.server = nil
		linuxPointerWatch.handler = 0
		linuxPointerWatch.coalescer = nil
		linuxPointerWatch.state.Reset()
	}
	linuxPointerWatch.mu.Unlock()

	if c != nil {
		c.Stop()
	}
	if s != nil {
		if handler != 0 {
			gSignalHandlerDisconnect(s.gdk, handler)
		}
		s.watchRaw = false
		s.syncRawMask()
		x11Flush(s.display)
	}
}

func x11PointerWatchEvent(_ uintptr, event, _ uintptr) int32 {
	if event == 0 {
		return 0
	}
	linuxPointerWatch.mu.RLock()
	s := linuxPointerWatch.server
	c := linuxPointerWatch.coalescer
	linuxPointerWatch.mu.RUnlock()
	if s == nil || c == nil {
		return 0
	}
	cookie := (*xGenericCookie)(cPointer(event))
	if cookie.typ != xGenericEvent || cookie.extension != s.opcode {
		return 0
	}
	switch cookie.event {
	case xiRawMotion, xiRawButtonPress, xiRawButtonRelease:
	default:
		return 0
	}
	if cookie.data == 0 {
		if xPointer.getEventData(s.display, cookie) == 0 {
			return 0
		}
		defer xPointer.freeEventData(s.display, cookie)
	}
	raw := (*xiRawEvent)(cPointer(cookie.data))
	at := linuxMonotonicNow()

	var rootRet, childRet uintptr
	var rootX, rootY, winX, winY int32
	var mask uint32
	if gdkX11DisplayErrorTrapPush != nil {
		gdkX11DisplayErrorTrapPush(s.gdk)
	}
	ok := xPointer.queryPointer(s.display, s.root, &rootRet, &childRet, &rootX, &rootY, &winX, &winY, &mask) != 0
	if gdkX11DisplayErrorTrapPop != nil {
		if gdkX11DisplayErrorTrapPop(s.gdk) != 0 {
			ok = false
		}
	}
	if !ok {
		return 0
	}

	scale, _ := x11DisplayScaleAndRate(s.gdk)
	pt := driver.Point{
		X: driver.Points(float64(rootX) / scale),
		Y: driver.Points(float64(rootY) / scale),
	}
	own := isOwnX11Child(s, childRet)
	if ev, emit := decodeX11RawPointer(&linuxPointerWatch.state, cookie.event, raw.detail, pt, at, own, mask); emit {
		c.Push(ev)
	}
	// Never consume the X event so GTK and pointerlock_x11 continue working.
	return 0
}

func x11DisplayScaleAndRate(gdk uintptr) (scale, maxRate float64) {
	scale = 1
	monitors := gdkDisplayGetMonitors(gdk)
	if monitors == 0 {
		return scale, driver.DefaultPointerRate
	}
	count := gListModelGetNItems(monitors)
	for i := range count {
		mon := gListModelGetItem(monitors, i)
		if mon == 0 {
			continue
		}
		if i == 0 {
			scale = float64(max(1, gdkMonitorGetScaleFactor(mon)))
		}
		maxRate = max(maxRate, float64(max(0, gdkMonitorGetRefreshRate(mon)))/1000)
		gObjectUnref(mon)
	}
	if maxRate <= 0 {
		maxRate = driver.DefaultPointerRate
	}
	return scale, maxRate
}

// isOwnX11Child reports whether child (the direct child of the X11 root window
// returned by XQueryPointer) belongs to one of this app's mapped windows,
// panels or popups. All Xlib requests run on our own windows' XIDs inside GDK's
// error trap.
func isOwnX11Child(s *xPointerServer, child uintptr) bool {
	if child == 0 {
		return false
	}
	if gdkX11SurfaceLookup != nil && gdkX11SurfaceLookup(s.gdk, child) != 0 {
		return true
	}
	var ownXIDs []uintptr
	windowHandles.Range(func(_, v any) bool {
		w := v.(*window)
		if w != nil && !w.closing.Load() && w.win != 0 && gtkWidgetGetMapped(w.win) != 0 {
			if surf := gtkNativeGetSurface(w.win); surf != 0 {
				if xid := gdkX11SurfaceGetXID(surf); xid != 0 {
					ownXIDs = append(ownXIDs, xid)
				}
			}
		}
		return true
	})
	for _, p := range overlayPopups {
		if p != nil && p.popover != 0 && gtkWidgetGetMapped(p.popover) != 0 {
			if surf := gtkNativeGetSurface(p.popover); surf != 0 {
				if xid := gdkX11SurfaceGetXID(surf); xid != 0 {
					ownXIDs = append(ownXIDs, xid)
				}
			}
		}
	}
	for _, xid := range ownXIDs {
		if xid == child {
			return true
		}
		if x11TopLevelAncestor(s, xid) == child {
			return true
		}
	}
	return false
}

// x11TopLevelAncestor walks upward from one of our own XIDs to its direct
// child of root (its window-manager frame, or itself when undecorated).
func x11TopLevelAncestor(s *xPointerServer, xid uintptr) uintptr {
	if xPointer.queryTree == nil || xid == 0 || xid == s.root {
		return 0
	}
	if gdkX11DisplayErrorTrapPush != nil {
		gdkX11DisplayErrorTrapPush(s.gdk)
		defer gdkX11DisplayErrorTrapPop(s.gdk)
	}
	cur := xid
	for range 8 {
		var root, parent, children uintptr
		var nchildren uint32
		if xPointer.queryTree(s.display, cur, &root, &parent, &children, &nchildren) == 0 {
			return 0
		}
		if children != 0 {
			xPointer.free(children)
		}
		if parent == 0 || parent == s.root || parent == root {
			return cur
		}
		cur = parent
	}
	return 0
}

func x11MaskHeldButton(mask uint32) driver.MouseButton {
	switch {
	case mask&x11Button1Mask != 0:
		return driver.MouseButtonLeft
	case mask&x11Button3Mask != 0:
		return driver.MouseButtonRight
	case mask&x11Button2Mask != 0:
		return driver.MouseButtonMiddle
	default:
		return driver.MouseButtonNone
	}
}

func decodeX11RawPointer(state *driver.PointerWatchState, eventType, detail int32, pt driver.Point, at time.Duration, ownWindow bool, queryMask uint32) (driver.PointerEvent, bool) {
	switch eventType {
	case xiRawMotion:
		return state.Move(pt, at, ownWindow, x11MaskHeldButton(queryMask))
	case xiRawButtonPress:
		switch detail {
		case 1:
			return state.Down(driver.MouseButtonLeft, pt, at, ownWindow)
		case 2:
			return state.Down(driver.MouseButtonMiddle, pt, at, ownWindow)
		case 3:
			return state.Down(driver.MouseButtonRight, pt, at, ownWindow)
		case 4:
			return state.Scroll(pt, driver.Point{Y: 1}, at, ownWindow)
		case 5:
			return state.Scroll(pt, driver.Point{Y: -1}, at, ownWindow)
		case 6:
			return state.Scroll(pt, driver.Point{X: -1}, at, ownWindow)
		case 7:
			return state.Scroll(pt, driver.Point{X: 1}, at, ownWindow)
		case 8:
			return state.Down(driver.MouseButtonBack, pt, at, ownWindow)
		case 9:
			return state.Down(driver.MouseButtonForward, pt, at, ownWindow)
		}
	case xiRawButtonRelease:
		switch detail {
		case 1:
			return state.Up(driver.MouseButtonLeft, pt, at, ownWindow)
		case 2:
			return state.Up(driver.MouseButtonMiddle, pt, at, ownWindow)
		case 3:
			return state.Up(driver.MouseButtonRight, pt, at, ownWindow)
		case 8:
			return state.Up(driver.MouseButtonBack, pt, at, ownWindow)
		case 9:
			return state.Up(driver.MouseButtonForward, pt, at, ownWindow)
		}
	}
	return driver.PointerEvent{}, false
}

func dispatchLinuxPointerEvent(ev driver.PointerEvent) {
	linuxPointerWatch.mu.RLock()
	if len(linuxPointerWatch.watchers) == 0 {
		linuxPointerWatch.mu.RUnlock()
		return
	}
	targets := make([]*engine.Engine, 0, len(linuxPointerWatch.watchers))
	for w, eng := range linuxPointerWatch.watchers {
		if !w.closing.Load() && eng != nil {
			targets = append(targets, eng)
		}
	}
	linuxPointerWatch.mu.RUnlock()

	for _, eng := range targets {
		cp := ev
		eng.Dispatch(driver.Event{Kind: driver.EventPointerWatch, Data: &cp})
	}
}
