//go:build darwin && !ios

package macos

import (
	"math"
	"time"

	"github.com/ebitengine/purego/objc"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/apple"
)

// Text and canvas views draw into a content layer of their own: a plain
// CALayer whose delegate draws in drawLayer:inContext:, below the view's
// sublayers as a backing store's contents would be. No view implements
// drawRect:, so AppKit gives none a backing store and never asks one to
// draw. AppKit's display pass recorded every drawRect: into a display list
// and replayed it, and scrolling a clip view marked every drawRect: view
// of its document for display. A content layer draws again only when its
// content or its size changes, and only while some of it can be seen.

var (
	// contentDrawer is the delegate of every content layer, which does
	// not retain it.
	contentDrawer objc.ID
	// contentActions turns off implicit animations of content layers.
	contentActions objc.ID
	// drawers maps content layers to their views.
	drawers = map[objc.ID]*view{}

	selContentsAreFlipped       = sel("contentsAreFlipped")
	selSetContents              = sel("setContents:")
	selSetContentsScale         = sel("setContentsScale:")
	selSetNeedsDisplayLayer     = sel("setNeedsDisplay")
	selSetNeedsDisplayInRect    = sel("setNeedsDisplayInRect:")
	selSetNeedsDisplayOnResize  = sel("setNeedsDisplayOnBoundsChange:")
	selSetZPosition, selActions = sel("setZPosition:"), sel("setActions:")
)

// contentZ puts a content layer below the view's other sublayers (its
// children and its border rings), where a backing store's contents draw.
// selectionZ places text selection highlights below text glyphs yet above
// inline span backgrounds (textBgZ), background fills (zFill = -1020), and
// inset shadows (zInset = -1000).
const (
	contentZ   = -1
	selectionZ = -2
	textBgZ    = -3
)

func registerContent() {
	drawer := register("NsgoContentDrawer", apple.Class("NSObject"), nil, []objc.MethodDef{{
		Cmd: sel("drawLayer:inContext:"),
		Fn:  drawContent,
	}})
	contentDrawer = objc.ID(drawer).Send(selNew)
	null := objc.ID(apple.Class("NSNull")).Send(sel("null"))
	keys := []string{"contents", "bounds", "position", "frame", "hidden", "contentsScale",
		"onOrderIn", "onOrderOut", "sublayers", "path", "fillColor"}
	dict := objc.ID(apple.Class("NSMutableDictionary")).Send(selNew)
	for _, k := range keys {
		dict.Send(sel("setObject:forKey:"), null, apple.NSString(k))
	}
	contentActions = dict
}

// drawContent draws a view's text or canvas into its content layer, top
// down as a flipped view's drawRect: did.
func drawContent(_ objc.ID, _ objc.SEL, layer objc.ID, ctx uintptr) {
	v := drawers[layer]
	if v == nil || ctx == 0 {
		return
	}
	v.drawMu.Lock()
	hasDrawing := v.drawing != nil
	v.drawMu.Unlock()
	if v.layout == nil && !hasDrawing {
		return
	}
	// The layer holds the view and the ink of its text past it, and a
	// text's may be larger still (sizeContent) or clipped to a visible slice.
	h, f := float64(v.frame.Size.Height), v.contentFrame()
	if v.layout != nil {
		f = v.laidFrame
	}
	if f.Size.Width <= 0 || f.Size.Height <= 0 {
		return
	}
	apple.DrawTopDown(ctx, f.Size.Height, !apple.MsgBool(layer, selContentsAreFlipped), func(baseUp bool) {
		apple.TranslateCTM(ctx, -f.Origin.X, -f.Origin.Y)
		if hasDrawing {
			if ch := canvases.Load(); ch != nil {
				ch.paint(v, ctx, layer, baseUp)
			}
			return
		}
		box := v.box
		v.layout.Draw(ctx, h, apple.Rect(float64(box.Origin.X), float64(box.Origin.Y),
			float64(box.Size.Width), float64(box.Size.Height)), baseUp)
		if v.animated.Has(driver.PropTextColor) {
			// A bound color paints over the whole text.
			apple.Tint(ctx, f, v.animated.TextColor)
		}
	})
}

// redraw draws v's content again: now if some of v can be seen, else
// once it shows (surface.revisit). Lists keep rows out of sight, and
// hidden screens stay mounted.
func (v *view) redraw() {
	if v.contentLayer == 0 && v.layout == nil && v.drawing == nil && v.shader == nil {
		return
	}
	if v.canDisplay() {
		v.display()
		return
	}
	v.deferDisplay()
}

