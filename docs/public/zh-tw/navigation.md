---
title: 導覽
description: 導覽棧、標題欄、模態框、選單和標籤欄。
group: 核心概念
order: 27
---

## 導覽棧

`base.NewNav` 儲存一個頁面棧：`Push` 開啟頁面，`Pop` 返回，`PopToRoot` 回到第一頁，`Replace` 替換頂部頁面。下面的頁面保持掛載並保留狀態。`ui.NavPage` 給頁面加上背景和 `ui.NavHeader`。

```go
nav := base.NewNav(cx, "inbox")

return nav.Stack(core.Style{FlexGrow: 1}, func(cx *core.Scope, route string, depth func() int) base.NavPage {
	if route == "inbox" {
		return ui.NavPage(cx, base.NavPage{Title: "收件箱", Children: []core.Node{
			ui.Button{Text: "開啟一條訊息", OnPress: func() { nav.Push("message") }},
		}}, ui.NavHeader{})
	}
	return ui.NavPage(cx, base.NavPage{Title: "訊息"}, ui.NavHeader{
		OnBack: func() { nav.Pop(1) }, BackLabel: "收件箱",
		Trailing: []core.Node{ui.IconButton{Icon: lucide.Archive, Label: "歸檔", Variant: ui.IconButtonGhost, OnPress: archive}},
	})
})
```

在 iOS 和 Android 上，標題欄、返回按鈕和轉場由系統繪製；其他平台由 `ui` 繪製。

- 頁面自己的 `Header` 替換標題，比如放一個搜尋框。
- `HeaderLargeTitle` 顯示大標題，頁面捲動時收起。
- `HeaderTitleStyle` 設定標題字型。
- `cx.OnBackPress` 在返回前執行，用於處理未儲存的修改。`NoPopOnSwipe` 關閉 iOS 的滑動返回。

## 全屏

`mobile.Immersive(cx, true)` 在手機上隱藏系統欄，`false` 恢復。頁面或對話框可以在顯示期間用 `StatusBar: core.StatusBarSetting{Immersive: core.ToggleOn}` 請求全屏。

## 模態框

`ui.Dialog` 在應用程式上方顯示一個介面；`ui.Sheet` 從底部滑出一個面板。兩者都在按 Esc 或點選外部時關閉。

```go
ui.Dialog{
	Open:         dialog.Get,
	OnOpenChange: func(open bool, _ base.Reason) { dialog.Set(open) },
	Title:        "重新命名",
	Description:  "新名稱會顯示在所有地方。",
	Children:     []core.Node{ui.Input{Value: name.Get, OnChange: name.Set}},
	Footer: []core.Node{
		ui.Button{Text: "取消", Variant: ui.ButtonSecondary, OnPress: func() { dialog.Set(false) }},
		ui.Button{Text: "儲存", OnPress: save},
	},
}
```

`ui.AlertDialog` 請使用者確認，`cx.ShowAlert` 顯示系統的提醒框（[對話框](ui/dialog.md)）。

## 選單

`ui.Menu` 從按鈕開啟選單項。`ui.ContextMenu` 在右鍵或長按時開啟。`ui.Popover`、`ui.HoverCard` 和 `ui.Tooltip` 在控制項旁顯示其他內容。

```go
ui.Menu{Trigger: ui.Button{Text: "操作", Variant: ui.ButtonSecondary}, Children: []core.Node{
	ui.MenuItem{Text: "重新命名", OnSelect: rename},
	ui.MenuItem{Text: "複製一份", OnSelect: duplicate},
	ui.MenuItem{Text: "刪除", Variant: ui.MenuItemDanger, OnSelect: remove},
}}
```

彈出框的 `OnPress` 返回 false 時保持關閉，適合只在某些情況下先詢問的操作：

```go
ui.Popover{Trigger: ui.Button{Text: "釋出", Disabled: nothingToShip}, OnPress: func() bool {
	if !protected() {
		ship()
	}
	return protected()
}, Children: []core.Node{confirmShip}}
```

## 標籤

- `ui.Tabs` 是分段控制項或標籤清單。
- `ui.Sidebar` 放桌面側欄的分割槽。
- `ui.TabShell` 把應用程式的頂層分割槽放在標籤欄旁邊。使用系統圖示時，在 iOS 和 Android 上用系統標籤欄，其他平台自己繪製。`BarHidden` 在詳情頁隱藏它。
- `mobile.TabBar` 是 iOS 和 Android 的系統標籤欄，帶液態玻璃或 Material 外觀。`Badge` 顯示數字或小紅點。

```go
mobile.TabBar{
	Items: []mobile.TabBarItem{{Title: "首頁", Icon: "house"}, {Title: "搜尋", Icon: "magnifyingglass"}},
	Selected: func() int { return tab.Get() },
	OnChange: func(i int) { tab.Set(i) },
}
```

`mobile.IsAvailable(cx)` 說明系統標籤欄是否顯示；其他平台請用 `ui.Tabs`。
