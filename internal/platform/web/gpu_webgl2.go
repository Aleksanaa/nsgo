//go:build js && wasm

package web

import (
	"syscall/js"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/webgl"
)

// webgl2Backend is the view's WebGL 2 fallback: package webgl's backend on its own <canvas>'s context, with the canvas's context loss listeners.
type webgl2Backend struct {
	*webgl.Backend
	canvasListeners listeners
}

func (b *webgl2Backend) resize(width, height int)     { b.Resize(width, height) }
func (b *webgl2Backend) submit(frame driver.GPUFrame) { b.Submit(frame) }
func (b *webgl2Backend) prepareCapture()              { b.PrepareCapture() }

func (b *webgl2Backend) destroy() {
	b.canvasListeners.release()
	b.Destroy()
}

func (g *gpuView) initWebGL2() {
	if g.ctrl.State == webgl.StateDestroyed {
		return
	}
	gl := g.canvas.Call("getContext", "webgl2", webgl.ContextAttributes(g.ctrl.Config))
	if !gl.Truthy() {
		g.emitEvent(g.ctrl.MakeError(driver.GPUErrorUnsupported, "neither WebGPU nor WebGL 2 is available"))
		return
	}
	b := &webgl2Backend{Backend: webgl.New(gl, g.ctrl, g.emitEvent, webgl.Options{ResolveAssetURL: resourceURL})}

	// Wire WebGL 2 context loss and automatic restoration.
	b.canvasListeners.on(g.canvas, "webglcontextlost", func(e js.Value) {
		if g.ctrl.State == webgl.StateDestroyed {
			return
		}
		// preventDefault() is required by the WebGL spec so the browser fires webglcontextrestored.
		e.Call("preventDefault")
		if ev := b.ContextLost(); ev != nil {
			g.emitEvent(ev)
		}
	})
	b.canvasListeners.on(g.canvas, "webglcontextrestored", func(js.Value) {
		if g.ctrl.State == webgl.StateDestroyed {
			return
		}
		if ev := b.ContextRestored(); ev != nil {
			g.emitEvent(ev)
		}
	})

	g.backend = b
	if ev := b.MarkReady(); ev != nil {
		g.emitEvent(ev)
	}
}
