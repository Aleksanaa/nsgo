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

// current is the build's kind with the platform host.js reports.
func current() Container {
	c := Container{Kind: buildKind}
	if v := js.Global().Get("nsgoMP"); v.Type() == js.TypeObject {
		if h := v.Get("host"); h.Type() == js.TypeObject {
			c.Platform = Platform(str(h.Get("platform")))
		}
	}
	return c
}
