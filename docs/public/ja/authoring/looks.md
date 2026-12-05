---
title: 見た目とテーマ
description: テーマから色を取り、コンポーネントにバリアントとサイズを持たせる。
group: コンポーネントを書く
order: 102
---

スタイル付きのコンポーネントは、`chipsui` のような自分のパッケージでスタイルなしのものを包み、スタイルを選ぶだけです。

## テーマからの色

色は `StyleFunc` の中で読みます。テーマや外観が変わると再実行されます。色を直書きしないでください。ダークモードで崩れます。

```go
// Toggle is chips.Toggle in the theme's colors.
type Toggle struct {
	On       func() bool
	OnChange func(bool)
	Label    string
}

func (t Toggle) Render(cx *core.Scope) core.Node {
	colors := ui.ColorsOf(cx)
	on := func() bool { return t.On != nil && t.On() }
	return chips.Toggle{On: t.On, OnChange: t.OnChange, Label: t.Label,
		Class: "flex-row items-center gap-2 rounded-full px-3 py-1",
		StyleFunc: func() core.Style {
			if on() {
				return core.Style{Background: colors.Accent()}
			}
			return core.Style{Background: colors.Inset()}
		},
		DotClass: "size-2 rounded-full",
		DotStyleFunc: func() core.Style {
			if on() {
				return core.Style{Background: colors.OnAccent()}
			}
			return core.Style{Background: colors.Faint()}
		},
		Children: []core.Node{ui.Text(t.Label, 13, ui.Medium, colors.Text)},
	}
}
```

## 独自のロール

パレットにない色は、自分の名前で `Palette.Colors` にライトとダークの両方で入れます。アプリは上書きできます。

```go
theme := core.DefaultTheme()
theme.Light.SetColor("chip", core.RGB(0xeef5ff))
theme.Dark.SetColor("chip", core.RGB(0x1b2a3d))
cx.SetTheme(theme)
```

`cx.Palette().Color("chip")` で読みます。テーマにあるかどうかもわかるので、なければロールに戻せます。

## バリアント

複数の見た目には `Variant` を使います。コンポーネント独自の型で、ゼロ値が既定の見た目です。真偽値のフィールドや共有の色の型は使いません。

```go
// ToggleVariant is a toggle's look.
type ToggleVariant uint8

const (
	// ToggleSolid fills the pill with the accent when on.
	ToggleSolid ToggleVariant = iota
	// ToggleOutline draws its edge in the accent instead.
	ToggleOutline
)
```

## サイズ

ほとんどのコンポーネントはサイズが 1 つで足ります。複数必要なら `ui.Button` に合わせて既定、小、大の `ui.Size` を取り、`Size.Height()` で高さがわかります。アバターのような形はポイントの `Size` を取ります。