func (v *view) deferDisplay() {
	if !v.stale {
		v.stale = true
		v.surface.stale = append(v.surface.stale, v)
	}
}

// redrawAnimated draws again what a canvas's animated arguments changed,
// as NSH's partial redraws: the area they cover in the ops it last drew
// and in those it plays now (apple.Damaged), or all of it where that
// cannot tell. Core Animation clips the replay of the whole drawing to
// the area, so the pixels are a full redraw's.
func (v *view) redrawAnimated() {
	_, displayed := v.surface.displayedContent[v]
	if v.drawing == nil || len(v.played) == 0 || !displayed || v.stale || !v.shown() {
		v.redraw()
		return
	}
	area, whole := apple.Damaged(v.drawing, v.played, v.surface.animator.CanvasOps(v.id, v.drawing))
	switch {
	case whole:
		v.display()
	case area.Size.Width > 0:
		v.drawLayer().Send(selSetNeedsDisplayInRect, area)
	}
}

// drawLayer returns v's content layer, made on first use at v's size.
func (v *view) drawLayer() objc.ID {
	if v.contentLayer != 0 {
		return v.contentLayer
	}
	layer := objc.ID(apple.Class("CALayer")).Send(selNew)
	layer.Send(selActions, contentActions)
	layer.Send(selSetDelegate, contentDrawer)
	layer.Send(selSetContentsScale, v.contentScale())
	if v.kind == driver.KindText {
		apple.SetContentsFormatRGBA8(layer)
	}
	if v.drawing != nil {
		apple.StretchCanvas(layer, v.drawing)
	}
	layer.Send(selSetZPosition, apple.Z(contentZ))
	frame, full, clipped, ok := v.planContentFrame(false)
	if !ok {
		frame = apple.CGRect{}
	}
	v.laidFrame = frame
	v.needFrame = full
	v.setClippedContent(ok && clipped)
	layer.Send(selSetFrame, v.laidFrame)
	v.attachContentLayer(layer)
	layer.Send(selRelease) // its host keeps it
	v.contentLayer = layer
	drawers[layer] = v
	return layer
}

// shown reports whether some of v can be seen: in the tree, neither it
// nor an ancestor hidden, and not outside what the scroll views around it
// show. It reads the batches' state, as NSH's does, rather than ask
// AppKit for a window, hidden ancestors and a visible CGRect for every
// text a frame changes. Transforms are left out: one at most draws a view
// early or late.
func (v *view) shown() bool {
	_, ok := v.shownPart()
	return ok
}

// shownPart is the part of v that can be seen, in v's own points, as
// shown finds it: the scroll views' offsets are those they show, which
// AppKit's geometry takes only once they commit.
func (v *view) shownPart() (driver.Bounds, bool) {
	return v.shownPartClip(false)
}

func (v *view) visibleClipRect() (driver.Bounds, bool) {
	return v.shownPartClip(true)
}

