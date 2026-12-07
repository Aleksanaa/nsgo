---
title: Switch
description: A setting that is on or off.
group: Components
order: 45
---

`ui.Switch` is a setting that applies at once. The app holds its value and updates it in `OnChange`.

```go preview=switch/basic
notifications := core.NewSignal(cx, true)
ui.Switch{Checked: notifications.Get, OnChange: notifications.Set, Label: "Notifications"}
```

## Sizes

`Size` is `SizeDefault`, `SizeSmall` or `SizeLarge`:

```go preview=switch/small
ui.Switch{Checked: sync.Get, OnChange: sync.Set, Label: "Sync automatically", Size: ui.SizeSmall}
```

For a choice in a form, use a [checkbox](checkbox.md); for one of several, a `ui.RadioGroup` or a [select](select.md).

## The system switch

[`ui.SetAdapt`](../ui.md#adapt-to-devices-and-windows) with `System: ui.SystemAuto` uses the platform's own switch on macOS and iOS, and `ui.SystemOn` on Android too; elsewhere it keeps the default look.

## Accessibility

It reads as a switch with its state, named by `Label`. Space toggles it.

Need your own look? Use [`base.Switch`](../authoring/base.md#switch).
