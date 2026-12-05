---
title: 部件与状态
description: 不保存应用拥有的状态，为每个部件提供样式，并告诉辅助技术组件是什么。
group: 编写组件
order: 101
---

本页按 `base` 构建控件的方式，构建一个开或关的胶囊 `Toggle`。

## 受控的值

控件不保存应用的值：应用以函数传入，并在回调中设置。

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

应用把值放在 signal 里：`chips.Toggle{On: bold.Get, OnChange: bold.Set, Label: "Bold"}`。

## 部件

每个部件接受以它命名的 `Class`、`Style` 和 `StyleFunc`（`DotClass`、`DotStyle`、`DotStyleFunc`）。部件通过 `PartStates` 获得控件的状态，所以 `checked:` 类名能作用于它，而屏幕阅读器只看到一个控件：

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

应用可以只用类名设置样式：

```go
chips.Toggle{
	On: bold.Get, OnChange: bold.Set, Label: "Bold",
	Class:    "flex-row items-center gap-2 rounded-full border border-zinc-300 px-3 py-1 checked:bg-blue-50",
	DotClass: "size-2 rounded-full bg-zinc-300 checked:bg-blue-500",
	Children: []core.Node{core.Text{Content: "Bold"}},
}
```

## 无障碍

控件的根说明它是什么：`Role`、`Label`、`Hint`，以及 `Checked`、`Selected`、`Disabled`、`Invalid` 或 `Expanded`。部件保持沉默。用方向键移动的控件是一个 Tab 停靠点。见[无障碍](../accessibility.md)。

## 透传什么

把根视图的 `OnLayout`、`Tooltip` 和 `TestID` 透传出去，让应用可以测量、说明和测试它。回调保持可选：`OnChange` 为 nil 时只显示值而不修改。
