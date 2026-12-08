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

`ui.TabShell` 把应用的顶层分区放在标签栏旁边，标签栏可以在底部或侧边。当所有标签都是带 `SystemIcon` 或 `Icon` 的分区时，在 iOS 和 Android 上用系统标签栏，其他平台自己绘制。切换分区时保留各分区的状态。

- `ShellTab.TestID` 标识绘制栏里的标签或操作按钮（以及系统栏上的对应项），便于用 `app.Press("id:...")` 点击并通过 `Props.Selected` 检查选中态；分区容器视图的 ID 用 `ShellTab.SectionTestID`。
- 给某一项设置 `ShellTab.OnPress` 可在标签栏中放置操作按钮（例如居中打开表单的 `+`）：点击时运行回调而不改变 `Selected`，无障碍角色为按钮而非标签，并支持 `Variant: ui.ShellTabAccent` 和纯图标时的 `Label`/`LabelFunc`。由于系统标签栏只支持可选中的标签，包含操作项的 `TabShell` 在 iOS 和 Android 上也会回退到绘制栏。

```go
ui.TabShell{
	Tabs: []ui.ShellTab{
		{Text: "首页", Icon: lucide.House, TestID: "tab-home", Content: home},
		{Icon: lucide.Plus, Label: "新建", Variant: ui.ShellTabAccent, TestID: "tab-new", OnPress: openSheet},
		{Text: "更多", Icon: lucide.Menu, TestID: "tab-more", Content: more},
	},
	Selected: selected.Get,
	OnChange: selected.Set,
}
```

`mobile.TabBar` 只是 iOS 和 Android 的系统标签栏；在其他平台上不占空间。`TabBarItem.TestID` 可为每个原生项设置标识符。

见[导航](../navigation.md#标签)。

## 键盘

标签列表是一个 Tab 停靠点；方向键在标签之间移动。

需要自己的外观？用 [`base.Tabs`](../authoring/base.md#tabs)。
