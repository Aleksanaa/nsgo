---
title: スライダー
description: トラック上で値 1 つか範囲を選ぶ。
group: コンポーネント
order: 47
---

`ui.Slider` はドラッグか矢印キーで値を選びます。

```go preview=slider/basic
volume := core.NewSignal(cx, 40.0)
ui.Slider{Value: volume.Get, OnChange: volume.Set, Min: 0, Max: 100, Step: 5, Label: "Volume"}
```

## 範囲

`High` と `OnHighChange` で 2 つ目のつまみを加えます。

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

## ステップとラベル

`Step` は値をステップに合わせ、0 なら任意の値です。`ValueText` はスクリーンリーダーが読む内容です。

```go preview=slider/format
ui.Slider{Value: speed.Get, OnChange: speed.Set, Min: 0.5, Max: 2, Step: 0.25, Label: "Speed",
	ValueText: func(v float64) string { return fmt.Sprintf("%g×", v) }}
```

`MaxFunc` と `MinFunc` はシグナルに従います。読み込み後の動画の長さなどです。

```go
ui.Slider{Value: position.Get, OnChange: position.Set, MaxFunc: duration.Get, Label: "Position"}
```

## 縦向き

`Axis: base.Vertical` で縦にし、高さを指定します。`Inverted` で両端を反転します。

```go
ui.Slider{Value: level.Get, OnChange: level.Set, Axis: base.Vertical, Label: "Level", Style: core.Style{Height: core.Pt(160)}}
```

独自の見た目が必要なら [`base.Slider`](../authoring/base.md#slider) を使ってください。
