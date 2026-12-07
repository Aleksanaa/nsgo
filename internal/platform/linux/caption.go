//go:build linux && !android

package linux

import (
	"math"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/caption"
)

// A hidden title bar keeps GTK's client-side decorations, as Windows keeps
// its frame: the GtkWindow stays decorated with a titlebar that never
// shows, so the app's content reaches the window's top while GTK still
// rounds its corners, draws its shadow and resizes it from its edges, and
// squares them when maximized or tiled. Over the app the surface draws
// NSGo's caption buttons, as the Windows backend does
// (internal/platform/caption), and takes the pointer over them before any
// view. A transparent window stays undecorated.

// captionState is what the window keeps of its caption buttons.
type captionState struct {
	// blank is the titlebar of a hidden title bar, a widget that never shows; held with the limits' header so either survives the other replacing it.
	blank uintptr
	// titlebar is the widget the GtkWindow has as its titlebar now, 0 for GTK's own.
	titlebar uintptr
	controls driver.WindowControlsStyle
	// noButtons is set while the app draws its own buttons (WindowControls.Hidden).
	noButtons bool
	hover     caption.Button
	// held is set from a press the buttons took to its release, pressed the button the first button went down on.
	held    bool
	pressed caption.Button
	// drawn is the look the buttons were last drawn in, so a change of it redraws them.
	drawn captionLook
}

// captionLook is what the buttons' drawing depends on beside the pointer.
type captionLook struct {
	maximized, inactive, dark bool
}

// captionButtons reports whether the surface draws the caption buttons: in a hidden title bar of a window of the app's own that the app did not take them from.
func (w *window) captionButtons() bool {
	return w.hidden() && w.ownWindow() && !w.transparent && !w.caption.noButtons
}

// captionGeometry is where the buttons sit, in device pixels when scale is the display's.
func (w *window) captionGeometry(scale float64) caption.Geometry[driver.Points] {
	px := func(p driver.Points) driver.Points { return driver.Points(math.Round(float64(p) * scale)) }
	return caption.Layout(w.caption.controls, px(caption.Height(w.chrome.height)), px)
}

// captionAt is the enabled caption button at surface point p, or None.
func (w *window) captionAt(p driver.Point) caption.Button {
	if !w.captionButtons() || w.surface == 0 {
		return caption.None
	}
	b := w.captionGeometry(1).At(p.X, p.Y, driver.Points(gtkWidgetGetWidth(w.surface)))
	if !caption.Enabled(b, w.chrome.constraints) {
		return caption.None
	}
	return b
}

// applyDecorations decorates the window as its title bar and transparency ask: undecorated while transparent, with GTK's client-side frame and a titlebar that never shows while the title bar is hidden, else with the system's title bar, the limits' header when they need one.
func (w *window) applyDecorations() {
	if w.win == 0 {
		return
	}
	switch {
	case w.transparent:
		gtkWindowSetDecorated(w.win, 0)
		return
	case w.chrome.titleBar == driver.TitleBarHidden:
		if w.caption.blank == 0 {
			w.caption.blank = gObjectRefSink(gtkBoxNew(0, 0))
			gtkWidgetSetVisible(w.caption.blank, 0)
		}
		w.setTitlebar(w.caption.blank)
	default:
		w.setTitlebar(w.limits.header)
	}
	gtkWindowSetDecorated(w.win, 1)
}

// setTitlebar gives the GtkWindow titlebar, 0 for its own. GTK requires going from none to one or back while the window is unrealized, so a realized window is unrealized first and mapped again if it was.
func (w *window) setTitlebar(titlebar uintptr) {
	if w.caption.titlebar == titlebar {
		return
	}
	bindWindowLimits()
	mapped := gtkWidgetGetMapped(w.win) != 0
	if (w.caption.titlebar == 0) != (titlebar == 0) && gtkWidgetGetRealized(w.win) != 0 {
		w.limits.rewatchState = w.watchedRoot != 0
		w.limits.native = 0
		gtkWidgetUnrealize(w.win)
	}
	gtkWindowSetTitlebar(w.win, titlebar)
	w.caption.titlebar = titlebar
	if mapped && gtkWidgetGetMapped(w.win) == 0 {
		gtkWidgetMap(w.win)
		w.updateDecorationLayout()
	}
}

