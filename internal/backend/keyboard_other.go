//go:build !((darwin && !ios && !nsgotui && !nsgoandroidhost) || (ios && !nsgowatch) || (linux && !android && !nsgotui && !nsgoandroidhost))

package backend

import (
	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/engine"
)

// RunKeyboard reports ErrKeyboardUnsupported on targets without system
// keyboard extension support.
func RunKeyboard(func(driver.KeyboardProxy) (engine.App, engine.HostOptions, driver.KeyboardSessionHandler), driver.KeyboardRuntimeOptions) error {
	return driver.ErrKeyboardUnsupported
}
