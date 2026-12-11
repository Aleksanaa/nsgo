//go:build js && wasm

// Package wasmhost reads the app's loader object in its JavaScript host.
package wasmhost

import (
	"os"
	"syscall/js"
)

// Configured reports whether the host started the module with an NSGO_WASM
// loader key in its environment.
func Configured() bool {
	return os.Getenv("NSGO_WASM") != ""
}

// Object returns the per-app loader object named by NSGO_WASM,
// or undefined when the host started the module without the loader.
func Object() js.Value {
	if key := os.Getenv("NSGO_WASM"); key != "" {
		if app := js.Global().Get(key); app.Type() == js.TypeObject {
			return app
		}
	}
	return js.Undefined()
}

// Field returns a field of the per-app loader object named by NSGO_WASM,
// or undefined when the host started the module without the loader.
func Field(name string) js.Value {
	if app := Object(); app.Type() == js.TypeObject {
		return app.Get(name)
	}
	return js.Undefined()
}
