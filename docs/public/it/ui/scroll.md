---
title: Scroll
description: La vista scorrevole della piattaforma, con paginazione, aggancio, zoom e aggiornamento.
group: Componenti
order: 49
---

`core.Scroll` è la vista scorrevole della piattaforma. Riempie il contenitore e il suo contenuto scorre.

```go preview=scroll/basic height=240
core.Scroll{Style: core.Style{FlexGrow: 1}, Children: []core.Node{
	core.View{Style: core.Style{Padding: core.All(16), Gap: 12}, Children: rows},
}}
```

Metti la spaziatura interna sul contenuto, così la barra di scorrimento resta al bordo.

## Comportamento

`Behavior` imposta paginazione, aggancio, rimbalzo e quando si nasconde la tastiera:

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

- `Horizontal` scorre in orizzontale.
- `MinZoomScale` e `MaxZoomScale` permettono lo zoom con due dita.
- `HideIndicator` nasconde la barra di scorrimento; `Bar` disegna la tua.

## Trascina per aggiornare

Imposta `OnRefresh`, e `Refreshing` mentre il lavoro è in corso:

```go
refreshing := core.NewSignal(cx, false)
core.Scroll{
	Refreshing: refreshing.Get,
	OnRefresh:  func() { refreshing.Set(true); reload(cx) },
	Children:   content,
}
```

## Scorrere dal codice

`Ref` scorre con `ScrollTo` e `ScrollToEnd`. `ScrollBy` sposta l'offset di una differenza e lascia proseguire un trascinamento o un'inerzia, per compensare una riga sopra misurata più alta della stima. Una vista all'interno si porta in vista da sola con `Reveal`:

```go
row.Reveal(core.RevealOptions{Vertical: core.ScrollAlignCenter, Animated: true})
```

`OnScroll` riporta lo spostamento; `OffsetValues` lo segue a ogni frame, per un'intestazione che si riduce scorrendo.

`AnchorContent` mantiene il punto del lettore quando si aggiunge contenuto sopra, come quando si caricano vecchi messaggi di chat.

## Bordi

Ogni piattaforma mantiene il proprio effetto ai bordi: un elastico su macOS e iOS, uno stiramento su Android, uno stop su Windows e Linux.
