---
title: 列表
description: 任意数量的行，只构建可见的部分，支持选择。
group: 组件
order: 48
---

`ui.List` 在原生滚动视图上显示行，只构建靠近屏幕的行。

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

`Count` 给出行数，`Row` 构建一行，`Key` 给每行一个身份。行可能移动时，请用 ID 而不是下标：

```go
ui.List{Count: count, Key: func(i int) any { return items[i].ID }, Row: func(cx *core.Scope, row core.ListRow) core.Node {
	return ui.Text(items[row.Index()].Title, 13, ui.Regular, colors.Text)
}}
```

行高可以不同；`EstimatedSize` 是对尚未构建的行的估计。

`Header`、`Footer` 和 `Empty` 在行周围添加内容；`Gap` 和 `Columns` 控制排列。

## 选择

`ui.NewSelection(cx, multiple)` 创建选择。方向键移动选择，Shift 扩展选择，回车或双击调用 `OnActivate`。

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

- `OnSelectionChange` 在用户改变选择时运行，应用自己改变时不会。
- `TapSelects` 让手机上的点按选择而不是打开。
- `RowLabel` 为屏幕阅读器和按键查找给行命名。

## 加载与滚动

`OnLoadMore` 在接近末尾时运行。`Ref` 用 `ScrollToIndex` 和 `ScrollToEnd` 滚动。更多内容见[列表与滚动](../lists.md)。
