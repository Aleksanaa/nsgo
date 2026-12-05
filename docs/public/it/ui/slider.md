---
title: Slider
description: Un valore, o un intervallo, lungo una traccia.
group: Componenti
order: 47
---

`ui.Slider` sceglie un valore trascinando o con le frecce.

```go preview=slider/basic
volume := core.NewSignal(cx, 40.0)
ui.Slider{Value: volume.Get, OnChange: volume.Set, Min: 0, Max: 100, Step: 5, Label: "Volume"}
```

## Un intervallo

`High` e `OnHighChange` aggiungono una seconda manopola:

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

## Passi ed etichette

`Step` arrotonda il valore; 0 permette qualsiasi valore. `ValueText` è ciò che dicono gli screen reader:

```go preview=slider/format
ui.Slider{Value: speed.Get, OnChange: speed.Set, Min: 0.5, Max: 2, Step: 0.25, Label: "Speed",
	ValueText: func(v float64) string { return fmt.Sprintf("%g×", v) }}
```

`MaxFunc` e `MinFunc` seguono i segnali, come la durata di un video una volta caricato:

```go
ui.Slider{Value: position.Get, OnChange: position.Set, MaxFunc: duration.Get, Label: "Position"}
```

## Verticale

`Axis: base.Vertical` lo mette in verticale; dagli un'altezza. `Inverted` inverte le estremità.

```go
ui.Slider{Value: level.Get, OnChange: level.Set, Axis: base.Vertical, Label: "Level", Style: core.Style{Height: core.Pt(160)}}
```

Ti serve un aspetto tuo? Usa [`base.Slider`](../authoring/base.md#slider).
