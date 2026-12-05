---
title: 滑桿
description: 在軌道上選一個值或一個範圍。
group: 元件
order: 47
---

`ui.Slider` 透過拖動或方向鍵選擇一個值。

```go preview=slider/basic
volume := core.NewSignal(cx, 40.0)
ui.Slider{Value: volume.Get, OnChange: volume.Set, Min: 0, Max: 100, Step: 5, Label: "音量"}
```

## 範圍

`High` 和 `OnHighChange` 新增第二個滑桿：

```go preview=slider/range
price := core.NewSignal(cx, 20.0)
ceiling := core.NewSignal(cx, 80.0)
ui.Slider{
	Value: price.Get, OnChange: price.Set,
	High: ceiling.Get, OnHighChange: ceiling.Set,
	Min: 0, Max: 100, Step: 1,
	Label: "價格", LowLabel: "最低", HighLabel: "最高",
}
```

## 步長與標籤

`Step` 讓值對齊步長；0 表示任意值。`ValueText` 是螢幕閱讀器讀出的內容：

```go preview=slider/format
ui.Slider{Value: speed.Get, OnChange: speed.Set, Min: 0.5, Max: 2, Step: 0.25, Label: "速度",
	ValueText: func(v float64) string { return fmt.Sprintf("%g×", v) }}
```

`MaxFunc` 和 `MinFunc` 跟隨 訊號，比如影片載入後的時長：

```go
ui.Slider{Value: position.Get, OnChange: position.Set, MaxFunc: duration.Get, Label: "位置"}
```

## 豎直方向

`Axis: base.Vertical` 讓滑桿豎起來，需要設定高度。`Inverted` 翻轉兩端。

```go
ui.Slider{Value: level.Get, OnChange: level.Set, Axis: base.Vertical, Label: "音量", Style: core.Style{Height: core.Pt(160)}}
```

需要自己的外觀？用 [`base.Slider`](../authoring/base.md#slider)。
