---
title: 部分與狀態
description: 不儲存應用程式擁有的狀態，為每個部分提供樣式，並告訴輔助技術元件是什麼。
group: 撰寫元件
order: 101
---

本頁按 `base` 建置控制項的方式，建置一個開或關的膠囊 `Toggle`。

## 受控的值

控制項不儲存應用程式的值：應用程式以函式傳入，並在回呼中設定。

```go
// Toggle is a pill that is on or off. Its parts are the pill and a dot
// inside it, then its children, the label.
type Toggle struct {
	On       func() bool
	Disabled func() bool
	// OnChange receives the value a press asks for, the opposite of On's.
	OnChange func(on bool)

	Class        string
	Style        core.Style
	StyleFunc    func() core.Style
	DotClass     string
	DotStyle     core.Style
	DotStyleFunc func() core.Style
	Children     []core.Node
	Label        string
}
```

應用程式把值放在 訊號 裡：`chips.Toggle{On: bold.Get, OnChange: bold.Set, Label: "Bold"}`。

## 部分

每個部分接受以它命名的 `Class`、`Style` 和 `StyleFunc`（`DotClass`、`DotStyle`、`DotStyleFunc`）。部分透過 `PartStates` 獲得控制項的狀態，所以 `checked:` 類名能作用於它，而螢幕閱讀器只看到一個控制項：

```go
func (t Toggle) Render(*core.Scope) core.Node {
	on := func() bool { return t.On != nil && t.On() }
	off := func() bool { return t.Disabled != nil && t.Disabled() }
	shows := func() core.PartStates { return core.PartStates{Checked: on(), Disabled: off()} }
	dot := core.View{Class: t.DotClass, Style: t.DotStyle, StyleFunc: t.DotStyleFunc, PartStates: shows}
	return core.View{
		Class: t.Class, Style: t.Style, StyleFunc: t.StyleFunc,
		Role: core.RoleSwitch, Label: t.Label, Checked: on, Disabled: t.Disabled,
		OnPress: func(core.PressEvent) {
			if t.OnChange != nil {
				t.OnChange(!on())
			}
		},
		Children: append([]core.Node{dot}, t.Children...),
	}
}
```

應用程式可以只用類名設定樣式：

```go
chips.Toggle{
	On: bold.Get, OnChange: bold.Set, Label: "Bold",
	Class:    "flex-row items-center gap-2 rounded-full border border-zinc-300 px-3 py-1 checked:bg-blue-50",
	DotClass: "size-2 rounded-full bg-zinc-300 checked:bg-blue-500",
	Children: []core.Node{core.Text{Content: "Bold"}},
}
```

## 無障礙

控制項的根說明它是什麼：`Role`、`Label`、`Hint`，以及 `Checked`、`Selected`、`Disabled`、`Invalid` 或 `Expanded`。部分保持沉默。用方向鍵移動的控制項是一個 Tab 停靠點。見[無障礙](../accessibility.md)。

## 透傳什麼

把根檢視的 `OnLayout`、`Tooltip` 和 `TestID` 透傳出去，讓應用程式可以測量、說明和測試它。回呼保持可選：`OnChange` 為 nil 時只顯示值而不修改。