func (v *view) shownPartClip(clipContainers bool) (driver.Bounds, bool) {
	s := v.surface
	// r is v's placed frame in the space of n's parent's content, o where
	// v's origin is in it.
	r := v.frame
	r.Origin.X += v.shift.X
	r.Origin.Y += v.shift.Y
	o := r.Origin
	for n := v; ; n = n.up {
		if n == nil || s.views[n.id] != n || n.viewStyle().Hidden {
			return driver.Bounds{}, false
		}
		if n.id == s.root {
			if clipContainers && n.frame.Size.Width > 0 && n.frame.Size.Height > 0 {
				x0, y0 := max(r.Origin.X, 0), max(r.Origin.Y, 0)
				x1 := min(r.Origin.X+r.Size.Width, n.frame.Size.Width)
				y1 := min(r.Origin.Y+r.Size.Height, n.frame.Size.Height)
				if x1 <= x0 || y1 <= y0 {
					return driver.Bounds{}, false
				}
				r = driver.Bounds{Origin: driver.Point{X: x0, Y: y0},
					Size: driver.Size{Width: x1 - x0, Height: y1 - y0}}
			}
			r.Origin.X -= o.X
			r.Origin.Y -= o.Y
			return r, true
		}
		p := n.up
		if p == nil {
			return driver.Bounds{}, false
		}
		if p.sc != nil {
			// The content shows from the offset, as large as the view.
			at, size := p.sc.at, p.frame.Size
			x0, y0 := max(r.Origin.X, at.X), max(r.Origin.Y, at.Y)
			x1 := min(r.Origin.X+r.Size.Width, at.X+size.Width)
			y1 := min(r.Origin.Y+r.Size.Height, at.Y+size.Height)
			if x1 <= x0 || y1 <= y0 {
				return driver.Bounds{}, false
			}
			r = driver.Bounds{Origin: driver.Point{X: x0 - at.X, Y: y0 - at.Y},
				Size: driver.Size{Width: x1 - x0, Height: y1 - y0}}
			o.X -= at.X
			o.Y -= at.Y
		} else if clipContainers && p.viewStyle().Clip && p.frame.Size.Width > 0 && p.frame.Size.Height > 0 {
			size := p.frame.Size
			x0, y0 := max(r.Origin.X, 0), max(r.Origin.Y, 0)
			x1 := min(r.Origin.X+r.Size.Width, size.Width)
			y1 := min(r.Origin.Y+r.Size.Height, size.Height)
			if x1 <= x0 || y1 <= y0 {
				return driver.Bounds{}, false
			}
			r = driver.Bounds{Origin: driver.Point{X: x0, Y: y0},
				Size: driver.Size{Width: x1 - x0, Height: y1 - y0}}
		}
		d := driver.Point{X: p.frame.Origin.X + p.shift.X, Y: p.frame.Origin.Y + p.shift.Y}
		r.Origin.X += d.X
		r.Origin.Y += d.Y
		o.X += d.X
		o.Y += d.Y
	}
}

func rectToBounds(r apple.CGRect) driver.Bounds {
	return driver.Bounds{
		Origin: driver.Point{X: driver.Points(r.Origin.X), Y: driver.Points(r.Origin.Y)},
		Size:   driver.Size{Width: driver.Points(r.Size.Width), Height: driver.Points(r.Size.Height)},
	}
}

func (v *view) transformBlocksClip() bool {
	return v.transformed || v.bound&driver.AnimatedTransformMask != 0
}

func (v *view) setClippedContent(clipped bool) {
	if v.clippedContent == clipped {
		return
	}
	v.clippedContent = clipped
	s := v.surface
	if s == nil {
		return
	}
	if clipped {
		if s.clipped == nil {
			s.clipped = make(map[*view]struct{})
		}
		s.clipped[v] = struct{}{}
	} else {
		delete(s.clipped, v)
	}
}

func (v *view) hasAncestor(ancestor *view) bool {
	for n := v; n != nil; n = n.up {
		if n == ancestor {
			return true
		}
	}
	return false
}

// unclipSubtree restores full content layers (and wakes clip-deferred stale
// layers) under v once v gains a transform or bound transform animation.
func (v *view) unclipSubtree() {
	s := v.surface
	if s == nil {
		return
	}
	for w := range s.clipped {
		if !w.hasAncestor(v) {
			continue
		}
		if _, displayed := s.displayedContent[w]; displayed {
			w.syncClippedContent()
		} else {
			w.setClippedContent(false)
		}
	}
	if len(s.stale) == 0 {
		return
	}
	waiting := s.stale[:0]
	for _, w := range s.stale {
		if s.views[w.id] != w {
			w.stale = false
			continue
		}
		if w.hasAncestor(v) && w.canDisplay() {
			w.stale = false
			w.display()
			continue
		}
		waiting = append(waiting, w)
	}
	clear(s.stale[len(waiting):])
	s.stale = waiting
}

func (v *view) canClipContent() bool {
	if v.layout == nil {
		return false
	}
	for n := v; n != nil; n = n.up {
		if n.transformBlocksClip() ||
			n.sc != nil && (n.zooms() || n.sc.zoom != 1) ||
			n.viewProps().BeyondWindow || overlayPanelOf(n) != nil {
			return false
		}
	}
	return true
}

func (v *view) canDisplay() bool {
	if !v.shown() {
		return false
	}
	if v.layout != nil {
		oversized := v.oversizedText
		if v.contentLayer == 0 {
			oversized = apple.NeedsClippedContent(rectToBounds(v.contentFrame()), v.contentScale())
		}
		if oversized && v.canClipContent() {
			_, ok := v.visibleClipRect()
			return ok
		}
	}
	return true
}

