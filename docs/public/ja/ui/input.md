---
title: 入力
description: プラットフォームのテキストフィールドと、フォーカスとキーボード。
group: コンポーネント
order: 43
---

`ui.Input` はプラットフォームのテキストフィールドです。`Value` と `OnChange` を使うと、テキストはアプリが持ちます。

```go preview=input/basic
name := core.NewSignal(cx, "")
ui.Input{
	Value:       name.Get,
	OnChange:    name.Set,
	Placeholder: "Your name",
	TestID:      "name",
}
```

`OnSubmit` は Return で実行されます。値を `""` にするとフィールドが空になります。

```go preview=input/submit
draft := core.NewSignal(cx, "")
ui.Input{Value: draft.Get, OnChange: draft.Set, Placeholder: "New task",
	OnSubmit: func(string) { add(); draft.Set("") }}
```

`Value` の代わりに `DefaultValue` を使うと、フィールドが自分でテキストを持ちます。

## オプション

- `Multiline` は折り返して伸び、`Masked` は文字を隠します。
- `Readonly` は選択できるが編集できず、`Disabled` は無効にします。
- `MaxLength` は長さを制限します。
- `KeyboardType`、`ReturnKeyType`、`AutoComplete` はスマートフォンのキーボードと自動入力を調整します。
- `InputSource` はフォーカス中にキーボードレイアウトを切り替えます。コード用のフィールドを英字にするなどです。

```go
ui.Input{Masked: true, Value: password.Get, OnChange: password.Set,
	AutoComplete: core.AutoCompletePassword}
```

## スタイル

`Style` は設定したもの（高さ、フォント、色）だけを置き換えます。`ui.Field` は枠のないフィールドで、普通の文字に見えて編集できます。

```go
ui.Input{Placeholder: "Filter", Style: core.Style{Height: core.Pt(ui.SizeSmall.Height()), FontSize: 12}}
ui.Field{DefaultValue: "Untitled", Style: core.Style{FontSize: 24, FontWeight: ui.Bold,
	Background: core.Transparent, BorderWidth: core.Zero}}
```

## フォーカスとイベント

`Ref` でフィールドにフォーカスし、外します。`OnFocus`、`OnBlur`、`OnKeyPress`、`OnPaste`、`OnSelectionChange` でユーザーの操作を追跡します。

```go
email := &core.Ref{}
ui.Input{Ref: email, Placeholder: "you@example.com"}
email.Focus()
```

`core.EnvKeyboard` で内容をスマートフォンのキーボードの上に保ちます（[フォーム](../forms.md#フォーカスとキーボード)）。

## 検証

ルールはアプリが決めます（[フォーム](../forms.md#検証)）。

```go preview=input/validation
err := core.NewSignal(cx, "")
core.View{Style: core.Style{Gap: 4}, Children: []core.Node{
	ui.Input{Value: email.Get, OnChange: email.Set, Label: "Email",
		OnSubmit: func(string) {
			if !strings.Contains(email.Get(), "@") {
				err.Set("Enter an email address.")
			} else {
				err.Set("")
			}
		}},
	ui.Textf(err.Get, 12, ui.Regular, colors.Danger),
}}
```

## アクセシビリティ

見えるラベルのないフィールドには `Label` を付けてください。プレースホルダーはラベルではありません。
