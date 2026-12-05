---
title: Checkbox
description: Uma caixa de seleção, marcada, desmarcada ou indeterminada.
group: Componentes
order: 44
---

`ui.Checkbox` é uma caixa com um rótulo. O app guarda se ela está marcada e atualiza em `OnChange`.

```go preview=checkbox/basic
done := core.NewSignal(cx, false)
ui.Checkbox{Checked: done.Get, OnChange: done.Set, Text: "Remember me"}
```

## Estados

- `Indeterminate` mostra um estado misto, como "selecionar tudo" sobre uma seleção parcial.
- `Disabled` bloqueia toques e foco.

```go preview=checkbox/indeterminate height=220
ui.Checkbox{
	Checked:       func() bool { return chosen.Get() == len(files) },
	Indeterminate: func() bool { return chosen.Get() > 0 && chosen.Get() < len(files) },
	OnChange:      chooseAll,
	Text:          "Select all",
}
```

## Shift para selecionar um intervalo

`OnChangeEvent` substitui `OnChange` e também recebe o toque, com suas teclas modificadoras:

```go
ui.Checkbox{Checked: done.Get, Text: "Remember me", OnChangeEvent: func(next bool, press core.PressEvent) {
	if press.Modifiers.Shift {
		chooseRange(next)
		return
	}
	done.Set(next)
}}
```

## Acessibilidade

É lida como caixa de seleção com seu estado, nomeada por `Text` ou `Label`. Espaço a alterna.

Precisa de aparência própria? Use [`base.Checkbox`](../authoring/base.md#checkbox).
