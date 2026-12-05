---
title: スタイルなしのコンポーネント
description: NSGo 自身の見た目のないコントロール。部品ごとにスタイルを付けたり、スタイル付きのライブラリの土台にしたりする。
group: コンポーネントを書く
order: 103
---

`base` には `ui` のすべてのコントロールが、振る舞い、状態、アクセシビリティはあるが見た目なしで入っています。各部品は `Class`、`Style`、`StyleFunc` を取るので（[部品と状態](parts.md)）、自分のデザインを与えたり、`ui` のように包んだりできます（[見た目とテーマ](looks.md)）。ギャラリーでは各コントロールが `ui` 版と並んでいます。

コントロールは `Invalid` で検証のシグナルに従い、`aria-invalid:` でスタイルを付けます。

## Button

`base.Button` の見た目は `Style` から、内容は `Children` から来ます。

```go
base.Button{
	Label:   "Save",
	OnPress: func(core.PressEvent) { save() },
	Style: core.Style{Background: core.RGB(0x007aff), Padding: core.Symmetric(8, 14), CornerRadius: 8, AlignSelf: core.AlignStart,
		Active: &core.Style{Opacity: core.Alpha(0.85)}},
	Children: []core.Node{core.Text{Content: "Save", Style: core.Style{Color: core.RGB(0xffffff)}}},
}
```

`Disabled`、`Busy`、`Selected`、`Expanded` は状態をスタイルとスクリーンリーダーに伝え、`OnPressDown` と `OnPressUp` は押下のフィードバックに使います。

## Checkbox

箱のスタイル、インジケータのスタイル、そして自分の印です。

```go
base.Checkbox{
	Checked:        done.Get,
	OnChange:       done.Set,
	Label:          "Remember me",
	Style:          core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 8},
	IndicatorStyle: core.Style{Width: core.Pt(18), Height: core.Pt(18), BorderWidth: 1, CornerRadius: 5},
	Indicator:      core.Icon{SVG: lucide.Check(), Style: core.Style{FontSize: 14}},
	Children:       []core.Node{core.Text{Content: "Remember me"}},
}
```

`checked:` のクラスはインジケータにも効きます。`OnChangeEvent` は Shift での範囲選択のために修飾キーも受け取ります。

## Switch

トラックとつまみ、そしてラベルです。

```go
base.Switch{
	Checked:    dark.Get,
	OnChange:   dark.Set,
	Label:      "Dark appearance",
	Style:      core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 8},
	TrackStyle: core.Style{Width: core.Pt(38), Height: core.Pt(22), CornerRadius: 11},
	ThumbStyle: core.Style{Width: core.Pt(18), Height: core.Pt(18), CornerRadius: 9},
}
```

## Slider

`base.Slider` は `base.SingleValue(v)` か `base.RangeValue(low, high)` を取り、トラック、インジケータ、つまみに別々にスタイルを付けます。

```go
level := core.NewSignal(cx, 3.0)
base.Slider{
	Value:      func() base.SliderValue { return base.SingleValue(level.Get()) },
	OnChange:   func(v base.SliderValue) { level.Set(v.End) },
	Min:        func() float64 { return 0 },
	Max:        func() float64 { return 10 },
	Step:       func() float64 { return 1 },
	Label:      "Level",
	Style:      core.Style{Height: core.Pt(28)},
	TrackStyle: core.Style{Height: core.Pt(4), CornerRadius: 2},
	ThumbStyle: core.Style{Width: core.Pt(18), Height: core.Pt(18), CornerRadius: 9},
}
```

`Axis` で縦にし、`Marks` で目盛りを加え、`OnChangeEnd` でドラッグの終わりを報告します。

## Rating

`base.Rating` は各星をどれだけ満たされているか（0〜1）から描きます。

