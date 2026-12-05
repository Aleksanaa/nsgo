---
title: Slider
description: One value, or a range, along a track.
group: Components
order: 47
---

`ui.Slider` picks a value by dragging or with the arrow keys.

```go preview=slider/basic
volume := core.NewSignal(cx, 40.0)
ui.Slider{Value: volume.Get, OnChange: volume.Set, Min: 0, Max: 100, Step: 5, Label: "Volume"}
```

## A range

`High` and `OnHighChange` add a second knob:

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

## Steps and labels

`Step` snaps the value; 0 allows any value. `ValueText` is what screen readers say:

```go preview=slider/format
ui.Slider{Value: speed.Get, OnChange: speed.Set, Min: 0.5, Max: 2, Step: 0.25, Label: "Speed",
	ValueText: func(v float64) string { return fmt.Sprintf("%g×", v) }}
```

`MaxFunc` and `MinFunc` follow signals, such as a video's duration once it loads:

```go
ui.Slider{Value: position.Get, OnChange: position.Set, MaxFunc: duration.Get, Label: "Position"}
```

## Vertical

`Axis: base.Vertical` stands it up; give it a height. `Inverted` flips the ends.

```go
ui.Slider{Value: level.Get, OnChange: level.Set, Axis: base.Vertical, Label: "Level", Style: core.Style{Height: core.Pt(160)}}
```

Need your own look? Use [`base.Slider`](../authoring/base.md#slider).
