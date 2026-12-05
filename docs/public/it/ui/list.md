---
title: List
description: Un numero qualsiasi di righe, costruite solo quando visibili, con selezione.
group: Componenti
order: 48
---

`ui.List` mostra righe su una vista scorrevole nativa e costruisce solo quelle vicine allo schermo.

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

## Righe

`Count` dice quante sono, `Row` ne costruisce una, e `Key` dà un'identità a ogni riga. Usa un ID, non l'indice, quando le righe possono spostarsi:

```go
ui.List{Count: count, Key: func(i int) any { return items[i].ID }, Row: func(cx *core.Scope, row core.ListRow) core.Node {
	return ui.Text(items[row.Index()].Title, 13, ui.Regular, colors.Text)
}}
```

Le righe possono avere altezze diverse; `EstimatedSize` è una stima per quelle non ancora costruite.

`Header`, `Footer` ed `Empty` aggiungono contenuto attorno alle righe; `Gap` e `Columns` le dispongono.

## Selezione

`ui.NewSelection(cx, multiple)` crea una selezione. Le frecce la spostano, Maiusc la estende, e Invio o un doppio clic chiama `OnActivate`.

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

- `OnSelectionChange` viene eseguito quando l'utente cambia la selezione, non quando lo fa l'app.
- `TapSelects` fa sì che un tocco selezioni invece di aprire, sui telefoni.
- `RowLabel` dà il nome a una riga per screen reader e ricerca durante la digitazione.

## Caricamento e scorrimento

`OnLoadMore` scatta vicino alla fine. `Ref` scorre con `ScrollToIndex` e `ScrollToEnd`. Altro in [Liste e scorrimento](../lists.md).
