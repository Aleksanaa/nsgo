---
title: 開關
description: 開或關的設定。
group: 元件
order: 45
---

`ui.Switch` 是立即生效的設定。值由應用程式儲存，並在 `OnChange` 中更新。

```go preview=switch/basic
notifications := core.NewSignal(cx, true)
ui.Switch{Checked: notifications.Get, OnChange: notifications.Set, Label: "通知"}
```

## 尺寸

`Size` 是 `SizeDefault`、`SizeSmall` 或 `SizeLarge`：

```go preview=switch/small
ui.Switch{Checked: sync.Get, OnChange: sync.Set, Label: "自動同步", Size: ui.SizeSmall}
```

表單中的選項請用[核取方塊](checkbox.md)；多選一請用 `ui.RadioGroup` 或[選擇器](select.md)。

## 系統開關

[`ui.SetAdapt`](../ui.md) 設 `System: true` 時，在 macOS、iOS 和 Android 上使用平台自己的開關，其他平台使用預設外觀。

## 無障礙

它被讀作開關和它的狀態，名稱來自 `Label`。空格切換。

需要自己的外觀？用 [`base.Switch`](../authoring/base.md#switch)。
