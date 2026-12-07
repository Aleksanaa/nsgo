---
title: Select
description: Une valeur parmi une liste, dans une liste déroulante ou une feuille.
group: Composants
order: 46
---

`ui.Select` choisit une valeur dans une liste, ouverte dans une feuille dans les petites fenêtres avec [`ui.SetAdapt`](../ui.md).

```go preview=select/basic height=280
size := core.NewSignal(cx, "m")
ui.Select[string]{
	Options: []ui.Option[string]{{Value: "s", Label: "Small"}, {Value: "m", Label: "Medium"}, {Value: "l", Label: "Large"}},
	Value:   size.Get,
	OnChange: size.Set,
	Label:   "Size",
}
```

## Options et recherche

- Chaque `ui.Option` a une `Value` et un `Label`, et éventuellement un `Group`, une `Icon` ou `Disabled`.
- `OptionsFunc` suit un signal.
- `Searchable` filtre pendant la saisie ; `OnClear` ajoute un bouton d'effacement.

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

## Taille

Un select fait 200 points de large sauf indication de `Style`. Sa hauteur et sa police suivent `Style`, pour s'aligner avec un petit bouton :

```go
ui.Select[string]{Options: sizes, Value: size.Get, OnChange: size.Set, Label: "Size",
	Style: core.Style{Height: core.Pt(ui.SizeSmall.Height()), FontSize: 12}}
```

## Clavier

Entrée, Espace et les flèches l'ouvrent ; taper saute à une option. Échap le ferme sans changement.

Besoin de votre propre déclencheur ou apparence ? Utilisez [`base.Select`](../authoring/base.md#select).
