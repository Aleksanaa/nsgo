---
title: Switch
description: Un'impostazione attiva o disattiva.
group: Componenti
order: 45
---

`ui.Switch` è un'impostazione che si applica subito. L'app tiene il suo valore e lo aggiorna in `OnChange`.

```go preview=switch/basic
notifications := core.NewSignal(cx, true)
ui.Switch{Checked: notifications.Get, OnChange: notifications.Set, Label: "Notifications"}
```

## Dimensioni

`Size` è `SizeDefault`, `SizeSmall` o `SizeLarge`:

```go preview=switch/small
ui.Switch{Checked: sync.Get, OnChange: sync.Set, Label: "Sync automatically", Size: ui.SizeSmall}
```

Per una scelta in un modulo usa una [casella di controllo](checkbox.md); per una tra molte, un `ui.RadioGroup` o un [select](select.md).

## L'interruttore di sistema

[`ui.SetAdapt`](../ui.md) con `System: ui.SystemAuto` usa l'interruttore della piattaforma su macOS e iOS, e con `ui.SystemOn` anche su Android; altrove mantiene l'aspetto predefinito.

## Accessibilità

Si legge come interruttore con il suo stato, con il nome da `Label`. Spazio lo commuta.

Ti serve un aspetto tuo? Usa [`base.Switch`](../authoring/base.md#switch).
