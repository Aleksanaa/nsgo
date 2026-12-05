---
title: 标签页
description: 标签列表、分段控件和标签栏。
group: 组件
order: 50
---

`ui.Tabs` 从少量值中选一个，以分段控件或标签列表显示。所选值对应的内容由应用显示。

```go preview=tabs/basic
section := core.NewSignal(cx, "overview")
ui.Tabs[string]{
	Options: []ui.Option[string]{
		{Value: "overview", Label: "概览"},
		{Value: "activity", Label: "动态"},
		{Value: "settings", Label: "设置"},
	},
	Value:    section.Get,
	OnChange: section.Set,
	Label:    "分区",
}
```

## 变体与尺寸

- `Variant`：`TabsSegmented`（默认）或 `TabsUnderline`。
- `Size`：`SizeDefault`、`SizeSmall` 或 `SizeLarge`。
- `Equal` 让各标签等宽。
- 选项可以有 `Icon`、`Disabled` 或自己的 `Content`。

```go preview=tabs/underline
ui.Tabs[string]{Variant: ui.TabsUnderline, Equal: true, Size: ui.SizeSmall, Options: tabs, Value: section.Get, OnChange: section.Set}
```

## 标签栏

`ui.TabShell` 把应用的顶层分区放在标签栏旁边，标签栏可以在底部或侧边。使用系统图标时，在 iOS 和 Android 上用系统标签栏，其他平台自己绘制。切换分区时保留各分区的状态。

`mobile.TabBar` 只是 iOS 和 Android 的系统标签栏；在其他平台上不占空间。

见[导航](../navigation.md#标签)。

## 键盘

标签列表是一个 Tab 停靠点；方向键在标签之间移动。

需要自己的外观？用 [`base.Tabs`](../authoring/base.md#tabs)。
