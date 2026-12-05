---
title: Partes y estados
description: No guardes estado que pertenece a la app, da estilo a cada parte y di a la tecnología de asistencia qué es el componente.
group: Escribir componentes
order: 101
---

Esta página construye `Toggle`, una píldora encendida o apagada, como `base` construye sus controles.

## Valores controlados

Un control no guarda ningún valor de la app: la app lo pasa como función y lo fija en un callback.

```go
// Toggle is a pill that is on or off. Its parts are the pill and a dot
// inside it, then its children, the label.
type Toggle struct {
	On       func() bool
	Disabled func() bool
	// OnChange receives the value a press asks for, the opposite of On's.
	OnChange func(on bool)

	Class        string
	Style        core.Style
	StyleFunc    func() core.Style
	DotClass     string
	DotStyle     core.Style
	DotStyleFunc func() core.Style
	Children     []core.Node
	Label        string
}
```

Una app guarda el valor en una señal: `chips.Toggle{On: bold.Get, OnChange: bold.Set, Label: "Bold"}`.

## Partes

Cada parte toma un `Class`, un `Style` y un `StyleFunc` con su nombre (`DotClass`, `DotStyle`, `DotStyleFunc`). Una parte recibe el estado del control mediante `PartStates`, así que las clases `checked:` se le aplican mientras los lectores de pantalla ven un solo control:

```go
func (t Toggle) Render(*core.Scope) core.Node {
	on := func() bool { return t.On != nil && t.On() }
	off := func() bool { return t.Disabled != nil && t.Disabled() }
	shows := func() core.PartStates { return core.PartStates{Checked: on(), Disabled: off()} }
	dot := core.View{Class: t.DotClass, Style: t.DotStyle, StyleFunc: t.DotStyleFunc, PartStates: shows}
	return core.View{
		Class: t.Class, Style: t.Style, StyleFunc: t.StyleFunc,
		Role: core.RoleSwitch, Label: t.Label, Checked: on, Disabled: t.Disabled,
		OnPress: func(core.PressEvent) {
			if t.OnChange != nil {
				t.OnChange(!on())
			}
		},
		Children: append([]core.Node{dot}, t.Children...),
	}
}
```

Una app puede darle estilo solo con clases:

```go
chips.Toggle{
	On: bold.Get, OnChange: bold.Set, Label: "Bold",
	Class:    "flex-row items-center gap-2 rounded-full border border-zinc-300 px-3 py-1 checked:bg-blue-50",
	DotClass: "size-2 rounded-full bg-zinc-300 checked:bg-blue-500",
	Children: []core.Node{core.Text{Content: "Bold"}},
}
```

## Accesibilidad

La raíz del control dice qué es: un `Role`, un `Label`, un `Hint`, y `Checked`, `Selected`, `Disabled`, `Invalid` o `Expanded`. Sus partes no dicen nada. Un control que se recorre con las flechas es una sola parada de Tab. Consulta [Accesibilidad](../accessibility.md).

## Qué dejar pasar

Pasa `OnLayout`, `Tooltip` y `TestID` a la vista raíz, para que las apps puedan medirlo, explicarlo y probarlo. Deja los callbacks opcionales: con `OnChange` nil, se muestra un valor sin cambiarlo.
