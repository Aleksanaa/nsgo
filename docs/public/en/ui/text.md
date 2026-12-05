---
title: Text
description: Paragraphs, spans, links, fonts and documents.
group: Components
order: 42
---

`ui.Text` and `ui.Textf` make a line of text in `ui`'s type, from a string or a function.

```go preview=text/basic
ui.Text("Settings", 20, ui.Bold, colors.Text)
ui.Textf(func() string { return fmt.Sprintf("%d files", n.Get()) }, 13, ui.Regular, colors.Muted)
```

They return a `core.Text`, which takes `Style` and `Spans` too:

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

## Spans and links

`Spans` mixes styles in one paragraph. A span with `OnPress` is a link.

```go preview=text/spans
core.Text{Style: core.Style{FontSize: 15}, Spans: []core.Span{
	{Content: "Read the "},
	{Content: "guide", Style: core.Style{TextDecoration: core.TextDecorationUnderline}, OnPress: openGuide},
	{Content: " before you start."},
}}
```

## Fonts

```go
core.Text{Content: "fn main() {}", Style: core.Style{FontFamily: core.FontMonospace, FontSize: 13}}
```

Register your own fonts with `nsgo.Fonts` ([Text](../text.md#fonts)).

## Documents

`textview.TextView` shows Markdown or HTML:

```go preview=text/document height=240
textview.TextView{Markdown: "## Notes\n\nA **native** document.", Styles: ui.TextViewStyles(cx),
	OnLinkPress: func(e textview.LinkPressEvent) { open(e.URL) }}
```

See [Text](../text.md) for selection, search, streaming and more.
