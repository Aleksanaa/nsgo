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
func connectHost(global string, apply func(engine.HostEnvironment)) engine.HostOptions {
	if global == "" {
		return engine.HostOptions{}
	}
	bridge := js.Global().Get(global)
	if bridge.Type() != js.TypeObject {
		log.Printf("nsgo: the page names a host bridge, %s, it does not have", global)
		return engine.HostOptions{}
	}
	settings := &engine.HostSettings{}
	if e := bridge.Get("environment"); e.Type() == js.TypeString {
		settings.Environment = hostEnvironmentJS(e.String())
		apply(settings.Environment)
	}
	bridge.Set("setEnvironment", js.FuncOf(func(_ js.Value, args []js.Value) any {
		if len(args) > 0 {
			env := hostEnvironmentJS(args[0].String())
			settings.SetEnvironment(env)
			apply(env)
		}
		return nil
	}))
	return engine.HostOptions{Settings: settings}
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