// releaseTitlebars drops the references the window holds on its titlebars.
func (w *window) releaseTitlebars() {
	for _, t := range []*uintptr{&w.caption.blank, &w.limits.header} {
		if *t != 0 {
			gObjectUnref(*t)
			*t = 0
		}
	}
}

// setControls follows WindowSetControls: the app takes the buttons away or picks their style.
func (w *window) setControls(c driver.WindowControls) {
	if c.Hidden == w.caption.noButtons && c.Style == w.caption.controls {
		return
	}
	w.caption.noButtons, w.caption.controls = c.Hidden, c.Style
	w.caption.hover, w.caption.pressed, w.caption.held = caption.None, caption.None, false
	w.updateEnvironment()
	w.redrawCaption()
}

// redrawCaption has the surface draw the buttons again.
func (w *window) redrawCaption() {
	if w.surface != 0 {
		gtkWidgetQueueDraw(w.surface)
	}
}

// currentCaptionLook is the look the buttons show in now.
func (w *window) currentCaptionLook() captionLook {
	return captionLook{
		maximized: gtkWindowIsMaximized(w.win) != 0,
		inactive:  !windowActive(w.win),
		dark:      w.shownDark(),
	}
}

// followCaptionLook redraws the buttons when the window's maximized or active state or appearance changed since they were drawn.
func (w *window) followCaptionLook() {
	if w.captionButtons() && w.currentCaptionLook() != w.caption.drawn {
		w.redrawCaption()
	}
}

// captionPointer takes a GDK pointer event of type typ over the caption buttons, or one that follows a press on them, before the views (captionPress, captionRelease, captionMotion), reporting whether it took it.
func (w *window) captionPointer(typ int32, at driver.Point, button uint32) bool {
	switch typ {
	case gdkMotionNotify:
		return w.captionMotion(at)
	case gdkButtonPress:
		return w.captionPress(at, button)
	case gdkButtonRelease:
		return w.captionRelease(at, button)
	}
	return false
}

// captionPress takes a press of button on a caption button: the first button holds it, and the others do nothing there.
func (w *window) captionPress(at driver.Point, button uint32) bool {
	b := w.captionAt(at)
	if b == caption.None {
		return false
	}
	w.caption.held = true
	if button == 1 {
		w.caption.pressed = b
		w.caption.hover = b
		w.redrawCaption()
	}
	return true
}

// captionRelease takes the release of a press the caption buttons took, which runs the button pressed if the pointer is still over it.
func (w *window) captionRelease(at driver.Point, button uint32) bool {
	if !w.caption.held {
		return false
	}
	pressed := w.caption.pressed
	w.caption.held, w.caption.pressed = false, caption.None
	w.redrawCaption()
	if button == 1 && w.captionAt(at) == pressed {
		w.runCaption(pressed)
	}
	return true
}

// captionMotion lights the button under the pointer, only the pressed one while a press holds one, and reports whether a press holds one.
func (w *window) captionMotion(at driver.Point) bool {
	under := w.captionAt(at)
	if p := w.caption.pressed; p != caption.None {
		if under != p {
			under = caption.None
		}
		w.setCaptionHover(under)
		return true
	}
	w.setCaptionHover(under)
	return false
}

// gdkButtonEventButton is the button of a GDK event of type typ, 0 for an event that is not a button's.
func gdkButtonEventButton(event uintptr, typ int32) uint32 {
	if typ != gdkButtonPress && typ != gdkButtonRelease {
		return 0
	}
	return gdkButtonEventGetButton(event)
}

// setCaptionHover lights b, None for none.
func (w *window) setCaptionHover(b caption.Button) {
	if w.caption.hover != b {
		w.caption.hover = b
		w.redrawCaption()
	}
}

