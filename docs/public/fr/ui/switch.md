---
title: Switch
description: Un réglage activé ou désactivé.
group: Composants
order: 45
---

`ui.Switch` est un réglage qui s'applique tout de suite. L'application garde sa valeur et la met à jour dans `OnChange`.

```go preview=switch/basic
notifications := core.NewSignal(cx, true)
ui.Switch{Checked: notifications.Get, OnChange: notifications.Set, Label: "Notifications"}
```

## Tailles

`Size` vaut `SizeDefault`, `SizeSmall` ou `SizeLarge` :

```go preview=switch/small
ui.Switch{Checked: sync.Get, OnChange: sync.Set, Label: "Sync automatically", Size: ui.SizeSmall}
```

Pour un choix dans un formulaire, utilisez une [case à cocher](checkbox.md) ; pour un parmi plusieurs, un `ui.RadioGroup` ou un [select](select.md).

## L'interrupteur du système

[`ui.SetAdapt`](../ui.md) avec `System: ui.SystemAuto` utilise l'interrupteur propre à la plateforme sur macOS et iOS, et avec `ui.SystemOn` aussi sur Android ; ailleurs, il garde l'apparence par défaut.

## Accessibilité

Il se lit comme un interrupteur avec son état, nommé par `Label`. Espace le bascule.

Besoin de votre propre apparence ? Utilisez [`base.Switch`](../authoring/base.md#switch).
