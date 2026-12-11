package core

import (
	"sync/atomic"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

// Icon draws an SVG — an icon, a logo, an illustration — in the text color
// it inherits, so a theme colors it as it colors text: its shapes scale to
// the icon's size and stay sharp.
//
// An icon is as high as the inherited font size, keeping the SVG's aspect
// ratio, unless Style sets a size. Its drawing is fitted and centered in
// the icon's box, whose aspect ratio a non-square box does not change.
//
//	core.Icon{SVG: lucide.Search(), Style: core.Style{FontSize: 20}, Label: "Search"}
//
// An icon is a decoration assistive technology does not see unless Label
// names it.
type Icon struct {
	// Class is Tailwind CSS classes, as View's: size-6 sizes it and
	// text-* colors it.
	Class     string
	SVG       *SVG
	SVGFunc   func() *SVG
	Style     Style
	StyleFunc func() Style
	OnPress   func(PressEvent)
	OnLayout  func(Bounds)
	Ref       *Ref
	Label     string
	LabelFunc func() string
	TestID    string
	// documentSize measures it at its document's size (SVGView).
	documentSize bool
}

// Render implements Node.
func (i Icon) Render(*Scope) Node { return i }

var (
	iconMountHook atomic.Pointer[func(*Tree, *Scope, *node, Icon)]
	iconMountImpl = (*Tree).mountIcon
)

func enableIconMount() {
	iconMountHook.CompareAndSwap(nil, &iconMountImpl)
}

func (i Icon) mountIn(t *Tree, cx *Scope, parent *node) {
	if fn := iconMountHook.Load(); fn != nil {
		(*fn)(t, cx, parent, i)
		return
	}
	if i.SVGFunc != nil {
		// Lazy icon accessors (such as icons/lucide) parse their SVG on first
		// call, which installs iconMountHook through ParseSVG. Probe untracked
		// so the enclosing computation does not subscribe to signals SVGFunc reads.
		cx.Untrack(func() { i.SVGFunc() })
		if fn := iconMountHook.Load(); fn != nil {
			(*fn)(t, cx, parent, i)
			return
		}
		// SVGFunc returned nil before any SVG has been parsed in this process:
		// watch it in a region and replace the placeholder with a canvas icon
		// once ParseSVG runs and installs iconMountHook.
		t.mountPendingIcon(cx, parent, i)
		return
	}
	t.mountEmptyIcon(cx, parent, i)
}

func (t *Tree) mountEmptyIcon(cx *Scope, parent *node, i Icon) {
	// No SVG has been parsed in this process: mount an empty view so nil-SVG
	// placeholders keep their layout and accessibility props without linking
	// canvas or SVG rendering into apps that never call ParseSVG.
	n := t.newNode(driver.KindView, parent, cx)
	t.setClasses(n, i.Class)
	t.bindStyle(cx, n, i.Style, i.StyleFunc)
	t.setRef(n, i.Ref)
	n.setHandlers(handlers{press: i.OnPress, layout: i.OnLayout})
	n.setProps(driver.ViewProps{Label: i.Label, TestID: i.TestID})
	t.bindIllustrationLabel(cx, n, i.LabelFunc)
}

func (t *Tree) mountPendingIcon(cx *Scope, parent *node, i Icon) {
	owner := cx.current()
	region := t.newRegion(parent, owner)
	var placeholder *Scope
	var watch *computation
	watch = cx.renderEffect(func() {
		_ = i.SVGFunc()
		if fn := iconMountHook.Load(); fn != nil {
			if placeholder != nil {
				placeholder.Dispose()
				placeholder = nil
				t.clear(region)
			}
			t.within(owner, func() { (*fn)(t, owner, region, i) })
			if watch != nil {
				watch.Dispose()
			}
			return
		}
		if placeholder == nil {
			placeholder = &Scope{}
			owner.adopt(placeholder)
			t.within(placeholder, func() { t.mountEmptyIcon(placeholder, region, i) })
		}
	})
	if iconMountHook.Load() != nil {
		watch.Dispose()
	}
}

// SVGView draws an SVG document as authored, as an <svg> written inline in
// a web page: in its own colors, sized by its width and height, else its
// viewBox, where Style sets no size. Its shapes are vectors, sharp at any
// size, and currentColor is the text color it inherits.
type SVGView struct {
	// Class is Tailwind CSS classes, as View's.
	Class     string
	SVG       *SVG
	SVGFunc   func() *SVG
	Style     Style
	StyleFunc func() Style
	OnPress   func(PressEvent)
	OnLayout  func(Bounds)
	Ref       *Ref
	Label     string
	LabelFunc func() string
	TestID    string
}

// Render implements Node.
func (v SVGView) Render(*Scope) Node {
	return Icon{Class: v.Class, SVG: v.SVG, SVGFunc: v.SVGFunc, Style: v.Style, StyleFunc: v.StyleFunc, OnPress: v.OnPress,
		OnLayout: v.OnLayout, Ref: v.Ref, Label: v.Label, LabelFunc: v.LabelFunc, TestID: v.TestID, documentSize: true}
}

type iconDrawingKey struct {
	svg   *SVG
	size  Size
	color Color
}

type textIconDrawingKey struct {
	treeID uint32
	svg    *SVG
	size   Size
	color  Color
	fonts  uint32
}

// iconNode is an icon's drawing state: the document, the color it inherits
// and the text it inherits it from.
type iconNode struct {
	staticSVG *SVG
	svg       *Signal[*SVG]
	color     *Signal[Color]
	fontSize  Points
	// documentSize is Icon's.
	documentSize bool
}

func (in *iconNode) currentSVG() *SVG {
	if in.svg != nil {
		return in.svg.Get()
	}
	return in.staticSVG
}

func (in *iconNode) currentSVGUntracked() *SVG {
	if in.svg != nil {
		return in.svg.GetUntracked()
	}
	return in.staticSVG
}

// naturalSize is what an icon measures without a style size: as high as its
// text, as wide as the SVG's aspect ratio makes it.
func (in *iconNode) naturalSize() Size {
	if in.documentSize {
		w, h := in.currentSVGUntracked().Size()
		return Size{Width: w, Height: h}
	}
	h := in.fontSize
	if h <= 0 {
		h = DefaultFontSize
	}
	w := h
	if sw, sh := in.currentSVGUntracked().Size(); sh > 0 && sw > 0 {
		w = h * sw / sh
	}
	return Size{Width: w, Height: h}
}

func (t *Tree) mountIcon(cx *Scope, parent *node, v Icon) {
	// Icons draw through the canvas protocol: the engine records the shapes
	// and a platform plays them, as canvases do.
	t.enableCanvas()
	n := t.newNode(driver.KindCanvas, parent, cx)
	t.setClasses(n, v.Class)
	t.bindStyle(cx, n, v.Style, v.StyleFunc)
	t.setRef(n, v.Ref)
	n.setHandlers(handlers{press: v.OnPress, layout: v.OnLayout})
	n.setProps(driver.ViewProps{Label: v.Label, TestID: v.TestID})
	t.bindIllustrationLabel(cx, n, v.LabelFunc)
	in := &iconNode{staticSVG: v.SVG, color: NewSignal(cx, Color(0)), documentSize: v.documentSize}
	cn := &canvasNode{size: NewSignal(cx, Size{})}
	ex := n.ownExtra()
	ex.icon, ex.canvas = in, cn
	t.canvases = append(t.canvases, n)
	if v.SVGFunc != nil {
		in.svg = NewSignal(cx, v.SVG)
		cx.renderEffect(func() {
			svg := v.SVGFunc()
			if svg == in.svg.Get() {
				return
			}
			oldW, oldH := in.svg.GetUntracked().Size()
			in.svg.Set(svg)
			if w, h := svg.Size(); w != oldW || h != oldH {
				t.relayout(n)
			}
		})
	}
	cn.effect = cx.renderEffect(func() {
		size := cn.size.Get()
		color := in.color.Get()
		svg := in.currentSVG()
		if size == (Size{}) {
			return
		}
		var d *driver.Drawing
		if svg != nil && !svg.HasText() {
			key := iconDrawingKey{svg: svg, size: size, color: color}
			if cached, ok := t.rt.iconDrawings.Get(key); ok {
				d = cached
			} else {
				d = driver.NewDrawing(nil)
				svg.Draw(d, size, color)
				t.rt.iconDrawings.Put(key, d)
			}
		} else if svg != nil {
			key := textIconDrawingKey{treeID: t.id, svg: svg, size: size, color: color, fonts: t.fonts}
			if cached, ok := t.rt.textIconDrawings.Get(key); ok {
				d = cached
			} else {
				d = driver.NewDrawing(t.text)
				svg.Draw(d, size, color)
				t.rt.textIconDrawings.Put(key, d)
			}
		} else {
			d = driver.NewDrawing(t.text)
			svg.Draw(d, size, color)
		}
		if len(d.Images) > 0 {
			driver.MaybeEnableCanvasImages(unwrapPlatform(t.text))
		}
		cn.drawing, cn.fresh = d, true
		t.touch(n)
	})
}

// MustParseSVG is ParseSVG for documents that are part of the program, such
// as embedded icons: it panics when one is in error.
func MustParseSVG(data []byte) *SVG {
	s, err := ParseSVG(data)
	if err != nil {
		panic(err)
	}
	return s
}