func (v *view) planContentFrame(hasLaid bool) (frame, full apple.CGRect, clipped, ok bool) {
	full = v.contentFrame()
	if v.layout == nil {
		v.oversizedText = false
		return full, full, false, true
	}
	scale := v.contentScale()
	fullBounds := rectToBounds(full)
	v.oversizedText = apple.NeedsClippedContent(fullBounds, scale)
	canClip := v.canClipContent()
	var visible driver.Bounds
	var hasVisible bool
	if canClip && v.oversizedText {
		visible, hasVisible = v.visibleClipRect()
	}
	keeps := !v.viewStyle().Rounded() && !v.clippedContent
	target, clipped, ok := apple.PlanTextContentFrame(
		fullBounds, v.frame.Size, scale, canClip,
		visible, hasVisible, rectToBounds(v.laidFrame), hasLaid, keeps,
	)
	if !ok {
		return apple.CGRect{}, full, clipped, false
	}
	return apple.BoundsRect(target), full, clipped, true
}

// revisit frees the backing stores of content that left the viewport, shifts
// viewport-clipped large text layers as they scroll, and schedules a draw for
// views that show again after a batch, scroll or layout animation.
func (s *surface) revisit() {
	for v := range s.displayedContent {
		if !v.canDisplay() && v.canDiscardContent() {
			layer := v.contentLayer
			apple.Msg(layer, selSetNeedsDisplayOnResize, 0)
			apple.Msg(layer, selSetContents, 0)
			delete(s.displayedContent, v)
			v.setClippedContent(false)
			v.deferDisplay()
			continue
		}
		if v.clippedContent || v.oversizedText {
			v.syncClippedContent()
		}
	}
	if len(s.stale) == 0 {
		return
	}
	waiting := s.stale[:0]
	for _, v := range s.stale {
		if s.views[v.id] != v {
			v.stale = false
			continue
		}
		if !v.canDisplay() {
			waiting = append(waiting, v)
			continue
		}
		v.stale = false
		v.display()
	}
	clear(s.stale[len(waiting):])
	s.stale = waiting
}

func (v *view) syncClippedContent() {
	if v.contentLayer == 0 || v.layout == nil {
		return
	}
	target, full, clipped, ok := v.planContentFrame(true)
	v.needFrame = full
	if !ok {
		if v.canDiscardContent() {
			layer := v.contentLayer
			apple.Msg(layer, selSetNeedsDisplayOnResize, 0)
			apple.Msg(layer, selSetContents, 0)
			delete(v.surface.displayedContent, v)
			v.setClippedContent(false)
			v.deferDisplay()
		}
		return
	}
	v.setClippedContent(clipped)
	if target != v.laidFrame {
		v.laidFrame = target
		v.contentLayer.Send(selSetFrame, target)
		apple.Msg(v.contentLayer, selSetNeedsDisplayLayer)
	}
}

// A transform or zoomable scroll view may place content within sight even when
// shown's unscaled layout bounds fall outside the scroll viewport.
func (v *view) canDiscardContent() bool {
	for n := v; n != nil; n = n.up {
		if n.viewStyle().Hidden {
			return true
		}
		if n.transformBlocksClip() || n.sc != nil && (n.zooms() || n.sc.zoom != 1) {
			return false
		}
	}
	return true
}

// nsgo:allow-duplicate The native view type belongs to its backend; span background grouping and layer sync live in apple.UpdateTextBackgroundLayers.
func (v *view) updateTextBackgrounds() {
	v.bgLayout, v.bgBox = v.layout, v.box
	apple.UpdateTextBackgroundLayers(&v.bgLayers, v.layout, boxRect(v.box), v.attachContentLayer, contentActions, textBgZ, v.contentScale)
}

// display draws v's content, which can be seen: a content layer when Core
// Animation next displays, a shader once the batch or the frame is
// applied.
func (v *view) display() {
	if v.shader != nil {
		if sh := shaders.Load(); sh != nil {
			sh.shadeLater(v.surface, v)
		}
		return
	}
	if v.layout != nil && (v.bgLayout != v.layout || v.bgBox != v.box) {
		v.updateTextBackgrounds()
	}
	fresh := v.contentLayer == 0
	layer := v.drawLayer()
	s := v.surface
	_, displayed := s.displayedContent[v]
	if !fresh && v.layout != nil {
		target, full, clipped, ok := v.planContentFrame(displayed)
		v.needFrame = full
		if !ok {
			return
		}
		v.setClippedContent(clipped)
		if target != v.laidFrame {
			v.laidFrame = target
			layer.Send(selSetFrame, target)
		}
	}
	if !displayed {
		if s.displayedContent == nil {
			s.displayedContent = make(map[*view]struct{})
		}
		s.displayedContent[v] = struct{}{}
		apple.Msg(layer, selSetNeedsDisplayOnResize, 1)
	}
	apple.Msg(layer, selSetNeedsDisplayLayer)
}

