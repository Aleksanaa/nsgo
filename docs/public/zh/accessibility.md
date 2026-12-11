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

`cx.Env()` 报告 `ScreenReader()`、`ReduceMotion()`、`IncreaseContrast()`、`Captions()`、`MonoAudio()`、`DifferentiateWithoutColor()`、`DimFlashingLights()`、`SwitchControl()`、`FontScale()` 和 `RTL()`。每一项都是随系统变化更新的 signal，在没有对应系统 API 的目标上返回 `false`：

- `Captions()`：iOS、tvOS、macOS 和 Android。
- `MonoAudio()`：iOS、tvOS、Android 和 Windows。
- `DifferentiateWithoutColor()`：iOS、tvOS、macOS 和 watchOS。
- `DimFlashingLights()`：iOS、tvOS（16.4+）和 macOS（13.3+）。
- `SwitchControl()`：iOS、tvOS、macOS、watchOS 和 Android（开关控制）。

文本跟随用户的文字大小，除非设置了 `NoFontScaling`。

在 iPhone 上，NSGo 会将 13 pt 正文字号映射到系统的 17 pt 正文字号。向 `nsgo.Run` 传入 `nsgo.UseAuthoredFontSizes()` 可使用应用自身的字号作为动态字体的基准。

## 画布无障碍

自绘的 `core.Canvas` 控件通过 `Drawing.Node(core.CanvasNode{...})` 向屏幕阅读器和 `nsgotest` 暴露语义子节点。每个节点可携带 `ID`、`Bounds`、`Role`、`Label`、`Hint`、数值范围（`Value`、`Min`、`Max`、`Step`）和 `ValueText`、状态（`Selected`、`Disabled`、`Expanded`、三态 `Checked`、`Busy`）、`Live` 区域以及 `Actions`。在 `core.Canvas.OnAccessibilityAction` 中处理屏幕阅读器操作，并用 `Ref.SetAccessibilityFocusNode(id)` 以编程方式移动焦点。

## 目标平台支持

| 目标 | 辅助技术 | 标准视图 | `CanvasNode` |
| --- | --- | --- | --- |
| macOS | 旁白（`NSAccessibility`） | 支持 | 支持 |
| iOS | 旁白（`UIAccessibility`） | 支持 | 支持 |
| tvOS | 旁白（`UIAccessibility` + Focus Engine） | 支持 | 支持 |
| Android | TalkBack（`AccessibilityNodeInfo` / `AccessibilityNodeProvider`） | 支持 | 支持 |
| Windows | 讲述人 / NVDA（UI Automation） | 支持（标准 UIA 模式；无自定义操作菜单） | 部分支持（`Invoke`、`RangeValue`、`Toggle`、`ExpandCollapse`、`SelectionItem`、实时区域和焦点；`CanvasActionScroll` / `CanvasActionDismiss` 降级为键盘或指针交互） |
| Linux | Orca（GTK 4 `GtkAccessible` / AT-SPI） | 部分支持（GTK 无分组与自定义操作菜单） | 支持 |
| Web | VoiceOver / NVDA / JAWS（WAI-ARIA DOM） | 支持（标准键盘操作；无自定义操作菜单） | 支持 |
| watchOS | 旁白（SwiftUI 修饰符） | 部分支持（标签、提示、值、特征、数码表冠；无实时区域与编程焦点） | 不支持（安全空操作；画布正常绘制并保留视图级标签/提示） |
| HarmonyOS | 鸿蒙屏幕朗读（ArkUI） | 部分支持（标签、提示、禁用/无效、`Announce`；暂未接入角色、焦点与操作） | 不支持（安全空操作；画布正常绘制并保留视图级标签/提示） |
| 小程序 | 宿主 ARIA 属性 | 部分支持（角色、标签、状态、`aria-live`；无范围值、焦点与操作） | 不支持（安全空操作；画布正常绘制并保留视图级 ARIA） |
| 小游戏 | 无（纯画布运行时） | 降级（保留在引擎与 `nsgotest` 中；无宿主无障碍树） | 不支持（安全空操作；可在 `nsgotest` 中检查） |
| TUI | 终端模拟器屏幕阅读器 | 降级（支持键盘 Tab 焦点；无系统无障碍树） | 不支持（空白单元格容器；可在 `nsgotest` 中检查） |
