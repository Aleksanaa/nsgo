---
title: テキスト
description: 段落、スパン、リンク、フォント、ドキュメント。
group: コンポーネント
order: 42
---

`ui.Text` と `ui.Textf` は文字列か関数から `ui` の書体のテキストを 1 行作ります。

```go preview=text/basic
ui.Text("Settings", 20, ui.Bold, colors.Text)
ui.Textf(func() string { return fmt.Sprintf("%d files", n.Get()) }, 13, ui.Regular, colors.Muted)
```

どちらも `core.Text` を返すので、`Style` と `Spans` も使えます。

```go
core.Text{ContentFunc: func() string {
	n := count.Get()
	if n == 1 {
		return "Pressed 1 time"
	}
	return fmt.Sprintf("Pressed %d times", n)
},
	MaxLines: 2, EllipsizeMode: core.EllipsizeTail, Style: core.Style{FontSize: 15}}
```

## スパンとリンク

`Spans` は 1 つの段落でスタイルを混ぜます。`OnPress` のあるスパンはリンクです。

```go preview=text/spans
core.Text{Style: core.Style{FontSize: 15}, Spans: []core.Span{
	{Content: "Read the "},
	{Content: "guide", Style: core.Style{TextDecoration: core.TextDecorationUnderline}, OnPress: openGuide},
	{Content: " before you start."},
}}
```

## フォント

```go
core.Text{Content: "fn main() {}", Style: core.Style{FontFamily: core.FontMonospace, FontSize: 13}}
```

自分のフォントは `nsgo.Fonts` で登録します（[テキスト](../text.md#フォント)）。

## ドキュメント

`textview.TextView` は Markdown か HTML を表示します。

```go preview=text/document height=240
textview.TextView{Markdown: "## Notes\n\nA **native** document.", Styles: ui.TextViewStyles(cx),
	OnLinkPress: func(e textview.LinkPressEvent) { open(e.URL) }}
```

選択、検索、ストリーミングなどは[テキスト](../text.md)を参照してください。
