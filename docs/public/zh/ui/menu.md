---
title: 菜单
description: 菜单、右键菜单和菜单项。
group: 组件
order: 52
---

`ui.Menu` 从按钮打开菜单项。`Presentation: base.PresentSheet` 改为从底部弹出面板。

```go preview=menu/basic height=280
ui.Menu{Trigger: ui.Button{Text: "操作", Variant: ui.ButtonSecondary}, Children: []core.Node{
	ui.MenuItem{Text: "重命名", Icon: lucide.Pencil, OnSelect: rename},
	ui.MenuItem{Text: "复制一份", Shortcut: "mod+d", OnSelect: duplicate},
	ui.MenuSeparator{},
	ui.MenuItem{Text: "删除", Variant: ui.MenuItemDanger, OnSelect: remove},
}}
```

菜单自己打开和关闭；`Open` 和 `OnOpenChange` 让应用控制它。

## 菜单项

- `ui.MenuItem`：`Text`、`Icon`、`Shortcut` 和 `OnSelect`。`Checked` 显示勾选；`Disabled` 禁用；`ui.MenuItemDanger` 标记为危险操作。
- `ui.MenuLabel` 是分组标题；`ui.MenuSeparator` 分隔分组。
- `ui.Submenu` 包含更多菜单项。`TextFunc` 就地更新文字；`Key` 让所在的行重新渲染时它仍保持打开。

```go preview=menu/checked height=320
ui.Menu{Trigger: ui.Button{Text: "显示", Variant: ui.ButtonGhost}, Children: []core.Node{
	ui.MenuLabel{Text: "排序方式"},
	ui.MenuItem{Text: "名称", Checked: func() bool { return sort.Get() == "name" }, OnSelect: func() { sort.Set("name") }},
	ui.MenuItem{Text: "日期", Checked: func() bool { return sort.Get() == "date" }, OnSelect: func() { sort.Set("date") }},
	ui.MenuSeparator{},
	ui.Submenu{Text: "分享", Children: []core.Node{
		ui.MenuItem{Text: "复制链接", OnSelect: copyLink},
		ui.MenuItem{Text: "邮件", OnSelect: emailLink},
	}},
}}
```

## 右键菜单

`ui.ContextMenu` 在右键或触屏长按时打开菜单项：

```go preview=menu/context height=220
ui.ContextMenu{Trigger: fileRow, Children: []core.Node{
	ui.MenuItem{Text: "打开", OnSelect: open},
	ui.MenuItem{Text: "删除", Variant: ui.MenuItemDanger, OnSelect: remove},
}}
```

## 键盘

按 Esc 或点击外部关闭菜单。方向键在菜单项间移动，右方向键打开子菜单，回车选择。

需要自己的外观？用 [`base.Menu`](../authoring/base.md#menu)。
