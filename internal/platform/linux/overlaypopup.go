//go:build linux && !android

package linux

// Anchored overlays shown past the edges of their window
// (driver.ViewProps.BeyondWindow), each in a popover of its own, a popup
// surface the compositor places against a box in the window (an xdg_popup
// on Wayland, an override-redirect window on X11), flipping or sliding it
// to keep it on screen as the system's menus are (NSH's popup.rs).
//
// A Wayland client knows neither where its window is on screen nor the work
// area, so the core does not place these overlays: it lays each out in the
// size of the window's monitor and puts it on its side of its anchor as if
// nothing were in the way (OverlayPlacedByPlatform), giving the box to put
// it beside (ViewProps.OverlayAnchor). The popover goes against that box on
// that side, and where the compositor put it, the side it flipped to and
// the room it had included, goes back to the core (EventOverlayPlaced),
// which moves the overlay's frame there.
//
// The overlay's view stays in its window's tree, at its frame in the root
// view's coordinates: hit testing, focus, the keyboard and accessibility go
// on as for any view of the window. Only its drawing moves: the root view's
// snapshot records the overlay's render node aside, and the popover's
// painter draws that node, the overlay's own shadows on a see-through
// surface around it, the popover's theme taken off. The popover's input
// region is the overlay's frame, so presses on its shadow go below; the
// window's own input controllers take its input at the same point of the
// root view. The popover is not autohide, so the window keeps the keyboard.
//
// A display without a compositing manager cannot show a see-through
// surface: there the overlays stay in their window.

