---
title: 组件参考
description: 最常用的组件，以及它们的变体、状态和无障碍。
group: 组件
order: 40
---

这些是 `ui` 的组件：带样式、跟随主题、支持无障碍。每页都从最短的示例开始。[在线体验](https://nsgo.dev/gallery/)可以在浏览器中查看每个组件的演示。

## 触控尺寸和形态

组件在所有设备上都是同一尺寸和形态。在根上调用 `ui.SetAdapt`，让触控设备得到更大的控件和底部面板：

```go
func Root(cx *core.Scope) core.Node {
	ui.SetAdapt(cx, ui.AdaptAuto)
	// ...
}
```

- 默认的 `ui.AdaptNone` 在所有设备上保持桌面形态；`ui.AdaptAuto` 在手机和平板上（包括浏览器中）使用触控形态；`ui.AdaptTouch` 在所有设备上使用触控形态。
- 触控形态下，按钮高 40、44 和 48 点，输入框与默认按钮等高，表单行至少 48 点，对话框、菜单和选择器从底部弹出面板。
- 更深处的 `SetAdapt` 只作用于它自己的子树。

## 操作

- [按钮](ui/button.md)：按钮、图标按钮和链接。

## 文本与输入

- [文本](ui/text.md)：段落、span 和链接。
- [输入框](ui/input.md)：文本框。
- [复选框](ui/checkbox.md)、[开关](ui/switch.md)、[选择器](ui/select.md)和[滑块](ui/slider.md)。

## 集合

- [列表](ui/list.md)：任意数量的行，支持选择。
- [滚动](ui/scroll.md)：支持分页、吸附、缩放和刷新的滚动视图。

## 导航

- [标签页](ui/tabs.md)：标签列表、分段控件和系统标签栏。

## 浮层

- [对话框](ui/dialog.md)：模态框、底部面板和提醒框。
- [菜单](ui/menu.md)：菜单和右键菜单。

## 提示条

`ui.Toaster` 显示会自动消失的简短消息。`Limit` 让它们排队，`ToastContent.Action` 添加按钮，`Toasts.Style` 统一修改样式。

## 在线体验中的更多组件

表格、图表、代码编辑器、富文本、终端、停靠面板、命令面板，以及颜色、日期和表情选择器。

一些较大的组件可以复制到你的应用里修改：聊天、代码编辑器、提交图、差异视图、文件选择器、流程图、富文本编辑器和终端。见[复制组件](copying-components.md)。
