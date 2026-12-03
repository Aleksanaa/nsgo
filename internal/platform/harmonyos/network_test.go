//go:build js && wasm

package harmonyos

import (
	"slices"
	"syscall/js"
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

func TestHarmonyNetworkFollowsNavigator(t *testing.T) {
	window := js.Global().Get("Object").New()
	navigator := js.Global().Get("Object").New()
	navigator.Set("onLine", true)
	window.Set("navigator", navigator)
	var listeners []js.Value
	add := js.FuncOf(func(_ js.Value, args []js.Value) any {
		listeners = append(listeners, args[1])
		return nil
	})
	defer add.Release()
	remove := js.FuncOf(func(_ js.Value, args []js.Value) any {
		for i, listener := range listeners {
			if listener.Equal(args[1]) {
				listeners = append(listeners[:i], listeners[i+1:]...)
				break
			}
		}
		return nil
	})
	defer remove.Release()
	window.Set("addEventListener", add)
	window.Set("removeEventListener", remove)

	var states []driver.Network
	initial, stop := watchNetwork(window, func(state driver.Network) { states = append(states, state) })
	online := driver.Network{Online: true}
	if initial != online || len(listeners) != 2 {
		stop()
		t.Fatalf("initial = %+v, listeners = %d", initial, len(listeners))
	}
	// The page dispatches one event at a time, so one of the two entries fires.
	navigator.Set("onLine", false)
	listeners[0].Invoke()
	navigator.Set("onLine", true)
	listeners[0].Invoke()
	stop()
	if want := []driver.Network{{}, online}; !slices.Equal(states, want) {
		t.Fatalf("changes = %+v, want %+v", states, want)
	}
	if len(listeners) != 0 {
		t.Fatalf("%d listeners remain after stop", len(listeners))
	}
}

func TestHarmonyNetworkFallsBackWithoutNavigator(t *testing.T) {
	window := js.Global().Get("Object").New()
	fallback := driver.Network{Online: true}
	if initial, stop := watchNetwork(window, func(driver.Network) {}); initial != fallback || stop != nil {
		t.Fatalf("missing navigator: initial = %+v, stop is nil = %v", initial, stop == nil)
	}
	window.Set("navigator", js.Global().Get("Object").New())
	if initial, stop := watchNetwork(window, func(driver.Network) {}); initial != fallback || stop != nil {
		t.Fatalf("missing onLine: initial = %+v, stop is nil = %v", initial, stop == nil)
	}
}
