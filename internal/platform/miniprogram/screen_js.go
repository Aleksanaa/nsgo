//go:build js && wasm

package miniprogram

import (
	"math"
	"sync/atomic"
	"syscall/js"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/webstyle"
)

// jsScreen is the screen painter's context over a canvas's 2D context of width × height pixels, drawing a layer on an offscreen canvas of the same size made with api, kept for the next paint.
type jsScreen struct {
	ctx           js.Value
	api           js.Value
	width, height int
	// under are the contexts the layers being drawn were begun over, and layers the offscreen canvases with their contexts, one per layer deep.
	under  []js.Value
	layers []screenLayer
	// drew is set when something was drawn since it was last cleared: a mini game with WebGL uploads its 2D drawing only then.
	drew bool
	// offscreen is set when ctx is an offscreen canvas's (nsgo dev -automation's screenshots, and the 2D canvas of a game drawing with WebGL), which the friend ranking's shared canvas may not be drawn onto.
	offscreen bool
}

type screenLayer struct{ canvas, ctx js.Value }

// maxLayers bounds how many layers deep the screen goes; a view deeper draws straight on, each part at its alpha.
const maxLayers = 4

func (c *jsScreen) set(prop string, value any) { c.ctx.Set(prop, value) }

func (c *jsScreen) call(method string, args ...any) {
	switch method {
	case "setLineDash":
		if c.ctx.Get(method).Type() != js.TypeFunction {
			return
		}
	case "fill", "stroke", "fillRect", "strokeRect", "fillText", "strokeText", "drawImage", "putImageData":
		c.drew = true
	}
	c.ctx.Call(method, args...)
}

func (c *jsScreen) textWidth(text string) float64 {
	return c.ctx.Call("measureText", text).Get("width").Float()
}

func (c *jsScreen) beginLayer(m affine) bool {
	depth := len(c.under)
	if depth >= maxLayers || c.width <= 0 || c.height <= 0 {
		return false
	}
	if depth == len(c.layers) {
		if !c.api.Truthy() || c.api.Get("createOffscreenCanvas").Type() != js.TypeFunction {
			return false
		}
		canvas := c.api.Call("createOffscreenCanvas", map[string]any{"type": "2d", "width": c.width, "height": c.height})
		if !canvas.Truthy() {
			return false
		}
		c.layers = append(c.layers, screenLayer{canvas, canvas.Call("getContext", "2d")})
	}
	l := c.layers[depth]
	if l.canvas.Get("width").Int() != c.width || l.canvas.Get("height").Int() != c.height {
		l.canvas.Set("width", c.width)
		l.canvas.Set("height", c.height)
	}
	l.ctx.Call("save")
	l.ctx.Call("setTransform", 1, 0, 0, 1, 0, 0)
	l.ctx.Call("clearRect", 0, 0, c.width, c.height)
	l.ctx.Call("setTransform", m[0], m[1], m[2], m[3], m[4], m[5])
	c.under = append(c.under, c.ctx)
	c.ctx = l.ctx
	return true
}

func (c *jsScreen) endLayer(alpha float64, composite string) {
	depth := len(c.under) - 1
	l := c.layers[depth]
	l.ctx.Call("restore")
	c.ctx = c.under[depth]
	c.under = c.under[:depth]
	c.ctx.Call("save")
	c.ctx.Call("setTransform", 1, 0, 0, 1, 0, 0)
	c.ctx.Set("globalAlpha", alpha)
	c.ctx.Set("globalCompositeOperation", composite)
	c.ctx.Call("drawImage", l.canvas, 0, 0)
	c.ctx.Call("restore")
	c.drew = true
}

