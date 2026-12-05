---
title: Text
description: Parágrafos, trechos, links, fontes e documentos.
group: Componentes
order: 42
---

`ui.Text` e `ui.Textf` criam uma linha de texto na tipografia de `ui`, a partir de uma string ou de uma função.

```go preview=text/basic
ui.Text("Settings", 20, ui.Bold, colors.Text)
ui.Textf(func() string { return fmt.Sprintf("%d files", n.Get()) }, 13, ui.Regular, colors.Muted)
```

Eles retornam um `core.Text`, que também aceita `Style` e `Spans`:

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

## Trechos e links

`Spans` mistura estilos em um parágrafo. Um trecho com `OnPress` é um link.

```go preview=text/spans
core.Text{Style: core.Style{FontSize: 15}, Spans: []core.Span{
	{Content: "Read the "},
	{Content: "guide", Style: core.Style{TextDecoration: core.TextDecorationUnderline}, OnPress: openGuide},
	{Content: " before you start."},
}}
```

## Fontes

```go
core.Text{Content: "fn main() {}", Style: core.Style{FontFamily: core.FontMonospace, FontSize: 13}}
```

Registre suas próprias fontes com `nsgo.Fonts` ([Texto](../text.md#fontes)).

## Documentos

`textview.TextView` mostra Markdown ou HTML:

```go preview=text/document height=240
textview.TextView{Markdown: "## Notes\n\nA **native** document.", Styles: ui.TextViewStyles(cx),
	OnLinkPress: func(e textview.LinkPressEvent) { open(e.URL) }}
```

Veja [Texto](../text.md) para seleção, busca, streaming e mais.
