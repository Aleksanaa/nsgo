---
title: Switch
description: Настройка, которая включена или выключена.
group: Компоненты
order: 45
---

`ui.Switch` — настройка, которая применяется сразу. Приложение хранит её значение и обновляет его в `OnChange`.

```go preview=switch/basic
notifications := core.NewSignal(cx, true)
ui.Switch{Checked: notifications.Get, OnChange: notifications.Set, Label: "Notifications"}
```

## Размеры

`Size` — это `SizeDefault`, `SizeSmall` или `SizeLarge`:

```go preview=switch/small
ui.Switch{Checked: sync.Get, OnChange: sync.Set, Label: "Sync automatically", Size: ui.SizeSmall}
```

Для выбора в форме используйте [флажок](checkbox.md); для одного из нескольких — `ui.RadioGroup` или [select](select.md).

## Системный переключатель

[`ui.SetAdapt`](../ui.md) с `System: ui.SystemAuto` использует собственный переключатель платформы на macOS и iOS, а с `ui.SystemOn` — и на Android; в других местах остаётся стандартное оформление.

## Доступность

Читается как переключатель со своим состоянием, с именем из `Label`. Пробел переключает его.

Нужно своё оформление? Используйте [`base.Switch`](../authoring/base.md#switch).
