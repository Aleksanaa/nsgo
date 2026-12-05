---
title: Checkbox
description: Una casella di controllo, selezionata, deselezionata o indeterminata.
group: Componenti
order: 44
---

`ui.Checkbox` è una casella con un'etichetta. L'app tiene se è selezionata e la aggiorna in `OnChange`.

```go preview=checkbox/basic
done := core.NewSignal(cx, false)
ui.Checkbox{Checked: done.Get, OnChange: done.Set, Text: "Remember me"}
```

## Stati

- `Indeterminate` mostra uno stato misto, come "seleziona tutto" su una selezione parziale.
- `Disabled` blocca pressioni e focus.

```go preview=checkbox/indeterminate height=220
ui.Checkbox{
	Checked:       func() bool { return chosen.Get() == len(files) },
	Indeterminate: func() bool { return chosen.Get() > 0 && chosen.Get() < len(files) },
	OnChange:      chooseAll,
	Text:          "Select all",
}
```

## Maiusc per selezionare un intervallo

`OnChangeEvent` sostituisce `OnChange` e riceve anche la pressione, con i suoi tasti modificatori:

```go
ui.Checkbox{Checked: done.Get, Text: "Remember me", OnChangeEvent: func(next bool, press core.PressEvent) {
	if press.Modifiers.Shift {
		chooseRange(next)
		return
	}
	done.Set(next)
}}
```

## Accessibilità

Si legge come casella di controllo con il suo stato, con il nome da `Text` o `Label`. Spazio la commuta.

Ti serve un aspetto tuo? Usa [`base.Checkbox`](../authoring/base.md#checkbox).
