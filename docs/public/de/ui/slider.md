---
title: Slider
description: Ein Wert oder ein Bereich entlang einer Spur.
group: Komponenten
order: 47
---

`ui.Slider` wählt einen Wert durch Ziehen oder mit den Pfeiltasten.

```go preview=slider/basic
volume := core.NewSignal(cx, 40.0)
ui.Slider{Value: volume.Get, OnChange: volume.Set, Min: 0, Max: 100, Step: 5, Label: "Volume"}
```

## Ein Bereich

`High` und `OnHighChange` fügen einen zweiten Regler hinzu:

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

## Schritte und Labels

`Step` rastet den Wert ein; 0 erlaubt jeden Wert. `ValueText` ist, was Screenreader sagen:

```go preview=slider/format
ui.Slider{Value: speed.Get, OnChange: speed.Set, Min: 0.5, Max: 2, Step: 0.25, Label: "Speed",
	ValueText: func(v float64) string { return fmt.Sprintf("%g×", v) }}
```

`MaxFunc` und `MinFunc` folgen Signalen, etwa der Dauer eines Videos, sobald es geladen ist:

```go
ui.Slider{Value: position.Get, OnChange: position.Set, MaxFunc: duration.Get, Label: "Position"}
```

## Vertikal

`Axis: base.Vertical` stellt ihn auf; gib ihm eine Höhe. `Inverted` vertauscht die Enden.

```go
ui.Slider{Value: level.Get, OnChange: level.Set, Axis: base.Vertical, Label: "Level", Style: core.Style{Height: core.Pt(160)}}
```

Brauchst du ein eigenes Aussehen? Nutze [`base.Slider`](../authoring/base.md#slider).
