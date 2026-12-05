---
title: Parties et états
description: Ne garder aucun état qui appartient à l'application, styler chaque partie et dire aux technologies d'assistance ce qu'est le composant.
group: Écrire des composants
order: 101
---

Cette page construit `Toggle`, une pastille activée ou désactivée, comme `base` construit ses contrôles.

## Valeurs contrôlées

Un contrôle ne garde aucune valeur de l'application : l'application la passe en fonction et la fixe dans un callback.

```go
// Toggle is a pill that is on or off. Its parts are the pill and a dot
// inside it, then its children, the label.
type Toggle struct {
	On       func() bool
	Disabled func() bool
	// OnChange receives the value a press asks for, the opposite of On's.
	OnChange func(on bool)

	Class        string
	Style        core.Style
	StyleFunc    func() core.Style
	DotClass     string
	DotStyle     core.Style
	DotStyleFunc func() core.Style
	Children     []core.Node
	Label        string
}
```

Une application garde la valeur dans un signal : `chips.Toggle{On: bold.Get, OnChange: bold.Set, Label: "Bold"}`.

## Parties

Chaque partie prend un `Class`, un `Style` et un `StyleFunc`, nommés d'après elle (`DotClass`, `DotStyle`, `DotStyleFunc`). Une partie reçoit l'état du contrôle via `PartStates`, donc les classes `checked:` s'y appliquent tandis que les lecteurs d'écran voient un seul contrôle :

```go
func (t Toggle) Render(*core.Scope) core.Node {
	on := func() bool { return t.On != nil && t.On() }
	off := func() bool { return t.Disabled != nil && t.Disabled() }
	shows := func() core.PartStates { return core.PartStates{Checked: on(), Disabled: off()} }
	dot := core.View{Class: t.DotClass, Style: t.DotStyle, StyleFunc: t.DotStyleFunc, PartStates: shows}
	return core.View{
		Class: t.Class, Style: t.Style, StyleFunc: t.StyleFunc,
		Role: core.RoleSwitch, Label: t.Label, Checked: on, Disabled: t.Disabled,
		OnPress: func(core.PressEvent) {
			if t.OnChange != nil {
				t.OnChange(!on())
			}
		},
		Children: append([]core.Node{dot}, t.Children...),
	}
}
```

Une application peut le styler avec des classes seulement :

```go
chips.Toggle{
	On: bold.Get, OnChange: bold.Set, Label: "Bold",
	Class:    "flex-row items-center gap-2 rounded-full border border-zinc-300 px-3 py-1 checked:bg-blue-50",
	DotClass: "size-2 rounded-full bg-zinc-300 checked:bg-blue-500",
	Children: []core.Node{core.Text{Content: "Bold"}},
}
```

## Accessibilité

La racine du contrôle dit ce qu'il est : un `Role`, un `Label`, un `Hint`, et `Checked`, `Selected`, `Disabled`, `Invalid` ou `Expanded`. Ses parties restent muettes. Un contrôle que parcourent les flèches est un seul arrêt de Tab. Voir [Accessibilité](../accessibility.md).

## Ce qu'il faut transmettre

Transmettez à la vue racine `OnLayout`, `Tooltip` et `TestID`, pour que les applications puissent le mesurer, l'expliquer et le tester. Gardez les callbacks facultatifs : avec un `OnChange` nil, il affiche une valeur sans la changer.
