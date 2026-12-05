---
title: Parti e stati
description: Non tenere stato che appartiene all'app, dai stile a ogni parte e di' alle tecnologie assistive cos'è il componente.
group: Scrivere componenti
order: 101
---

Questa pagina costruisce `Toggle`, una pillola accesa o spenta, come `base` costruisce i suoi controlli.

## Valori controllati

Un controllo non tiene alcun valore dell'app: l'app lo passa come funzione e lo imposta in un callback.

```go
// Toggle is a pill that is on or off. Its parts are the pill and a dot
// inside it, then its children, the label.
type Toggle struct {
	On       func() bool
	Disabled func() bool
	// OnChange receives the value a press asks for, the opposite of On's.
	OnChange func(on bool)

	Class        string
	Style        core.Style
	StyleFunc    func() core.Style
	DotClass     string
	DotStyle     core.Style
	DotStyleFunc func() core.Style
	Children     []core.Node
	Label        string
}
```

Un'app tiene il valore in un segnale: `chips.Toggle{On: bold.Get, OnChange: bold.Set, Label: "Bold"}`.

## Parti

Ogni parte accetta un `Class`, uno `Style` e una `StyleFunc`, con il suo nome (`DotClass`, `DotStyle`, `DotStyleFunc`). Una parte riceve lo stato del controllo tramite `PartStates`, così le classi `checked:` si applicano a essa mentre gli screen reader vedono un solo controllo:

```go
func (t Toggle) Render(*core.Scope) core.Node {
	on := func() bool { return t.On != nil && t.On() }
	off := func() bool { return t.Disabled != nil && t.Disabled() }
	shows := func() core.PartStates { return core.PartStates{Checked: on(), Disabled: off()} }
	dot := core.View{Class: t.DotClass, Style: t.DotStyle, StyleFunc: t.DotStyleFunc, PartStates: shows}
	return core.View{
		Class: t.Class, Style: t.Style, StyleFunc: t.StyleFunc,
		Role: core.RoleSwitch, Label: t.Label, Checked: on, Disabled: t.Disabled,
		OnPress: func(core.PressEvent) {
			if t.OnChange != nil {
				t.OnChange(!on())
			}
		},
		Children: append([]core.Node{dot}, t.Children...),
	}
}
```

Un'app può dargli stile solo con le classi:

```go
chips.Toggle{
	On: bold.Get, OnChange: bold.Set, Label: "Bold",
	Class:    "flex-row items-center gap-2 rounded-full border border-zinc-300 px-3 py-1 checked:bg-blue-50",
	DotClass: "size-2 rounded-full bg-zinc-300 checked:bg-blue-500",
	Children: []core.Node{core.Text{Content: "Bold"}},
}
```

## Accessibilità

La radice del controllo dice cos'è: un `Role`, una `Label`, un `Hint`, e `Checked`, `Selected`, `Disabled`, `Invalid` o `Expanded`. Le sue parti tacciono. Un controllo percorso con le frecce è una sola fermata del Tab. Vedi [Accessibilità](../accessibility.md).

## Cosa inoltrare

Inoltra `OnLayout`, `Tooltip` e `TestID` alla vista radice, così le app possono misurarlo, spiegarlo e testarlo. Lascia i callback facoltativi: con `OnChange` nil, mostra un valore senza cambiarlo.
