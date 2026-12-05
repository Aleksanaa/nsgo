---
title: Partes e estados
description: Não guarde estado que é do app, estilize cada parte e diga às tecnologias assistivas o que o componente é.
group: Escrevendo componentes
order: 101
---

Esta página constrói o `Toggle`, uma pílula ligada ou desligada, do jeito que o `base` constrói seus controles.

## Valores controlados

Um controle não guarda nenhum valor do app: o app o passa como função e o define em um callback.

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

Um app guarda o valor em um sinal: `chips.Toggle{On: bold.Get, OnChange: bold.Set, Label: "Bold"}`.

## Partes

Cada parte recebe um `Class`, um `Style` e um `StyleFunc` com o nome dela (`DotClass`, `DotStyle`, `DotStyleFunc`). Uma parte recebe o estado do controle por `PartStates`, então as classes `checked:` se aplicam a ela enquanto os leitores de tela veem um controle só:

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

Um app pode estilizá-lo só com classes:

```go
chips.Toggle{
	On: bold.Get, OnChange: bold.Set, Label: "Bold",
	Class:    "flex-row items-center gap-2 rounded-full border border-zinc-300 px-3 py-1 checked:bg-blue-50",
	DotClass: "size-2 rounded-full bg-zinc-300 checked:bg-blue-500",
	Children: []core.Node{core.Text{Content: "Bold"}},
}
```

## Acessibilidade

A raiz do controle diz o que ele é: um `Role`, um `Label`, um `Hint`, e `Checked`, `Selected`, `Disabled`, `Invalid` ou `Expanded`. Suas partes ficam em silêncio. Um controle que as setas percorrem é uma única parada de Tab. Veja [Acessibilidade](../accessibility.md).

## O que repassar

Repasse `OnLayout`, `Tooltip` e `TestID` para a view raiz, para os apps poderem medi-lo, explicá-lo e testá-lo. Deixe os callbacks opcionais: com `OnChange` nil, ele mostra um valor sem mudá-lo.
