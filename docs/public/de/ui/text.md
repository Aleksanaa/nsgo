---
title: Text
description: Absätze, Spans, Links, Schriften und Dokumente.
group: Komponenten
order: 42
---

`ui.Text` und `ui.Textf` erzeugen eine Textzeile in der Typografie von `ui`, aus einem String oder einer Funktion.

```go preview=text/basic
ui.Text("Settings", 20, ui.Bold, colors.Text)
ui.Textf(func() string { return fmt.Sprintf("%d files", n.Get()) }, 13, ui.Regular, colors.Muted)
```

Sie geben einen `core.Text` zurück, der auch `Style` und `Spans` nimmt:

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

## Spans und Links

`Spans` mischt Stile in einem Absatz. Ein Span mit `OnPress` ist ein Link.

```go preview=text/spans
core.Text{Style: core.Style{FontSize: 15}, Spans: []core.Span{
	{Content: "Read the "},
	{Content: "guide", Style: core.Style{TextDecoration: core.TextDecorationUnderline}, OnPress: openGuide},
	{Content: " before you start."},
}}
```

## Schriften

```go
core.Text{Content: "fn main() {}", Style: core.Style{FontFamily: core.FontMonospace, FontSize: 13}}
```

Registriere eigene Schriften mit `nsgo.Fonts` ([Text](../text.md#schriften)).

## Dokumente

`textview.TextView` zeigt Markdown oder HTML:

```go preview=text/document height=240
textview.TextView{Markdown: "## Notes\n\nA **native** document.", Styles: ui.TextViewStyles(cx),
	OnLinkPress: func(e textview.LinkPressEvent) { open(e.URL) }}
```

Auswahl, Suche, Streaming und mehr unter [Text](../text.md).
