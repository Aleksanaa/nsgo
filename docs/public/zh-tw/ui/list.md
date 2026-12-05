---
title: 清單
description: 任意數量的行，只建置可見的部分，支援選擇。
group: 元件
order: 48
---

`ui.List` 在原生捲動檢視上顯示行，只建置靠近螢幕的行。

```go preview=list/basic height=280
ui.List{
	Count:         func() int { return len(items) },
	Key:           func(i int) any { return items[i].ID },
	EstimatedSize: 44,
	Row: func(cx *core.Scope, row core.ListRow) core.Node {
		item := items[row.Index()]
		return ui.Text(item.Title, 13, ui.Regular, colors.Text)
	},
}
```

## 行

`Count` 給出行數，`Row` 建置一行，`Key` 給每行一個身份。行可能移動時，請用 ID 而不是下標：

```go
ui.List{Count: count, Key: func(i int) any { return items[i].ID }, Row: func(cx *core.Scope, row core.ListRow) core.Node {
	return ui.Text(items[row.Index()].Title, 13, ui.Regular, colors.Text)
}}
```

行高可以不同；`EstimatedSize` 是對尚未建置的行的估計。

`Header`、`Footer` 和 `Empty` 在行周圍新增內容；`Gap` 和 `Columns` 控制排列。

## 選擇

`ui.NewSelection(cx, multiple)` 建立選擇。方向鍵移動選擇，Shift 擴充選擇，回車或雙擊呼叫 `OnActivate`。

```go preview=list/selection height=320
selected := ui.NewSelection(cx, true)
ui.List{
	Count:      count,
	Key:        func(i int) any { return items[i].ID },
	Selection:  selected,
	OnActivate: func(i int) { open(items[i]) },
	RowLabel:   func(i int) string { return items[i].Title },
	Row:        func(cx *core.Scope, row core.ListRow) core.Node { return rowContent(cx, items[row.Index()]) },
}
```

- `OnSelectionChange` 在使用者改變選擇時執行，應用程式自己改變時不會。
- `TapSelects` 讓手機上的點按選擇而不是開啟。
- `RowLabel` 為螢幕閱讀器和按鍵查詢給行命名。

## 載入與捲動

`OnLoadMore` 在接近末尾時執行。`Ref` 用 `ScrollToIndex` 和 `ScrollToEnd` 捲動。更多內容見[清單與捲動](../lists.md)。
