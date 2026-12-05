---
title: Casilla
description: Una casilla de verificación, marcada, desmarcada o indeterminada.
group: Componentes
order: 44
---

`ui.Checkbox` es una casilla con etiqueta. La app guarda si está marcada y la actualiza en `OnChange`.

```go preview=checkbox/basic
done := core.NewSignal(cx, false)
ui.Checkbox{Checked: done.Get, OnChange: done.Set, Text: "Remember me"}
```

## Estados

- `Indeterminate` muestra un estado mixto, como «seleccionar todo» sobre una selección parcial.
- `Disabled` impide pulsaciones y foco.

```go preview=checkbox/indeterminate height=220
ui.Checkbox{
	Checked:       func() bool { return chosen.Get() == len(files) },
	Indeterminate: func() bool { return chosen.Get() > 0 && chosen.Get() < len(files) },
	OnChange:      chooseAll,
	Text:          "Select all",
}
```

## Mayús para seleccionar un rango

`OnChangeEvent` sustituye a `OnChange` y también recibe la pulsación, con sus teclas modificadoras:

```go
ui.Checkbox{Checked: done.Get, Text: "Remember me", OnChangeEvent: func(next bool, press core.PressEvent) {
	if press.Modifiers.Shift {
		chooseRange(next)
		return
	}
	done.Set(next)
}}
```

## Accesibilidad

Se lee como casilla con su estado, con el nombre de `Text` o `Label`. Espacio la alterna.

¿Necesitas tu propia apariencia? Usa [`base.Checkbox`](../authoring/base.md#checkbox).
