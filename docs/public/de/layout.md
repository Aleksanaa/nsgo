---
title: Layout
description: Flexbox, Grid, Größen und Positionen, mit sicherem Bereich und Tastatur.
group: Kernkonzepte
order: 21
---

## Boxen

Jedes Element ist eine Box in einer Flexbox, standardmäßig eine Spalte, wie in React Native.

```go
core.View{
	Style: core.Style{Direction: core.Row, Gap: 12, Padding: core.All(16), AlignItems: core.AlignCenter},
	Children: []core.Node{
		core.Text{Content: "One"},
		core.Text{Content: "Two"},
	},
}
```

- `Direction`: `Column`, `Row` oder ihre `Reverse`-Formen; `Wrap` verteilt Kinder auf mehrere Zeilen.
- `JustifyContent` platziert Kinder entlang der Achse, `AlignItems` quer dazu, `AlignSelf` für ein einzelnes Kind.
- `Gap` trennt sie. `Padding` und `Margin` nehmen `core.All`, `core.Symmetric` oder `core.Edges`.

## Größen

`Width`, `Height` und ihre `Min`- und `Max`-Varianten nehmen `core.Pt` für Punkte oder `core.Pct` für einen Prozentsatz des Elternelements. `FlexGrow` nimmt den freien Platz.

```go
core.View{Style: core.Style{Direction: core.Row, Gap: 16}, Children: []core.Node{
	core.View{Style: core.Style{Width: core.Pt(220)}},
	core.View{Style: core.Style{FlexGrow: 1}},
}}
```

- Ohne Größe nimmt eine Box die ihres Inhalts.
- Eine Box, die wächst, schrumpft auch, ebenso Scroll-Views und die Boxen um sie herum, sodass eine Liste scrollt, wie tief sie auch sitzt.
- Damit Text in einer Zeile umbricht, gib ihm `FlexGrow: 1` oder `FlexShrink: core.Shrink(1)`.
- `AspectRatio` ist Breite durch Höhe. `AutoMargin` schiebt eine Box an eine Seite.
- Ein Bildschirm, der das Fenster füllt, nimmt `FlexGrow: 1`.

## Grid

`DisplayGrid` nutzt CSS-Grid, mit der Spur-Syntax von CSS:

```go
core.View{Style: core.Style{
	Display: core.DisplayGrid,
	GridTemplateColumns: "repeat(3, 1fr)",
	GridAutoRows: "44px",
	Gap: 12,
}, Children: []core.Node{
	core.View{Style: core.Style{GridColumn: core.GridLines{Start: core.GridSpan(2)}}},
}}
```

`repeat(auto-fill, minmax(160px, 1fr))` erzeugt so viele Spalten, wie passen.

## Position

`Absolute` nimmt eine Box aus dem Fluss und platziert sie mit `Top`, `Right`, `Bottom` und `Left` im nächsten positionierten Vorfahren. `Fixed` platziert sie im Fenster, egal was scrollt; `Sticky` heftet sie in der nächsten Scroll-View an.

```go
core.View{Style: core.Style{Position: core.Absolute, Top: core.Pt(8), Right: core.Pt(8)}}
```

`ZIndex` stapelt Geschwister. `Overflow` beschneidet Kinder. `DisplayNone` entfernt eine Box aus dem Layout.

## Sicherer Bereich und Tastatur

`PaddingEnv` fügt einer Seite den sicheren Bereich oder die Tastatur hinzu, sodass Inhalt Notches meidet und über der Tastatur bleibt, während sie sich bewegt.

```go
core.View{Style: core.Style{
	Padding: core.All(16),
	PaddingEnv: core.EnvEdges{Top: core.EnvSafeArea, Bottom: core.EnvSafeArea},
}}
```

`core.EnvAll(core.EnvSafeArea)` deckt jede Seite ab. `cx.Env().SafeArea()` und `cx.Env().KeyboardHeight()` lesen die Werte im Code.

Auf Foldables listet `cx.Env().Geometry()` die Bereiche, in die ein Falz das Fenster teilt, und wie weit das Gerät geöffnet ist. Nichts ändert sich von selbst: Die App wählt ihre Bereiche.

## Rechts nach links

`LayoutDirection` ordnet einen Teilbaum von rechts nach links an. Links und rechts in Abständen und Positionen bedeuten Anfang und Ende und tauschen daher; `PhysicalEdges` hält sie fest.

## Tailwind-Klassen

`Class` nimmt Tailwind-Klassen, mit Breakpoints, die dem Fenster folgen:

```go
core.View{Class: "flex flex-col gap-3 p-4 md:flex-row md:gap-6 dark:bg-zinc-900 rtl:flex-row-reverse"}
```

`sm:` bis `2xl:` gelten ab 40 bis 96 rem Breite. `dark:`, `rtl:`, `portrait:`, `ios:`, `android:`, `web:` und andere folgen der Umgebung. Klassen werden unter `Style` zusammengeführt.
