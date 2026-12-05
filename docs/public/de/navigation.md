---
title: Navigation
description: Navigationsstapel, Kopfzeilen, Modale, Menüs und Tab-Leisten.
group: Kernkonzepte
order: 27
---

## Ein Stapel

`base.NewNav` hält einen Stapel von Seiten: `Push` öffnet eine, `Pop` geht zurück, `PopToRoot` kehrt zur ersten zurück, `Replace` tauscht die oberste aus. Darunterliegende Seiten bleiben mit ihrem Zustand eingehängt. `ui.NavPage` gibt einer Seite einen Hintergrund und einen `ui.NavHeader`.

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

Auf iOS und Android zeichnet das System die Kopfzeile, ihren Zurück-Button und ihren Übergang. Anderswo zeichnet `ui` sie.

- Der eigene `Header` einer Seite ersetzt den Titel, etwa durch ein Suchfeld.
- `HeaderLargeTitle` zeigt einen großen Titel, der beim Scrollen der Seite zusammenklappt.
- `HeaderTitleStyle` setzt die Schrift des Titels.
- `cx.OnBackPress` läuft vor dem Zurückgehen, für ungesicherte Änderungen. `NoPopOnSwipe` schaltet das Zurückwischen von iOS ab.

## Vollbild

`mobile.Immersive(cx, true)` blendet auf Telefonen die Systemleisten aus, `false` holt sie zurück. Eine Seite oder ein Dialog kann es, solange sie angezeigt werden, mit `StatusBar: core.StatusBarSetting{Immersive: core.ToggleOn}` verlangen.

## Modale

`ui.Dialog` zeigt eine Fläche über der App; `ui.Sheet` schiebt ein Panel nach oben. Beide schließen mit Escape oder einem Druck außerhalb.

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

`ui.AlertDialog` bittet um Bestätigung, und `cx.ShowAlert` zeigt den Hinweis des Systems ([Dialog](ui/dialog.md)).

## Menüs

`ui.Menu` öffnet Einträge von einem Button aus. `ui.ContextMenu` öffnet sie per Rechtsklick oder langem Druck. `ui.Popover`, `ui.HoverCard` und `ui.Tooltip` zeigen anderen Inhalt neben einem Steuerelement.

```go
ui.Menu{Trigger: ui.Button{Text: "Actions", Variant: ui.ButtonSecondary}, Children: []core.Node{
	ui.MenuItem{Text: "Rename", OnSelect: rename},
	ui.MenuItem{Text: "Duplicate", OnSelect: duplicate},
	ui.MenuItem{Text: "Delete", Variant: ui.MenuItemDanger, OnSelect: remove},
}}
```

Das `OnPress` eines Popovers kann false zurückgeben, um geschlossen zu bleiben, für eine Aktion, die nur manchmal erst nachfragt:

```go
ui.Popover{Trigger: ui.Button{Text: "Ship", Disabled: nothingToShip}, OnPress: func() bool {
	if !protected() {
		ship()
	}
	return protected()
}, Children: []core.Node{confirmShip}}
```

## Tabs

- `ui.Tabs` ist ein segmentiertes Steuerelement oder eine Tab-Liste.
- `ui.Sidebar` hält die Abschnitte einer Desktop-Seitenleiste.
- `ui.TabShell` hält Abschnitte der obersten Ebene neben einer Tab-Leiste. Mit System-Icons nutzt es auf iOS und Android die Leiste des Systems und zeichnet anderswo seine eigene. `BarHidden` blendet sie auf Detailseiten aus.
- `mobile.TabBar` ist die System-Tab-Leiste auf iOS und Android, im Look von Liquid Glass oder Material. `Badge` zeigt eine Zahl oder einen Punkt.

```go
mobile.TabBar{
	Items: []mobile.TabBarItem{{Title: "Home", Icon: "house"}, {Title: "Search", Icon: "magnifyingglass"}},
	Selected: func() int { return tab.Get() },
	OnChange: func(i int) { tab.Set(i) },
}
```

`mobile.IsAvailable(cx)` sagt, ob die Systemleiste angezeigt wird; anderswo nutze `ui.Tabs`.
