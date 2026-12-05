---
title: Formularios
description: Campos de texto, foco, el teclado, opciones y validación.
group: Conceptos básicos
order: 28
---

## Campos de texto

`ui.Input` es el campo de texto de la plataforma. Con `Value` y `OnChange`, la app guarda el texto:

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

- `Masked` oculta los caracteres; `Multiline` ajusta y crece.
- `Readonly` permite seleccionar pero no editar; `Disabled` lo desactiva.
- `KeyboardType` elige el teclado del teléfono, como `core.KeyboardEmail`.
- `AutoComplete` dice al sistema qué autocompletar.
- `MaxLength` limita la longitud.
- `OnKeyPress` y `OnPaste` reciben teclas y pegados.
- `Suggest` con un `ui.SuggestList` ofrece sugerencias tras `@` u otro disparador.

## Foco y teclado

`Ref.Focus()` enfoca un campo; `cx.DismissKeyboard()` cierra el teclado del teléfono. `OnFocus` y `OnBlur` siguen el foco.

```go
email := &core.Ref{}
ui.Input{Ref: email, Placeholder: "you@example.com"}
email.Focus()
```

Mantén el contenido sobre el teclado del teléfono con `core.EnvKeyboard`; se mueve con la animación del teclado:

```go
core.View{Style: core.Style{
	Padding:    core.All(16),
	PaddingEnv: core.EnvEdges{Bottom: core.EnvKeyboard},
	Gap:        12,
}, Children: form}
```

Una vista de desplazamiento puede ocultar el teclado al arrastrar:

```go
core.Scroll{Behavior: core.ScrollBehavior{
	KeyboardDismissMode:       core.KeyboardDismissOnDrag,
	KeyboardShouldPersistTaps: core.KeyboardTapsHandled,
}, Children: []core.Node{form}}
```

## Opciones

- `ui.Switch`: un ajuste que se aplica al momento.
- `ui.Checkbox`: marcado, desmarcado o mixto.
- `ui.RadioGroup` y `ui.Radio`: uno entre pocos.
- `ui.Select`: uno entre muchos, en un desplegable o una hoja.
- `ui.NumberInput`: un número con `Min`, `Max`, `Step` y `Precision`.
- `ui.DatePicker`, `ui.TimeField`, `ui.ColorPicker`, `ui.TagInput` y `ui.OtpInput`.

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

## Filas agrupadas

`ui.FormSection` pone filas en una tarjeta, con un título encima, un pie debajo y un divisor entre filas. `ui.FormRow` es una fila: un título, un detalle, un icono o un control.

- `CardStyle` cambia la tarjeta; `DividerInset` ajusta los divisores.
- `LeadingWidth`, `TileSize` y `MinHeight` dimensionan una fila.
- Para una elección única, envuelve la sección en `base.RadioGroup` y da a las filas `Role: core.RoleRadio`.

## Validación

La app decide las reglas: guarda el error en una señal, establécelo en `OnSubmit` u `OnBlur`, y muéstralo con `core.Show`:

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

`cx.AnimateLayout` hace aparecer el mensaje con animación.
