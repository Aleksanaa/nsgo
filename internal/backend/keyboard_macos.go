//go:build darwin && !ios && !nsgotui && !nsgoandroidhost

package backend

import (
	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/engine"
	"github.com/nsgo-dev/nsgo/internal/platform/macos"
)

// RunKeyboard runs a macOS InputMethodKit input method.
func RunKeyboard(makeSession func(driver.KeyboardProxy) (engine.App, engine.HostOptions, driver.KeyboardSessionHandler), opts driver.KeyboardRuntimeOptions) error {
	return macos.RunKeyboard(makeSession, opts)
}
