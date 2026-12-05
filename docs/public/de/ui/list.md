---
title: List
description: Beliebig viele Zeilen, nur im Sichtbereich gebaut, mit Auswahl.
group: Komponenten
order: 48
---

`ui.List` zeigt Zeilen auf einer nativen Scroll-View und baut nur die in der Nähe des Bildschirms.

```go preview=list/basic height=280
ui.List{
	Count:         func() int { return len(items) },
	Key:           func(i int) any { return items[i].ID },
	EstimatedSize: 44,
	Row: func(cx *core.Scope, row core.ListRow) core.Node {
		item := items[row.Index()]
		return ui.Text(item.Title, 13, ui.Regular, colors.Text)
	},
}
```

## Zeilen

`Count` sagt, wie viele, `Row` baut eine, und `Key` gibt jeder Zeile eine Identität. Nutze eine ID, nicht den Index, wenn sich Zeilen bewegen können:

```go
ui.List{Count: count, Key: func(i int) any { return items[i].ID }, Row: func(cx *core.Scope, row core.ListRow) core.Node {
	return ui.Text(items[row.Index()].Title, 13, ui.Regular, colors.Text)
}}
```

Zeilen dürfen unterschiedlich hoch sein; `EstimatedSize` ist eine Schätzung für noch nicht gebaute.

`Header`, `Footer` und `Empty` fügen Inhalt um die Zeilen hinzu; `Gap` und `Columns` ordnen sie an.

## Auswahl

`ui.NewSelection(cx, multiple)` erzeugt eine Auswahl. Pfeiltasten bewegen sie, Umschalt erweitert sie, und Return oder ein Doppelklick ruft `OnActivate` auf.

```go preview=list/selection height=320
selected := ui.NewSelection(cx, true)
ui.List{
	Count: count, Key: func(i int) any { return items[i].ID },
	Selection: selected,
	OnActivate: func(i int) { open(items[i]) },
	RowLabel:   func(i int) string { return items[i].Title },
	Row: func(cx *core.Scope, row core.ListRow) core.Node { return rowContent(cx, items[row.Index()]) },
}
```

- `OnSelectionChange` läuft, wenn der Nutzer die Auswahl ändert, nicht wenn die App es tut.
- `TapSelects` lässt einen Tipp auf Telefonen auswählen statt öffnen.
- `RowLabel` benennt eine Zeile für Screenreader und Schnellsuche.

## Laden und Scrollen

`OnLoadMore` läuft nahe dem Ende. `Ref` scrollt mit `ScrollToIndex` und `ScrollToEnd`. Mehr unter [Listen und Scrollen](../lists.md).
