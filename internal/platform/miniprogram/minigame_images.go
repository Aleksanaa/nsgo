//go:build js && wasm && nsgominigame

package miniprogram

import (
	"time"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

// imageInfo answers ItemImageInfo (core.Scope.ImageSize, PrefetchImage) in a mini game, whose API has no getImageInfo for the mini program's answer to call: the image loads as the screen draws it, through the canvas's createImage into the canvas image cache, after the subpackage holding an asset: path, and the views that show it next draw it from there. A failed load answers with the subpackage's or the host's error. An image that failed earlier loads again at once, its subpackage too, whatever its draws' backoff says: the request is the app asking again, as a Retry button does, and the web backend loads again on every request.
func (gm *game) imageInfo(it *driver.MountItem) {
	count := it.Count
	answer := func(ev driver.Event) {
		ev.Kind, ev.Count = driver.EventImageInfo, count
		gm.dispatch(ev)
	}
	var src driver.ImageSource
	if it.Image() != nil {
		src = it.Image().Source
	}
	switch {
	case src.Pixels != nil:
		answer(driver.Event{Size: driver.Size{Width: driver.Points(src.Pixels.Rect.Dx()), Height: driver.Points(src.Pixels.Rect.Dy())}})
		return
	case src.Offscreen != nil || (src.URI == "" && len(src.Data) == 0):
		answer(driver.Event{Text: "miniprogram: the image source has nothing to load"})
		return
	}
	reply := func(im *canvasImage) {
		if im.loaded {
			answer(driver.Event{Size: driver.Size{Width: driver.Points(im.img.Get("width").Float()), Height: driver.Points(im.img.Get("height").Float())}})
			return
		}
		text := "miniprogram: the image did not load"
		if im.err != nil {
			text = im.err.Error()
		}
		answer(driver.Event{Text: text})
	}
	if cached, ok := gm.images.peek(src.Key()); ok && cached.failed {
		cached.retryAt = time.Time{}
	}
	im := gm.canvasImage(src, 0)
	if im.loaded || im.failed {
		reply(im)
		return
	}
	im.waiters = append(im.waiters, reply)
}
