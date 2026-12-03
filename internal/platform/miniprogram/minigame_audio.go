//go:build js && wasm && nsgominigame

package miniprogram

import "github.com/nsgo-dev/nsgo/internal/driver"

// Audio in a mini game is routed here, ahead of the mini program's services (game.service): driver.ItemAudio's sounds through the host's WebAudioContext and its players through InnerAudioContext. Nothing is routed yet: the environment reports no audio (Env.CanPlayAudio false), so core sends no ItemAudio, and audio takes no item.

// audio carries out it when it is audio, reporting whether it did.
func (gm *game) audio(*driver.MountItem) bool { return false }

// service carries out an item no view shows: audio first, then what a mini program does.
func (gm *game) service(it *driver.MountItem) {
	if gm.audio(it) {
		return
	}
	gm.surface.service(it)
}
