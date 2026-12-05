---
title: 滑块
description: 在轨道上选一个值或一个范围。
group: 组件
order: 47
---

`ui.Slider` 通过拖动或方向键选择一个值。

```go preview=slider/basic
volume := core.NewSignal(cx, 40.0)
ui.Slider{Value: volume.Get, OnChange: volume.Set, Min: 0, Max: 100, Step: 5, Label: "音量"}
```

## 范围

`High` 和 `OnHighChange` 添加第二个滑块：

```go preview=slider/range
price := core.NewSignal(cx, 20.0)
ceiling := core.NewSignal(cx, 80.0)
ui.Slider{
	Value: price.Get, OnChange: price.Set,
	High: ceiling.Get, OnHighChange: ceiling.Set,
	Min: 0, Max: 100, Step: 1,
	Label: "价格", LowLabel: "最低", HighLabel: "最高",
}
```

## 步长与标签

`Step` 让值对齐步长；0 表示任意值。`ValueText` 是屏幕阅读器读出的内容：

```go preview=slider/format
ui.Slider{Value: speed.Get, OnChange: speed.Set, Min: 0.5, Max: 2, Step: 0.25, Label: "速度",
	ValueText: func(v float64) string { return fmt.Sprintf("%g×", v) }}
```

`MaxFunc` 和 `MinFunc` 跟随 signal，比如视频加载后的时长：

```go
ui.Slider{Value: position.Get, OnChange: position.Set, MaxFunc: duration.Get, Label: "位置"}
```

## 竖直方向

`Axis: base.Vertical` 让滑块竖起来，需要设置高度。`Inverted` 翻转两端。

```go
ui.Slider{Value: level.Get, OnChange: level.Set, Axis: base.Vertical, Label: "音量", Style: core.Style{Height: core.Pt(160)}}
```

需要自己的外观？用 [`base.Slider`](../authoring/base.md#slider)。