// gradient makes p's canvas gradient over w × h. Canvas gradients are circular, so a radial one is drawn to its larger radius, and a host without conic gradients paints the first stop's color.
func (c *jsScreen) gradient(p *driver.GradientPaint, w, h float64) any {
	if len(p.Stops) == 0 {
		return "transparent"
	}
	var g js.Value
	switch p.Kind {
	case driver.GradientRadial:
		cx, cy := float64(p.CX)*w, float64(p.CY)*h
		g = c.ctx.Call("createRadialGradient", cx, cy, 0, cx, cy, math.Max(math.Max(float64(p.RX)*w, float64(p.RY)*h), 1e-6))
	case driver.GradientConic:
		if c.ctx.Get("createConicGradient").Type() != js.TypeFunction {
			return webstyle.Color(p.Stops[0].Color)
		}
		g = c.ctx.Call("createConicGradient", (float64(p.Angle)-90)*math.Pi/180, float64(p.CX)*w, float64(p.CY)*h)
	default:
		g = c.ctx.Call("createLinearGradient", float64(p.X0)*w, float64(p.Y0)*h, float64(p.X1)*w, float64(p.Y1)*h)
	}
	for _, s := range p.Stops {
		g.Call("addColorStop", math.Min(math.Max(float64(s.Offset), 0), 1), webstyle.Color(s.Color))
	}
	return g
}

// canvasDrawer draws a canvas view on a screen once core constructs a Canvas or Icon (EnableCanvas), so games and screenshots without canvases drop internal/platform/canvas2d.
var canvasDrawer atomic.Pointer[func(*surface, js.Value, *view, driver.Size, float64) bool]

func enableCanvasDrawer() {
	if canvasDrawer.Load() == nil {
		fn := (*surface).drawCanvasOn
		canvasDrawer.Store(&fn)
	}
}

// surfaceContent draws views' canvases and images onto the screen's context, or the layer it draws, for the screen painter, from the surface's image cache.
type surfaceContent struct {
	s      *surface
	screen *jsScreen
	ratio  float64
}

// on is the content drawn onto ctx instead, an effect's picture.
func (sc surfaceContent) on(ctx screenContext) screenContent {
	if js, ok := ctx.(*jsScreen); ok {
		sc.screen = js
	}
	return sc
}

func (sc surfaceContent) drawing(v *view, size driver.Size) bool {
	fn := canvasDrawer.Load()
	if fn == nil {
		return true
	}
	sc.screen.drew = true
	return (*fn)(sc.s, sc.screen.ctx, v, size, sc.ratio)
}

// drawCanvasOn plays v's drawing onto ctx, clipped to its content size, the drawing's origin at the context's; its transforms that set the matrix outright land where the view is, as long as nothing turns or scales it.
func (s *surface) drawCanvasOn(ctx js.Value, v *view, size driver.Size, ratio float64) bool {
	w, h := float64(size.Width), float64(size.Height)
	ctx.Call("save")
	ctx.Call("beginPath")
	ctx.Call("rect", 0, 0, w, h)
	ctx.Call("clip")
	waiting := false
	p := s.player(ctx, v.id, v.drawing, ratio, math.Hypot(w, h), &waiting)
	if ctx.Get("getTransform").Type() == js.TypeFunction {
		m := ctx.Call("getTransform")
		p.OriginX, p.OriginY = -m.Get("e").Float()/ratio, -m.Get("f").Float()/ratio
	}
	ops := s.m.animator.CanvasOps(v.id, v.drawing)
	for i := range ops {
		p.Play(&ops[i])
	}
	for range p.Depth() {
		ctx.Call("restore")
	}
	ctx.Call("restore")
	return !waiting
}

