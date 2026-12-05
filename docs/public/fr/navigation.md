---
title: Navigation
description: Piles de navigation, en-têtes, modales, menus et barres d'onglets.
group: Concepts clés
order: 27
---

## Une pile

`base.NewNav` garde une pile de pages : `Push` en ouvre une, `Pop` revient en arrière, `PopToRoot` revient à la première, `Replace` remplace celle du dessus. Les pages en dessous restent montées avec leur état. `ui.NavPage` donne à une page un fond et un `ui.NavHeader`.

```go
nav := base.NewNav(cx, "inbox")

return nav.Stack(core.Style{FlexGrow: 1}, func(cx *core.Scope, route string, depth func() int) base.NavPage {
	if route == "inbox" {
		return ui.NavPage(cx, base.NavPage{Title: "Inbox", Children: []core.Node{
			ui.Button{Text: "Open a message", OnPress: func() { nav.Push("message") }},
		}}, ui.NavHeader{})
	}
	return ui.NavPage(cx, base.NavPage{Title: "Message"}, ui.NavHeader{
		OnBack: func() { nav.Pop(1) }, BackLabel: "Inbox",
		Trailing: []core.Node{ui.IconButton{Icon: lucide.Archive, Label: "Archive", Variant: ui.IconButtonGhost, OnPress: archive}},
	})
})
```

Sur iOS et Android, le système dessine l'en-tête, son bouton retour et sa transition. Ailleurs, `ui` le dessine.

- Le `Header` propre d'une page remplace le titre, par exemple par un champ de recherche.
- `HeaderLargeTitle` affiche un grand titre qui se replie quand la page défile.
- `HeaderTitleStyle` fixe la police du titre.
- `cx.OnBackPress` s'exécute avant le retour, pour les modifications non enregistrées. `NoPopOnSwipe` désactive le balayage retour d'iOS.

## Plein écran

`mobile.Immersive(cx, true)` cache les barres système sur téléphone, et `false` les fait revenir. Une page ou un dialogue peut le demander pendant qu'il s'affiche avec `StatusBar: core.StatusBarSetting{Immersive: core.ToggleOn}`.

## Modales

`ui.Dialog` affiche une surface par-dessus l'application ; `ui.Sheet` fait monter un panneau. Les deux se ferment avec Échap ou un appui à l'extérieur.

```go
ui.Dialog{
	Open:         dialog.Get,
	OnOpenChange: func(open bool, _ base.Reason) { dialog.Set(open) },
	Title:        "Rename",
	Description:  "The new name shows everywhere.",
	Children:     []core.Node{ui.Input{Value: name.Get, OnChange: name.Set}},
	Footer: []core.Node{
		ui.Button{Text: "Cancel", Variant: ui.ButtonSecondary, OnPress: func() { dialog.Set(false) }},
		ui.Button{Text: "Save", OnPress: save},
	},
}
```

`ui.AlertDialog` demande une confirmation, et `cx.ShowAlert` affiche l'alerte du système ([Dialog](ui/dialog.md)).

## Menus

`ui.Menu` ouvre des éléments depuis un bouton. `ui.ContextMenu` les ouvre au clic droit ou à l'appui long. `ui.Popover`, `ui.HoverCard` et `ui.Tooltip` affichent d'autres contenus à côté d'un contrôle.

```go
ui.Menu{Trigger: ui.Button{Text: "Actions", Variant: ui.ButtonSecondary}, Children: []core.Node{
	ui.MenuItem{Text: "Rename", OnSelect: rename},
	ui.MenuItem{Text: "Duplicate", OnSelect: duplicate},
	ui.MenuItem{Text: "Delete", Variant: ui.MenuItemDanger, OnSelect: remove},
}}
```

Le `OnPress` d'un popover peut renvoyer false pour rester fermé, pour une action qui ne demande confirmation que parfois :

```go
ui.Popover{Trigger: ui.Button{Text: "Ship", Disabled: nothingToShip}, OnPress: func() bool {
	if !protected() {
		ship()
	}
	return protected()
}, Children: []core.Node{confirmShip}}
```

## Onglets

- `ui.Tabs` est un contrôle segmenté ou une liste d'onglets.
- `ui.Sidebar` contient les sections d'une barre latérale de bureau.
- `ui.TabShell` garde les sections de premier niveau à côté d'une barre d'onglets. Avec des icônes système, il utilise la barre du système sur iOS et Android, et dessine la sienne ailleurs. `BarHidden` la cache sur les pages de détail.
- `mobile.TabBar` est la barre d'onglets du système sur iOS et Android, en Liquid Glass ou Material. `Badge` affiche un nombre ou un point.

```go
mobile.TabBar{
	Items: []mobile.TabBarItem{{Title: "Home", Icon: "house"}, {Title: "Search", Icon: "magnifyingglass"}},
	Selected: func() int { return tab.Get() },
	OnChange: func(i int) { tab.Set(i) },
}
```

`mobile.IsAvailable(cx)` dit si la barre système s'affiche ; ailleurs, utilisez `ui.Tabs`.
