---
title: Menu
description: Menus, context menus and their items.
group: Components
order: 52
---

`ui.Menu` opens items from a button, or as a sheet from the bottom in small windows with [`ui.SetAdapt`](../ui.md#adapt-to-devices-and-windows).

```go preview=menu/basic height=280
ui.Menu{Trigger: ui.Button{Text: "Actions", Variant: ui.ButtonSecondary}, Children: []core.Node{
	ui.MenuItem{Text: "Rename", Icon: lucide.Pencil, OnSelect: rename},
	ui.MenuItem{Text: "Duplicate", Shortcut: "mod+d", OnSelect: duplicate},
	ui.MenuSeparator{},
	ui.MenuItem{Text: "Delete", Variant: ui.MenuItemDanger, OnSelect: remove},
}}
```

The menu opens and closes itself; `Open` and `OnOpenChange` let the app control it.

## Items

- `ui.MenuItem`: `Text`, `Icon`, `Shortcut` and `OnSelect`. `Checked` shows a check; `Disabled` turns it off; `ui.MenuItemDanger` marks it destructive.
- `ui.MenuLabel` heads a group; `ui.MenuSeparator` divides groups.
- `ui.Submenu` holds more items. `TextFunc` changes its text in place; `Key` keeps it open when the row holding it renders again.

```go preview=menu/checked height=320
ui.Menu{Trigger: ui.Button{Text: "View", Variant: ui.ButtonGhost}, Children: []core.Node{
	ui.MenuLabel{Text: "Sort by"},
	ui.MenuItem{Text: "Name", Checked: func() bool { return sort.Get() == "name" }, OnSelect: func() { sort.Set("name") }},
	ui.MenuItem{Text: "Date", Checked: func() bool { return sort.Get() == "date" }, OnSelect: func() { sort.Set("date") }},
	ui.MenuSeparator{},
	ui.Submenu{Text: "Share", Children: []core.Node{
		ui.MenuItem{Text: "Copy link", OnSelect: copyLink},
		ui.MenuItem{Text: "Email", OnSelect: emailLink},
	}},
}}
```

## Context menus

`ui.ContextMenu` opens items on a right-click, or a long press on touch screens:

```go preview=menu/context height=220
ui.ContextMenu{Trigger: fileRow, Children: []core.Node{
	ui.MenuItem{Text: "Open", OnSelect: open},
	ui.MenuItem{Text: "Delete", Variant: ui.MenuItemDanger, OnSelect: remove},
}}
```

## Keyboard

Escape or a press outside closes a menu. Arrow keys move through items, Right opens a submenu, and Return chooses.

Need your own look? Use [`base.Menu`](../authoring/base.md#menu).
