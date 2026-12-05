---
title: Tabs
description: Listes d'onglets, contrôles segmentés et barres d'onglets.
group: Composants
order: 50
---

`ui.Tabs` choisit une valeur parmi quelques-unes, en contrôle segmenté ou en liste d'onglets. L'application affiche le contenu de la valeur choisie.

```go preview=tabs/basic
section := core.NewSignal(cx, "overview")
ui.Tabs[string]{
	Options: []ui.Option[string]{
		{Value: "overview", Label: "Overview"},
		{Value: "activity", Label: "Activity"},
		{Value: "settings", Label: "Settings"},
	},
	Value:    section.Get,
	OnChange: section.Set,
	Label:    "Sections",
}
```

## Variantes et tailles

- `Variant` : `TabsSegmented` (par défaut) ou `TabsUnderline`.
- `Size` : `SizeDefault`, `SizeSmall` ou `SizeLarge`.
- `Equal` donne la même largeur aux onglets.
- Une option peut avoir une `Icon`, `Disabled` ou son propre `Content`.

```go preview=tabs/underline
ui.Tabs[string]{Variant: ui.TabsUnderline, Equal: true, Size: ui.SizeSmall, Options: tabs, Value: section.Get, OnChange: section.Set}
```

## Barres d'onglets

`ui.TabShell` garde les sections de premier niveau d'une application à côté d'une barre d'onglets, en bas ou sur un côté. Avec des icônes système, il utilise la barre du système sur iOS et Android, et dessine la sienne ailleurs. Changer de section garde l'état de chacune.

`mobile.TabBar` n'est que la barre d'onglets du système sur iOS et Android ; ailleurs, elle ne prend pas de place.

Voir [Navigation](../navigation.md#onglets).

## Clavier

La liste d'onglets est un seul arrêt de Tab ; les flèches passent d'un onglet à l'autre.

Besoin de votre propre apparence ? Utilisez [`base.Tabs`](../authoring/base.md#tabs).
