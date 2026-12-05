---
title: Части и состояния
description: Не храните состояние приложения, стилизуйте каждую часть и сообщайте вспомогательным технологиям, что это за компонент.
group: Написание компонентов
order: 101
---

На этой странице строится `Toggle` — пилюля, которая включена или выключена, — так же, как `base` строит свои элементы управления.

## Управляемые значения

Элемент управления не хранит значений приложения: приложение передаёт значение функцией и задаёт его в колбэке.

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

Приложение хранит значение в сигнале: `chips.Toggle{On: bold.Get, OnChange: bold.Set, Label: "Bold"}`.

## Части

Каждая часть принимает `Class`, `Style` и `StyleFunc`, названные по ней (`DotClass`, `DotStyle`, `DotStyleFunc`). Часть получает состояние элемента через `PartStates`, так что классы `checked:` применяются к ней, а экранные дикторы видят один элемент:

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

Приложение может стилизовать его одними классами:

```go
chips.Toggle{
	On: bold.Get, OnChange: bold.Set, Label: "Bold",
	Class:    "flex-row items-center gap-2 rounded-full border border-zinc-300 px-3 py-1 checked:bg-blue-50",
	DotClass: "size-2 rounded-full bg-zinc-300 checked:bg-blue-500",
	Children: []core.Node{core.Text{Content: "Bold"}},
}
```

## Доступность

Корень элемента говорит, что это: `Role`, `Label`, `Hint`, а также `Checked`, `Selected`, `Disabled`, `Invalid` или `Expanded`. Его части молчат. Элемент, по которому перемещают стрелки, — одна остановка Tab. См. [Доступность](../accessibility.md).

## Что передавать дальше

Передавайте корневому представлению `OnLayout`, `Tooltip` и `TestID`, чтобы приложения могли его измерять, пояснять и тестировать. Оставляйте колбэки необязательными: при `OnChange`, равном nil, значение показывается без изменения.