// runCaption does what button b does.
func (w *window) runCaption(b caption.Button) {
	switch b {
	case caption.Minimize:
		w.setCaptionHover(caption.None)
		w.minimize()
	case caption.Maximize:
		w.toggleMaximize()
	case caption.Close:
		w.requestClose()
	}
}

// snapshotCaption draws the caption buttons over the app at the right of a surface width points wide, aligning their glyphs to the display's pixels.
func (w *window) snapshotCaption(snap uintptr, width float32) {
	if !w.captionButtons() {
		return
	}
	look := w.currentCaptionLook()
	w.caption.drawn = look
	scale := max(float64(w.displayScale()), 1)
	g := w.captionGeometry(scale)
	px := func(p driver.Points) driver.Points { return driver.Points(math.Round(float64(p) * scale)) }
	pt := func(v driver.Points) float32 { return float32(float64(v) / scale) }
	glyph := px(caption.GlyphSize)
	stroke := max(px(1), 1)
	radius := float32(0)
	if w.caption.controls != driver.WindowControlsSystem {
		radius = 8
	}
	fill := func(x, y, wd, h driver.Points, c driver.Color) {
		col := rgba(c)
		gtkSnapshotAppendColor(snap, &col, &grapheneRect{pt(x), pt(y), pt(wd), pt(h)})
	}
	full := px(driver.Points(width))
	for i, b := range caption.Buttons {
		left := g.Left(i, full)
		hovered := w.caption.hover == b
		pressed := hovered && w.caption.pressed == b
		if bg := caption.Background(b, w.caption.controls, hovered, pressed, look.dark); bg&0xff != 0 {
			r := roundedRect(pt(left), pt(g.Top), pt(g.Width), pt(g.Height), radius)
			gtkSnapshotPushRoundedClip(snap, &r)
			col := rgba(bg)
			gtkSnapshotAppendColor(snap, &col, &r.bounds)
			gtkSnapshotPop(snap)
		}
		fg := caption.Foreground(b, hovered, caption.Enabled(b, w.chrome.constraints), look.inactive, look.dark)
		x, y := left+(g.Width-glyph)/2, g.Top+(g.Height-glyph)/2
		switch {
		case b == caption.Minimize:
			// The minus sits a little low, as its glyph reads.
			fill(x, y+px(2)+glyph/2, glyph, stroke, fg)
		case b == caption.Maximize && look.maximized:
			// Restore: a square with another behind it.
			o := max(px(2), 2)
			strokeBox(fill, x, y+o, glyph-o, stroke, fg)
			fill(x+o, y, glyph-o, stroke, fg)
			fill(x+glyph-stroke, y, stroke, glyph-o, fg)
			fill(x+o, y, stroke, o, fg)
			fill(x+glyph-o, y+glyph-o-stroke, o, stroke, fg)
		case b == caption.Maximize:
			strokeBox(fill, x, y, glyph, stroke, fg)
		default:
			path := gskPath([]driver.Segment{
				{Kind: driver.SegmentMove, P: [3][2]float64{{float64(pt(x)), float64(pt(y))}}},
				{Kind: driver.SegmentLine, P: [3][2]float64{{float64(pt(x + glyph)), float64(pt(y + glyph))}}},
				{Kind: driver.SegmentMove, P: [3][2]float64{{float64(pt(x + glyph)), float64(pt(y))}}},
				{Kind: driver.SegmentLine, P: [3][2]float64{{float64(pt(x)), float64(pt(y + glyph))}}},
			})
			s := gskStrokeNew(pt(stroke))
			col := rgba(fg)
			gtkSnapshotAppendStroke(snap, path, s, &col)
			gskStrokeFree(s)
			gskPathUnref(path)
		}
	}
}

// strokeBox draws a square's outline side long inside the pixels from x, y with fill.
func strokeBox(fill func(x, y, w, h driver.Points, c driver.Color), x, y, side, stroke driver.Points, c driver.Color) {
	fill(x, y, side, stroke, c)
	fill(x, y+side-stroke, side, stroke, c)
	fill(x, y+stroke, stroke, side-2*stroke, c)
	fill(x+side-stroke, y+stroke, stroke, side-2*stroke, c)
}
