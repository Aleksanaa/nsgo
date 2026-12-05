---
title: Teile und Zustände
description: Keinen Zustand der App halten, jeden Teil stylen und assistiven Technologien sagen, was die Komponente ist.
group: Komponenten schreiben
order: 101
---

Diese Seite baut `Toggle`, eine Pille, die an oder aus ist, so wie `base` seine Steuerelemente baut.

## Kontrollierte Werte

Ein Steuerelement hält keinen Wert der App: Die App übergibt ihn als Funktion und setzt ihn in einem Callback.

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

Eine App hält den Wert in einem Signal: `chips.Toggle{On: bold.Get, OnChange: bold.Set, Label: "Bold"}`.

## Teile

Jeder Teil nimmt ein `Class`, einen `Style` und eine `StyleFunc`, nach ihm benannt (`DotClass`, `DotStyle`, `DotStyleFunc`). Ein Teil bekommt den Zustand des Steuerelements über `PartStates`, sodass `checked:`-Klassen auf ihn wirken, während Screenreader ein Steuerelement sehen:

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

Eine App kann es allein mit Klassen stylen:

```go
chips.Toggle{
	On: bold.Get, OnChange: bold.Set, Label: "Bold",
	Class:    "flex-row items-center gap-2 rounded-full border border-zinc-300 px-3 py-1 checked:bg-blue-50",
	DotClass: "size-2 rounded-full bg-zinc-300 checked:bg-blue-500",
	Children: []core.Node{core.Text{Content: "Bold"}},
}
```

## Barrierefreiheit

Die Wurzel des Steuerelements sagt, was es ist: eine `Role`, ein `Label`, ein `Hint` und `Checked`, `Selected`, `Disabled`, `Invalid` oder `Expanded`. Seine Teile bleiben stumm. Ein Steuerelement, durch das die Pfeiltasten wandern, ist ein Tab-Stopp. Siehe [Barrierefreiheit](../accessibility.md).

## Was weiterreichen

Reiche `OnLayout`, `Tooltip` und `TestID` an die Wurzel-View weiter, damit Apps es messen, erklären und testen können. Halte Callbacks optional: Ein `OnChange` mit nil zeigt einen Wert, ohne ihn zu ändern.
