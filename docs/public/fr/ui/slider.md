---
title: Slider
description: Une valeur, ou une plage, le long d'un rail.
group: Composants
order: 47
---

`ui.Slider` choisit une valeur en glissant ou avec les flèches.

```go preview=slider/basic
volume := core.NewSignal(cx, 40.0)
ui.Slider{Value: volume.Get, OnChange: volume.Set, Min: 0, Max: 100, Step: 5, Label: "Volume"}
```

## Une plage

`High` et `OnHighChange` ajoutent un second bouton :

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

## Pas et étiquettes

`Step` arrondit la valeur ; 0 autorise toute valeur. `ValueText` est ce que disent les lecteurs d'écran :

```go preview=slider/format
ui.Slider{Value: speed.Get, OnChange: speed.Set, Min: 0.5, Max: 2, Step: 0.25, Label: "Speed",
	ValueText: func(v float64) string { return fmt.Sprintf("%g×", v) }}
```

`MaxFunc` et `MinFunc` suivent des signaux, comme la durée d'une vidéo une fois chargée :

```go
ui.Slider{Value: position.Get, OnChange: position.Set, MaxFunc: duration.Get, Label: "Position"}
```

## Vertical

`Axis: base.Vertical` le met debout ; donnez-lui une hauteur. `Inverted` inverse les extrémités.

```go
ui.Slider{Value: level.Get, OnChange: level.Set, Axis: base.Vertical, Label: "Level", Style: core.Style{Height: core.Pt(160)}}
```

Besoin de votre propre apparence ? Utilisez [`base.Slider`](../authoring/base.md#slider).
