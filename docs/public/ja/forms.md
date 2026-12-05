---
title: フォーム
description: テキストフィールド、フォーカス、キーボード、選択肢、検証。
group: コアコンセプト
order: 28
---

## テキストフィールド

`ui.Input` はプラットフォームのテキストフィールドです。`Value` と `OnChange` を使うと、テキストはアプリが持ちます。

```go
name, email := core.NewSignal(cx, ""), &core.Ref{}

ui.Input{
	Value:         name.Get,
	OnChange:      name.Set,
	Placeholder:   "Your name",
	ReturnKeyType: core.ReturnKeyNext,
	OnSubmit:      func(string) { email.Focus() },
}
```

- `Masked` は文字を隠し、`Multiline` は折り返して伸びます。
- `Readonly` は選択できるが編集できず、`Disabled` は無効にします。
- `KeyboardType` はスマートフォンのキーボードを選びます（`core.KeyboardEmail` など）。
- `AutoComplete` は自動入力の内容をシステムに伝えます。
- `MaxLength` は長さを制限します。
- `OnKeyPress` と `OnPaste` はキーとペーストを受け取ります。
- `Suggest` と `ui.SuggestList` で `@` などのあとに候補を出します。

## フォーカスとキーボード

`Ref.Focus()` はフィールドにフォーカスし、`cx.DismissKeyboard()` はスマートフォンのキーボードを閉じます。`OnFocus` と `OnBlur` でフォーカスを追跡します。

```go
email := &core.Ref{}
ui.Input{Ref: email, Placeholder: "you@example.com"}
email.Focus()
```

`core.EnvKeyboard` で内容をスマートフォンのキーボードの上に保ち、キーボードのアニメーションに合わせて動かします。

```go
core.View{Style: core.Style{
	Padding:    core.All(16),
	PaddingEnv: core.EnvEdges{Bottom: core.EnvKeyboard},
	Gap:        12,
}, Children: form}
```

スクロールビューはドラッグでキーボードを閉じられます。

```go
core.Scroll{Behavior: core.ScrollBehavior{
	KeyboardDismissMode:       core.KeyboardDismissOnDrag,
	KeyboardShouldPersistTaps: core.KeyboardTapsHandled,
}, Children: []core.Node{form}}
```

## 選択肢

- `ui.Switch`：すぐに反映される設定。
- `ui.Checkbox`：オン、オフ、または中間。
- `ui.RadioGroup` と `ui.Radio`：いくつかから 1 つ。
- `ui.Select`：多くから 1 つ、ドロップダウンかシートで。
- `ui.NumberInput`：`Min`、`Max`、`Step`、`Precision` つきの数値。
- `ui.DatePicker`、`ui.TimeField`、`ui.ColorPicker`、`ui.TagInput`、`ui.OtpInput`。

```go
notifications := core.NewSignal(cx, true)
ui.Switch{Checked: notifications.Get, OnChange: notifications.Set, Label: "Notifications"}

size := core.NewSignal(cx, "m")
ui.Select[string]{
	Options:  []ui.Option[string]{{Value: "s", Label: "Small"}, {Value: "m", Label: "Medium"}, {Value: "l", Label: "Large"}},
	Value:    size.Get,
	OnChange: size.Set,
	Label:    "Size",
}
```

```go
gravity := core.NewSignal(cx, 9.81)
ui.NumberInput{Value: gravity.Get, OnChange: gravity.Set, Min: 0, Max: 100, Step: 0.1, Precision: 0.01, Label: "Gravity"}
```

## グループ化された行

`ui.FormSection` は行をカードに載せ、上にタイトル、下にフッター、行の間に区切り線を付けます。`ui.FormRow` は 1 行で、タイトル、詳細、アイコン、コントロールを持ちます。

- `CardStyle` でカードを変え、`DividerInset` で区切り線を調整します。
- `LeadingWidth`、`TileSize`、`MinHeight` で行のサイズを決めます。
- 単一選択では、セクションを `base.RadioGroup` で包み、行に `Role: core.RoleRadio` を付けます。

## 検証

ルールはアプリが決めます。エラーをシグナルに置き、`OnSubmit` か `OnBlur` で設定し、`core.Show` で表示します。

```go
address := core.NewSignal(cx, "")
err := core.NewSignal(cx, "")
colors := ui.ColorsOf(cx)
core.View{Style: core.Style{Gap: 4}, Children: []core.Node{
	ui.Input{
		Value:    address.Get,
		OnChange: func(v string) { address.Set(v); err.Set("") },
		Label:    "Email",
		OnSubmit: func(string) {
			if !strings.Contains(address.Get(), "@") {
				err.Set("Enter an email address.")
			}
		},
	},
	core.Show{
		When: func() bool { return err.Get() != "" },
		Then: func(*core.Scope) core.Node { return ui.Textf(err.Get, 12, ui.Regular, colors.Danger) },
	},
}}
```

`cx.AnimateLayout` でメッセージをアニメーション付きで表示します。
