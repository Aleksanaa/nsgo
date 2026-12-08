//go:build linux && !android && !nsgotui && !nsgoandroidhost

package backend

import (
	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/engine"
	"github.com/nsgo-dev/nsgo/internal/platform/linux"
)

// RunKeyboard runs a Linux IBus input method engine.
func RunKeyboard(makeSession func(driver.KeyboardProxy) (engine.App, engine.HostOptions, driver.KeyboardSessionHandler), opts driver.KeyboardRuntimeOptions) error {
	return linux.RunKeyboard(makeSession, opts)
}
