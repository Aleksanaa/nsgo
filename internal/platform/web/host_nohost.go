//go:build js && wasm && nsgo_nohost

package web

import (
	"log"
	"syscall/js"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/engine"
)

// connectHost applies the page host's appearance, locale and fontScale settings
// using the browser's native JSON.parse in release builds where the app never
// calls HostParams, OnHostEvent, CallHost or PostHost (nsgo_nohost), leaving
// Go's reflection-based encoding/json unlinked.
func connectHost(global string, apply func(engine.HostEnvironment), onUnmount func()) (engine.HostOptions, func()) {
	if global == "" {
		return engine.HostOptions{}, nil
	}
	bridge := js.Global().Get(global)
	if bridge.Type() != js.TypeObject {
		log.Printf("nsgo: the page names a host bridge, %s, it does not have", global)
		return engine.HostOptions{}, nil
	}
	settings := &engine.HostSettings{}
	if e := bridge.Get("environment"); e.Type() == js.TypeString {
		settings.Environment = hostEnvironmentJS(e.String())
		apply(settings.Environment)
	}
	setEnvFn := js.FuncOf(func(_ js.Value, args []js.Value) any {
		if len(args) > 0 {
			env := hostEnvironmentJS(args[0].String())
			settings.SetEnvironment(env)
			apply(env)
		}
		return nil
	})
	bridge.Set("setEnvironment", setEnvFn)
	var unmountFn js.Func
	if onUnmount != nil {
		unmountFn = js.FuncOf(func(js.Value, []js.Value) any {
			onUnmount()
			return nil
		})
		bridge.Set("unmount", unmountFn)
	}
	closed := false
	cleanup := func() {
		if closed {
			return
		}
		closed = true
		if bridge.Truthy() && bridge.Get("setEnvironment").Equal(setEnvFn.Value) {
			bridge.Set("setEnvironment", js.Null())
		}
		setEnvFn.Release()
		if !unmountFn.IsUndefined() {
			if bridge.Truthy() && bridge.Get("unmount").Equal(unmountFn.Value) {
				bridge.Set("unmount", js.Null())
			}
			unmountFn.Release()
		}
	}
	return engine.HostOptions{Settings: settings}, cleanup
}

func hostEnvironmentJS(data string) engine.HostEnvironment {
	parsed := js.Global().Get("JSON").Call("parse", data)
	if parsed.Type() != js.TypeObject || parsed.IsNull() {
		return engine.HostEnvironment{}
	}
	var env engine.HostEnvironment
	if loc := parsed.Get("locale"); loc.Type() == js.TypeString {
		env.Locale = loc.String()
	}
	if fs := parsed.Get("fontScale"); fs.Type() == js.TypeNumber {
		env.FontScale = float32(fs.Float())
	}
	if app := parsed.Get("appearance"); app.Type() == js.TypeString {
		switch app.String() {
		case "light":
			env.Appearance = driver.AppearanceLight
		case "dark":
			env.Appearance = driver.AppearanceDark
		}
	}
	return env
}
