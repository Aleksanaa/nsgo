---
title: Navigazione
description: Pile di navigazione, intestazioni, modali, menu e barre a schede.
group: Concetti chiave
order: 27
---

## Una pila

`base.NewNav` tiene una pila di pagine: `Push` ne apre una, `Pop` torna indietro, `PopToRoot` torna alla prima, `Replace` sostituisce quella in cima. Le pagine sotto restano montate con il loro stato. `ui.NavPage` dà a una pagina uno sfondo e un `ui.NavHeader`.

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

Su iOS e Android il sistema disegna l'intestazione, il suo pulsante indietro e la transizione. Altrove la disegna `ui`.

- L'`Header` di una pagina sostituisce il titolo, per esempio con un campo di ricerca.
- `HeaderLargeTitle` mostra un titolo grande che si riduce quando la pagina scorre.
- `HeaderTitleStyle` imposta il font del titolo.
- `cx.OnBackPress` viene eseguito prima di tornare indietro, per le modifiche non salvate. `NoPopOnSwipe` disattiva lo scorrimento indietro di iOS.

## Schermo intero

`mobile.Immersive(cx, true)` nasconde le barre di sistema sui telefoni, e `false` le riporta. Una pagina o un dialogo può chiederlo mentre è visibile con `StatusBar: core.StatusBarSetting{Immersive: core.ToggleOn}`.

## Modali

`ui.Dialog` mostra una superficie sopra l'app; `ui.Sheet` fa salire un pannello. Entrambi si chiudono con Esc o una pressione all'esterno.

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

`ui.AlertDialog` chiede conferma, e `cx.ShowAlert` mostra l'avviso del sistema ([Dialog](ui/dialog.md)).

## Menu

`ui.Menu` apre voci da un pulsante. `ui.ContextMenu` le apre con un clic destro o una pressione prolungata. `ui.Popover`, `ui.HoverCard` e `ui.Tooltip` mostrano altro contenuto accanto a un controllo.

```go
ui.Menu{Trigger: ui.Button{Text: "Actions", Variant: ui.ButtonSecondary}, Children: []core.Node{
	ui.MenuItem{Text: "Rename", OnSelect: rename},
	ui.MenuItem{Text: "Duplicate", OnSelect: duplicate},
	ui.MenuItem{Text: "Delete", Variant: ui.MenuItemDanger, OnSelect: remove},
}}
```

L'`OnPress` di un popover può restituire false per restare chiuso, per un'azione che solo a volte chiede prima:

```go
ui.Popover{Trigger: ui.Button{Text: "Ship", Disabled: nothingToShip}, OnPress: func() bool {
	if !protected() {
		ship()
	}
	return protected()
}, Children: []core.Node{confirmShip}}
```

## Schede

- `ui.Tabs` è un controllo segmentato o un elenco di schede.
- `ui.Sidebar` contiene le sezioni di una barra laterale desktop.
- `ui.TabShell` tiene le sezioni di primo livello accanto a una barra a schede. Con icone di sistema usa la barra del sistema su iOS e Android, e disegna la propria altrove. `BarHidden` la nasconde nelle pagine di dettaglio.
- `mobile.TabBar` è la barra a schede del sistema su iOS e Android, con aspetto Liquid Glass o Material. `Badge` mostra un numero o un punto.

```go
mobile.TabBar{
	Items: []mobile.TabBarItem{{Title: "Home", Icon: "house"}, {Title: "Search", Icon: "magnifyingglass"}},
	Selected: func() int { return tab.Get() },
	OnChange: func(i int) { tab.Set(i) },
}
```

`mobile.IsAvailable(cx)` dice se la barra di sistema è visibile; altrove usa `ui.Tabs`.
