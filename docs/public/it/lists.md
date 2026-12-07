---
title: Liste e scorrimento
description: Viste scorrevoli native e liste che costruiscono solo le righe sullo schermo.
group: Concetti chiave
order: 26
---

## Una vista scorrevole

`core.Scroll` è la vista scorrevole della piattaforma: inerzia, rimbalzo e barre di scorrimento sono nativi. I figli si impilano in colonna, o in riga con `Horizontal`.

```go
core.Scroll{Style: core.Style{FlexGrow: 1}, Children: []core.Node{
	core.View{Style: core.Style{Padding: core.All(16), Gap: 12}, Children: rows},
}}
```

Metti la spaziatura interna sul contenuto, non attorno alla vista scorrevole, così la barra di scorrimento resta al bordo.

- `Behavior` imposta paginazione, aggancio, rimbalzo e quando si nasconde la tastiera.
- `OnRefresh` e `Refreshing` aggiungono il trascina per aggiornare.
- `MinZoomScale` e `MaxZoomScale` permettono lo zoom con due dita.
- `OnScroll` riporta lo spostamento; `Ref` scorre dal codice con `ScrollTo`, `ScrollToEnd` e `ScrollBy`.

```go
page := core.Scroll{
	OnScroll: func(e core.ScrollEvent) { y.Set(e.Offset.Y) },
	Behavior: core.ScrollBehavior{
		Paging:                    true,
		KeyboardDismissMode:       core.KeyboardDismissOnDrag,
		KeyboardShouldPersistTaps: core.KeyboardTapsHandled,
	},
	Children: []core.Node{...},
}
```

## Una lista

`core.List` mostra un numero qualsiasi di righe e costruisce solo quelle vicine allo schermo. `Count` dice quante sono, `Row` ne costruisce una, e `Key` tiene ogni riga con la sua voce.

```go
core.List{
	Count:         func() int { return len(items.Get()) },
	Key:           func(i int) any { return items.Get()[i].ID },
	EstimatedSize: 56,
	Row: func(cx *core.Scope, r core.ListRow) core.Node {
		return core.View{Style: core.Style{Padding: core.All(12)}, Children: []core.Node{
			core.Text{ContentFunc: func() string { return items.Get()[r.Index()].Title }},
		}}
	},
}
```

Le righe vengono riciclate: leggi `r.Index()` dentro funzioni come `ContentFunc`, non una volta sola costruendo la riga.

- `Header`, `Footer`, `Empty` e `Separator` riempiono attorno e tra le righe.
- `NumColumns` crea una griglia; `Horizontal` scorre in orizzontale.
- `StickyHeaderIndices` fissa delle righe, come le intestazioni di sezione.
- `OnLoadMore` scatta vicino alla fine, per caricare la pagina successiva.
- `Alignment: core.ListAlignEnd` parte dalla fine e segue le nuove righe, come una chat.
- `Ref.ScrollToIndex` scorre fino a una riga.

```go
core.List{Ref: list, Count: count, EstimatedSize: 64, Row: row, OnLoadMore: loadMore,
	StickyHeaderIndices: headers(cx), Footer: core.View{Style: core.Style{Height: core.Pt(24)}}}
```

## Tabelle

`base/datatable` mostra un milione di righe con intestazione fissa, colonne bloccate, ordinamento, selezione e colonne ridimensionabili e spostabili. `base.Table` è una tabella semplice per pochi dati, e `base/plot` disegna grafici.
