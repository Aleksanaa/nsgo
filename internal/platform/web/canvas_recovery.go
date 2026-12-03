//go:build js && wasm

package web

import (
	"syscall/js"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

// listenCanvasRecovery schedules a replay after the browser may have discarded
// the 2D backing buffers. Context restoration can arrive after a page is visible.
func (s *surface) listenCanvasRecovery(ls *listeners) {
	schedule := func(js.Value) {
		if !s.closed && s.doc.Get("visibilityState").String() == "visible" {
			s.canvasRecoveryPending = true
			s.startTicking()
		}
	}
	ls.on(s.doc, "visibilitychange", schedule)
	ls.on(js.Global(), "pageshow", func(e js.Value) {
		if e.Get("persisted").Truthy() {
			schedule(e)
		}
	})
	// A 2D context's restoration event does not bubble.
	ls.add(s.host, "contextrestored", true, func(e js.Value) {
		if e.Get("target").Get("tagName").String() == "CANVAS" {
			schedule(e)
		}
	})
}

// restoreCanvases replays mounted 2D canvases without rebuilding their views.
// The detached canvases they draw from may have lost their pixels too, so the
// replay makes its pixel images and offscreen drawings anew.
func (s *surface) restoreCanvases() {
	s.canvasFrames, s.canvasFramePixels = nil, 0
	for _, e := range s.offscreen {
		e.version = 0
	}
	ch := canvases.Load()
	for _, v := range s.views {
		if v == nil {
			continue
		}
		if v.kind == driver.KindCanvas && ch != nil {
			ch.paint(s, v)
		}
		if im := v.image; im != nil {
			for _, bitmap := range [2]*pixelCanvas{im.source.bitmap, im.placeholder.bitmap} {
				if bitmap != nil && bitmap.data.Truthy() {
					bitmap.ctx.Call("putImageData", bitmap.data, 0, 0)
				}
			}
		}
	}
}
