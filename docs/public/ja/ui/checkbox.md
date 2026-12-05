---
title: チェックボックス
description: オン、オフ、中間のチェックボックス。
group: コンポーネント
order: 44
---

`ui.Checkbox` はラベル付きの箱です。チェック状態はアプリが持ち、`OnChange` で更新します。

```go preview=checkbox/basic
done := core.NewSignal(cx, false)
ui.Checkbox{Checked: done.Get, OnChange: done.Set, Text: "Remember me"}
```

## 状態

- `Indeterminate` は中間状態を表示します。一部が選ばれているときの「すべて選択」などです。
- `Disabled` は押下とフォーカスを止めます。

```go preview=checkbox/indeterminate height=220
ui.Checkbox{
	Checked:       func() bool { return chosen.Get() == len(files) },
	Indeterminate: func() bool { return chosen.Get() > 0 && chosen.Get() < len(files) },
	OnChange:      chooseAll,
	Text:          "Select all",
}
```

## Shift で範囲を選ぶ

`OnChangeEvent` は `OnChange` の代わりに使い、修飾キーつきの押下も受け取ります。

```go
ui.Checkbox{Checked: done.Get, Text: "Remember me", OnChangeEvent: func(next bool, press core.PressEvent) {
	if press.Modifiers.Shift {
		chooseRange(next)
		return
	}
	done.Set(next)
}}
```

## アクセシビリティ

状態つきのチェックボックスとして読まれ、名前は `Text` か `Label` です。Space で切り替えます。

独自の見た目が必要なら [`base.Checkbox`](../authoring/base.md#checkbox) を使ってください。
