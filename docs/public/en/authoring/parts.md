---
title: Parts and states
description: Hold no state the app owns, style every part, and tell assistive technology what the component is.
group: Writing components
order: 101
---

This page builds `Toggle`, a pill that is on or off, the way `base` builds its controls.

## Controlled values

A control holds no value of the app's: the app passes it as a function and sets it in a callback.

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

An app keeps the value in a signal: `chips.Toggle{On: bold.Get, OnChange: bold.Set, Label: "Bold"}`.

## Parts

Each part takes a `Class`, a `Style` and a `StyleFunc`, named after it (`DotClass`, `DotStyle`, `DotStyleFunc`). A part takes the control's state through `PartStates`, so `checked:` classes apply to it while screen readers see one control:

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

An app can style it with classes alone:

```go
chips.Toggle{
	On: bold.Get, OnChange: bold.Set, Label: "Bold",
	Class:    "flex-row items-center gap-2 rounded-full border border-zinc-300 px-3 py-1 checked:bg-blue-50",
	DotClass: "size-2 rounded-full bg-zinc-300 checked:bg-blue-500",
	Children: []core.Node{core.Text{Content: "Bold"}},
}
```

## Accessibility

The control's root says what it is: a `Role`, a `Label`, a `Hint`, and `Checked`, `Selected`, `Disabled`, `Invalid` or `Expanded`. Its parts stay silent. A control the arrows move through is one Tab stop. See [Accessibility](../accessibility.md).

## What to pass through

Hand on the root view's `OnLayout`, `Tooltip` and `TestID`, so apps can measure, explain and test it. Keep callbacks optional: a nil `OnChange` shows a value without changing it.
