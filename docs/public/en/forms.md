---
title: Forms
description: Text fields, focus, the keyboard, choices and validation.
group: Core concepts
order: 28
---

## Text fields

`ui.Input` is the platform's text field. With `Value` and `OnChange`, the app holds the text:

```go
name, email := core.NewSignal(cx, ""), &core.Ref{}

ui.Input{
	Value:         name.Get,
	OnChange:      name.Set,
	Placeholder:   "Your name",
	ReturnKeyType: core.ReturnKeyNext,
	OnSubmit:      func(string) { email.Focus() },
}
```

- `Masked` hides characters; `Multiline` wraps and grows.
- `Readonly` allows selecting but not editing; `Disabled` turns it off.
- `KeyboardType` picks the phone keyboard, such as `core.KeyboardEmail`.
- `AutoComplete` tells the system what to autofill.
- `MaxLength` caps the length.
- `OnKeyPress` and `OnPaste` hear keys and pastes.
- `Suggest` with a `ui.SuggestList` offers completions after `@` or another trigger.

## Focus and the keyboard

`Ref.Focus()` focuses a field; `cx.DismissKeyboard()` closes the phone keyboard. `OnFocus` and `OnBlur` follow focus.

```go
email := &core.Ref{}
ui.Input{Ref: email, Placeholder: "you@example.com"}
email.Focus()
```

Keep content above the phone keyboard with `core.EnvKeyboard`; it moves with the keyboard's animation:

```go
core.View{Style: core.Style{
	Padding:    core.All(16),
	PaddingEnv: core.EnvEdges{Bottom: core.EnvKeyboard},
	Gap:        12,
}, Children: form}
```

A scroll view can hide the keyboard on drag:

```go
core.Scroll{Behavior: core.ScrollBehavior{
	KeyboardDismissMode:       core.KeyboardDismissOnDrag,
	KeyboardShouldPersistTaps: core.KeyboardTapsHandled,
}, Children: []core.Node{form}}
```

## Choices

- `ui.Switch`: a setting that applies at once.
- `ui.Checkbox`: checked, unchecked or mixed.
- `ui.RadioGroup` and `ui.Radio`: one of a few.
- `ui.Select`: one of many, in a dropdown or sheet.
- `ui.NumberInput`: a number with `Min`, `Max`, `Step` and `Precision`.
- `ui.DatePicker`, `ui.TimeField`, `ui.ColorPicker`, `ui.TagInput` and `ui.OtpInput`.

```go
notifications := core.NewSignal(cx, true)
ui.Switch{Checked: notifications.Get, OnChange: notifications.Set, Label: "Notifications"}

size := core.NewSignal(cx, "m")
ui.Select[string]{
	Options:  []ui.Option[string]{{Value: "s", Label: "Small"}, {Value: "m", Label: "Medium"}, {Value: "l", Label: "Large"}},
	Value:    size.Get,
	OnChange: size.Set,
	Label:    "Size",
}
```

```go
gravity := core.NewSignal(cx, 9.81)
ui.NumberInput{Value: gravity.Get, OnChange: gravity.Set, Min: 0, Max: 100, Step: 0.1, Precision: 0.01, Label: "Gravity"}
```

## Grouped rows

`ui.FormSection` puts rows on a card, with a title above and a footer below, and a divider between rows. `ui.FormRow` is one row: a title, a detail, an icon or a control.

- `CardStyle` changes the card; `DividerInset` adjusts dividers.
- `LeadingWidth`, `TileSize` and `MinHeight` size a row.
- For a single choice, wrap the section in `base.RadioGroup` and give rows `Role: core.RoleRadio`.

## Validation

The app owns the rules: keep the error in a signal, set it in `OnSubmit` or `OnBlur`, and show it with `core.Show`:

```go
address := core.NewSignal(cx, "")
err := core.NewSignal(cx, "")
colors := ui.ColorsOf(cx)
core.View{Style: core.Style{Gap: 4}, Children: []core.Node{
	ui.Input{
		Value:    address.Get,
		OnChange: func(v string) { address.Set(v); err.Set("") },
		Label:    "Email",
		OnSubmit: func(string) {
			if !strings.Contains(address.Get(), "@") {
				err.Set("Enter an email address.")
			}
		},
	},
	core.Show{
		When: func() bool { return err.Get() != "" },
		Then: func(*core.Scope) core.Node { return ui.Textf(err.Get, 12, ui.Regular, colors.Danger) },
	},
}}
```

`cx.AnimateLayout` animates the message in.
