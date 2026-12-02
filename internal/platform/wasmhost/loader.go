//go:build js && wasm

// Package wasmhost reads the app's loader object in its JavaScript host.
package wasmhost

import (
	"os"
	"syscall/js"
)

// Field returns a field of the per-app loader object named by NSGO_WASM,
// or undefined when the host started the module without the loader.
func Field(name string) js.Value {
	if key := os.Getenv("NSGO_WASM"); key != "" {
		if app := js.Global().Get(key); app.Type() == js.TypeObject {
			return app.Get(name)
		}
	}
	return js.Undefined()
}
