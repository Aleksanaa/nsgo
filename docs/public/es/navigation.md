---
title: Navegación
description: Pilas de navegación, cabeceras, modales, menús y barras de pestañas.
group: Conceptos básicos
order: 27
---

## Una pila

`base.NewNav` mantiene una pila de páginas: `Push` abre una, `Pop` vuelve atrás, `PopToRoot` regresa a la primera, `Replace` cambia la superior. Las páginas de debajo siguen montadas con su estado. `ui.NavPage` da a una página un fondo y un `ui.NavHeader`.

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

En iOS y Android, el sistema dibuja la cabecera, su botón atrás y su transición. En otros sitios la dibuja `ui`.

- El `Header` propio de una página sustituye al título, por ejemplo con un campo de búsqueda.
- `HeaderLargeTitle` muestra un título grande que se pliega al desplazarse.
- `HeaderTitleStyle` establece la fuente del título.
- `cx.OnBackPress` se ejecuta antes de volver atrás, para cambios sin guardar. `NoPopOnSwipe` desactiva el deslizar para volver de iOS.

## Pantalla completa

`mobile.Immersive(cx, true)` oculta las barras del sistema en teléfonos, y `false` las devuelve. Una página o diálogo puede pedirlo mientras se muestra con `StatusBar: core.StatusBarSetting{Immersive: core.ToggleOn}`.

## Modales

`ui.Dialog` muestra una superficie sobre la app; `ui.Sheet` desliza un panel desde abajo. Ambos se cierran con Escape o una pulsación fuera.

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

`ui.AlertDialog` pide confirmación, y `cx.ShowAlert` muestra la alerta del sistema ([Diálogo](ui/dialog.md)).

## Menús

`ui.Menu` abre elementos desde un botón. `ui.ContextMenu` los abre con clic derecho o pulsación larga. `ui.Popover`, `ui.HoverCard` y `ui.Tooltip` muestran otro contenido junto a un control.

```go
ui.Menu{Trigger: ui.Button{Text: "Actions", Variant: ui.ButtonSecondary}, Children: []core.Node{
	ui.MenuItem{Text: "Rename", OnSelect: rename},
	ui.MenuItem{Text: "Duplicate", OnSelect: duplicate},
	ui.MenuItem{Text: "Delete", Variant: ui.MenuItemDanger, OnSelect: remove},
}}
```

El `OnPress` de un popover puede devolver false para quedarse cerrado, para una acción que solo a veces pregunta antes:

```go
ui.Popover{Trigger: ui.Button{Text: "Ship", Disabled: nothingToShip}, OnPress: func() bool {
	if !protected() {
		ship()
	}
	return protected()
}, Children: []core.Node{confirmShip}}
```

## Pestañas

- `ui.Tabs` es un control segmentado o una lista de pestañas.
- `ui.Sidebar` contiene las secciones de una barra lateral de escritorio.
- `ui.TabShell` mantiene las secciones principales de una app junto a una barra de pestañas. Con iconos del sistema, usa la barra del sistema en iOS y Android, y dibuja la suya en otros sitios. `BarHidden` la oculta en páginas de detalle.
- `mobile.TabBar` es la barra de pestañas del sistema en iOS y Android, con apariencia Liquid Glass o Material. `Badge` muestra un número o un punto.

```go
mobile.TabBar{
	Items: []mobile.TabBarItem{{Title: "Home", Icon: "house"}, {Title: "Search", Icon: "magnifyingglass"}},
	Selected: func() int { return tab.Get() },
	OnChange: func(i int) { tab.Set(i) },
}
```

`mobile.IsAvailable(cx)` indica si se muestra la barra del sistema; en otros sitios usa `ui.Tabs`.
