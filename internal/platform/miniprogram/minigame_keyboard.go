//go:build js && wasm && nsgominigame

package miniprogram

import "github.com/nsgo-dev/nsgo/internal/driver"

// A mini game draws its text fields itself and has no input element: a field the user taps, or the app focuses, opens the host's keyboard (nsgoMP.showKeyboard, wx.showKeyboard's options), whose input, confirm and complete come back as the kbinput, kbconfirm and kbcomplete events, each with the keyboard's text. The field's state stays the mounter's (edited, field).

// tapField focuses a text field the user tapped and opens the keyboard on it.
func (gm *game) tapField(v *view) {
	if gm.m.focused != v {
		gm.m.field(v.id, driver.EventFocus, "")
	}
	gm.showKeyboard(v)
}

// focusChanged opens the keyboard on a field the app focused, or closes it as the app blurs it.
func (gm *game) focusChanged(v *view, focused bool) {
	if focused {
		gm.showKeyboard(v)
	} else if gm.field == v {
		gm.field = nil
		gm.bridge.Call("hideKeyboard")
	}
	gm.invalidate()
}

// showKeyboard opens the host's keyboard on v with its text and configuration.
func (gm *game) showKeyboard(v *view) {
	c := v.inputConfig
	if c == nil || v.inputDisabled || v.inputReadonly {
		return
	}
	confirm := "done"
	switch c.ReturnKey {
	case driver.ReturnKeyGo:
		confirm = "go"
	case driver.ReturnKeyNext:
		confirm = "next"
	case driver.ReturnKeySearch:
		confirm = "search"
	case driver.ReturnKeySend:
		confirm = "send"
	}
	opts := map[string]any{"defaultValue": v.value, "multiple": c.Multiline, "confirmType": confirm,
		"confirmHold": c.Submit() == driver.SubmitBehaviorSubmit}
	if v.maxLength > 0 {
		opts["maxLength"] = v.maxLength
	}
	gm.field = v
	gm.bridge.Call("showKeyboard", opts)
}

// keyboard handles the keyboard's kbinput, kbconfirm and kbcomplete with its text.
func (gm *game) keyboard(name, text string) {
	v := gm.field
	if v == nil || gm.m.view(v.id) != v {
		gm.field = nil
		return
	}
	switch name {
	case "kbinput":
		gm.m.edited(v.id, text)
	case "kbconfirm":
		gm.m.field(v.id, driver.EventSubmitEditing, text)
	case "kbcomplete":
		gm.field = nil
		gm.m.field(v.id, driver.EventBlur, "")
	}
	gm.invalidate()
}
