---
title: 开关
description: 开或关的设置。
group: 组件
order: 45
---

`ui.Switch` 是立即生效的设置。值由应用保存，并在 `OnChange` 中更新。

```go preview=switch/basic
notifications := core.NewSignal(cx, true)
ui.Switch{Checked: notifications.Get, OnChange: notifications.Set, Label: "通知"}
```

## 尺寸

`Size` 是 `SizeDefault`、`SizeSmall` 或 `SizeLarge`：

```go preview=switch/small
ui.Switch{Checked: sync.Get, OnChange: sync.Set, Label: "自动同步", Size: ui.SizeSmall}
```

表单中的选项请用[复选框](checkbox.md)；多选一请用 `ui.RadioGroup` 或[选择器](select.md)。

## 系统开关

[`ui.SetAdapt`](../ui.md) 设 `System: ui.SystemAuto` 时在 macOS 和 iOS 上使用平台自己的开关，设 `ui.SystemOn` 时 Android 也使用；其他平台保持默认外观。

## 无障碍

它被读作开关和它的状态，名称来自 `Label`。空格切换。

需要自己的外观？用 [`base.Switch`](../authoring/base.md#switch)。
