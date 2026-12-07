---
title: 捲動
description: 平台的捲動檢視，支援分頁、吸附、縮放和重新整理。
group: 元件
order: 49
---

`core.Scroll` 是平台自己的捲動檢視。它填滿容器，內容在其中捲動。

```go preview=scroll/basic height=240
core.Scroll{Style: core.Style{FlexGrow: 1}, Children: []core.Node{
	core.View{Style: core.Style{Padding: core.All(16), Gap: 12}, Children: rows},
}}
```

把內邊距放在內容上，讓捲軸貼著邊緣。

## 行為

`Behavior` 設定分頁、吸附、回彈，以及何時收起鍵盤：

```go preview=scroll/paging height=240
core.Scroll{
	Behavior: core.ScrollBehavior{
		Paging:                    true,
		KeyboardDismissMode:       core.KeyboardDismissOnDrag,
		KeyboardShouldPersistTaps: core.KeyboardTapsHandled,
	},
	Children: pages,
}
```

- `Horizontal` 橫向捲動。
- `MinZoomScale` 和 `MaxZoomScale` 允許雙指縮放。
- `HideIndicator` 隱藏捲軸；`Bar` 繪製自己的捲軸。

## 下拉重新整理

設定 `OnRefresh`，並在工作進行時設定 `Refreshing`：

```go
refreshing := core.NewSignal(cx, false)
core.Scroll{
	Refreshing: refreshing.Get,
	OnRefresh:  func() { refreshing.Set(true); reload(cx) },
	Children:   content,
}
```

## 用程式碼捲動

`Ref` 用 `ScrollTo` 和 `ScrollToEnd` 捲動。`ScrollBy` 按差值移動偏移，不打斷拖曳或慣性滑動，用於補償上方某列測得比估計更高的差值。內部的檢視可以用 `Reveal` 把自己捲動到可見：

```go
row.Reveal(core.RevealOptions{Vertical: core.ScrollAlignCenter, Animated: true})
```

`OnScroll` 報告偏移；`OffsetValues` 每幀跟隨它，用於隨捲動收起的標題欄。

`AnchorContent` 在上方新增內容時保持閱讀位置，比如載入更早的聊天訊息時。

## 邊緣

每個平台保留自己的邊緣效果：macOS 和 iOS 是回彈，Android 是拉伸，Windows 和 Linux 是停住。
