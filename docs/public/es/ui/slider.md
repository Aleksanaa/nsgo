---
title: Deslizador
description: Un valor, o un rango, a lo largo de una pista.
group: Componentes
order: 47
---

`ui.Slider` elige un valor arrastrando o con las flechas.

```go preview=slider/basic
volume := core.NewSignal(cx, 40.0)
ui.Slider{Value: volume.Get, OnChange: volume.Set, Min: 0, Max: 100, Step: 5, Label: "Volume"}
```

## Un rango

`High` y `OnHighChange` añaden un segundo tirador:

```go preview=slider/range
price := core.NewSignal(cx, 20.0)
ceiling := core.NewSignal(cx, 80.0)
ui.Slider{
	Value: price.Get, OnChange: price.Set,
	High: ceiling.Get, OnHighChange: ceiling.Set,
	Min: 0, Max: 100, Step: 1,
	Label: "Price", LowLabel: "Minimum", HighLabel: "Maximum",
}
```

## Pasos y etiquetas

`Step` ajusta el valor a pasos; 0 permite cualquier valor. `ValueText` es lo que dicen los lectores de pantalla:

```go preview=slider/format
ui.Slider{Value: speed.Get, OnChange: speed.Set, Min: 0.5, Max: 2, Step: 0.25, Label: "Speed",
	ValueText: func(v float64) string { return fmt.Sprintf("%g×", v) }}
```

`MaxFunc` y `MinFunc` siguen a señales, como la duración de un vídeo cuando carga:

```go
ui.Slider{Value: position.Get, OnChange: position.Set, MaxFunc: duration.Get, Label: "Position"}
```

## Vertical

`Axis: base.Vertical` lo pone de pie; dale una altura. `Inverted` invierte los extremos.

```go
ui.Slider{Value: level.Get, OnChange: level.Set, Axis: base.Vertical, Label: "Level", Style: core.Style{Height: core.Pt(160)}}
```

¿Necesitas tu propia apariencia? Usa [`base.Slider`](../authoring/base.md#slider).
