---
title: Checkbox
description: Ein Kontrollkästchen, angehakt, nicht angehakt oder unbestimmt.
group: Komponenten
order: 44
---

`ui.Checkbox` ist ein Kästchen mit Label. Die App hält, ob es angehakt ist, und aktualisiert es in `OnChange`.

```go preview=checkbox/basic
done := core.NewSignal(cx, false)
ui.Checkbox{Checked: done.Get, OnChange: done.Set, Text: "Remember me"}
```

## Zustände

- `Indeterminate` zeigt einen gemischten Zustand, etwa „alle auswählen“ über einer Teilauswahl.
- `Disabled` stoppt Drücke und Fokus.

```go preview=checkbox/indeterminate height=220
ui.Checkbox{
	Checked:       func() bool { return chosen.Get() == len(files) },
	Indeterminate: func() bool { return chosen.Get() > 0 && chosen.Get() < len(files) },
	OnChange:      chooseAll,
	Text:          "Select all",
}
```

## Umschalt für eine Bereichsauswahl

`OnChangeEvent` ersetzt `OnChange` und bekommt zusätzlich den Druck, mit seinen Modifikatortasten:

```go
ui.Checkbox{Checked: done.Get, Text: "Remember me", OnChangeEvent: func(next bool, press core.PressEvent) {
	if press.Modifiers.Shift {
		chooseRange(next)
		return
	}
	done.Set(next)
}}
```

## Barrierefreiheit

Es liest sich als Kontrollkästchen mit seinem Zustand, benannt nach `Text` oder `Label`. Die Leertaste schaltet es um.

Brauchst du ein eigenes Aussehen? Nutze [`base.Checkbox`](../authoring/base.md#checkbox).
