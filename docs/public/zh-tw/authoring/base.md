---
title: 無樣式元件
description: NSGo 自己的無外觀控制項，可以逐個部分設定樣式，或在其上建置帶樣式的元件程式庫。
group: 撰寫元件
order: 103
---

`base` 包含 `ui` 的每個控制項，有行為、狀態和無障礙，但沒有外觀。每個部分接受 `Class`、`Style` 和 `StyleFunc`（[部分與狀態](parts.md)），所以你可以給它自己的設計，或像 `ui` 那樣包裝它（[外觀與主題](looks.md)）。線上體驗中，每個控制項都與它的 `ui` 形式並列展示。

控制項接受 `Invalid` 來跟隨校驗 訊號，用 `aria-invalid:` 設定樣式。

## Button

`base.Button` 的外觀來自 `Style`，內容來自 `Children`：

```go
base.Button{
	Label:   "儲存",
	OnPress: func(core.PressEvent) { save() },
	Style: core.Style{Background: core.RGB(0x007aff), Padding: core.Symmetric(8, 14), CornerRadius: 8, AlignSelf: core.AlignStart,
		Active: &core.Style{Opacity: core.Alpha(0.85)}},
	Children: []core.Node{core.Text{Content: "儲存", Style: core.Style{Color: core.RGB(0xffffff)}}},
}
```

`Disabled`、`Busy`、`Selected` 和 `Expanded` 把狀態告訴樣式和螢幕閱讀器。`OnPressDown` 和 `OnPressUp` 用於按下反饋。

## Checkbox

方框一個樣式，指示器一個樣式，再加上你的標記：

```go
base.Checkbox{
	Checked:        done.Get,
	OnChange:       done.Set,
	Label:          "記住我",
	Style:          core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 8},
	IndicatorStyle: core.Style{Width: core.Pt(18), Height: core.Pt(18), BorderWidth: 1, CornerRadius: 5},
	Indicator:      core.Icon{SVG: lucide.Check(), Style: core.Style{FontSize: 14}},
	Children:       []core.Node{core.Text{Content: "記住我"}},
}
```

`checked:` 類名能作用到指示器。`OnChangeEvent` 還能拿到按下時的修飾鍵，用於 Shift 範圍選擇。

## Switch

一個軌道和一個滑桿，然後是標籤：

```go
base.Switch{
	Checked:    dark.Get,
	OnChange:   dark.Set,
	Label:      "深色外觀",
	Style:      core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 8},
	TrackStyle: core.Style{Width: core.Pt(38), Height: core.Pt(22), CornerRadius: 11},
	ThumbStyle: core.Style{Width: core.Pt(18), Height: core.Pt(18), CornerRadius: 9},
}
```

## Slider

`base.Slider` 接受 `base.SingleValue(v)` 或 `base.RangeValue(low, high)`，軌道、指示器和滑桿分別設定樣式：

```go
level := core.NewSignal(cx, 3.0)
base.Slider{
	Value:      func() base.SliderValue { return base.SingleValue(level.Get()) },
	OnChange:   func(v base.SliderValue) { level.Set(v.End) },
	Min:        func() float64 { return 0 },
	Max:        func() float64 { return 10 },
	Step:       func() float64 { return 1 },
	Label:      "等級",
	Style:      core.Style{Height: core.Pt(28)},
	TrackStyle: core.Style{Height: core.Pt(4), CornerRadius: 2},
	ThumbStyle: core.Style{Width: core.Pt(18), Height: core.Pt(18), CornerRadius: 9},
}
```

`Axis` 讓它豎直，`Marks` 新增刻度，`OnChangeEnd` 在拖動結束時報告。

## Rating

`base.Rating` 根據每顆星的填充程度（0 到 1）繪製它：

```go
base.Rating{
	Value:    score.Get,
	OnChange: score.Set,
	Half:     true,
	Label:    "評分",
	Star: func(i int, fill func() float64) core.Node {
		return core.Icon{SVGFunc: func() *core.SVG { return starOf(fill()) }}
	},
}
```

`Half` 允許半星。它是一個可調節的 Tab 停靠點。

## Select

`base.Select` 接受條目和一個 `*string` 值，`nil` 表示未選。觸發器、彈出框和行分別設定樣式：

```go
choice := core.NewSignal[*string](cx, nil)
base.Select{
	Items: func() []base.SelectItem {
		return []base.SelectItem{{Value: "s", Title: "小"}, {Value: "m", Title: "中"}}
	},
	Value:      choice.Get,
	OnChange:   choice.Set,
	Label:      "尺寸",
	Style:      core.Style{Height: core.Pt(28), Padding: core.Symmetric(4, 10), BorderWidth: 1, CornerRadius: 6},
	PopupStyle: core.Style{Padding: core.All(4), CornerRadius: 8},
	ItemStyle:  core.Style{Padding: core.Symmetric(4, 8), CornerRadius: 4},
}
```

同一 `Group` 的條目共用一個標題；`SearchField` 新增搜尋；`Cleanable` 新增清除按鈕。

## Tabs

`base.Tabs` 包含 `base.Tab`，用 `IndicatorStyle` 繪製指示器：

```go
base.Tabs{Label: "分割槽", IndicatorStyle: core.Style{Height: core.Pt(2), Background: core.RGB(0x007aff)}, Children: []core.Node{
	base.Tab{Label: "概覽", Selected: func() bool { return section.Get() == "overview" },
		OnPress: func(core.PressEvent) { section.Set("overview") }, Children: []core.Node{core.Text{Content: "概覽"}}},
	base.Tab{Label: "動態", Selected: func() bool { return section.Get() == "activity" },
		OnPress: func(core.PressEvent) { section.Set("activity") }, Children: []core.Node{core.Text{Content: "動態"}}},
}}
```

## Dialog

`base.Dialog` 接受背景、層和彈出框的樣式，`Animation` 或 `TransitionShader`，以及你的子元素。`OnConfirm` 在按回車時執行。`Presentation` 選擇 iOS 的呈現方式。`base.Sheet` 從任意邊滑出；`base.Popover` 錨定在觸發器上。`base.ShowAlertDialog` 顯示系統的提醒框：

```go
base.ShowAlertDialog(cx, base.AlertDialog{
	Title: "刪除這條筆記？",
	Actions: []core.AlertAction{
		{Label: "取消", Role: core.AlertCancel},
		{Label: "刪除", Role: core.AlertDestructive},
	},
}, func(label string) {
	if label == "刪除" {
		remove()
	}
})
```

## Menu

`base.Menu` 從你的觸發器開啟選單項，`base.ContextMenu` 在指標處開啟。`Checked` 讓選單項可勾選，`Indicator` 繪製它的標記：

```go
base.Menu{Trigger: core.Text{Content: "操作"}, Children: []core.Node{
	base.MenuItem{Label: "顯示側邊欄", Checked: sidebar.Get, OnSelect: func() { sidebar.Set(!sidebar.Get()) }},
	base.Submenu{Label: "分享", Children: []core.Node{
		base.MenuItem{Label: "複製連結", OnSelect: copyLink},
		base.MenuItem{Label: "郵件", OnSelect: emailLink},
	}},
}}
```

## EmojiPicker

`base.EmojiPicker` 按應用程式語言中的名稱搜尋所有表情，帶分類、最近使用和膚色：

```go
base.EmojiPicker{
	Recent:   recent.Get,
	OnSelect: func(e base.Emoji) { insert(e.Emoji) },
	Style:    core.Style{Width: core.Pt(320), Height: core.Pt(360)},
}
```

`ui.EmojiPicker` 是帶主題的形式。
