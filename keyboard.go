package nsgo

import (
	"errors"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/internal/backend"
	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/engine"
	"github.com/nsgo-dev/nsgo/keyboard"
)

// RunKeyboard runs a system-level keyboard extension or input method (IME)
// constructed by factory on the current platform.
//
// On iOS, RunKeyboard registers NSGoKeyboardController (UIInputViewController)
// inside the Keyboard.appex extension process. On macOS, it starts an
// InputMethodKit server (IMKServer) and enters the AppKit run loop. On Linux,
// it connects to the IBus daemon over D-Bus and enters the GTK 4 main loop.
//
// On unsupported targets (Windows, Android, HarmonyOS, Web, tvOS, watchOS and
// terminal builds), RunKeyboard returns keyboard.ErrUnsupported.
func RunKeyboard(factory keyboard.Factory, opts ...keyboard.Option) error {
	if factory == nil {
		return errors.New("keyboard: nil factory")
	}
	rtOpts, ok := driver.ResolveKeyboardOptions(opts)
	if !ok {
		return errors.New("keyboard: option resolver unavailable")
	}
	if rtOpts.Appearance == core.AppearanceSystem {
		rtOpts.Appearance = startAppearance()
	}
	makeSession := func(proxy driver.KeyboardProxy) (engine.App, engine.HostOptions, driver.KeyboardSessionHandler) {
		res, _ := driver.BindKeyboardSessionWithOptions(factory, proxy, rtOpts)
		var app engine.App
		if viewFn, ok := res.View.(func(*core.Scope) core.Node); ok && viewFn != nil {
			app = viewFn
		}
		host := engine.HostOptions{
			DataDir:  rtOpts.DataDir,
			OnError:  rtOpts.OnError,
			Channel:  core.NewHost(),
			Settings: &engine.HostSettings{},
		}
		return app, host, res.Handler
	}
	return backend.RunKeyboard(makeSession, rtOpts)
}
