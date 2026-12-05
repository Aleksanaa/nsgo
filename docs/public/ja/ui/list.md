---
title: リスト
description: 見える分だけを作る、任意の数の行と選択。
group: コンポーネント
order: 48
---

`ui.List` はネイティブのスクロールビューに行を表示し、画面に近い行だけを作ります。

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

`Count` が行数、`Row` が 1 行を作り、`Key` が各行に識別子を与えます。行が動く可能性があるなら、インデックスではなく ID を使ってください。

```go
ui.List{Count: count, Key: func(i int) any { return items[i].ID }, Row: func(cx *core.Scope, row core.ListRow) core.Node {
	return ui.Text(items[row.Index()].Title, 13, ui.Regular, colors.Text)
}}
```

行の高さはばらばらでもかまいません。`EstimatedSize` はまだ作られていない行の見積もりです。

`Header`、`Footer`、`Empty` で行の周りに内容を足し、`Gap` と `Columns` で並べ方を決めます。

## 選択

`ui.NewSelection(cx, multiple)` で選択を作ります。矢印キーで移動し、Shift で広げ、Return かダブルクリックで `OnActivate` を呼びます。

```go preview=list/selection height=320
selected := ui.NewSelection(cx, true)
ui.List{
	Count: count, Key: func(i int) any { return items[i].ID },
	Selection: selected,
	OnActivate: func(i int) { open(items[i]) },
	RowLabel:   func(i int) string { return items[i].Title },
	Row: func(cx *core.Scope, row core.ListRow) core.Node { return rowContent(cx, items[row.Index()]) },
}
```

- `OnSelectionChange` はユーザーが選択を変えたときに実行され、アプリが変えたときは実行されません。
- `TapSelects` はスマートフォンでタップを開くのではなく選択にします。
- `RowLabel` はスクリーンリーダーとタイプアヘッドのために行に名前を付けます。

## 読み込みとスクロール

`OnLoadMore` は末尾に近づくと実行されます。`Ref` の `ScrollToIndex` と `ScrollToEnd` でスクロールします。詳しくは[リストとスクロール](../lists.md)を参照してください。
