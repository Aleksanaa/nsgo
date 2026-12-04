---
title: Input
description: The platform's text field, controlled or not, with focus and the software keyboard.
group: Components
order: 53
---

`ui.Input` is the platform's text field in `ui`'s look, one line unless `Multiline`. It has `base.Input`'s fields, as every styled field does; `ui.Field` is the same field with no size of its own, in a rim that does not follow the pointer or the focus; `core.Transparent` in its `Background` and `core.Zero` in its `BorderWidth` turn the box off, for text that reads as plain text but edits.

```go preview=input/basic
name := core.NewSignal(cx, "")
ui.Input{
	Value:       name.Get,
	OnChange:    name.Set,
	Placeholder: "Your name",
	TestID:      "name",
}
```

## Controlled and uncontrolled

With `Value`, the field is controlled: the app holds the value and updates it in `OnChange`. With `DefaultValue`, the field keeps its own. A controlled field can be cleared by setting its value to `""`.

```go preview=input/submit
draft := core.NewSignal(cx, "")
ui.Input{Value: draft.Get, OnChange: draft.Set, Placeholder: "New task",
	OnSubmit: func(string) { add(); draft.Set("") }}
```

## Fields

`Multiline` wraps, starts three lines tall and grows with its text unless its style sets `Height` or `MinHeight`. `Masked` hides the characters, `Readonly` stops edits while the text still selects and copies, `Disabled` turns the field off, and `MaxLength` caps the UTF-16 units the user enters. `Placeholder` can be a function with `PlaceholderFunc`.

```go
ui.Input{Masked: true, Value: password.Get, OnChange: password.Set,
	AutoComplete: core.AutoCompletePassword}
```

`KeyboardType` picks a software keyboard (`KeyboardEmail`, `KeyboardNumber`, `KeyboardURL` and the rest), `ReturnKeyType` labels its return key, and `SubmitBehavior` says whether Return submits or breaks a multiline line. `AutoCapitalize`, `NoAutoCorrect` and `AutoComplete` tune the system's help.

`InputSource` selects a keyboard input source while the field has the focus and restores the user's as it loses it, unless `KeepInputSource`: `"com.apple.keylayout.ABC"` keeps a field for codes or commands in English on macOS. The ID is the platform's, a keyboard layout ID such as `"00000409"` on Windows and a Fcitx 5 or IBus input method on Linux; a source that is not enabled, phones and the web change nothing.

```go
ui.Input{Placeholder: "Bundle ID", InputSource: "com.apple.keylayout.ABC"}
```

`Style` merges over the field's look, and `StyleFunc` over that: what they set, such as the height, the padding, the font or a color, replaces `ui`'s, and the rest stays. The rim darkens under the pointer and takes the accent while focused as long as neither sets `BorderColor` or `Hover`. A zero `Padding` leaves `ui`'s; `core.Zero`, a length that is set, takes it away (`Padding: core.All(core.Zero)`).

```go
ui.Input{Placeholder: "Filter", Style: core.Style{Height: core.Pt(ui.SizeSmall.Height()), FontSize: 12}}
ui.Field{DefaultValue: "Untitled", Style: core.Style{FontSize: 24, FontWeight: ui.Bold,
	Background: core.Transparent, BorderWidth: core.Zero}}
```

## Focus and events

`Ref` focuses and blurs the field. `OnFocus` and `OnBlur` follow the focus, `OnSelectionChange` and `OnCaretMove` the selection and the caret, `OnKeyPress` each typed key, `OnPaste` what is pasted and `OnCompositionChange` an input method composing.

```go
email := &core.Ref{}
ui.Input{Ref: email, Placeholder: "you@example.com"}
email.Focus()
```

The software keyboard covers the bottom of a phone. Put `core.EnvKeyboard` on the bottom padding or margin of the content so it stays above the keyboard; the move animates with it. `cx.DismissKeyboard()` closes the keyboard, and `cx.Env().KeyboardHeight()` reads its height.

## Validation

The app owns the rules. A signal holds the error, `OnBlur` or `OnSubmit` sets it, and a message under the field shows it ([Forms](../forms.md#validation)).

```go preview=input/validation
err := core.NewSignal(cx, "")
core.View{Style: core.Style{Gap: 4}, Children: []core.Node{
	ui.Input{Value: email.Get, OnChange: email.Set, Label: "Email",
		OnSubmit: func(string) {
			if !strings.Contains(email.Get(), "@") {
				err.Set("Enter an email address.")
			} else {
				err.Set("")
			}
		}},
	ui.Textf(err.Get, 12, ui.Regular, colors.Danger),
}}
```

## Accessibility

The field reports `RoleTextField`, or `RoleSearchField` for a search box when its `Role` says so, and reads its `Label`; `Placeholder` is not a label, so give a field with no visible label a `Label`. `Readonly` and `Disabled` are reported, and `OnSubmit` is the keyboard's action. Single-line, masked and multiline fields expose the current `Placeholder` as the native accessibility placeholder or hint on macOS, iOS and Linux, updating and clearing without a second focus stop for a multiline field's drawn placeholder label.

## Platform

iOS, Android, Windows and Linux use their native fields; the web uses an `<input>` or `<textarea>`. The software keyboard, autofill, input methods and text direction are the platform's. Focus and typing are tested the same way on every target.

## Related

- [Forms](../forms.md): fields, validation, choices and the keyboard.
- [Accessibility](../accessibility.md): labels and focus.
- [Layout](../layout.md): keeping content above the keyboard.
- The gallery's Input and Form pages.