// image draws v's image fitted in box, as its resize mode and position place it, telling the app its size the first time it draws.
func (sc surfaceContent) image(v *view, c *driver.ImageConfig, box driver.Size) bool {
	s, ctx := sc.s, sc.screen.ctx
	sc.screen.drew = true
	src := c.Source
	var img js.Value
	var natural driver.Size
	// key is what the picture is drawn from, which its tinted copies are kept by.
	var key any
	ranking := src.URI == driver.MiniProgramRankingURI
	if ranking {
		// WeChat's open data guide lets the shared canvas be drawn onto the screen canvas only, never an offscreen one: a screenshot and a layer leave it out, and it is drawn untinted, as a tinted copy is an offscreen canvas that would also miss the ranking's later redraws.
		if sc.screen.offscreen || len(sc.screen.under) > 0 {
			return true
		}
		img = s.sharedCanvas()
		if !img.Truthy() || img.Get("width").Float() <= 0 || img.Get("height").Float() <= 0 {
			return true
		}
		s.sharedShown = true
		natural = driver.Size{Width: driver.Points(img.Get("width").Float() / sc.ratio), Height: driver.Points(img.Get("height").Float() / sc.ratio)}
	} else if src.Pixels != nil {
		key = src.Pixels
		img = s.canvasPixelFrame(src.Pixels)
		natural = src.Size
		if natural.Width <= 0 || natural.Height <= 0 {
			natural = driver.Size{Width: driver.Points(src.Pixels.Rect.Dx()), Height: driver.Points(src.Pixels.Rect.Dy())}
		}
		if !img.Truthy() {
			return true
		}
	} else {
		im := s.canvasImage(src, v.id)
		if !im.loaded {
			if im.failed && v.imageNatural == (driver.Size{}) {
				v.imageNatural = driver.Size{Width: -1, Height: -1}
				text := "nsgo: the image did not load"
				if im.err != nil {
					text += ": " + im.err.Error()
				}
				s.m.send(v, driver.Event{Kind: driver.EventError, Text: text})
				s.m.send(v, driver.Event{Kind: driver.EventLoadEnd})
			}
			return im.failed
		}
		key = im
		img = im.img
		density := float64(src.Density())
		if density <= 0 {
			density = 1
		}
		natural = driver.Size{Width: driver.Points(img.Get("width").Float() / density), Height: driver.Points(img.Get("height").Float() / density)}
		if v.imageNatural != natural {
			s.m.imageLoaded(v.id, natural.Width, natural.Height)
		}
	}
	fit := c.ResizeMode.Fit(natural, box, c.Position)
	if tint := v.style.TintColor; tint != 0 && !ranking {
		img = sc.tinted(img, tintKey{key, tint, int(math.Ceil(float64(fit.Size.Width) * sc.ratio)), int(math.Ceil(float64(fit.Size.Height) * sc.ratio))})
	}
	ctx.Call("save")
	ctx.Call("beginPath")
	ctx.Call("rect", 0, 0, float64(box.Width), float64(box.Height))
	ctx.Call("clip")
	ctx.Set("imageSmoothingEnabled", c.Sampling != driver.ImageSamplingNearest)
	ctx.Call("drawImage", img, float64(fit.Origin.X), float64(fit.Origin.Y), float64(fit.Size.Width), float64(fit.Size.Height))
	ctx.Call("restore")
	return true
}

// sharedCanvas is the open data context's shared canvas a mini game's friend ranking is drawn on (nsgoMP.host.sharedCanvas, host.js), or undefined where there is none.
func (s *surface) sharedCanvas() js.Value {
	h := s.bridge.Get("host")
	if h.Type() != js.TypeObject || h.Get("sharedCanvas").Type() != js.TypeFunction {
		return js.Undefined()
	}
	return h.Call("sharedCanvas")
}

// tintKey is a tinted copy of a picture: what it is drawn from, the tint and its size in pixels.
type tintKey struct {
	src           any
	tint          driver.Color
	width, height int
}

// maxTinted bounds the tinted copies the surface keeps; past it they are all dropped and made again as they draw.
const maxTinted = 32

// tinted returns img recolored by the key's tint through its alpha, as the mini program's mask layer and the web paint TintColor, at the key's size: an offscreen canvas kept for the next paint. Where the host makes no offscreen canvases it returns img.
func (sc surfaceContent) tinted(img js.Value, k tintKey) js.Value {
	s := sc.s
	if c, ok := s.tinted[k]; ok {
		return c
	}
	if k.width <= 0 || k.height <= 0 || !s.api.Truthy() || s.api.Get("createOffscreenCanvas").Type() != js.TypeFunction {
		return img
	}
	canvas := s.api.Call("createOffscreenCanvas", map[string]any{"type": "2d", "width": k.width, "height": k.height})
	if !canvas.Truthy() {
		return img
	}
	ctx := canvas.Call("getContext", "2d")
	ctx.Call("drawImage", img, 0, 0, k.width, k.height)
	ctx.Set("globalCompositeOperation", "source-in")
	ctx.Set("fillStyle", webstyle.Color(k.tint))
	ctx.Call("fillRect", 0, 0, k.width, k.height)
	if s.tinted == nil || len(s.tinted) >= maxTinted {
		s.tinted = map[tintKey]js.Value{}
	}
	s.tinted[k] = canvas
	return canvas
}