import (
	"math"
	"slices"
	"sync"
	"unsafe"

	"github.com/ebitengine/purego"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

// popupCSS takes the popover's theme off: no frame, background, shadow,
// arrow or padding around what the overlay draws.
const popupCSS = `popover.nsgo-popup, popover.nsgo-popup > contents {
	background: none; border: none; border-radius: 0; box-shadow: none;
	margin: 0; padding: 0; min-width: 0; min-height: 0;
}
popover.nsgo-popup > arrow { min-width: 0; min-height: 0; }`

// popupMotionRoom is room around an overlay's frame for what its children
// draw past it in motion, beyond its own shadows.
const popupMotionRoom = 12

const offMeasure = objectClassSize + 12*8

var (
	gtkPopoverNew               func() uintptr
	gtkPopoverSetChild          func(uintptr, uintptr)
	gtkPopoverSetAutohide       func(uintptr, int32)
	gtkPopoverSetCascadePopdown func(uintptr, int32)
	gtkPopoverSetOffset         func(uintptr, int32, int32)
	gtkPopoverPresent           func(uintptr)
	gtkWidgetSetCanFocus        func(uintptr, int32)
	gtkWidgetGetDisplay         func(uintptr) uintptr
	gdkPopupGetPositionX        func(uintptr) int32
	gdkPopupGetPositionY        func(uintptr) int32
	gdkPopupGetRectAnchor       func(uintptr) int32
	gdkEventGetSurface          func(uintptr) uintptr

	cbPainterSnapshot, cbPainterMeasure, cbPainterClassInit uintptr
	cbPopupRealize, cbPopupLayout                           uintptr
	painterType                                             uintptr

	bindOverlayPopups = sync.OnceFunc(func() {
		gtk := func(fn any, name string) { purego.RegisterLibFunc(fn, gtkLib, name) }
		gtk(&gtkPopoverNew, "gtk_popover_new")
		gtk(&gtkPopoverSetChild, "gtk_popover_set_child")
		gtk(&gtkPopoverSetAutohide, "gtk_popover_set_autohide")
		gtk(&gtkPopoverSetCascadePopdown, "gtk_popover_set_cascade_popdown")
		gtk(&gtkPopoverSetOffset, "gtk_popover_set_offset")
		gtk(&gtkPopoverPresent, "gtk_popover_present")
		gtk(&gtkWidgetSetCanFocus, "gtk_widget_set_can_focus")
		gtk(&gtkWidgetGetDisplay, "gtk_widget_get_display")
		gtk(&gdkPopupGetPositionX, "gdk_popup_get_position_x")
		gtk(&gdkPopupGetPositionY, "gdk_popup_get_position_y")
		gtk(&gdkPopupGetRectAnchor, "gdk_popup_get_rect_anchor")
		gtk(&gdkEventGetSurface, "gdk_event_get_surface")
		bindLook()
		bindWindowLimits()
		cbPainterSnapshot = newCallback(painterSnapshotCallback)
		cbPainterMeasure = newCallback(painterMeasureCallback)
		cbPainterClassInit = newCallback(func(class, data uintptr) {
			setSlot(class, offSnapshot, cbPainterSnapshot)
			setSlot(class, offMeasure, cbPainterMeasure)
		})
		cbPopupRealize = newCallback(popupRealizeCallback)
		cbPopupLayout = newCallback(popupLayoutCallback)
		var widget gTypeQuery
		gTypeQueryFn(gtkWidgetGetType(), &widget)
		painterType = gTypeRegisterStaticSimple(gtkWidgetGetType(), cstr("NsgoPopupPainter"), widget.classSize,
			cbPainterClassInit, widget.instanceSize, 0, 0)
	})
	popupStyled bool
	// overlayPopups are the open popups, by their handle, which their
	// widgets' callbacks and input controllers carry.
	overlayPopups = map[uintptr]*overlayPopup{}
)

// overlayPopup is an overlay shown in a popover of its own.
type overlayPopup struct {
	w      *window
	v      *view
	handle uintptr
	// popover is the popup and painter what it shows, the render node of
	// the overlay its root view recorded (node).
	popover, painter, node uintptr
	// above are the render nodes of the Topmost overlays the window shows
	// after this one, as a drag's preview: the popup draws them over its
	// overlay where they cross it, as the window would.
	above []uintptr
	// offset is where the root view's origin is in the painter, and size
	// the painter's.
	offX, offY    float32
	width, height int32
	// marginX and marginY are the room around the frame the popup has.
	marginX, marginY float32
	// request is the box and side the popup was last placed against, and
	// the overlay's size then: placed again only when they change.
	request     driver.Bounds
	side        uint8
	appliedSide uint8
	size        driver.Size
	placedOnce  bool
	// want is where the core put the overlay as it was last placed.
	want driver.Point
	// told is where the core was last told the popup went.
	told    driver.Event
	toldSet bool
}

// popupsEnabled reports whether overlays show past the window: with a
// compositor to show a see-through popup.
func popupsEnabled(widget uintptr) bool {
	display := gdkDisplayGetDefault()
	return display != 0 && gdkDisplayIsComposited(display) != 0
}

// syncPopups runs after each batch: the root view hears its monitor's
// size, the overlays marked past the window get a popup, those no longer
// marked lose theirs, and each popup goes against its box.
func (w *window) syncPopups() {
	if w.closing.Load() {
		return
	}
	bindOverlayPopups()
	root := w.view(w.root)
	enabled := root != nil && root.widget != 0 && popupsEnabled(root.widget)
	w.tellOverlayRoom(root, enabled)
	for _, p := range slices.Clone(w.overlayPopups) {
		if !enabled || p.v.deleted || p.v.parent != root || !showsBeyond(p.v) {
			p.close()
		}
	}
	if !enabled {
		return
	}
	for _, v := range root.children {
		if v != nil && v.widget != 0 && showsBeyond(v) && w.popupOf(v) == nil {
			w.openPopup(root, v)
		}
	}
	for _, p := range w.overlayPopups {
		p.place()
	}
}

// showsBeyond reports whether the core placed v for a popup of its own.
func showsBeyond(v *view) bool { return v.props.BeyondWindow && !v.style.Hidden }

// popupOf returns the popup showing overlay v, nil while it shows in the
// window.
func (w *window) popupOf(v *view) *overlayPopup {
	for _, p := range w.overlayPopups {
		if p.v == v {
			return p
		}
	}
	return nil
}

// tellOverlayRoom gives the root view the size of its window's monitor, or
// none while its overlays stay in it.
func (w *window) tellOverlayRoom(root *view, enabled bool) {
	if w.engine == nil {
		return
	}
	var room driver.Size
	ok := false
	if enabled {
		if native := gtkWidgetGetNative(root.widget); native != 0 {
			if surface := gtkNativeGetSurface(native); surface != 0 {
				if monitor := gdkDisplayGetMonitorAtSurface(gdkDisplayGetDefault(), surface); monitor != 0 {
					var g gdkMonitorRectangle
					gdkMonitorGetGeometry(monitor, &g)
					room, ok = driver.Size{Width: driver.Points(g.Width), Height: driver.Points(g.Height)}, g.Width > 0
				}
			}
		}
	}
	if ok == w.overlayRoomSent && room == w.overlayRoom {
		return
	}
	w.overlayRoom, w.overlayRoomSent = room, ok
	ev := driver.Event{Kind: driver.EventOverlayArea}
	if ok {
		ev.Index, ev.Size = driver.OverlayPlacedByPlatform, room
	}
	w.engine.Dispatch(ev)
}

// openPopup shows overlay v of root in a popover of its own.
func (w *window) openPopup(root, v *view) {
	if !popupStyled {
		popupStyled = true
		provider := gtkCssProviderNew()
		gtkCssProviderLoadFromString(provider, cstr(popupCSS))
		gtkStyleContextAddForDisplay(gdkDisplayGetDefault(), provider, 800+2)
	}
	h := nextHandle.Add(1)
	p := &overlayPopup{w: w, v: v, handle: h}
	overlayPopups[h] = p
	p.painter = gObjectRef(gObjectNew(painterType, nil))
	setWidget(p.painter, widgetRef{w: w, popup: p})
	p.popover = gtkPopoverNew()
	gtkWidgetAddCSSClass(p.popover, cstr("nsgo-popup"))
	gtkPopoverSetHasArrow(p.popover, 0)
	// Not modal: it takes neither the keyboard nor a grab, so the window
	// keeps the focus, and it hides only when the core hides it.
	gtkPopoverSetAutohide(p.popover, 0)
	gtkPopoverSetCascadePopdown(p.popover, 0)
	gtkWidgetSetCanFocus(p.popover, 0)
	// Its alignment is the overlay's start as the core placed it, already
	// mirrored in a right-to-left layout.
	gtkWidgetSetDirection(p.popover, 1) // GTK_TEXT_DIR_LTR
	gtkPopoverSetChild(p.popover, p.painter)
	gtkWidgetSetParent(p.popover, w.surface)
	gSignalConnect(p.popover, "realize", cbPopupRealize, h)
	w.setupPointerInputs(p.popover, h)
	w.overlayPopups = append(w.overlayPopups, p)
	p.place()
	gtkPopoverPopup(p.popover)
	// The window no longer draws it.
	gtkWidgetQueueDraw(root.widget)
}

// close takes p's popover away; the window draws its overlay again while
// it stays there.
func (p *overlayPopup) close() {
	w := p.w
	w.overlayPopups = slices.DeleteFunc(w.overlayPopups, func(q *overlayPopup) bool { return q == p })
	delete(overlayPopups, p.handle)
	gtkPopoverPopdown(p.popover)
	gtkWidgetUnparent(p.popover)
	forgetWidget(p.painter)
	gObjectUnref(p.painter)
	if p.node != 0 {
		gskRenderNodeUnref(p.node)
		p.node = 0
	}
	p.dropAbove()
	if root := w.view(w.root); root != nil && root.widget != 0 {
		gtkWidgetQueueDraw(root.widget)
	}
}

// closePopups closes the window's popups as it goes.
func (w *window) closePopups() {
	for _, p := range slices.Clone(w.overlayPopups) {
		p.close()
	}
}

// place puts p against its overlay's box, on the side the core chose,
// where the core put the overlay, when the box or its size changed.
func (p *overlayPopup) place() { p.placeAt(nil) }

// placeAt is place, with the frame at origin when not nil: where the core
// put it before the platform said where it went.
func (p *overlayPopup) placeAt(origin *driver.Point) {
	v := p.v
	f := v.frame
	if origin != nil {
		f.Origin = *origin
	}
	mx, my := popupMargin(&v.style)
	p.marginX, p.marginY = mx, my
	offX, offY := mx-float32(f.Origin.X), my-float32(f.Origin.Y)
	if offX != p.offX || offY != p.offY {
		p.offX, p.offY = offX, offY
		gtkWidgetQueueDraw(p.painter)
	}
	width, height := int32(math.Ceil(float64(f.Size.Width)+float64(mx)*2)), int32(math.Ceil(float64(f.Size.Height)+float64(my)*2))
	if width != p.width || height != p.height {
		p.width, p.height = width, height
		gtkWidgetQueueResize(p.painter)
	}
	box, side := v.props.OverlayAnchor, v.props.OverlaySide
	if p.placedOnce && box == p.request && side == p.side && f.Size == p.size {
		gtkPopoverPresent(p.popover)
		return
	}
	p.placedOnce, p.request, p.side, p.appliedSide, p.size, p.want = true, box, side, side, f.Size, f.Origin
	p.applyPlacement(box, side, f, mx, my)
}

func (p *overlayPopup) applyPlacement(box driver.Bounds, side uint8, f driver.Bounds, mx, my float32) {
	rect, ox, oy := popupLayout(box, side, f, mx, my)
	// What GTK takes of the gap to the box, for its theme's arrow, given
	// back.
	switch g := p.w.popupGap; side {
	case driver.OverlaySideTop:
		oy -= g
	case driver.OverlaySideLeft:
		ox -= g
	case driver.OverlaySideRight:
		ox += g
	default:
		oy += g
	}
	const alignFill, alignStart = 0, 1
	const posLeft, posRight, posTop, posBottom = 0, 1, 2, 3
	pos := int32(posBottom)
	switch side {
	case driver.OverlaySideTop:
		pos = posTop
	case driver.OverlaySideLeft:
		pos = posLeft
	case driver.OverlaySideRight:
		pos = posRight
	}
	if pos == posTop || pos == posBottom {
		gtkWidgetSetHalign(p.popover, alignStart)
		gtkWidgetSetValign(p.popover, alignFill)
	} else {
		gtkWidgetSetValign(p.popover, alignStart)
		gtkWidgetSetHalign(p.popover, alignFill)
	}
	gtkPopoverSetPosition(p.popover, pos)
	// The box is in the root view's coordinates, the popover's parent the
	// surface the root view fills.
	gtkPopoverSetPointingTo(p.popover, &rect)
	gtkPopoverSetOffset(p.popover, ox, oy)
	gtkPopoverPresent(p.popover)
}

// flippedPopupFrame mirrors frame f across box when the compositor flips a
// popup from wantSide to actualSide so its shadow margin offset is computed
// for the side it actually landed on.
func flippedPopupFrame(box driver.Bounds, wantSide, actualSide uint8, f driver.Bounds) driver.Bounds {
	out := f
	switch {
	case wantSide == driver.OverlaySideBottom && actualSide == driver.OverlaySideTop:
		gap := f.Origin.Y - (box.Origin.Y + box.Size.Height)
		out.Origin.Y = box.Origin.Y - f.Size.Height - gap
	case wantSide == driver.OverlaySideTop && actualSide == driver.OverlaySideBottom:
		gap := box.Origin.Y - (f.Origin.Y + f.Size.Height)
		out.Origin.Y = box.Origin.Y + box.Size.Height + gap
	case wantSide == driver.OverlaySideRight && actualSide == driver.OverlaySideLeft:
		gap := f.Origin.X - (box.Origin.X + box.Size.Width)
		out.Origin.X = box.Origin.X - f.Size.Width - gap
	case wantSide == driver.OverlaySideLeft && actualSide == driver.OverlaySideRight:
		gap := box.Origin.X - (f.Origin.X + f.Size.Width)
		out.Origin.X = box.Origin.X + box.Size.Width + gap
	}
	return out
}

// popupLayout returns the rectangle and offset that put a popup of frame
// (in the root view's coordinates, mx and my around it) where the core
// placed it against box on side, the popover's start on the rectangle's.
// Positive gaps stay in the rectangle; negative margins (shadow/motion room
// extending into box) stay in the offset so the rectangle stays within box.
func popupLayout(box driver.Bounds, side uint8, f driver.Bounds, mx, my float32) (gdkRectangle, int32, int32) {
	ax, ay := float32(box.Origin.X), float32(box.Origin.Y)
	aw, ah := max(float32(box.Size.Width), 1), max(float32(box.Size.Height), 1)
	left, top := float32(f.Origin.X)-mx, float32(f.Origin.Y)-my
	right := float32(f.Origin.X+f.Size.Width) + mx
	bottom := float32(f.Origin.Y+f.Size.Height) + my
	x, y, w, h := ax, ay, aw, ah
	var ox, oy float32
	switch side {
	case driver.OverlaySideTop:
		ox = left - ax
		if gap := ay - bottom; gap >= 0 {
			y, h = ay-gap, ah+gap
		} else {
			oy = bottom - ay
		}
	case driver.OverlaySideRight:
		oy = top - ay
		if gap := left - (ax + aw); gap >= 0 {
			w = aw + gap
		} else {
			ox = left - (ax + aw)
		}
	case driver.OverlaySideLeft:
		oy = top - ay
		if gap := ax - right; gap >= 0 {
			x, w = ax-gap, aw+gap
		} else {
			ox = right - ax
		}
	default:
		ox = left - ax
		if gap := top - (ay + ah); gap >= 0 {
			h = ah + gap
		} else {
			oy = top - (ay + ah)
		}
	}
	round := func(v float32) int32 { return int32(math.Round(float64(v))) }
	return gdkRectangle{round(x), round(y), max(round(w), 1), max(round(h), 1)}, round(ox), round(oy)
}

// popupMargin is the room around an overlay of style s its popup has on
// each axis: its shadows' and outline's reach, the same on both sides so a
// flipped popup keeps its gap, and room for motion.
func popupMargin(s *driver.ViewStyle) (float32, float32) {
	var x, y float32
	if o := s.Outline; o.Visible() {
		r := max(float32(o.Offset+o.Width), 0)
		x, y = max(x, r), max(y, r)
	}
	if s.ShadowColor&0xff != 0 {
		r := 2 * max(float32(s.ShadowRadius), 0)
		x, y = max(x, abs32(float32(s.ShadowOffset.X))+r), max(y, abs32(float32(s.ShadowOffset.Y))+r)
	}
	if e := s.Effects; e != nil {
		for _, b := range e.Shadows {
			if b.Inset || b.Color&0xff == 0 {
				continue
			}
			r := float32(b.Spread) + 1.5*max(float32(b.Blur), 0)
			x, y = max(x, abs32(float32(b.Offset.X))+r), max(y, abs32(float32(b.Offset.Y))+r)
		}
	}
	return float32(math.Ceil(float64(x + popupMotionRoom))), float32(math.Ceil(float64(y + popupMotionRoom)))
}

func abs32(v float32) float32 { return float32(math.Abs(float64(v))) }

// placed tells the core where the compositor put p, the side it flipped to
// and the room it had included, and has the popup take the pointer only
// over the overlay's frame.
func (p *overlayPopup) placed(surface uintptr) {
	w := p.w
	root := w.view(w.root)
	if root == nil || w.engine == nil {
		return
	}
	native := gtkWidgetGetNative(w.surface)
	if native == 0 {
		return
	}
	var nx, ny float64
	gtkNativeGetSurfaceTransform(native, &nx, &ny)
	var rootAt graphenePoint
	if gtkWidgetComputePoint(w.surface, native, &graphenePoint{}, &rootAt) == 0 {
		return
	}
	var px, py float64
	gtkNativeGetSurfaceTransform(p.popover, &px, &py)
	var painterAt graphenePoint
	if gtkWidgetComputePoint(p.painter, p.popover, &graphenePoint{}, &painterAt) == 0 {
		return
	}
	x := float32(gdkPopupGetPositionX(surface)) + float32(px) + painterAt.x + p.marginX - float32(nx) - rootAt.x
	y := float32(gdkPopupGetPositionY(surface)) + float32(py) + painterAt.y + p.marginY - float32(ny) - rootAt.y
	// The side of the box the compositor's rectangle anchor says, a
	// GdkGravity, which counts from GDK_GRAVITY_NORTH_WEST at 1.
	const northEast, east, southWest, south, southEast = 3, 6, 7, 8, 9
	g := gdkPopupGetRectAnchor(surface)
	f := p.v.frame
	var side uint8
	switch p.side {
	case driver.OverlaySideLeft, driver.OverlaySideRight:
		side = driver.OverlaySideLeft
		if g == northEast || g == east || g == southEast {
			side = driver.OverlaySideRight
		}
		if x+float32(f.Size.Width) <= float32(p.request.Origin.X)+1 {
			side = driver.OverlaySideLeft
		} else if x >= float32(p.request.Origin.X+p.request.Size.Width)-1 {
			side = driver.OverlaySideRight
		}
	default:
		side = driver.OverlaySideTop
		if g == southWest || g == south || g == southEast {
			side = driver.OverlaySideBottom
		}
		if y+float32(f.Size.Height) <= float32(p.request.Origin.Y)+1 {
			side = driver.OverlaySideTop
		} else if y >= float32(p.request.Origin.Y+p.request.Size.Height)-1 {
			side = driver.OverlaySideBottom
		}
	}
	// When the compositor flips or slides the popup to the opposite side,
	// GTK/Wayland keeps the offset we set for the requested side (e.g. a
	// negative y offset compensating for shadow margin on bottom pushes a
	// flipped top popup further upward). Re-apply the placement for the
	// actual side once so the visible frame stays flush with its anchor.
	if side != p.appliedSide && p.appliedSide == p.side && (p.marginX > 0 || p.marginY > 0) {
		wantSide := p.side
		flipped := side
		p.appliedSide = flipped
		h := p.handle
		w.post(func() {
			if q := overlayPopups[h]; q != nil && q.side == wantSide && q.appliedSide == flipped {
				ff := flippedPopupFrame(q.request, q.side, flipped, driver.Bounds{Origin: q.want, Size: q.size})
				q.applyPlacement(q.request, flipped, ff, q.marginX, q.marginY)
			}
		})
		return
	}
	// The compositor shrinks a popup the screen has no room for: the
	// frame's share of what it gave is the overlay's room there. The
	// popover lays the painter out from the surface's start whichever side
	// was cut, so the frame keeps what is past its start.
	shown := driver.Size{
		Width:  driver.Points(min(float32(gdkSurfaceGetWidth(surface))-painterAt.x-p.marginX, float32(f.Size.Width))),
		Height: driver.Points(min(float32(gdkSurfaceGetHeight(surface))-painterAt.y-p.marginY, float32(f.Size.Height))),
	}
	ev := driver.Event{Kind: driver.EventOverlayPlaced, ID: p.v.id,
		Point: driver.Point{X: driver.Points(math.Round(float64(x))), Y: driver.Points(math.Round(float64(y)))},
		Index: int(side), Size: shown}
	// GTK puts a popover a few pixels nearer the box than asked, for the
	// arrow its theme would draw: learned from the first one placed on the
	// side asked, and given back to every popover from then on.
	// Only once it is where it was asked across: the first layout of a
	// popup can come before the compositor placed it.
	if w.popupGap == 0 && uint8(side) == p.side {
		var lost, across float32
		switch side {
		case driver.OverlaySideTop:
			lost, across = float32(ev.Point.Y-p.want.Y), float32(ev.Point.X-p.want.X)
		case driver.OverlaySideLeft:
			lost, across = float32(ev.Point.X-p.want.X), float32(ev.Point.Y-p.want.Y)
		case driver.OverlaySideRight:
			lost, across = float32(p.want.X-ev.Point.X), float32(ev.Point.Y-p.want.Y)
		default:
			lost, across = float32(p.want.Y-ev.Point.Y), float32(ev.Point.X-p.want.X)
		}
		if lost >= 1 && lost <= 12 && abs32(across) < 1 {
			w.popupGap = int32(math.Round(float64(lost)))
			h := p.handle
			w.post(func() {
				if q := overlayPopups[h]; q != nil {
					q.placedOnce = false
					want := q.want
					q.placeAt(&want)
				}
			})
		}
	}
	if !p.toldSet || ev.Point != p.told.Point || ev.Index != p.told.Index || ev.Size != p.told.Size {
		p.told, p.toldSet = ev, true
		w.engine.Dispatch(ev)
	}
	// The shadow lets the pointer through: only the frame takes it.
	r := cairoRectInt{int32(math.Round(px + float64(painterAt.x+p.marginX))), int32(math.Round(py + float64(painterAt.y+p.marginY))),
		int32(math.Ceil(float64(f.Size.Width))), int32(math.Ceil(float64(f.Size.Height)))}
	if p.v.props.PointerEvents == driver.PointerEventsNone {
		r.width, r.height = 0, 0
	}
	h := p.handle
	w.post(func() {
		q := overlayPopups[h]
		if q == nil {
			return
		}
		native := gtkWidgetGetNative(q.popover)
		if native == 0 {
			return
		}
		if s := gtkNativeGetSurface(native); s != 0 {
			region := cairoRegionCreate()
			cairoRegionUnionRectangle(region, &r)
			gdkSurfaceSetInputRegion(s, region)
			cairoRegionDestroy(region)
		}
	})
}

// captureOverlay records overlay c's render node aside for its popup instead of
// drawing it into its root view v, and reports whether it did. A Topmost
// overlay the window shows after a popup's goes to that popup too.
func (w *window) captureOverlay(v *view, c, snap uintptr) bool {
	if len(w.overlayPopups) == 0 || v.id != w.root {
		return false
	}
	var p *overlayPopup
	for _, q := range w.overlayPopups {
		if q.v.widget == c {
			p = q
		}
	}
	if p == nil {
		return w.shareTopmost(v, c, snap)
	}
	aside := gtkSnapshotNew()
	gtkWidgetSnapshotChild(v.widget, c, aside)
	if p.node != 0 {
		gskRenderNodeUnref(p.node)
	}
	p.node = gtkSnapshotFreeToNode(aside)
	// The root view draws its children in order, this overlay before
	// those above it, which shareTopmost hands over again.
	p.dropAbove()
	gtkWidgetQueueDraw(p.painter)
	return true
}

// shareTopmost draws root view v's child c, when it is a Topmost overlay
// shown in the window, into snap and into the popups of the overlays before
// it, and reports whether it did.
func (w *window) shareTopmost(v *view, c, snap uintptr) bool {
	r, ok := lookupWidget(c)
	if !ok || r.v == nil || !r.v.props.Topmost {
		return false
	}
	at := slices.Index(v.children, r.v)
	var below []*overlayPopup
	for _, p := range w.overlayPopups {
		if i := slices.Index(v.children, p.v); i >= 0 && i < at {
			below = append(below, p)
		}
	}
	if len(below) == 0 {
		return false
	}
	aside := gtkSnapshotNew()
	gtkWidgetSnapshotChild(v.widget, c, aside)
	node := gtkSnapshotFreeToNode(aside)
	if node == 0 {
		return true
	}
	gtkSnapshotAppendNode(snap, node)
	for _, p := range below {
		p.above = append(p.above, gskRenderNodeRef(node))
		gtkWidgetQueueDraw(p.painter)
	}
	gskRenderNodeUnref(node)
	return true
}

// dropAbove lets go of the Topmost overlays p drew over its own.
func (p *overlayPopup) dropAbove() {
	for _, n := range p.above {
		gskRenderNodeUnref(n)
	}
	p.above = p.above[:0]
}

// popupAt returns where event happened in the root view when it happened
// on a popup of the window's.
func (w *window) popupAt(event uintptr) (driver.Point, bool) {
	if len(w.overlayPopups) == 0 {
		return driver.Point{}, false
	}
	surface := gdkEventGetSurface(event)
	for _, p := range w.overlayPopups {
		native := gtkWidgetGetNative(p.popover)
		if native == 0 || gtkNativeGetSurface(native) != surface {
			continue
		}
		var x, y float64
		if gdkEventGetPosition(event, &x, &y) == 0 {
			return driver.Point{}, false
		}
		var sx, sy float64
		gtkNativeGetSurfaceTransform(p.popover, &sx, &sy)
		var at graphenePoint
		if gtkWidgetComputePoint(p.popover, p.painter, &graphenePoint{float32(x - sx), float32(y - sy)}, &at) == 0 {
			return driver.Point{}, false
		}
		return driver.Point{X: driver.Points(at.x - p.offX), Y: driver.Points(at.y - p.offY)}, true
	}
	return driver.Point{}, false
}

// popupInput returns the window a popup's input controller's data names,
// with x and y, in the painter, taken into the root view.
func popupInput(data uintptr, x, y float64) (*window, float64, float64) {
	if p := overlayPopups[data]; p != nil {
		return p.w, x - float64(p.offX), y - float64(p.offY)
	}
	return windowOf(data), x, y
}

// pressBeyond reports a press beyond the window, as it loses the focus to
// another app or window, as outside each overlay that watches presses.
func (w *window) pressBeyond() {
	if len(w.overlayPopups) == 0 || w.engine == nil {
		return
	}
	far := driver.Point{X: -1e6, Y: -1e6}
	for _, v := range w.views {
		if v != nil && v.events.Has(driver.EventPressOutside) {
			w.engine.Dispatch(driver.Event{Kind: driver.EventPressOutside, ID: v.id, Point: far})
		}
	}
}

func popupRealizeCallback(widget, data uintptr) {
	p := overlayPopups[data]
	if p == nil {
		return
	}
	native := gtkWidgetGetNative(p.popover)
	if native == 0 {
		return
	}
	if s := gtkNativeGetSurface(native); s != 0 {
		gSignalConnect(s, "layout", cbPopupLayout, data)
	}
}

func popupLayoutCallback(surface uintptr, width, height int32, data uintptr) {
	if p := overlayPopups[data]; p != nil {
		p.placed(surface)
	}
}

func painterSnapshotCallback(widget, snapshot uintptr) {
	r, ok := lookupWidget(widget)
	if !ok || r.popup == nil || r.popup.node == 0 {
		return
	}
	p := r.popup
	gtkSnapshotSave(snapshot)
	gtkSnapshotTranslate(snapshot, &graphenePoint{p.offX, p.offY})
	gtkSnapshotAppendNode(snapshot, p.node)
	for _, n := range p.above {
		gtkSnapshotAppendNode(snapshot, n)
	}
	gtkSnapshotRestore(snapshot)
}

// painterMeasureCallback sizes the painter to its overlay and what it
// draws around it, down to nothing: a compositor that shrinks the popup (a
// list taller than the screen) gets a popover that takes it, where GTK
// would take one down whose minimum the surface is under. The core then
// lays the overlay out in that room.
func painterMeasureCallback(widget uintptr, orientation, forSize int32, minimum, natural, minBaseline, natBaseline unsafe.Pointer) {
	var v int32
	if r, ok := lookupWidget(widget); ok && r.popup != nil {
		v = r.popup.height
		if orientation == 0 { // GTK_ORIENTATION_HORIZONTAL
			v = r.popup.width
		}
	}
	*(*int32)(minimum) = 0
	*(*int32)(natural) = v
	*(*int32)(minBaseline) = -1
	*(*int32)(natBaseline) = -1
}