```go
base.Rating{
	Value:    score.Get,
	OnChange: score.Set,
	Half:     true,
	Label:    "Rating",
	Star: func(i int, fill func() float64) core.Node {
		return core.Icon{SVGFunc: func() *core.SVG { return starOf(fill()) }}
	},
}
```

`Half` で半分の星を許します。1 つの調整可能な Tab 停止位置です。

## Select

`base.Select` は項目と `*string` の値を取り、`nil` は未選択です。トリガー、ポップアップ、行にスタイルを付けます。

```go
choice := core.NewSignal[*string](cx, nil)
base.Select{
	Items: func() []base.SelectItem {
		return []base.SelectItem{{Value: "s", Title: "Small"}, {Value: "m", Title: "Medium"}}
	},
	Value:      choice.Get,
	OnChange:   choice.Set,
	Label:      "Size",
	Style:      core.Style{Height: core.Pt(28), Padding: core.Symmetric(4, 10), BorderWidth: 1, CornerRadius: 6},
	PopupStyle: core.Style{Padding: core.All(4), CornerRadius: 8},
	ItemStyle:  core.Style{Padding: core.Symmetric(4, 8), CornerRadius: 4},
}
```

同じ `Group` の項目は見出しを共有し、`SearchField` で検索を、`Cleanable` でクリアボタンを加えます。

## Tabs

`base.Tabs` は `base.Tab` を持ち、`IndicatorStyle` でインジケータを描きます。

```go
base.Tabs{Label: "Sections", IndicatorStyle: core.Style{Height: core.Pt(2), Background: core.RGB(0x007aff)}, Children: []core.Node{
	base.Tab{Label: "Overview", Selected: func() bool { return section.Get() == "overview" },
		OnPress: func(core.PressEvent) { section.Set("overview") }, Children: []core.Node{core.Text{Content: "Overview"}}},
	base.Tab{Label: "Activity", Selected: func() bool { return section.Get() == "activity" },
		OnPress: func(core.PressEvent) { section.Set("activity") }, Children: []core.Node{core.Text{Content: "Activity"}}},
}}
```

## Dialog

`base.Dialog` は背景、レイヤー、ポップアップのスタイル、`Animation` か `TransitionShader`、そして子を取ります。`OnConfirm` は Return で実行されます。`Presentation` は iOS の表示方法を選びます。`base.Sheet` はどの端からでも出て、`base.Popover` はトリガーに付きます。`base.ShowAlertDialog` はシステムのアラートを表示します。

```go
base.ShowAlertDialog(cx, base.AlertDialog{
	Title: "Delete the note?",
	Actions: []core.AlertAction{
		{Label: "Cancel", Role: core.AlertCancel},
		{Label: "Delete", Role: core.AlertDestructive},
	},
}, func(label string) {
	if label == "Delete" {
		remove()
	}
})
```

## Menu

`base.Menu` は自分のトリガーから、`base.ContextMenu` はポインタの位置で項目を開きます。`Checked` で項目をチェック可能にし、`Indicator` で印を描きます。

```go
base.Menu{Trigger: core.Text{Content: "Actions"}, Children: []core.Node{
	base.MenuItem{Label: "Show sidebar", Checked: sidebar.Get, OnSelect: func() { sidebar.Set(!sidebar.Get()) }},
	base.Submenu{Label: "Share", Children: []core.Node{
		base.MenuItem{Label: "Copy link", OnSelect: copyLink},
		base.MenuItem{Label: "Email", OnSelect: emailLink},
	}},
}}
```

## EmojiPicker

`base.EmojiPicker` は、カテゴリ、最近使ったもの、肌の色とともに、アプリの言語での名前ですべての絵文字を検索します。

```go
base.EmojiPicker{
	Recent:   recent.Get,
	OnSelect: func(e base.Emoji) { insert(e.Emoji) },
	Style:    core.Style{Width: core.Pt(320), Height: core.Pt(360)},
}
```

`ui.EmojiPicker` はテーマ付きの形です。
