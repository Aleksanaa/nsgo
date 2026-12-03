//go:build js && wasm && nsgominigame

package miniprogram

import "github.com/nsgo-dev/nsgo/internal/driver"

// A mini game's text fields take their text from the host's keyboard (keyboard.go), over the runtime's nsgoMP.showKeyboard, updateKeyboard and hideKeyboard; its kbinput, kbconfirm and kbcomplete events come back to keyboard.

// newKeyboard is the game's keyboard over its mounter and bridge. The keyboard is driven with mu held, and a host may answer showKeyboard or hideKeyboard by calling its onKeyboardInput, onKeyboardComplete... handlers at once, which reach game.event and take mu: the calls are made once mu is released.
func (gm *game) newKeyboard() fieldKeyboard {
	return fieldKeyboard{m: gm.m, call: func(method string, opts map[string]any) {
		gm.afterUnlock(func() {
			if opts == nil {
				gm.bridge.Call(method)
				return
			}
			gm.bridge.Call(method, opts)
		})
	}}
}

// tapField focuses a text field the user tapped and opens the keyboard on it.
func (gm *game) tapField(v *view) {
	gm.kb.tap(v)
	gm.invalidate()
}

// focusChanged opens the keyboard on a field the app focused, or closes it as the app blurs it.
func (gm *game) focusChanged(v *view, focused bool) {
	gm.kb.focusChanged(v, focused)
	gm.invalidate()
}

// keyboard handles the keyboard's kbinput, kbconfirm and kbcomplete with its text.
func (gm *game) keyboard(name, text string) {
	gm.kb.event(name, text)
	gm.invalidate()
}

// syncKeyboard tells the keyboard what the app changed on its field.
func (gm *game) syncKeyboard() { gm.kb.sync() }

// keyboardService carries out ItemDismissKeyboard, reporting whether it did.
func (gm *game) keyboardService(it *driver.MountItem) bool {
	if it.Kind != driver.ItemDismissKeyboard {
		return false
	}
	gm.kb.dismiss()
	gm.invalidate()
	return true
}
