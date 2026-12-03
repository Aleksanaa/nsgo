package miniprogram

import "github.com/nsgo-dev/nsgo/internal/driver"

// A mini game draws its text fields itself and has no input element: a field the user taps, or the app focuses, opens the host's keyboard (wx.showKeyboard, which shows the text being edited in an input bar of its own above the keyboard), and the keyboard's input, confirm and complete (wx.onKeyboardInput, onKeyboardConfirm, onKeyboardComplete) come back with the keyboard's whole text. The field's state stays the mounter's: an input is the user's edit (mounter.edited), a confirm submits as the field's submit behavior says, and the keyboard closing blurs the field. Text the app sets while the keyboard is open goes to it with wx.updateKeyboard. The keyboard is plain Go over call, so tests run it with a recording.

// keyboardMaxLength is the length a field with no limit of its own gives the host's keyboard, which takes a number: WeChat's showKeyboard requires maxLength.
const keyboardMaxLength = 1 << 16

// fieldKeyboard is the host's keyboard over a mounter's text fields.
type fieldKeyboard struct {
	m *mounter
	// call calls the runtime's showKeyboard, updateKeyboard or hideKeyboard, with opts unless nil.
	call func(method string, opts map[string]any)
	// field is the text field the keyboard is open on, and shown the text the keyboard shows.
	field *view
	shown string
}

// tap focuses a text field the user tapped, blurring the one focused before, and opens the keyboard on it.
func (k *fieldKeyboard) tap(v *view) {
	if old := k.m.focused; old != v {
		if old != nil {
			k.m.field(old.id, driver.EventBlur, "")
		}
		k.m.field(v.id, driver.EventFocus, "")
	}
	k.show(v)
}

// focusChanged opens the keyboard on a field the app focused, or closes it as the app blurs the field it is open on.
func (k *fieldKeyboard) focusChanged(v *view, focused bool) {
	if focused {
		k.show(v)
	} else if k.field == v {
		k.field = nil
		k.call("hideKeyboard", nil)
	}
}

// show opens the keyboard on v with its text and configuration; a field the user cannot edit opens none.
func (k *fieldKeyboard) show(v *view) {
	if v.inputConfig == nil || v.inputDisabled || v.inputReadonly {
		return
	}
	k.field, k.shown = v, v.value
	k.call("showKeyboard", keyboardOptions(v))
}

// event handles the keyboard's kbinput, kbconfirm and kbcomplete with its text.
func (k *fieldKeyboard) event(name, text string) {
	v := k.field
	if v == nil || k.m.view(v.id) != v {
		k.field = nil
		return
	}
	switch name {
	case "kbinput":
		k.edit(v, text)
	case "kbconfirm":
		k.edit(v, text)
		// A multiline field the return key adds lines to has its keyboard's confirm button close the keyboard, as a done button does, without submitting.
		if v.inputConfig.Submit() != driver.SubmitBehaviorNewline {
			k.m.field(v.id, driver.EventSubmitEditing, v.value)
		}
	case "kbcomplete":
		// The text is not taken: it may be from before the app set the field's text, which the closing keyboard was not told.
		k.field = nil
		if k.m.focused == v {
			k.m.field(v.id, driver.EventBlur, "")
		}
	}
}

// edit takes the keyboard's text as the user's edit of v.
func (k *fieldKeyboard) edit(v *view, text string) {
	k.shown = text
	if text != v.value {
		k.m.edited(v.id, text)
	}
}

// sync brings the keyboard up to date after the mounter applied the app's changes: the text the app set on its field, or the field gone, which closes it.
func (k *fieldKeyboard) sync() {
	v := k.field
	switch {
	case v == nil:
	case k.m.view(v.id) != v:
		k.field = nil
		k.call("hideKeyboard", nil)
	case v.value != k.shown:
		k.shown = v.value
		k.call("updateKeyboard", map[string]any{"value": v.value})
	}
}

// dismiss closes the keyboard and blurs the field it is open on (core.Scope.DismissKeyboard).
func (k *fieldKeyboard) dismiss() {
	if v := k.field; v != nil {
		k.field = nil
		if k.m.focused == v {
			k.m.field(v.id, driver.EventBlur, "")
		}
	}
	k.call("hideKeyboard", nil)
}

// keyboardOptions are wx.showKeyboard's options for v: its text, its lines, its return key's label, whether confirming keeps the keyboard open (a field that submits and keeps the focus), its length limit and a number pad for numbers.
func keyboardOptions(v *view) map[string]any {
	c := v.inputConfig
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
	kind := "text"
	if c.KeyboardType == driver.KeyboardNumber || c.KeyboardType == driver.KeyboardPhone {
		kind = "number"
	}
	limit := keyboardMaxLength
	if v.maxLength > 0 {
		limit = v.maxLength
	}
	return map[string]any{"defaultValue": v.value, "multiple": c.Multiline, "confirmType": confirm,
		"confirmHold": c.Submit() == driver.SubmitBehaviorSubmit, "maxLength": limit, "keyboardType": kind}
}
