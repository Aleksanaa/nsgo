//go:build ios && !nsgowatch

package backend

import (
	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/engine"
	"github.com/nsgo-dev/nsgo/internal/platform/ios"
)

// RunKeyboard runs an iOS Custom Keyboard Extension.
func RunKeyboard(makeSession func(driver.KeyboardProxy) (engine.App, engine.HostOptions, driver.KeyboardSessionHandler), opts driver.KeyboardRuntimeOptions) error {
	return ios.RunKeyboard(makeSession, opts)
}

// StartKeyboardExtension runs mainFn until it calls nsgo.RunKeyboard and
// registers NSGoKeyboardController before NSExtensionMain starts.
func StartKeyboardExtension(mainFn func()) {
	ios.StartKeyboardExtension(mainFn)
}
