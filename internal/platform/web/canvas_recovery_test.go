//go:build js && wasm

package web

import (
	goimage "image"
	"image/color"
	"syscall/js"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

func TestCanvasRecovery(t *testing.T) {
	s, v := canvasZoomSurface(t)
	g := js.Global()
	var ls listeners
	s.listenCanvasRecovery(&ls)
	t.Cleanup(func() {
		ls.release()
		s.stopTicking()
		if !s.frame.IsUndefined() {
			s.frame.Release()
		}
		g.Get("Reflect").Call("deleteProperty", s.doc, "visibilityState")
	})

	pixels := goimage.NewRGBA(goimage.Rect(0, 0, 1, 1))
	pixels.SetRGBA(0, 0, color.RGBA{R: 255, A: 255})
	s.mount(&driver.MountBatch{Items: []driver.MountItem{
		{Kind: driver.ItemCreate, ID: 6, View: driver.KindImage},
		{Kind: driver.ItemFrame, ID: 6, Frame: driver.Bounds{Size: driver.Size{Width: 1, Height: 1}}},
		{Kind: driver.ItemImage, ID: 6, Payload: &driver.ImageConfig{Source: driver.ImageSource{Pixels: pixels}}},
		{Kind: driver.ItemInsert, ID: 6, Parent: 1},
		// A drawing of pixels draws them from a detached canvas the surface keeps.
		{Kind: driver.ItemCreate, ID: 7, View: driver.KindCanvas},
		{Kind: driver.ItemFrame, ID: 7, Frame: driver.Bounds{Size: driver.Size{Width: 1, Height: 1}}},
		{Kind: driver.ItemCanvas, ID: 7, Drawing: driver.NewDrawing(nil).DrawImageIn(driver.ImageSource{Pixels: pixels}, 0, 0, 1, 1)},
		{Kind: driver.ItemInsert, ID: 7, Parent: 1},
	}})
	bitmap := s.view(6).image.source.bitmap.el
	drawn := s.view(7).inner
	canvases := []js.Value{v.inner, bitmap, drawn}
	alpha := func(canvas js.Value) int {
		return canvas.Call("getContext", "2d").Call("getImageData", 0, 0, 1, 1).Get("data").Index(3).Int()
	}
	dispatch := func(target js.Value, name string) {
		target.Call("dispatchEvent", g.Get("Event").New(name))
	}
	visibility := func(state string) {
		g.Get("Object").Call("defineProperty", s.doc, "visibilityState", map[string]any{"value": state, "configurable": true})
	}
	visibility("hidden")
	dispatch(s.doc, "visibilitychange")
	if s.canvasRecoveryPending {
		t.Error("the hidden page scheduled a replay")
	}
	visibility("visible")
	for _, c := range canvases {
		if got := alpha(c); got != 255 {
			t.Fatalf("the original canvas pixel has alpha %d, want 255", got)
		}
	}
	for _, tc := range []struct {
		name    string
		restore func()
	}{
		{"visibility", func() {
			visibility("hidden")
			visibility("visible")
			dispatch(s.doc, "visibilitychange")
		}},
		{"back-forward cache", func() {
			g.Call("dispatchEvent", g.Get("PageTransitionEvent").New("pageshow", map[string]any{"persisted": true}))
		}},
		{"context restored", func() {
			dispatch(bitmap, "contextrestored")
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			for _, f := range s.canvasFrames {
				c := f.image.img
				c.Set("width", c.Get("width"))
			}
			for _, c := range canvases {
				// Reset the backing store without updating the drawing or image.
				c.Set("width", c.Get("width"))
				if got := alpha(c); got != 0 {
					t.Fatalf("the cleared canvas pixel has alpha %d, want 0", got)
				}
			}
			tc.restore()
			for deadline := time.Now().Add(5 * time.Second); ; time.Sleep(5 * time.Millisecond) {
				drawingAlpha, imageAlpha, drawnAlpha := alpha(v.inner), alpha(bitmap), alpha(drawn)
				if drawingAlpha == 255 && imageAlpha == 255 && drawnAlpha == 255 {
					break
				}
				if time.Now().After(deadline) {
					t.Fatalf("the canvas, pixel image and drawn pixels have alpha %d, %d and %d after resuming, want 255 each", drawingAlpha, imageAlpha, drawnAlpha)
				}
			}
		})
	}
}
