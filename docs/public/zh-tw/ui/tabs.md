---
title: 分頁
description: 標籤清單、分段控制項和標籤欄。
group: 元件
order: 50
---

`ui.Tabs` 從少量值中選一個，以分段控制項或標籤清單顯示。所選值對應的內容由應用程式顯示。

```go preview=tabs/basic
section := core.NewSignal(cx, "overview")
ui.Tabs[string]{
	Options: []ui.Option[string]{
		{Value: "overview", Label: "概覽"},
		{Value: "activity", Label: "動態"},
		{Value: "settings", Label: "設定"},
	},
	Value:    section.Get,
	OnChange: section.Set,
	Label:    "分割槽",
}
```

## 變體與尺寸

- `Variant`：`TabsSegmented`（預設）或 `TabsUnderline`。
- `Size`：`SizeDefault`、`SizeSmall` 或 `SizeLarge`。
- `Equal` 讓各標籤等寬。
- 選項可以有 `Icon`、`Disabled` 或自己的 `Content`。

```go preview=tabs/underline
ui.Tabs[string]{Variant: ui.TabsUnderline, Equal: true, Size: ui.SizeSmall, Options: tabs, Value: section.Get, OnChange: section.Set}
```

## 標籤欄

`ui.TabShell` 把應用程式的頂層分割槽放在標籤欄旁邊，標籤欄可以在底部或側邊。使用系統圖示時，在 iOS 和 Android 上用系統標籤欄，其他平台自己繪製。切換分割槽時保留各分割槽的狀態。

`mobile.TabBar` 只是 iOS 和 Android 的系統標籤欄；在其他平台上不佔空間。

見[導覽](../navigation.md#標籤)。

## 鍵盤

標籤清單是一個 Tab 停靠點；方向鍵在標籤之間移動。

需要自己的外觀？用 [`base.Tabs`](../authoring/base.md#tabs)。
