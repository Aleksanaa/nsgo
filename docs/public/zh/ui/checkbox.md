---
title: 复选框
description: 复选框，可选中、未选中或部分选中。
group: 组件
order: 44
---

`ui.Checkbox` 是一个带标签的方框。是否选中由应用保存，并在 `OnChange` 中更新。

```go preview=checkbox/basic
done := core.NewSignal(cx, false)
ui.Checkbox{Checked: done.Get, OnChange: done.Set, Text: "记住我"}
```

## 状态

- `Indeterminate` 显示部分选中，比如部分选择时的"全选"。
- `Disabled` 禁止按下和聚焦。

```go preview=checkbox/indeterminate height=220
ui.Checkbox{
	Checked:       func() bool { return chosen.Get() == len(files) },
	Indeterminate: func() bool { return chosen.Get() > 0 && chosen.Get() < len(files) },
	OnChange:      chooseAll,
	Text:          "全选",
}
```

## 按住 Shift 选择范围

`OnChangeEvent` 替代 `OnChange`，并且还能拿到按下事件及其修饰键：

```go
ui.Checkbox{Checked: done.Get, Text: "记住我", OnChangeEvent: func(next bool, press core.PressEvent) {
	if press.Modifiers.Shift {
		chooseRange(next)
		return
	}
	done.Set(next)
}}
```

## 无障碍

它被读作复选框和它的状态，名称来自 `Text` 或 `Label`。空格切换选中。

需要自己的外观？用 [`base.Checkbox`](../authoring/base.md#checkbox)。
