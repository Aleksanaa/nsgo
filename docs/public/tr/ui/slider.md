---
title: Slider
description: Bir iz boyunca tek değer veya bir aralık.
group: Bileşenler
order: 47
---

`ui.Slider` sürükleyerek veya ok tuşlarıyla bir değer seçer.

```go preview=slider/basic
volume := core.NewSignal(cx, 40.0)
ui.Slider{Value: volume.Get, OnChange: volume.Set, Min: 0, Max: 100, Step: 5, Label: "Volume"}
```

## Bir aralık

`High` ve `OnHighChange` ikinci bir topuz ekler:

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

## Adımlar ve etiketler

`Step` değeri yuvarlar; 0 her değere izin verir. `ValueText` ekran okuyucuların söylediğidir:

```go preview=slider/format
ui.Slider{Value: speed.Get, OnChange: speed.Set, Min: 0.5, Max: 2, Step: 0.25, Label: "Speed",
	ValueText: func(v float64) string { return fmt.Sprintf("%g×", v) }}
```

`MaxFunc` ve `MinFunc`, yüklendikten sonra bir videonun süresi gibi sinyalleri izler:

```go
ui.Slider{Value: position.Get, OnChange: position.Set, MaxFunc: duration.Get, Label: "Position"}
```

## Dikey

`Axis: base.Vertical` onu dikey yapar; ona bir yükseklik verin. `Inverted` uçları ters çevirir.

```go
ui.Slider{Value: level.Get, OnChange: level.Set, Axis: base.Vertical, Label: "Level", Style: core.Style{Height: core.Pt(160)}}
```

Kendi görünümünüz mü gerekiyor? [`base.Slider`](../authoring/base.md#slider) kullanın.
