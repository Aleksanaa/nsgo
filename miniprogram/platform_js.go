//go:build js && wasm && nsgominiprogram

package miniprogram

import "syscall/js"

// platformHost is the runtime's nsgoMP.host, which host.js makes for the mini program or mini game.
func platformHost() host {
	v := js.Global().Get("nsgoMP")
	if v.Type() != js.TypeObject {
		return nil
	}
	if v = v.Get("host"); v.Type() != js.TypeObject {
		return nil
	}
	return jsHost{v}
}
