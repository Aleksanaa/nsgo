//go:build windows

package windows

import (
	"encoding/json"
	"log"
	"unsafe"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

// sendInput delivers trusted user input to the WebView2 page: pointer input through ICoreWebView2CompositionController::SendMouseInput, or WebView2's DevTools Input.dispatchMouseEvent when it holds Alt or the Windows key, and keys and text through its Input.dispatchKeyEvent, taking keyboard focus first as a real click does.
func (wv *webView) sendInput(in driver.WebInput) {
	if wv.closed || wv.failed || wv.comp == nil || wv.web == nil {
		return
	}
	wv.takeFocus()
	switch in.Kind {
	case driver.WebInputClick, driver.WebInputMove, driver.WebInputDown, driver.WebInputUp, driver.WebInputWheel:
		calls, ok := webNativeMouseEvents(in)
		if !ok {
			for _, ev := range webMouseEventsForInput(in) {
				params, err := json.Marshal(ev)
				if err != nil {
					continue
				}
				wv.devTools("Input.dispatchMouseEvent", string(params), "send pointer input", func(string, error) {})
			}
			return
		}
		scale := float64(wv.raster)
		if scale <= 0 {
			scale = wv.w.scale
		}
		x, y := webClickPoint(in.Point, scale, wv.zoomFactor())
		for _, c := range calls {
			wv.sendSyntheticMouse(c.kind, c.keys, c.data, x, y)
		}
	case driver.WebInputText, driver.WebInputKey:
		events := webKeyEventsForInput(in)
		if in.Kind == driver.WebInputKey && events == nil {
			log.Printf("nsgo: Windows web views have no key %q", in.Key)
		}
		for _, ev := range events {
			params, err := json.Marshal(ev)
			if err != nil {
				continue
			}
			wv.devTools("Input.dispatchKeyEvent", string(params), "send key input", func(string, error) {})
		}
	}
}

func (wv *webView) zoomFactor() float64 {
	if wv.controller == nil {
		return 1
	}
	var zoom float64
	if failed(wv.controller.call(controllerGetZoomFactor, uintptr(unsafe.Pointer(&zoom)))) || zoom <= 0 {
		return 1
	}
	return zoom
}

func (wv *webView) sendSyntheticMouse(kind, keys, data uintptr, x, y int32) {
	if wv.comp == nil {
		return
	}
	args := append([]uintptr{kind, keys, data}, pointArgs(x, y)...)
	wv.comp.call(compSendMouseInput, args...)
}
