//go:build js && wasm

package web

import "syscall/js"

// pageStyle installs shared rules once for the lifetime of the document, even
// when multiple independently loaded applications use them.
func pageStyle(doc js.Value, name, css string) {
	key := "__nsgoStyle_" + name
	if doc.Get(key).IsUndefined() {
		newStyleSheet(doc, name, css)
		doc.Set(key, true)
	}
}

// newStyleSheet installs a sheet without creating an inline <style> on
// browsers with constructable stylesheets. Older browsers can still use a
// style element if the document's policy allows it.
func newStyleSheet(doc js.Value, name, css string) js.Value {
	if sheet := constructStyleSheet(doc, css); sheet.Truthy() {
		return sheet
	}
	el := doc.Call("createElement", "style")
	el.Set("id", name)
	el.Set("textContent", css)
	doc.Get("head").Call("appendChild", el)
	if sheet := el.Get("sheet"); sheet.Truthy() && sheet.Get("insertRule").Type() == js.TypeFunction {
		return sheet
	}
	el.Call("remove")
	js.Global().Get("console").Call("warn", "nsgo: stylesheet "+name+" is unavailable (no CSSOM access)")
	return js.Undefined()
}

func constructStyleSheet(doc js.Value, css string) (sheet js.Value) {
	adopted := doc.Get("adoptedStyleSheets")
	if !adopted.Truthy() {
		return js.Undefined()
	}
	ctor := doc.Get("defaultView").Get("CSSStyleSheet")
	if ctor.Type() != js.TypeFunction {
		return js.Undefined()
	}
	proto := ctor.Get("prototype")
	if proto.Get("replaceSync").Type() != js.TypeFunction || proto.Get("insertRule").Type() != js.TypeFunction {
		return js.Undefined()
	}
	// A browser can expose the interface without allowing construction or
	// adoption. Call through Reflect so a throwing setter can be caught too.
	defer func() {
		if failure := recover(); failure != nil {
			if _, ok := failure.(js.Error); !ok {
				panic(failure)
			}
			sheet = js.Undefined()
		}
	}()
	sheet = ctor.New()
	if css != "" {
		sheet.Call("replaceSync", css)
	}
	// Assign the array rather than mutating it: older implementations expose a frozen array.
	if !js.Global().Get("Reflect").Call("set", doc, "adoptedStyleSheets", adopted.Call("concat", sheet)).Bool() {
		return js.Undefined()
	}
	return sheet
}

// removeStyleSheet removes only the owned sheet, leaving the host's and other
// surfaces' sheets in place.
func removeStyleSheet(doc, sheet js.Value) {
	if !sheet.Truthy() {
		return
	}
	if el := sheet.Get("ownerNode"); el.Truthy() {
		el.Call("remove")
		return
	}
	adopted := doc.Get("adoptedStyleSheets")
	if i := adopted.Call("indexOf", sheet).Int(); i >= 0 {
		remaining := adopted.Call("slice")
		remaining.Call("splice", i, 1)
		doc.Set("adoptedStyleSheets", remaining)
	}
}
