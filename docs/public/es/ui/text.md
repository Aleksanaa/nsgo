---
title: Texto
description: Párrafos, spans, enlaces, fuentes y documentos.
group: Componentes
order: 42
---

`ui.Text` y `ui.Textf` crean una línea de texto con la tipografía de `ui`, a partir de una cadena o una función.

```go preview=text/basic
ui.Text("Settings", 20, ui.Bold, colors.Text)
ui.Textf(func() string { return fmt.Sprintf("%d files", n.Get()) }, 13, ui.Regular, colors.Muted)
```

Devuelven un `core.Text`, que también acepta `Style` y `Spans`:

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

## Spans y enlaces

`Spans` mezcla estilos en un párrafo. Un span con `OnPress` es un enlace.

```go preview=text/spans
core.Text{Style: core.Style{FontSize: 15}, Spans: []core.Span{
	{Content: "Read the "},
	{Content: "guide", Style: core.Style{TextDecoration: core.TextDecorationUnderline}, OnPress: openGuide},
	{Content: " before you start."},
}}
```

## Fuentes

```go
core.Text{Content: "fn main() {}", Style: core.Style{FontFamily: core.FontMonospace, FontSize: 13}}
```

Registra tus fuentes con `nsgo.Fonts` ([Texto](../text.md#fuentes)).

## Documentos

`textview.TextView` muestra Markdown o HTML:

```go preview=text/document height=240
textview.TextView{Markdown: "## Notes\n\nA **native** document.", Styles: ui.TextViewStyles(cx),
	OnLinkPress: func(e textview.LinkPressEvent) { open(e.URL) }}
```

Consulta [Texto](../text.md) para selección, búsqueda, streaming y más.
