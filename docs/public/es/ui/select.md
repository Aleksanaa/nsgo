---
title: Selector
description: Un valor de una lista, en un desplegable o una hoja.
group: Componentes
order: 46
---

`ui.Select` elige un valor de una lista, abierta como una hoja en ventanas pequeñas con [`ui.SetAdapt`](../ui.md).

```go preview=select/basic height=280
size := core.NewSignal(cx, "m")
ui.Select[string]{
	Options: []ui.Option[string]{{Value: "s", Label: "Small"}, {Value: "m", Label: "Medium"}, {Value: "l", Label: "Large"}},
	Value:   size.Get,
	OnChange: size.Set,
	Label:   "Size",
}
```

## Opciones y búsqueda

- Cada `ui.Option` tiene un `Value` y un `Label`, y opcionalmente un `Group`, un `Icon` o `Disabled`.
- `OptionsFunc` sigue a una señal.
- `Searchable` filtra mientras escribes; `OnClear` añade un botón de borrar.

```go preview=select/searchable height=400
ui.Select[string]{
	Options:  languages,
	Value:    language.Get,
	OnChange: language.Set,
	Searchable: true,
	SearchPlaceholder: "Search languages",
	OnClear:  func() { language.Set("") },
	Placeholder: "Choose a language",
}
```

## Tamaño

Un selector mide 200 puntos de ancho salvo que `Style` diga otra cosa. Su altura y fuente siguen a `Style`, así puede alinearse con un botón pequeño:

```go
ui.Select[string]{Options: sizes, Value: size.Get, OnChange: size.Set, Label: "Size",
	Style: core.Style{Height: core.Pt(ui.SizeSmall.Height()), FontSize: 12}}
```

## Teclado

Retorno, Espacio y las flechas lo abren; escribir salta a una opción. Escape lo cierra sin cambios.

¿Necesitas tu propio disparador o apariencia? Usa [`base.Select`](../authoring/base.md#select).
