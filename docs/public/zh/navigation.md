---
title: 导航
description: 导航栈、标题栏、模态框、菜单和标签栏。
group: 核心概念
order: 27
---

## 导航栈

`base.NewNav` 保存一个页面栈：`Push` 打开页面，`Pop` 返回，`PopToRoot` 回到第一页，`Replace` 替换顶部页面。下面的页面保持挂载并保留状态。`ui.NavPage` 给页面加上背景和 `ui.NavHeader`。

```go
nav := base.NewNav(cx, "inbox")

return nav.Stack(core.Style{FlexGrow: 1}, func(cx *core.Scope, route string, depth func() int) base.NavPage {
	if route == "inbox" {
		return ui.NavPage(cx, base.NavPage{Title: "收件箱", Children: []core.Node{
			ui.Button{Text: "打开一条消息", OnPress: func() { nav.Push("message") }},
		}}, ui.NavHeader{})
	}
	return ui.NavPage(cx, base.NavPage{Title: "消息"}, ui.NavHeader{
		OnBack: func() { nav.Pop(1) }, BackLabel: "收件箱",
		Trailing: []core.Node{ui.IconButton{Icon: lucide.Archive, Label: "归档", Variant: ui.IconButtonGhost, OnPress: archive}},
	})
})
```

在 iOS 和 Android 上，标题栏、返回按钮和转场由系统绘制；其他平台由 `ui` 绘制。

- 页面自己的 `Header` 替换标题，比如放一个搜索框。
- `HeaderLargeTitle` 显示大标题，页面滚动时收起。
- `HeaderTitleStyle` 设置标题字体。
- `cx.OnBackPress` 在返回前运行，用于处理未保存的修改。`NoPopOnSwipe` 关闭 iOS 的滑动返回。

## 全屏

`mobile.Immersive(cx, true)` 在手机上隐藏系统栏，`false` 恢复。页面或对话框可以在显示期间用 `StatusBar: core.StatusBarSetting{Immersive: core.ToggleOn}` 请求全屏。

## 模态框

`ui.Dialog` 在应用上方显示一个界面；`ui.Sheet` 从底部滑出一个面板。两者都在按 Esc 或点击外部时关闭。

```go
ui.Dialog{
	Open:         dialog.Get,
	OnOpenChange: func(open bool, _ base.Reason) { dialog.Set(open) },
	Title:        "重命名",
	Description:  "新名称会显示在所有地方。",
	Children:     []core.Node{ui.Input{Value: name.Get, OnChange: name.Set}},
	Footer: []core.Node{
		ui.Button{Text: "取消", Variant: ui.ButtonSecondary, OnPress: func() { dialog.Set(false) }},
		ui.Button{Text: "保存", OnPress: save},
	},
}
```

`ui.AlertDialog` 请用户确认，`cx.ShowAlert` 显示系统的提醒框（[对话框](ui/dialog.md)）。

## 菜单

`ui.Menu` 从按钮打开菜单项。`ui.ContextMenu` 在右键或长按时打开。`ui.Popover`、`ui.HoverCard` 和 `ui.Tooltip` 在控件旁显示其他内容。

```go
ui.Menu{Trigger: ui.Button{Text: "操作", Variant: ui.ButtonSecondary}, Children: []core.Node{
	ui.MenuItem{Text: "重命名", OnSelect: rename},
	ui.MenuItem{Text: "复制一份", OnSelect: duplicate},
	ui.MenuItem{Text: "删除", Variant: ui.MenuItemDanger, OnSelect: remove},
}}
```

弹出框的 `OnPress` 返回 false 时保持关闭，适合只在某些情况下先询问的操作：

```go
ui.Popover{Trigger: ui.Button{Text: "发布", Disabled: nothingToShip}, OnPress: func() bool {
	if !protected() {
		ship()
	}
	return protected()
}, Children: []core.Node{confirmShip}}
```

## 标签

- `ui.Tabs` 是分段控件或标签列表。
- `ui.Sidebar` 放桌面侧栏的分区。
- `ui.TabShell` 把应用的顶层分区放在标签栏旁边。当所有标签都是带 `SystemIcon` 或 `Icon` 的分区时，在 iOS 和 Android 上用系统标签栏，其他平台自己绘制。`BarHidden` 在详情页隐藏它。
  - `ShellTab.TestID` 命名绘制栏里的标签或操作按钮（以及系统栏项的标识符），方便测试按 ID 点击和断言选中态；需要命名分区容器视图时用 `ShellTab.SectionTestID`。
  - 设置 `ShellTab.OnPress`（可搭配 `Variant: ui.ShellTabAccent`，纯图标操作搭配 `Label`/`LabelFunc`）可在栏里放一个操作按钮（例如打开面板的 `+`）：点击时只执行回调、不改变 `Selected`，无障碍角色为按钮而非标签。包含操作项的 `TabShell` 在所有平台都会回退到绘制栏。
- `mobile.TabBar` 是 iOS 和 Android 的系统标签栏，带液态玻璃或 Material 外观。`Badge` 显示数字或小红点，`TabBarItem.TestID` 设置各项标识符。

```go
mobile.TabBar{
	Items: []mobile.TabBarItem{{Title: "首页", Icon: "house"}, {Title: "搜索", Icon: "magnifyingglass"}},
	Selected: func() int { return tab.Get() },
	OnChange: func(i int) { tab.Set(i) },
}
```

`mobile.IsAvailable(cx)` 说明系统标签栏是否显示；其他平台请用 `ui.Tabs`。
