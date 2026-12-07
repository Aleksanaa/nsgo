---
title: セレクト
description: リストから値を 1 つ、ドロップダウンかシートで選ぶ。
group: コンポーネント
order: 46
---

`ui.Select` はリストから値を 1 つ選びます。[`ui.SetAdapt`](../ui.md) を使うと小さなウィンドウではシートで開きます。

```go preview=select/basic height=280
size := core.NewSignal(cx, "m")
ui.Select[string]{
	Options: []ui.Option[string]{{Value: "s", Label: "Small"}, {Value: "m", Label: "Medium"}, {Value: "l", Label: "Large"}},
	Value:   size.Get,
	OnChange: size.Set,
	Label:   "Size",
}
```

## 選択肢と検索

- 各 `ui.Option` は `Value` と `Label` を持ち、`Group`、`Icon`、`Disabled` も持てます。
- `OptionsFunc` はシグナルに従います。
- `Searchable` で入力による絞り込みを、`OnClear` でクリアボタンを付けます。

```go preview=select/searchable height=400
ui.Select[string]{
	Options:  languages,
	Value:    language.Get,
	OnChange: language.Set,
	Searchable: true,
	SearchPlaceholder: "Search languages",
	OnClear:  func() { language.Set("") },
	Placeholder: "Choose a language",
}
```

## サイズ

セレクトの幅は `Style` で指定しない限り 200 ポイントです。高さとフォントは `Style` に従うので、小さいボタンと揃えられます。

```go
ui.Select[string]{Options: sizes, Value: size.Get, OnChange: size.Set, Label: "Size",
	Style: core.Style{Height: core.Pt(ui.SizeSmall.Height()), FontSize: 12}}
```

## キーボード

Return、Space、矢印キーで開き、入力で選択肢に飛びます。Esc で変更せずに閉じます。

独自のトリガーや見た目が必要なら [`base.Select`](../authoring/base.md#select) を使ってください。
