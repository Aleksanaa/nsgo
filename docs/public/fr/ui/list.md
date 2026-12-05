---
title: List
description: N'importe quel nombre de lignes, construites seulement à l'écran, avec sélection.
group: Composants
order: 48
---

`ui.List` affiche des lignes sur une vue défilante native et ne construit que celles proches de l'écran.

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

## Lignes

`Count` dit combien, `Row` en construit une, et `Key` donne une identité à chaque ligne. Utilisez un ID, pas l'index, quand les lignes peuvent bouger :

```go
ui.List{Count: count, Key: func(i int) any { return items[i].ID }, Row: func(cx *core.Scope, row core.ListRow) core.Node {
	return ui.Text(items[row.Index()].Title, 13, ui.Regular, colors.Text)
}}
```

Les lignes peuvent avoir des hauteurs différentes ; `EstimatedSize` est une estimation pour celles pas encore construites.

`Header`, `Footer` et `Empty` ajoutent du contenu autour des lignes ; `Gap` et `Columns` les disposent.

## Sélection

`ui.NewSelection(cx, multiple)` crée une sélection. Les flèches la déplacent, Maj l'étend, et Entrée ou un double-clic appelle `OnActivate`.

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

- `OnSelectionChange` s'exécute quand l'utilisateur change la sélection, pas quand l'application le fait.
- `TapSelects` fait qu'un toucher sélectionne au lieu d'ouvrir, sur téléphone.
- `RowLabel` nomme une ligne pour les lecteurs d'écran et la saisie rapide.

## Chargement et défilement

`OnLoadMore` s'exécute près de la fin. `Ref` fait défiler avec `ScrollToIndex` et `ScrollToEnd`. Plus dans [Listes et défilement](../lists.md).
