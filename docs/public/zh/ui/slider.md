---
title: 滑块
description: 沿轨道选择一个值或一个范围，支持键盘和指针。
group: 组件
order: 37
---

`ui.Slider` 是 `ui` 外观的滑块，沿轨道选值，并负责拖动、步进和键盘。单个值是单个旋钮；`High` 让它成为一个范围。

```go preview=slider/basic
volume := core.NewSignal(cx, 40.0)
ui.Slider{Value: volume.Get, OnChange: volume.Set, Min: 0, Max: 100, Step: 5, Label: "音量"}
```

## 范围

设置 `High` 和 `OnHighChange` 可以选择两个值。`Value` 是低端。`LowLabel` 和 `HighLabel` 为辅助技术命名两个旋钮。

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

## 步进与值

`Step` 让值吸附；步进为 0 时可以取任意值。`ValueText` 改变辅助技术读出的值，`Disabled` 停用它。

```go preview=slider/format
ui.Slider{Value: speed.Get, OnChange: speed.Set, Min: 0.5, Max: 2, Step: 0.25, Label: "速度",
	ValueText: func(v float64) string { return fmt.Sprintf("%g×", v) }}
```

范围或步进会变化时（例如视频报告时长时）用 `MinFunc`、`MaxFunc` 和 `StepFunc`。它们优先于对应的静态字段，并就地更新已挂载的滑块，保留它的焦点和正在进行的拖动。显式的 `MaxFunc` 返回 0 时范围可以收拢为一点，直到时长到来；应用的值会保留，并在当前范围内显示。

```go
ui.Slider{Value: position.Get, OnChange: position.Set, MaxFunc: duration.Get, Label: "位置"}
```

## 方向

`Axis: base.Vertical` 让滑块竖起来，最小值在底部；用 `Style` 给它一个高度。`Inverted` 把最小值放到另一端：垂直滑块的顶部，水平滑块的末端。沿轨道的方向键跟着方向走。`ui.Progress` 也接受同样的 `Axis` 和 `Inverted`。

```go
ui.Slider{Value: level.Get, OnChange: level.Set, Axis: base.Vertical, Label: "音量", Style: core.Style{Height: core.Pt(160)}}
```

## 行为

拖动跟随指针，并在移动时报告 `OnChange`。方向键按一步移动获得焦点的旋钮，Home 和 End 到两端，Page Up 和 Page Down 移动更远。`Step` 大于 0 时，`ui.Slider` 在轨道下标记最多 60 个刻度。

## 无障碍

滑块报告 `RoleAdjustable`、`Label` 和值；范围有两个旋钮，各自带标签。`ValueText` 替代数字被读出。键盘和屏幕阅读器的增减操作可以改变它。

## 平台

轨道由应用绘制，在所有平台上尺寸相同。按压、焦点和屏幕阅读器来自平台；触摸拖动与指针拖动使用相同的步进。

## 相关

- [表单](../forms.md)：表单中的滑块。
- [无障碍](../accessibility.md)：值和可调节角色。
- gallery 的 Slider、RangeSlider 和 Rating 页面。
- [无样式组件](../authoring/base.md#slider)：`base.Slider`，可以垂直放置并带自定义刻度。
