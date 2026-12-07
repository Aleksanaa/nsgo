---
title: Menú
description: Menús, menús contextuales y sus elementos.
group: Componentes
order: 52
---

`ui.Menu` abre elementos desde un botón, o como una hoja desde abajo en ventanas pequeñas con [`ui.SetAdapt`](../ui.md).

```go preview=menu/basic height=280
ui.Menu{Trigger: ui.Button{Text: "Actions", Variant: ui.ButtonSecondary}, Children: []core.Node{
	ui.MenuItem{Text: "Rename", Icon: lucide.Pencil, OnSelect: rename},
	ui.MenuItem{Text: "Duplicate", Shortcut: "mod+d", OnSelect: duplicate},
	ui.MenuSeparator{},
	ui.MenuItem{Text: "Delete", Variant: ui.MenuItemDanger, OnSelect: remove},
}}
```

El menú se abre y se cierra solo; `Open` y `OnOpenChange` permiten que la app lo controle.

## Elementos

- `ui.MenuItem`: `Text`, `Icon`, `Shortcut` y `OnSelect`. `Checked` muestra una marca; `Disabled` lo desactiva; `ui.MenuItemDanger` lo marca como destructivo.
- `ui.MenuLabel` encabeza un grupo; `ui.MenuSeparator` separa grupos.
- `ui.Submenu` contiene más elementos. `TextFunc` cambia su texto en el sitio; `Key` lo mantiene abierto cuando su fila se vuelve a renderizar.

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

## Menús contextuales

`ui.ContextMenu` abre elementos con clic derecho, o pulsación larga en pantallas táctiles:

```go preview=menu/context height=220
ui.ContextMenu{Trigger: fileRow, Children: []core.Node{
	ui.MenuItem{Text: "Open", OnSelect: open},
	ui.MenuItem{Text: "Delete", Variant: ui.MenuItemDanger, OnSelect: remove},
}}
```

## Teclado

Escape o una pulsación fuera cierran un menú. Las flechas recorren los elementos, Derecha abre un submenú y Retorno elige.

¿Necesitas tu propia apariencia? Usa [`base.Menu`](../authoring/base.md#menu).
