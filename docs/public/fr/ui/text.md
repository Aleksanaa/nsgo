---
title: Text
description: Paragraphes, segments, liens, polices et documents.
group: Composants
order: 42
---

`ui.Text` et `ui.Textf` créent une ligne de texte dans la typographie de `ui`, depuis une chaîne ou une fonction.

```go preview=text/basic
ui.Text("Settings", 20, ui.Bold, colors.Text)
ui.Textf(func() string { return fmt.Sprintf("%d files", n.Get()) }, 13, ui.Regular, colors.Muted)
```

Ils renvoient un `core.Text`, qui accepte aussi `Style` et `Spans` :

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

## Segments et liens

`Spans` mélange les styles dans un paragraphe. Un segment avec `OnPress` est un lien.

```go preview=text/spans
core.Text{Style: core.Style{FontSize: 15}, Spans: []core.Span{
	{Content: "Read the "},
	{Content: "guide", Style: core.Style{TextDecoration: core.TextDecorationUnderline}, OnPress: openGuide},
	{Content: " before you start."},
}}
```

## Polices

```go
core.Text{Content: "fn main() {}", Style: core.Style{FontFamily: core.FontMonospace, FontSize: 13}}
```

Enregistrez vos propres polices avec `nsgo.Fonts` ([Texte](../text.md#polices)).

## Documents

`textview.TextView` affiche du Markdown ou du HTML :

```go preview=text/document height=240
textview.TextView{Markdown: "## Notes\n\nA **native** document.", Styles: ui.TextViewStyles(cx),
	OnLinkPress: func(e textview.LinkPressEvent) { open(e.URL) }}
```

Voir [Texte](../text.md) pour la sélection, la recherche, le flux et plus.
