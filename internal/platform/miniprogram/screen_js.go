//go:build js && wasm

package miniprogram

import (
	"math"
	"sync/atomic"
	"syscall/js"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/webstyle"
)

// jsScreen is the screen painter's context over a canvas's 2D context.
type jsScreen struct{ ctx js.Value }

func (c jsScreen) set(prop string, value any) { c.ctx.Set(prop, value) }

func (c jsScreen) call(method string, args ...any) {
	if method == "setLineDash" && c.ctx.Get(method).Type() != js.TypeFunction {
		return
	}
	c.ctx.Call(method, args...)
}

func (c jsScreen) textWidth(text string) float64 {
	return c.ctx.Call("measureText", text).Get("width").Float()
}

// gradient makes p's canvas gradient over w × h. Canvas gradients are circular, so a radial one is drawn to its larger radius, and a host without conic gradients paints the first stop's color.
func (c jsScreen) gradient(p *driver.GradientPaint, w, h float64) any {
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

// surfaceContent draws views' canvases and images onto ctx for the screen painter, from the surface's image cache.
type surfaceContent struct {
	s     *surface
	ctx   js.Value
	ratio float64
}

func (sc surfaceContent) drawing(v *view, size driver.Size) bool {
	fn := canvasDrawer.Load()
	if fn == nil {
		return true
	}
	return (*fn)(sc.s, sc.ctx, v, size, sc.ratio)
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
	s, ctx := sc.s, sc.ctx
	src := c.Source
	var img js.Value
	var natural driver.Size
	if src.Pixels != nil {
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
				s.m.send(v, driver.Event{Kind: driver.EventError, Text: "nsgo: the image did not load"})
				s.m.send(v, driver.Event{Kind: driver.EventLoadEnd})
			}
			return im.failed
		}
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
	ctx.Call("save")
	ctx.Call("beginPath")
	ctx.Call("rect", 0, 0, float64(box.Width), float64(box.Height))
	ctx.Call("clip")
	ctx.Set("imageSmoothingEnabled", c.Sampling != driver.ImageSamplingNearest)
	ctx.Call("drawImage", img, float64(fit.Origin.X), float64(fit.Origin.Y), float64(fit.Size.Width), float64(fit.Size.Height))
	ctx.Call("restore")
	return true
}
