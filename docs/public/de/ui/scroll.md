---
title: Scroll
description: Die Scroll-View der Plattform, mit Paging, Einrasten, Zoom und Aktualisieren.
group: Komponenten
order: 49
---

`core.Scroll` ist die eigene Scroll-View der Plattform. Sie füllt ihren Container, und ihr Inhalt scrollt.

```go preview=scroll/basic height=240
core.Scroll{Style: core.Style{FlexGrow: 1}, Children: []core.Node{
	core.View{Style: core.Style{Padding: core.All(16), Gap: 12}, Children: rows},
}}
```

Setze den Innenabstand auf den Inhalt, damit die Scrollleiste am Rand bleibt.

## Verhalten

`Behavior` setzt Paging, Einrasten, Federn und wann die Tastatur verschwindet:

```go preview=scroll/paging height=240
core.Scroll{
	Behavior: core.ScrollBehavior{
		Paging:                    true,
		KeyboardDismissMode:       core.KeyboardDismissOnDrag,
		KeyboardShouldPersistTaps: core.KeyboardTapsHandled,
	},
	Children: pages,
}
```

- `Horizontal` scrollt quer.
- `MinZoomScale` und `MaxZoomScale` erlauben Zoomen mit zwei Fingern.
- `HideIndicator` blendet die Scrollleiste aus; `Bar` zeichnet deine eigene.

## Ziehen zum Aktualisieren

Setze `OnRefresh`, und `Refreshing`, solange die Arbeit läuft:

```go
refreshing := core.NewSignal(cx, false)
core.Scroll{
	Refreshing: refreshing.Get,
	OnRefresh:  func() { refreshing.Set(true); reload(cx) },
	Children:   content,
}
```

## Aus dem Code scrollen

`Ref` scrollt mit `ScrollTo` und `ScrollToEnd`. `ScrollBy` verschiebt den Versatz um eine Differenz und lässt ein Ziehen oder Gleiten weiterlaufen, etwa um eine Zeile oberhalb auszugleichen, die höher gemessen wurde als geschätzt. Eine View darin scrollt sich mit `Reveal` selbst ins Bild:

```go
row.Reveal(core.RevealOptions{Vertical: core.ScrollAlignCenter, Animated: true})
```

`OnScroll` meldet den Versatz; `OffsetValues` folgt ihm in jedem Frame, für eine Kopfzeile, die beim Scrollen zusammenklappt.

`AnchorContent` hält die Position des Lesers, wenn oben Inhalt hinzukommt, etwa wenn ältere Chat-Nachrichten laden.

## Ränder

Jede Plattform behält ihren eigenen Randeffekt: ein Gummiband auf macOS und iOS, eine Dehnung auf Android, einen Stopp unter Windows und Linux.