// sizeContent keeps v's content layer over its bounds; a new size draws
// it again (needsDisplayOnBoundsChange). A frame as before is not sent:
// a table's cells keep theirs as their texts change, and the CGRect costs
// purego a reflected call each time. A text's layer keeps a larger frame
// (apple.KeptContent) and draws again within it, unless its view is
// rounded: Core Animation then blends the corners' edges a level apart.
// Oversized text layers render only a padded window around their visible slice.
func (v *view) sizeContent() {
	if v.shader != nil {
		if sh := shaders.Load(); sh != nil {
			sh.sizeShader(v)
		}
	}
	if g := gpus.Load(); g != nil && v.gpu != nil {
		g.sizeView(v)
	}
	if v.contentLayer == 0 {
		return
	}
	if v.layout == nil {
		v.oversizedText = false
		v.setClippedContent(false)
		f := v.contentFrame()
		if f == v.needFrame && f == v.laidFrame {
			return
		}
		v.needFrame = f
		if f != v.laidFrame {
			v.laidFrame = f
			v.contentLayer.Send(selSetFrame, f)
		}
		return
	}
	_, displayed := v.surface.displayedContent[v]
	prevClipped := v.clippedContent
	prevLaid := v.laidFrame
	target, full, clipped, ok := v.planContentFrame(displayed)
	if !clipped && !prevClipped && full == v.needFrame && (!v.viewStyle().Rounded() || full == v.laidFrame) {
		return
	}
	v.needFrame = full
	if !ok {
		return
	}
	v.setClippedContent(clipped)
	if target == prevLaid {
		if !clipped && !prevClipped && !v.viewStyle().Rounded() {
			v.redraw()
		}
		return
	}
	v.laidFrame = target
	v.contentLayer.Send(selSetFrame, target)
	if target.Origin != prevLaid.Origin || clipped != prevClipped {
		v.redraw()
	}
}

// contentFrame is the frame of v's content layer: its bounds, grown to
// hold its text's ink past them.
func (v *view) contentFrame() apple.CGRect {
	w, h := float64(v.frame.Size.Width), float64(v.frame.Size.Height)
	if v.layout == nil {
		return apple.Rect(0, 0, w, h)
	}
	b := v.box
	return v.layout.ContentFrame(w, h, apple.Rect(float64(b.Origin.X), float64(b.Origin.Y), float64(b.Size.Width), float64(b.Size.Height)))
}

// rescale draws every content layer again at the window's backing scale.
func (s *surface) rescale() {
	for _, v := range s.views {
		if v != nil && v.shader != nil {
			if sh := shaders.Load(); sh != nil {
				sh.sizeShader(v)
			}
		}
		if g := gpus.Load(); g != nil && v != nil && v.gpu != nil {
			g.sizeView(v)
		}
		if v == nil {
			continue
		}
		if v.selectionLayer != 0 {
			v.selectionLayer.Send(selSetContentsScale, v.contentScale())
		}
		for _, l := range v.bgLayers {
			l.Send(selSetContentsScale, v.contentScale())
		}
		if v.contentLayer == 0 {
			continue
		}
		v.contentLayer.Send(selSetContentsScale, v.contentScale())
		v.sizeContent()
		v.redraw()
	}
}

// forgetContent clears Go references to v's content, selection, and span
// background layers, which stay attached to their native view and go with it
// (including through exit fade/shrink ghosts).
func (v *view) forgetContent() {
	v.selectionLayer = 0
	v.bgLayers = nil
	v.bgLayout = nil
	v.setClippedContent(false)
	v.oversizedText = false
	if v.contentLayer != 0 {
		delete(v.surface.displayedContent, v)
		delete(drawers, v.contentLayer)
		v.contentLayer = 0
	}
}

// A canvas draws at once on the main thread, as NSH's does, unless it
// paints often (frequentPaints a second or more: an animation, live
// data) and keeps no layer, when Core Animation replays it on its
// threads (drawsAsynchronously) and the main thread stays free. Drawing
// there holds graphics memory while any canvas does (tens of MB for the
// process) and Metal work per layer, which a canvas redrawn now and then
// gains nothing from. A drawing painted unchanged stablePaints times
// whose static part (driver.CanvasSplit) is long keeps that part as a
// CGLayer, and each paint draws the layer and plays only the ops after
// it: a frame of a pulsing dot over a chart plays the dot, not the
// chart. Short or changing drawings replay whole: drawing a layer costs
// about what playing a sparkline does, and making one runs on the main
// thread.
const (
	frequentPaints = 10
	stablePaints   = 30
	minStaticOps   = 128
)

