---
title: Switch
description: Eine Einstellung, die an oder aus ist.
group: Komponenten
order: 45
---

`ui.Switch` ist eine Einstellung, die sofort gilt. Die App hält ihren Wert und aktualisiert ihn in `OnChange`.

```go preview=switch/basic
notifications := core.NewSignal(cx, true)
ui.Switch{Checked: notifications.Get, OnChange: notifications.Set, Label: "Notifications"}
```

## Größen

`Size` ist `SizeDefault`, `SizeSmall` oder `SizeLarge`:

```go preview=switch/small
ui.Switch{Checked: sync.Get, OnChange: sync.Set, Label: "Sync automatically", Size: ui.SizeSmall}
```

Für eine Auswahl in einem Formular nutze ein [Kontrollkästchen](checkbox.md); für eins von mehreren eine `ui.RadioGroup` oder ein [Select](select.md).

## Der System-Schalter

[`ui.SetAdapt`](../ui.md) mit `System: ui.SystemAuto` nutzt auf macOS und iOS den eigenen Schalter der Plattform, mit `ui.SystemOn` auch auf Android; anderswo bleibt das Standardaussehen.

## Barrierefreiheit

Er liest sich als Schalter mit seinem Zustand, benannt nach `Label`. Die Leertaste schaltet ihn um.

Brauchst du ein eigenes Aussehen? Nutze [`base.Switch`](../authoring/base.md#switch).
