---
title: Componentes sin estilo
description: Los controles de NSGo sin aspecto, para darles estilo parte a parte o construir encima una biblioteca con estilo.
group: Escribir componentes
order: 103
---

`base` tiene cada control de `ui`, con comportamiento, estado y accesibilidad pero sin aspecto. Cada parte toma un `Class`, `Style` y `StyleFunc` ([Partes y estados](parts.md)), así que puedes darle tu propio diseño o envolverlo como hace `ui` ([Aspectos y temas](looks.md)). La galería muestra cada uno junto a su forma `ui`.

Los controles toman `Invalid` para seguir una señal de validación, con estilo mediante `aria-invalid:`.

## Button

`base.Button` toma su aspecto de `Style` y su contenido de `Children`:

```go
base.Button{
	Label:   "Save",
	OnPress: func(core.PressEvent) { save() },
	Style: core.Style{Background: core.RGB(0x007aff), Padding: core.Symmetric(8, 14), CornerRadius: 8, AlignSelf: core.AlignStart,
		Active: &core.Style{Opacity: core.Alpha(0.85)}},
	Children: []core.Node{core.Text{Content: "Save", Style: core.Style{Color: core.RGB(0xffffff)}}},
}
```

`Disabled`, `Busy`, `Selected` y `Expanded` comunican el estado a los estilos y a los lectores de pantalla. `OnPressDown` y `OnPressUp` dan respuesta a la pulsación.

## Checkbox

Un estilo para la caja, otro para el indicador, y tu marca:

```go
base.Checkbox{
	Checked:        done.Get,
	OnChange:       done.Set,
	Label:          "Remember me",
	Style:          core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 8},
	IndicatorStyle: core.Style{Width: core.Pt(18), Height: core.Pt(18), BorderWidth: 1, CornerRadius: 5},
	Indicator:      core.Icon{SVG: lucide.Check(), Style: core.Style{FontSize: 14}},
	Children:       []core.Node{core.Text{Content: "Remember me"}},
}
```

Las clases `checked:` llegan al indicador. `OnChangeEvent` también recibe las teclas modificadoras de la pulsación, para seleccionar rangos con Mayús.

## Switch

Un riel y un pulgar, y luego la etiqueta:

```go
base.Switch{
	Checked:    dark.Get,
	OnChange:   dark.Set,
	Label:      "Dark appearance",
	Style:      core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 8},
	TrackStyle: core.Style{Width: core.Pt(38), Height: core.Pt(22), CornerRadius: 11},
	ThumbStyle: core.Style{Width: core.Pt(18), Height: core.Pt(18), CornerRadius: 9},
}
```

## Slider

`base.Slider` toma `base.SingleValue(v)` o `base.RangeValue(low, high)`, y da estilo por separado al riel, al indicador y a los pulgares:

```go
level := core.NewSignal(cx, 3.0)
base.Slider{
	Value:      func() base.SliderValue { return base.SingleValue(level.Get()) },
	OnChange:   func(v base.SliderValue) { level.Set(v.End) },
	Min:        func() float64 { return 0 },
	Max:        func() float64 { return 10 },
	Step:       func() float64 { return 1 },
	Label:      "Level",
	Style:      core.Style{Height: core.Pt(28)},
	TrackStyle: core.Style{Height: core.Pt(4), CornerRadius: 2},
	ThumbStyle: core.Style{Width: core.Pt(18), Height: core.Pt(18), CornerRadius: 9},
}
```

`Axis` lo pone en vertical, `Marks` añade marcas y `OnChangeEnd` avisa cuando termina un arrastre.

## Rating

`base.Rating` dibuja cada estrella según lo llena que está, de 0 a 1:

```go
base.Rating{
	Value:    score.Get,
	OnChange: score.Set,
	Half:     true,
	Label:    "Rating",
	Star: func(i int, fill func() float64) core.Node {
		return core.Icon{SVGFunc: func() *core.SVG { return starOf(fill()) }}
	},
}
```

`Half` permite medias estrellas. Es una sola parada de Tab ajustable.

## Select

`base.Select` toma elementos y un valor `*string`, `nil` para ninguno. Da estilo al disparador, al popup y a las filas:

```go
choice := core.NewSignal[*string](cx, nil)
base.Select{
	Items: func() []base.SelectItem {
		return []base.SelectItem{{Value: "s", Title: "Small"}, {Value: "m", Title: "Medium"}}
	},
	Value:      choice.Get,
	OnChange:   choice.Set,
	Label:      "Size",
	Style:      core.Style{Height: core.Pt(28), Padding: core.Symmetric(4, 10), BorderWidth: 1, CornerRadius: 6},
	PopupStyle: core.Style{Padding: core.All(4), CornerRadius: 8},
	ItemStyle:  core.Style{Padding: core.Symmetric(4, 8), CornerRadius: 4},
}
```

Los elementos con el mismo `Group` comparten encabezado; `SearchField` añade búsqueda; `Cleanable` añade un botón para borrar.

## Tabs

`base.Tabs` contiene `base.Tab` y dibuja el indicador desde `IndicatorStyle`:

```go
base.Tabs{Label: "Sections", IndicatorStyle: core.Style{Height: core.Pt(2), Background: core.RGB(0x007aff)}, Children: []core.Node{
	base.Tab{Label: "Overview", Selected: func() bool { return section.Get() == "overview" },
		OnPress: func(core.PressEvent) { section.Set("overview") }, Children: []core.Node{core.Text{Content: "Overview"}}},
	base.Tab{Label: "Activity", Selected: func() bool { return section.Get() == "activity" },
		OnPress: func(core.PressEvent) { section.Set("activity") }, Children: []core.Node{core.Text{Content: "Activity"}}},
}}
```

## Dialog

`base.Dialog` toma estilos de fondo, capa y popup, una `Animation` o un `TransitionShader`, y tus hijos. `OnConfirm` se ejecuta con Retorno. `Presentation` elige una presentación de iOS. `base.Sheet` se desliza desde cualquier borde; `base.Popover` se ancla a un disparador. `base.ShowAlertDialog` muestra la alerta del sistema:

```go
base.ShowAlertDialog(cx, base.AlertDialog{
	Title: "Delete the note?",
	Actions: []core.AlertAction{
		{Label: "Cancel", Role: core.AlertCancel},
		{Label: "Delete", Role: core.AlertDestructive},
	},
}, func(label string) {
	if label == "Delete" {
		remove()
	}
})
```

## Menu

`base.Menu` abre elementos desde tu disparador, y `base.ContextMenu` en el puntero. `Checked` hace marcable un elemento, e `Indicator` dibuja su marca:

```go
base.Menu{Trigger: core.Text{Content: "Actions"}, Children: []core.Node{
	base.MenuItem{Label: "Show sidebar", Checked: sidebar.Get, OnSelect: func() { sidebar.Set(!sidebar.Get()) }},
	base.Submenu{Label: "Share", Children: []core.Node{
		base.MenuItem{Label: "Copy link", OnSelect: copyLink},
		base.MenuItem{Label: "Email", OnSelect: emailLink},
	}},
}}
```

## EmojiPicker

`base.EmojiPicker` busca cada emoji por sus nombres en los idiomas de la app, con categorías, recientes y tonos de piel:

```go
base.EmojiPicker{
	Recent:   recent.Get,
	OnSelect: func(e base.Emoji) { insert(e.Emoji) },
	Style:    core.Style{Width: core.Pt(320), Height: core.Pt(360)},
}
```

`ui.EmojiPicker` es la forma con tema.
