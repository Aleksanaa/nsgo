---
title: Input
description: The platform's text field, with focus and the keyboard.
group: Components
order: 43
---

`ui.Input` is the platform's text field. With `Value` and `OnChange`, the app holds its text.

```go preview=input/basic
name := core.NewSignal(cx, "")
ui.Input{
	Value:       name.Get,
	OnChange:    name.Set,
	Placeholder: "Your name",
	TestID:      "name",
}
```

`OnSubmit` runs on Return. Set the value to `""` to clear the field:

```go preview=input/submit
draft := core.NewSignal(cx, "")
ui.Input{Value: draft.Get, OnChange: draft.Set, Placeholder: "New task",
	OnSubmit: func(string) { add(); draft.Set("") }}
```

With `DefaultValue` instead of `Value`, the field keeps its own text.

## Options

- `Multiline` wraps and grows; `Masked` hides characters.
- `Readonly` allows selecting but not editing; `Disabled` turns it off.
- `MaxLength` caps the length.
- `KeyboardType`, `ReturnKeyType` and `AutoComplete` tune the phone keyboard and autofill.
- `InputSource` switches the keyboard layout while focused, such as to English for a code field.

```go
ui.Input{Masked: true, Value: password.Get, OnChange: password.Set,
	AutoComplete: core.AutoCompletePassword}
```

## Style

`Style` replaces only what it sets: height, font, colors. `ui.Field` is a field with no frame of its own, for text that looks plain but edits:

```go
ui.Input{Placeholder: "Filter", Style: core.Style{Height: core.Pt(ui.SizeSmall.Height()), FontSize: 12}}
ui.Field{DefaultValue: "Untitled", Style: core.Style{FontSize: 24, FontWeight: ui.Bold,
	Background: core.Transparent, BorderWidth: core.Zero}}
```

## Focus and events

`Ref` focuses and blurs the field. `OnFocus`, `OnBlur`, `OnKeyPress`, `OnPaste` and `OnSelectionChange` follow what the user does.

```go
email := &core.Ref{}
ui.Input{Ref: email, Placeholder: "you@example.com"}
email.Focus()
```

Keep content above the phone keyboard with `core.EnvKeyboard` ([Forms](../forms.md#focus-and-the-keyboard)).

## Validation

The app owns the rules ([Forms](../forms.md#validation)):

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

Give a field with no visible label a `Label`: a placeholder is not a label.
