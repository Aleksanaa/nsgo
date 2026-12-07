---
title: 元件參考
description: 最常用的元件，以及它們的變體、狀態和無障礙。
group: 元件
order: 40
---

這些是 `ui` 的元件：帶樣式、跟隨主題、支援無障礙。每頁都從最短的範例開始。[線上體驗](https://nsgo.dev/gallery/)可以在瀏覽器中檢視每個元件的演示。

## 觸控尺寸和形態

元件在所有裝置上都是同一尺寸和形態。在根上呼叫 `ui.SetAdapt`，讓觸控裝置得到更大的控制項和底部面板：

```go
func Root(cx *core.Scope) core.Node {
	ui.SetAdapt(cx, ui.AdaptAuto)
	// ...
}
```

- 預設的 `ui.AdaptNone` 在所有裝置上保持桌面形態；`ui.AdaptAuto` 在手機和平板上（包括瀏覽器中）使用觸控形態；`ui.AdaptTouch` 在所有裝置上使用觸控形態。
- 觸控形態下，按鈕高 40、44 和 48 點，輸入框與預設按鈕等高，表單列至少 48 點，對話框、選單和選擇器從底部彈出面板。
- 更深處的 `SetAdapt` 只作用於它自己的子樹。

## 操作

- [按鈕](ui/button.md)：按鈕、圖示按鈕和連結。

## 文字與輸入

- [文字](ui/text.md)：段落、span 和連結。
- [輸入框](ui/input.md)：文字欄位。
- [核取方塊](ui/checkbox.md)、[開關](ui/switch.md)、[選擇器](ui/select.md)和[滑桿](ui/slider.md)。

## 集合

- [清單](ui/list.md)：任意數量的行，支援選擇。
- [捲動](ui/scroll.md)：支援分頁、吸附、縮放和重新整理的捲動檢視。

## 導覽

- [分頁](ui/tabs.md)：標籤清單、分段控制項和系統標籤欄。

## 浮層

- [對話框](ui/dialog.md)：模態框、底部面板和提醒框。
- [選單](ui/menu.md)：選單和右鍵選單。

## 通知訊息

`ui.Toaster` 顯示會自動消失的簡短訊息。`Limit` 讓它們排隊，`ToastContent.Action` 新增按鈕，`Toasts.Style` 統一修改樣式。

## 線上體驗中的更多元件

表格、圖表、程式碼編輯器、富文字、終端機、停靠面板、命令面板，以及顏色、日期和表情選擇器。

一些較大的元件可以複製到你的應用程式裡修改：聊天、程式碼編輯器、提交圖、差異檢視、檔案選擇器、流程圖、富文字編輯器和終端機。見[複製元件](copying-components.md)。
