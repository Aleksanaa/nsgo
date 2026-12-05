---
title: アクセシビリティ
description: スクリーンリーダーとキーボードのためのラベル、ロール、値、アクション、フォーカス。
group: コアコンセプト
order: 32
---

`ui` のコンポーネントはもともとアクセシブルです。このページは自分で作るビューのためのものです。

## スクリーンリーダーが読むもの

- `Label`：読み上げる内容。ラベルのないテキストは内容を読みます。
- `Role`：それが何か。`core.RoleButton`、`RoleHeader`、`RoleCheckbox`、`RoleAdjustable` など。
- `Hint`：操作すると何が起きるか。
- `LabelFunc` と `HintFunc` は言語の切り替えなどのシグナルに従います。

```go
core.View{
	Role:  core.RoleButton,
	Label: "Add to cart",
	Hint:  "Adds the item and opens the cart",
	OnPress: add,
	Children: []core.Node{core.Icon{SVG: lucide.ShoppingCart}},
}
```

`Accessible` はグループを 1 つの要素として読み、カードの名前と価格を続けて読みます。

```go
core.View{Accessible: true, Label: "Apples, $1.20 a kilo", Children: []core.Node{
	core.Text{Content: "Apples"},
	core.Text{Content: "$1.20 a kilo"},
}}
```

- `AccessibilityElementsHidden` はシェブロンなどの装飾を隠します。
- `AccessibilityValue` はスライダーの数値などの値を伝えます。
- `Checked`、`Selected`、`Expanded`、`Busy`、`Invalid` はコントロールの状態を伝えます。

## 見えるラベル

`LabelFor` はテキストとコントロールを結び付けます。テキストを押すとコントロールにフォーカスし、テキストがその名前になります。

```go
field := new(core.Ref)
return core.View{Children: []core.Node{
	core.Text{Content: "Email", LabelFor: field},
	base.Input{Ref: field},
}}
```

`LabelledBy` は複数の要素でコントロールに名前を付けます。

## アクション

`AccessibilityActions` はスクリーンリーダーが要素に対して行える操作（増やす、減らすなど）を並べ、`OnAccessibilityAction` が処理します。

```go
core.View{
	Role: core.RoleAdjustable,
	Label: "Quantity",
	AccessibilityValue: func() core.AccessibilityValue {
		return core.AccessibilityValue{Max: 10, Now: float32(n.Get()), Text: fmt.Sprintf("%d items", n.Get())}
	},
	AccessibilityActions: []core.AccessibilityAction{{Name: core.ActionIncrement}, {Name: core.ActionDecrement}},
	OnAccessibilityAction: func(name string) {
		if name == core.ActionIncrement {
			n.Update(func(v int) int { return v + 1 })
		} else {
			n.Update(func(v int) int { return v - 1 })
		}
	},
	Children: quantityControls,
}
```

## ライブな変化

`LiveRegion` はビューのテキストが変わると読み上げます。`core.LiveRegionPolite` は待ち、`LiveRegionAssertive` は割り込みます。`cx.Announce` は 1 つのメッセージを読み上げます。

```go
core.Text{ContentFunc: func() string { return fmt.Sprintf("%d items in the basket", count.Get()) },
	LiveRegion: core.LiveRegionPolite}
```

## フォーカスとキーボード

デスクトップ、Web、Apple TV では押せるビューが Tab の停止位置になります。Return と Space でフォーカスされたビューを押し、矢印キーでタブ、ラジオグループ、メニューの中を移動します。

- `NoFocus` は停止位置を外し、`Focusable` は加えます。
- `Style.FocusVisible` はキーボードのフォーカスのときだけフォーカスリングを描きます。
- `Ref.Focus()` はフォーカスを移し、`core.FocusedRef(cx)` はあとで戻すためにフォーカスの位置を覚えます。
- ハードウェアキーボードをつないだスマートフォンでも押せるビューにフォーカスできます。

## ユーザーの設定

`cx.Env()` は `ScreenReader()`、`ReduceMotion()`、`IncreaseContrast()`、`FontScale()`、`RTL()` を返します。テキストはユーザーの文字サイズに従います（`NoFontScaling` を除く）。
