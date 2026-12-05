---
title: Entrada
description: El campo de texto de la plataforma, con foco y teclado.
group: Componentes
order: 43
---

`ui.Input` es el campo de texto de la plataforma. Con `Value` y `OnChange`, la app guarda su texto.

```go preview=input/basic
name := core.NewSignal(cx, "")
ui.Input{
	Value:       name.Get,
	OnChange:    name.Set,
	Placeholder: "Your name",
	TestID:      "name",
}
```

`OnSubmit` se ejecuta con Retorno. Pon el valor en `""` para vaciar el campo:

```go preview=input/submit
draft := core.NewSignal(cx, "")
ui.Input{Value: draft.Get, OnChange: draft.Set, Placeholder: "New task",
	OnSubmit: func(string) { add(); draft.Set("") }}
```

Con `DefaultValue` en lugar de `Value`, el campo guarda su propio texto.

## Opciones

- `Multiline` ajusta y crece; `Masked` oculta los caracteres.
- `Readonly` permite seleccionar pero no editar; `Disabled` lo desactiva.
- `MaxLength` limita la longitud.
- `KeyboardType`, `ReturnKeyType` y `AutoComplete` ajustan el teclado del teléfono y el autocompletado.
- `InputSource` cambia la distribución del teclado mientras está enfocado, por ejemplo a inglés para un campo de código.

```go
ui.Input{Masked: true, Value: password.Get, OnChange: password.Set,
	AutoComplete: core.AutoCompletePassword}
```

## Estilo

`Style` sustituye solo lo que establece: alto, fuente, colores. `ui.Field` es un campo sin marco, para texto que parece normal pero se edita:

```go
ui.Input{Placeholder: "Filter", Style: core.Style{Height: core.Pt(ui.SizeSmall.Height()), FontSize: 12}}
ui.Field{DefaultValue: "Untitled", Style: core.Style{FontSize: 24, FontWeight: ui.Bold,
	Background: core.Transparent, BorderWidth: core.Zero}}
```

## Foco y eventos

`Ref` enfoca y desenfoca el campo. `OnFocus`, `OnBlur`, `OnKeyPress`, `OnPaste` y `OnSelectionChange` siguen lo que hace el usuario.

```go
email := &core.Ref{}
ui.Input{Ref: email, Placeholder: "you@example.com"}
email.Focus()
```

Mantén el contenido sobre el teclado del teléfono con `core.EnvKeyboard` ([Formularios](../forms.md#foco-y-teclado)).

## Validación

La app decide las reglas ([Formularios](../forms.md#validación)):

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

## Accesibilidad

Da un `Label` a un campo sin etiqueta visible: un texto de ejemplo no es una etiqueta.
