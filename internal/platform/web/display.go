//go:build js && wasm

package web

import (
	"math"
	"slices"
	"syscall/js"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

func (s *surface) displaySnapshot() ([]driver.DisplayInfo, string) {
	screen := js.Global().Get("screen")
	if !screen.Truthy() || screen.Get("width").Type() != js.TypeNumber || screen.Get("height").Type() != js.TypeNumber {
		return nil, ""
	}
	frame := driver.Bounds{Size: driver.Size{Width: driver.Points(screen.Get("width").Float()), Height: driver.Points(screen.Get("height").Float())}}
	visible := frame
	if width, height := screen.Get("availWidth"), screen.Get("availHeight"); width.Type() == js.TypeNumber && height.Type() == js.TypeNumber {
		visible.Size = driver.Size{Width: driver.Points(width.Float()), Height: driver.Points(height.Float())}
	}
	const id = "screen"
	rate := s.watch.refreshRate
	return []driver.DisplayInfo{{ID: id, Frame: frame, VisibleFrame: visible, Main: true,
		Scale: float32(js.Global().Get("devicePixelRatio").Float()), RefreshRate: rate, RefreshRateEstimated: rate > 0}}, id
}

// measureDisplayRate samples a short run of visible browser frames. Idle
// pages need no continuous frame clock to report an estimate.
func (s *surface) measureDisplayRate() {
	w := &s.watch
	if s.closed || w.measuringDisplay || s.doc.Get("visibilityState").String() != "visible" {
		return
	}
	w.measuringDisplay = true
	const intervals = 12
	samples := make([]float64, 0, intervals)
	last, frames := 0.0, 0
	w.displayFrameFn = js.FuncOf(func(_ js.Value, args []js.Value) any {
		w.displayFrameID = js.Undefined()
		if s.closed {
			s.stopDisplayRate()
			return nil
		}
		visible := s.doc.Get("visibilityState").String() == "visible"
		if visible {
			now := args[0].Float()
			if delta := now - last; frames > 0 && delta > 0 && delta <= 100 {
				samples = append(samples, delta)
			}
			last, frames = now, frames+1
			if len(samples) < intervals && frames < intervals*2 {
				w.displayFrameID = js.Global().Call("requestAnimationFrame", w.displayFrameFn)
				return nil
			}
		}
		s.stopDisplayRate()
		if visible && len(samples) >= 4 {
			slices.Sort(samples)
			w.refreshRate = math.Round(1000 / samples[len(samples)/2])
			s.updateEnv()
		}
		return nil
	})
	w.displayFrameID = js.Global().Call("requestAnimationFrame", w.displayFrameFn)
}

func (s *surface) stopDisplayRate() {
	w := &s.watch
	if w.displayFrameID.Truthy() && js.Global().Get("cancelAnimationFrame").Type() == js.TypeFunction {
		js.Global().Call("cancelAnimationFrame", w.displayFrameID)
	}
	w.displayFrameID = js.Undefined()
	if !w.displayFrameFn.IsUndefined() {
		w.displayFrameFn.Release()
		w.displayFrameFn = js.Func{}
	}
	w.measuringDisplay = false
}
