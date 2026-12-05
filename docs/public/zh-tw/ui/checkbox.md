---
title: 核取方塊
description: 核取方塊，可選中、未選中或部分選中。
group: 元件
order: 44
---

`ui.Checkbox` 是一個帶標籤的方框。是否選中由應用程式儲存，並在 `OnChange` 中更新。

```go preview=checkbox/basic
done := core.NewSignal(cx, false)
ui.Checkbox{Checked: done.Get, OnChange: done.Set, Text: "記住我"}
```

## 狀態

- `Indeterminate` 顯示部分選中，比如部分選擇時的"全選"。
- `Disabled` 禁止按下和聚焦。

```go preview=checkbox/indeterminate height=220
ui.Checkbox{
	Checked:       func() bool { return chosen.Get() == len(files) },
	Indeterminate: func() bool { return chosen.Get() > 0 && chosen.Get() < len(files) },
	OnChange:      chooseAll,
	Text:          "全選",
}
```

## 按住 Shift 選擇範圍

`OnChangeEvent` 替代 `OnChange`，並且還能拿到按下事件及其修飾鍵：

```go
ui.Checkbox{Checked: done.Get, Text: "記住我", OnChangeEvent: func(next bool, press core.PressEvent) {
	if press.Modifiers.Shift {
		chooseRange(next)
		return
	}
	done.Set(next)
}}
```

## 無障礙

它被讀作核取方塊和它的狀態，名稱來自 `Text` 或 `Label`。空格切換選中。

需要自己的外觀？用 [`base.Checkbox`](../authoring/base.md#checkbox)。
