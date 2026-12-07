---
title: Interruptor
description: Un ajuste activado o desactivado.
group: Componentes
order: 45
---

`ui.Switch` es un ajuste que se aplica al momento. La app guarda su valor y lo actualiza en `OnChange`.

```go preview=switch/basic
notifications := core.NewSignal(cx, true)
ui.Switch{Checked: notifications.Get, OnChange: notifications.Set, Label: "Notifications"}
```

## Tamaños

`Size` es `SizeDefault`, `SizeSmall` o `SizeLarge`:

```go preview=switch/small
ui.Switch{Checked: sync.Get, OnChange: sync.Set, Label: "Sync automatically", Size: ui.SizeSmall}
```

Para una opción en un formulario, usa una [casilla](checkbox.md); para una entre varias, un `ui.RadioGroup` o un [selector](select.md).

## El interruptor del sistema

[`ui.SetAdapt`](../ui.md) con `System: ui.SystemAuto` usa el interruptor propio de la plataforma en macOS e iOS, y con `ui.SystemOn` también en Android; en otros sitios mantiene la apariencia por defecto.

## Accesibilidad

Se lee como interruptor con su estado, con el nombre de `Label`. Espacio lo alterna.

¿Necesitas tu propia apariencia? Usa [`base.Switch`](../authoring/base.md#switch).