// canvasPaint is how a canvas view paints: its static part, the layer
// kept of it, and how often it paints.
type canvasPaint struct {
	split   driver.CanvasSplit // At is 0 when no part is kept
	layer   *apple.CanvasLayer
	painted int // paints of the drawing without a layer
	async   bool

	// The paints in the second that began at since, and whether that
	// second or the one before it had frequentPaints.
	since    time.Time
	paints   int
	frequent bool
}

// set takes a new drawing, nil when the view goes.
func (c *canvasPaint) set(d *driver.Drawing) {
	c.layer.Release()
	c.layer, c.painted, c.split = nil, 0, driver.CanvasSplit{}
	if d == nil {
		return
	}
	// Short static parts play faster than a layer draws.
	if s := driver.SplitCanvas(d); s.At >= minStaticOps && s.Static(d) {
		c.split = s
	}
}

// count counts a paint at now.
func (c *canvasPaint) count(now time.Time) {
	if !c.since.IsZero() && now.Sub(c.since) < time.Second {
		c.paints++
		if c.paints >= frequentPaints {
			c.frequent = true
		}
		return
	}
	// A new second: the last one was slow, or a quiet second came
	// between.
	if !c.since.IsZero() && (c.paints < frequentPaints || now.Sub(c.since) >= 2*time.Second) {
		c.frequent = false
	}
	c.since, c.paints = now, 1
}

// keeps reports whether the static part is or is about to be kept as a
// layer; such a canvas draws at once, where its layer is made.
func (c *canvasPaint) keeps() bool { return c.split.At > 0 && c.painted >= stablePaints }

func (v *view) canvasState() *canvasPaint {
	cp, _ := v.canvas.(*canvasPaint)
	return cp
}

// paintCanvas plays v's drawing into ctx, its content layer's top-down
// context, over the layer of its static part where it keeps one, and
// sets where the next paint happens.
func (v *view) paintCanvas(ctx uintptr, layer objc.ID, baseUp bool) {
	v.drawMu.Lock()
	d := v.drawing
	d.Retain()
	v.drawMu.Unlock()
	if d == nil {
		return
	}
	defer d.Release()
	c := v.canvasState()
	if c == nil {
		c = &canvasPaint{}
		v.canvas = c
	}
	c.count(time.Now())
	ops := v.surface.animator.CanvasOps(v.id, d)
	host := apple.CanvasHost{Ratio: v.contentScale(), Redraw: v.redraw, Owner: v, BaseUp: baseUp}
	w, h := float64(v.frame.Size.Width), float64(v.frame.Size.Height)
	if kept := v.staticLayer(ctx, d, ops, w, h, host); kept != nil {
		kept.Draw(ctx, w, h)
		apple.PlayOver(ctx, d, ops, c.split, host)
	} else {
		apple.Play(ctx, d, ops, host)
	}
	v.played = append(v.played[:0], ops...)
	if async := c.frequent && !c.keeps(); async != c.async {
		c.async = async
		layer.Send(sel("setDrawsAsynchronously:"), async)
	}
}

// staticLayer returns the layer of v's static part at its size, made
// once the drawing was painted stablePaints times, or nil.
func (v *view) staticLayer(ctx uintptr, d *driver.Drawing, ops []driver.DrawOp, w, h float64, host apple.CanvasHost) *apple.CanvasLayer {
	c := v.canvasState()
	if c == nil || c.split.At == 0 || c.split.At >= len(ops) {
		return nil
	}
	scale := v.contentScale()
	pw, ph := int(math.Ceil(w*scale)), int(math.Ceil(h*scale))
	if l := c.layer; l != nil && l.Drawing == d && l.Width == pw && l.Height == ph {
		return l
	}
	c.layer.Release()
	c.layer = nil
	c.painted++
	// A layer is made for the context it draws into: once the canvas
	// draws at once.
	if c.painted <= stablePaints || c.async {
		return nil
	}
	c.layer = apple.NewCanvasLayer(ctx, d, ops, c.split, w, h, scale, host)
	return c.layer
}
