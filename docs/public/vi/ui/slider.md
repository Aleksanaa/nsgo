---
title: Slider
description: Một giá trị, hoặc một khoảng, dọc theo thanh trượt.
group: Thành phần
order: 47
---

`ui.Slider` chọn giá trị bằng cách kéo hoặc dùng phím mũi tên.

```go preview=slider/basic
volume := core.NewSignal(cx, 40.0)
ui.Slider{Value: volume.Get, OnChange: volume.Set, Min: 0, Max: 100, Step: 5, Label: "Volume"}
```

## Một khoảng

`High` và `OnHighChange` thêm núm thứ hai:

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

## Bước và nhãn

`Step` làm tròn giá trị; 0 cho phép mọi giá trị. `ValueText` là những gì trình đọc màn hình đọc:

```go preview=slider/format
ui.Slider{Value: speed.Get, OnChange: speed.Set, Min: 0.5, Max: 2, Step: 0.25, Label: "Speed",
	ValueText: func(v float64) string { return fmt.Sprintf("%g×", v) }}
```

`MaxFunc` và `MinFunc` theo signal, như thời lượng video khi đã tải:

```go
ui.Slider{Value: position.Get, OnChange: position.Set, MaxFunc: duration.Get, Label: "Position"}
```

## Dọc

`Axis: base.Vertical` dựng nó đứng; hãy cho nó chiều cao. `Inverted` đảo hai đầu.

```go
ui.Slider{Value: level.Get, OnChange: level.Set, Axis: base.Vertical, Label: "Level", Style: core.Style{Height: core.Pt(160)}}
```

Cần giao diện riêng? Dùng [`base.Slider`](../authoring/base.md#slider).
