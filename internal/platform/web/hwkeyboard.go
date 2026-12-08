package web

import "github.com/nsgo-dev/nsgo/internal/driver"

// virtualKeyboardHeightThreshold is the visual-viewport bottom inset above
// which a full software keyboard is considered visible, distinct from an
// iPadOS shortcut bar shown while a physical keyboard is attached.
const virtualKeyboardHeightThreshold driver.Points = 120

// isHardwareKeyDown reports whether a browser keydown event came from a
// physical keyboard rather than a virtual (on-screen) keyboard or IME
// composition. Virtual keyboards on iOS Safari and Android Chrome leave
// KeyboardEvent.code empty or emit Unidentified/Process keys.
func isHardwareKeyDown(key, code string, isComposing bool, keyboardHeight driver.Points) bool {
	if isComposing || code == "" || key == "" || key == "Unidentified" || key == "Process" {
		return false
	}
	if keyboardHeight > virtualKeyboardHeightThreshold {
		return false
	}
	return true
}

// webHardwareKeyboard reports whether the browser should expose a connected
// hardware keyboard: true when navigator.keyboard is available or after a
// non-virtual keydown has been observed.
func webHardwareKeyboard(hasNavigatorKeyboard, sawHardwareKey bool) bool {
	return hasNavigatorKeyboard || sawHardwareKey
}
