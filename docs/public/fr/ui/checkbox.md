---
title: Checkbox
description: Une case à cocher, cochée, décochée ou indéterminée.
group: Composants
order: 44
---

`ui.Checkbox` est une case avec une étiquette. L'application garde l'état coché et le met à jour dans `OnChange`.

```go preview=checkbox/basic
done := core.NewSignal(cx, false)
ui.Checkbox{Checked: done.Get, OnChange: done.Set, Text: "Remember me"}
```

## États

- `Indeterminate` affiche un état mixte, comme « tout sélectionner » sur une sélection partielle.
- `Disabled` bloque les appuis et le focus.

```go preview=checkbox/indeterminate height=220
ui.Checkbox{
	Checked:       func() bool { return chosen.Get() == len(files) },
	Indeterminate: func() bool { return chosen.Get() > 0 && chosen.Get() < len(files) },
	OnChange:      chooseAll,
	Text:          "Select all",
}
```

## Maj pour sélectionner une plage

`OnChangeEvent` remplace `OnChange` et reçoit aussi l'appui, avec ses touches de modification :

```go
ui.Checkbox{Checked: done.Get, Text: "Remember me", OnChangeEvent: func(next bool, press core.PressEvent) {
	if press.Modifiers.Shift {
		chooseRange(next)
		return
	}
	done.Set(next)
}}
```

## Accessibilité

Elle se lit comme une case à cocher avec son état, nommée par `Text` ou `Label`. Espace la bascule.

Besoin de votre propre apparence ? Utilisez [`base.Checkbox`](../authoring/base.md#checkbox).
