//go:build js && wasm

package harmonyos

import (
	"syscall/js"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

// networkWatcher supplies the route ArkWeb reports for the page.
type networkWatcher struct{}

// WatchNetwork reads navigator.onLine and follows the page's online and offline events.
func (networkWatcher) WatchNetwork(changed func(driver.Network)) (driver.Network, func()) {
	return watchNetwork(js.Global(), changed)
}

// watchNetwork reads window's navigator, so a test supplies one.
func watchNetwork(window js.Value, changed func(driver.Network)) (driver.Network, func()) {
	navigator := window.Get("navigator")
	if !navigator.Truthy() || navigator.Get("onLine").Type() != js.TypeBoolean {
		return driver.Network{Online: true}, nil
	}
	read := func() driver.Network {
		return driver.Network{Online: navigator.Get("onLine").Bool()}
	}
	callback := js.FuncOf(func(js.Value, []js.Value) any {
		changed(read())
		return nil
	})
	window.Call("addEventListener", "online", callback)
	window.Call("addEventListener", "offline", callback)
	return read(), func() {
		window.Call("removeEventListener", "online", callback)
		window.Call("removeEventListener", "offline", callback)
		callback.Release()
	}
}
