---
title: Accessibilité
description: Étiquettes, rôles, valeurs, actions et focus pour les lecteurs d'écran et les claviers.
group: Concepts clés
order: 32
---

Les composants de `ui` sont déjà accessibles. Cette page concerne les vues que vous construisez vous-même.

## Ce que lit un lecteur d'écran

- `Label` : ce qu'il dit. Un texte sans étiquette lit son contenu.
- `Role` : ce que c'est, comme `core.RoleButton`, `RoleHeader`, `RoleCheckbox` ou `RoleAdjustable`.
- `Hint` : ce que fait son activation.
- `LabelFunc` et `HintFunc` suivent des signaux, comme un changement de langue.

```go
core.View{
	Role:  core.RoleButton,
	Label: "Add to cart",
	Hint:  "Adds the item and opens the cart",
	OnPress: add,
	Children: []core.Node{core.Icon{SVG: lucide.ShoppingCart}},
}
```

`Accessible` lit un groupe comme un seul élément, pour que le nom et le prix d'une carte arrivent ensemble :

```go
core.View{Accessible: true, Label: "Apples, $1.20 a kilo", Children: []core.Node{
	core.Text{Content: "Apples"},
	core.Text{Content: "$1.20 a kilo"},
}}
```

- `AccessibilityElementsHidden` cache la décoration, comme un chevron.
- `AccessibilityValue` donne une valeur, comme le nombre d'un curseur.
- `Checked`, `Selected`, `Expanded`, `Busy` et `Invalid` rapportent l'état d'un contrôle.

## Étiquettes visibles

`LabelFor` lie un texte à un contrôle : appuyer sur le texte donne le focus au contrôle, et le texte le nomme.

```go
field := new(core.Ref)
return core.View{Children: []core.Node{
	core.Text{Content: "Email", LabelFor: field},
	base.Input{Ref: field},
}}
```

`LabelledBy` nomme un contrôle à partir de plusieurs éléments.

## Actions

`AccessibilityActions` liste ce qu'un lecteur d'écran peut faire sur un élément, comme augmenter et diminuer ; `OnAccessibilityAction` les traite.

```go
core.View{
	Role: core.RoleAdjustable,
	Label: "Quantity",
	AccessibilityValue: func() core.AccessibilityValue {
		return core.AccessibilityValue{Max: 10, Now: float32(n.Get()), Text: fmt.Sprintf("%d items", n.Get())}
	},
	AccessibilityActions: []core.AccessibilityAction{{Name: core.ActionIncrement}, {Name: core.ActionDecrement}},
	OnAccessibilityAction: func(name string) {
		if name == core.ActionIncrement {
			n.Update(func(v int) int { return v + 1 })
		} else {
			n.Update(func(v int) int { return v - 1 })
		}
	},
	Children: quantityControls,
}
```

## Changements en direct

`LiveRegion` annonce le texte d'une vue quand il change. `core.LiveRegionPolite` attend ; `LiveRegionAssertive` interrompt. `cx.Announce` prononce un message.

```go
core.Text{ContentFunc: func() string { return fmt.Sprintf("%d items in the basket", count.Get()) },
	LiveRegion: core.LiveRegionPolite}
```

## Focus et clavier

Sur ordinateur, le web et l'Apple TV, les vues qui acceptent les appuis sont des arrêts de Tab. Entrée et Espace appuient sur la vue focalisée, et les flèches parcourent onglets, groupes radio et menus.

- `NoFocus` retire un arrêt ; `Focusable` en ajoute un.
- `Style.FocusVisible` dessine un anneau de focus seulement pour le focus clavier.
- `Ref.Focus()` déplace le focus ; `core.FocusedRef(cx)` retient où il était, pour le rétablir plus tard.
- Les téléphones avec clavier physique peuvent aussi focaliser les éléments pressables.

## Les réglages de l'utilisateur

`cx.Env()` rapporte `ScreenReader()`, `ReduceMotion()`, `IncreaseContrast()`, `FontScale()` et `RTL()`. Le texte suit la taille de texte de l'utilisateur sauf avec `NoFontScaling`.
