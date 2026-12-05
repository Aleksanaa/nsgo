---
title: Slider
description: Satu nilai, atau rentang, di sepanjang lintasan.
group: Komponen
order: 47
---

`ui.Slider` memilih nilai dengan menyeret atau tombol panah.

```go preview=slider/basic
volume := core.NewSignal(cx, 40.0)
ui.Slider{Value: volume.Get, OnChange: volume.Set, Min: 0, Max: 100, Step: 5, Label: "Volume"}
```

## Rentang

`High` dan `OnHighChange` menambahkan kenop kedua:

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

## Langkah dan label

`Step` membulatkan nilai; 0 mengizinkan nilai apa pun. `ValueText` adalah yang diucapkan pembaca layar:

```go preview=slider/format
ui.Slider{Value: speed.Get, OnChange: speed.Set, Min: 0.5, Max: 2, Step: 0.25, Label: "Speed",
	ValueText: func(v float64) string { return fmt.Sprintf("%g×", v) }}
```

`MaxFunc` dan `MinFunc` mengikuti sinyal, seperti durasi video setelah dimuat:

```go
ui.Slider{Value: position.Get, OnChange: position.Set, MaxFunc: duration.Get, Label: "Position"}
```

## Vertikal

`Axis: base.Vertical` membuatnya tegak; beri ia tinggi. `Inverted` membalik ujungnya.

```go
ui.Slider{Value: level.Get, OnChange: level.Set, Axis: base.Vertical, Label: "Level", Style: core.Style{Height: core.Pt(160)}}
```

Butuh tampilan sendiri? Gunakan [`base.Slider`](../authoring/base.md#slider).
