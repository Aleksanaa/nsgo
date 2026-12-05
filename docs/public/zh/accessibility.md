---
title: 无障碍
description: 为屏幕阅读器和键盘提供标签、角色、值、操作和焦点。
group: 核心概念
order: 32
---

`ui` 的组件本身已经支持无障碍。本页针对你自己构建的视图。

## 屏幕阅读器读什么

- `Label`：读出的内容。没有标签的文本读出它的内容。
- `Role`：它是什么，比如 `core.RoleButton`、`RoleHeader`、`RoleCheckbox` 或 `RoleAdjustable`。
- `Hint`：激活它会做什么。
- `LabelFunc` 和 `HintFunc` 跟随 signal，比如语言切换。

```go
core.View{
	Role:  core.RoleButton,
	Label: "加入购物车",
	Hint:  "加入商品并打开购物车",
	OnPress: add,
	Children: []core.Node{core.Icon{SVG: lucide.ShoppingCart}},
}
```

`Accessible` 把一组内容作为一个元素读出，让卡片的名称和价格一起读：

```go
core.View{Accessible: true, Label: "苹果，每公斤 12 元", Children: []core.Node{
	core.Text{Content: "苹果"},
	core.Text{Content: "每公斤 12 元"},
}}
```

- `AccessibilityElementsHidden` 隐藏装饰，比如箭头。
- `AccessibilityValue` 给出值，比如滑块的数字。
- `Checked`、`Selected`、`Expanded`、`Busy` 和 `Invalid` 报告控件的状态。

## 可见标签

`LabelFor` 把文本和控件关联起来：点击文本会聚焦控件，文本也成为控件的名称。

```go
field := new(core.Ref)
return core.View{Children: []core.Node{
	core.Text{Content: "邮箱", LabelFor: field},
	base.Input{Ref: field},
}}
```

`LabelledBy` 用多个元素为控件命名。

## 操作

`AccessibilityActions` 列出屏幕阅读器可以对元素执行的操作，比如增加和减少；`OnAccessibilityAction` 处理它们。

```go
core.View{
	Role:  core.RoleAdjustable,
	Label: "数量",
	AccessibilityValue: func() core.AccessibilityValue {
		return core.AccessibilityValue{Max: 10, Now: float32(n.Get()), Text: fmt.Sprintf("%d 件", n.Get())}
	},
	AccessibilityActions: []core.AccessibilityAction{{Name: core.ActionIncrement}, {Name: core.ActionDecrement}},
	OnAccessibilityAction: func(name string) {
		if name == core.ActionIncrement {
			n.Update(func(v int) int { return v + 1 })
		} else {
			n.Update(func(v int) int { return v - 1 })
		}
	},
	Children: quantityControls,
}
```

## 实时变化

`LiveRegion` 在视图文字变化时播报。`core.LiveRegionPolite` 等用户空闲时播报；`LiveRegionAssertive` 立即打断。`cx.Announce` 播报一条消息。

```go
core.Text{ContentFunc: func() string { return fmt.Sprintf("购物车里有 %d 件商品", count.Get()) },
	LiveRegion: core.LiveRegionPolite}
```

## 焦点与键盘

在桌面、Web 和 Apple TV 上，能按的视图都是 Tab 停靠点。回车和空格按下聚焦的视图，方向键在标签、单选组和菜单中移动。

- `NoFocus` 去掉停靠点；`Focusable` 添加停靠点。
- `Style.FocusVisible` 只在键盘聚焦时画焦点环。
- `Ref.Focus()` 移动焦点；`core.FocusedRef(cx)` 记住焦点所在，以便之后恢复。
- 接了硬件键盘的手机也能聚焦可按的视图。

## 用户的设置

`cx.Env()` 报告 `ScreenReader()`、`ReduceMotion()`、`IncreaseContrast()`、`FontScale()` 和 `RTL()`。文本跟随用户的文字大小，除非设置了 `NoFontScaling`。
