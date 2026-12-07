---
title: スクロール
description: ページング、スナップ、ズーム、更新つきのプラットフォームのスクロールビュー。
group: コンポーネント
order: 49
---

`core.Scroll` はプラットフォームのスクロールビューです。コンテナを満たし、その中で内容がスクロールします。

```go preview=scroll/basic height=240
core.Scroll{Style: core.Style{FlexGrow: 1}, Children: []core.Node{
	core.View{Style: core.Style{Padding: core.All(16), Gap: 12}, Children: rows},
}}
```

パディングは内容に付け、スクロールバーを端に保ちます。

## 動作

`Behavior` はページング、スナップ、バウンス、キーボードを閉じるタイミングを設定します。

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

- `Horizontal` で横にスクロールします。
- `MinZoomScale` と `MaxZoomScale` でピンチズームを許可します。
- `HideIndicator` でスクロールバーを隠し、`Bar` で自前のものを描きます。

## 引っ張って更新

`OnRefresh` を設定し、処理中は `Refreshing` を設定します。

```go
refreshing := core.NewSignal(cx, false)
core.Scroll{
	Refreshing: refreshing.Get,
	OnRefresh:  func() { refreshing.Set(true); reload(cx) },
	Children:   content,
}
```

## コードからスクロール

`Ref` の `ScrollTo` と `ScrollToEnd` でスクロールします。`ScrollBy` はドラッグや慣性を止めずにオフセットを差分だけ動かし、見積もりより高く測られた上の行を補正するのに使います。中のビューは `Reveal` で自分を見える位置までスクロールさせます。

```go
row.Reveal(core.RevealOptions{Vertical: core.ScrollAlignCenter, Animated: true})
```

`OnScroll` はオフセットを報告し、`OffsetValues` は毎フレームそれを追い、スクロールで畳むヘッダーに使います。

`AnchorContent` は、古いチャットメッセージを読み込むときのように上に内容が追加されても読んでいる位置を保ちます。

## 端の効果

各プラットフォームは自分の端の効果を保ちます。macOS と iOS はラバーバンド、Android はストレッチ、Windows と Linux は停止です。
