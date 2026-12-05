---
title: Slider
description: Одно значение или диапазон вдоль дорожки.
group: Компоненты
order: 47
---

`ui.Slider` выбирает значение перетаскиванием или стрелками.

```go preview=slider/basic
volume := core.NewSignal(cx, 40.0)
ui.Slider{Value: volume.Get, OnChange: volume.Set, Min: 0, Max: 100, Step: 5, Label: "Volume"}
```

## Диапазон

`High` и `OnHighChange` добавляют второй ползунок:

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

## Шаги и подписи

`Step` округляет значение; 0 допускает любое. `ValueText` — то, что произносят экранные дикторы:

```go preview=slider/format
ui.Slider{Value: speed.Get, OnChange: speed.Set, Min: 0.5, Max: 2, Step: 0.25, Label: "Speed",
	ValueText: func(v float64) string { return fmt.Sprintf("%g×", v) }}
```

`MaxFunc` и `MinFunc` следуют сигналам, например длительности видео после загрузки:

```go
ui.Slider{Value: position.Get, OnChange: position.Set, MaxFunc: duration.Get, Label: "Position"}
```

## Вертикально

`Axis: base.Vertical` ставит его вертикально; задайте высоту. `Inverted` меняет концы местами.

```go
ui.Slider{Value: level.Get, OnChange: level.Set, Axis: base.Vertical, Label: "Level", Style: core.Style{Height: core.Pt(160)}}
```

Нужно своё оформление? Используйте [`base.Slider`](../authoring/base.md#slider).
