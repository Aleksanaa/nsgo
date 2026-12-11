---
title: Diálogo
description: Modales, hojas y alertas.
group: Componentes
order: 51
---

`ui.Dialog` muestra una superficie sobre la app, o una hoja desde abajo en ventanas pequeñas con [`ui.SetAdapt`](../ui.md).

```go preview=dialog/basic height=360
open := core.NewSignal(cx, false)
ui.Dialog{
	Open:         open.Get,
	OnOpenChange: func(v bool, _ base.Reason) { open.Set(v) },
	Title:        "Rename the file",
	Description:  "The new name shows everywhere.",
	Children:     []core.Node{ui.Input{Value: name.Get, OnChange: name.Set}},
	Footer: []core.Node{
		ui.Button{Text: "Cancel", Variant: ui.ButtonSecondary, OnPress: func() { open.Set(false) }},
		ui.Button{Text: "Save", OnPress: save},
	},
}
```

## Abrir y cerrar

La app guarda si está abierto. `OnOpenChange` recibe cada petición de cierre, con un motivo, como Escape o una pulsación fuera.

- `NoCloseOnEscape` y `NoCloseOnBackdropPress` lo mantienen abierto.
- `Title`, `Description` y `Footer` lo rellenan; `Bare` deja toda la superficie a `Children`.
- `Leading` y `Trailing` ponen botones, como Cancelar y Hecho, junto al título.
- `Style` y `StyleFunc` cambian el estilo de la superficie.

## Hojas

`ui.Sheet` es un panel desde abajo. Una pulsación fuera, Escape o atrás llaman a `OnClose`; `CloseOnSwipe` añade deslizar hacia abajo.

```go preview=dialog/sheet height=320
ui.Sheet{Open: filters.Get, OnClose: func() { filters.Set(false) }, Children: filterControls}
```

## Alertas

`ui.AlertDialog` pide confirmación al usuario. Cada acción lo cierra; una pulsación fuera no.

```go preview=dialog/alert height=320
ui.AlertDialog{
	Open:         confirm.Get,
	OnOpenChange: func(v bool, _ base.Reason) { confirm.Set(v) },
	Title:        "Delete the note?",
	Description:  "This cannot be undone.",
	Actions: []ui.AlertAction{
		{Text: "Cancel", Variant: ui.ButtonSecondary, Role: core.AlertCancel},
		{Text: "Delete", Variant: ui.ButtonDanger, Role: core.AlertDestructive, Default: true, OnPress: remove},
	},
}
```

- `Role: core.AlertCancel` se ejecuta con Escape o atrás.
- `Default: true` se ejecuta con Retorno y recibe el foco.

Para la alerta propia del sistema, usa `cx.ShowAlert` ([servicios de plataforma](../services.md#alertas-y-portapapeles)).

## Accesibilidad

Los diálogos leen su título y descripción al abrirse. El foco entra y vuelve al cerrarse.

¿Necesitas tu propia apariencia o las presentaciones de iOS? Usa [`base.Dialog` y `base.Sheet`](../authoring/base.md#dialog).
