---
title: Select
description: Un valore da un elenco, in un menu a tendina o un foglio.
group: Componenti
order: 46
---

`ui.Select` sceglie un valore da un elenco, aperto come foglio nelle finestre piccole con [`ui.SetAdapt`](../ui.md).

```go preview=select/basic height=280
size := core.NewSignal(cx, "m")
ui.Select[string]{
	Options: []ui.Option[string]{{Value: "s", Label: "Small"}, {Value: "m", Label: "Medium"}, {Value: "l", Label: "Large"}},
	Value:   size.Get,
	OnChange: size.Set,
	Label:   "Size",
}
```

## Opzioni e ricerca

- Ogni `ui.Option` ha un `Value` e una `Label`, e facoltativamente un `Group`, un'`Icon` o `Disabled`.
- `OptionsFunc` segue un segnale.
- `Searchable` filtra mentre scrivi; `OnClear` aggiunge un pulsante per svuotare.

```go preview=select/searchable height=400
ui.Select[string]{
	Options:  languages,
	Value:    language.Get,
	OnChange: language.Set,
	Searchable: true,
	SearchPlaceholder: "Search languages",
	OnClear:  func() { language.Set("") },
	Placeholder: "Choose a language",
}
```

## Dimensione

Un select è largo 200 punti, salvo diversa indicazione di `Style`. Altezza e font seguono `Style`, così si allinea a un pulsante piccolo:

```go
ui.Select[string]{Options: sizes, Value: size.Get, OnChange: size.Set, Label: "Size",
	Style: core.Style{Height: core.Pt(ui.SizeSmall.Height()), FontSize: 12}}
```

## Tastiera

Invio, Spazio e le frecce lo aprono; scrivere salta a un'opzione. Esc lo chiude senza modifiche.

Ti serve un attivatore o un aspetto tuo? Usa [`base.Select`](../authoring/base.md#select).
