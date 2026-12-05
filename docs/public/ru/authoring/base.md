---
title: Компоненты без стиля
description: Элементы управления NSGo без оформления — чтобы стилизовать по частям или строить поверх них стилизованную библиотеку.
group: Написание компонентов
order: 103
---

В `base` есть каждый элемент управления `ui`, с поведением, состоянием и доступностью, но без оформления. Каждая часть принимает `Class`, `Style` и `StyleFunc` ([Части и состояния](parts.md)), так что можно дать свой дизайн или обернуть его, как делает `ui` ([Оформление и темы](looks.md)). Галерея показывает каждый рядом с его версией из `ui`.

Элементы управления принимают `Invalid`, чтобы следовать сигналу проверки, и стилизуются через `aria-invalid:`.

## Button

`base.Button` берёт оформление из `Style`, а содержимое — из `Children`:

```go
base.Button{
	Label:   "Save",
	OnPress: func(core.PressEvent) { save() },
	Style: core.Style{Background: core.RGB(0x007aff), Padding: core.Symmetric(8, 14), CornerRadius: 8, AlignSelf: core.AlignStart,
		Active: &core.Style{Opacity: core.Alpha(0.85)}},
	Children: []core.Node{core.Text{Content: "Save", Style: core.Style{Color: core.RGB(0xffffff)}}},
}
```

`Disabled`, `Busy`, `Selected` и `Expanded` сообщают состояние стилям и экранным дикторам. `OnPressDown` и `OnPressUp` дают отклик на нажатие.

## Checkbox

Стиль для квадратика, стиль для индикатора и ваша галочка:

```go
base.Checkbox{
	Checked:        done.Get,
	OnChange:       done.Set,
	Label:          "Remember me",
	Style:          core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 8},
	IndicatorStyle: core.Style{Width: core.Pt(18), Height: core.Pt(18), BorderWidth: 1, CornerRadius: 5},
	Indicator:      core.Icon{SVG: lucide.Check(), Style: core.Style{FontSize: 14}},
	Children:       []core.Node{core.Text{Content: "Remember me"}},
}
```

Классы `checked:` доходят до индикатора. `OnChangeEvent` получает и клавиши-модификаторы нажатия, для выбора диапазона с Shift.

## Switch

Дорожка и бегунок, затем подпись:

```go
base.Switch{
	Checked:    dark.Get,
	OnChange:   dark.Set,
	Label:      "Dark appearance",
	Style:      core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 8},
	TrackStyle: core.Style{Width: core.Pt(38), Height: core.Pt(22), CornerRadius: 11},
	ThumbStyle: core.Style{Width: core.Pt(18), Height: core.Pt(18), CornerRadius: 9},
}
```

## Slider

`base.Slider` принимает `base.SingleValue(v)` или `base.RangeValue(low, high)` и отдельно стилизует дорожку, индикатор и бегунки:

```go
level := core.NewSignal(cx, 3.0)
base.Slider{
	Value:      func() base.SliderValue { return base.SingleValue(level.Get()) },
	OnChange:   func(v base.SliderValue) { level.Set(v.End) },
	Min:        func() float64 { return 0 },
	Max:        func() float64 { return 10 },
	Step:       func() float64 { return 1 },
	Label:      "Level",
	Style:      core.Style{Height: core.Pt(28)},
	TrackStyle: core.Style{Height: core.Pt(4), CornerRadius: 2},
	ThumbStyle: core.Style{Width: core.Pt(18), Height: core.Pt(18), CornerRadius: 9},
}
```

`Axis` делает его вертикальным, `Marks` добавляет деления, а `OnChangeEnd` сообщает о конце перетаскивания.

## Rating

`base.Rating` рисует каждую звезду по степени заполнения, от 0 до 1:

```go
base.Rating{
	Value:    score.Get,
	OnChange: score.Set,
	Half:     true,
	Label:    "Rating",
	Star: func(i int, fill func() float64) core.Node {
		return core.Icon{SVGFunc: func() *core.SVG { return starOf(fill()) }}
	},
}
```

`Half` разрешает половинки. Это одна регулируемая остановка Tab.

## Select

`base.Select` принимает элементы и значение `*string`, `nil` — ничего не выбрано. Стилизуйте триггер, всплывающее окно и строки:

```go
choice := core.NewSignal[*string](cx, nil)
base.Select{
	Items: func() []base.SelectItem {
		return []base.SelectItem{{Value: "s", Title: "Small"}, {Value: "m", Title: "Medium"}}
	},
	Value:      choice.Get,
	OnChange:   choice.Set,
	Label:      "Size",
	Style:      core.Style{Height: core.Pt(28), Padding: core.Symmetric(4, 10), BorderWidth: 1, CornerRadius: 6},
	PopupStyle: core.Style{Padding: core.All(4), CornerRadius: 8},
	ItemStyle:  core.Style{Padding: core.Symmetric(4, 8), CornerRadius: 4},
}
```

Элементы с одинаковым `Group` делят заголовок; `SearchField` добавляет поиск; `Cleanable` — кнопку очистки.

## Tabs

`base.Tabs` содержит `base.Tab` и рисует индикатор из `IndicatorStyle`:

```go
base.Tabs{Label: "Sections", IndicatorStyle: core.Style{Height: core.Pt(2), Background: core.RGB(0x007aff)}, Children: []core.Node{
	base.Tab{Label: "Overview", Selected: func() bool { return section.Get() == "overview" },
		OnPress: func(core.PressEvent) { section.Set("overview") }, Children: []core.Node{core.Text{Content: "Overview"}}},
	base.Tab{Label: "Activity", Selected: func() bool { return section.Get() == "activity" },
		OnPress: func(core.PressEvent) { section.Set("activity") }, Children: []core.Node{core.Text{Content: "Activity"}}},
}}
```

## Dialog

`base.Dialog` принимает стили фона, слоя и всплывающего окна, `Animation` или `TransitionShader` и ваших детей. `OnConfirm` срабатывает по Return. `Presentation` выбирает презентацию iOS. `base.Sheet` выезжает с любого края; `base.Popover` привязывается к триггеру. `base.ShowAlertDialog` показывает системное оповещение:

```go
base.ShowAlertDialog(cx, base.AlertDialog{
	Title: "Delete the note?",
	Actions: []core.AlertAction{
		{Label: "Cancel", Role: core.AlertCancel},
		{Label: "Delete", Role: core.AlertDestructive},
	},
}, func(label string) {
	if label == "Delete" {
		remove()
	}
})
```

## Menu

`base.Menu` открывает пункты от вашего триггера, а `base.ContextMenu` — у указателя. `Checked` делает пункт отмечаемым, а `Indicator` рисует его отметку:

```go
base.Menu{Trigger: core.Text{Content: "Actions"}, Children: []core.Node{
	base.MenuItem{Label: "Show sidebar", Checked: sidebar.Get, OnSelect: func() { sidebar.Set(!sidebar.Get()) }},
	base.Submenu{Label: "Share", Children: []core.Node{
		base.MenuItem{Label: "Copy link", OnSelect: copyLink},
		base.MenuItem{Label: "Email", OnSelect: emailLink},
	}},
}}
```

## EmojiPicker

`base.EmojiPicker` ищет каждый эмодзи по его названиям на языках приложения, с категориями, недавними и оттенками кожи:

```go
base.EmojiPicker{
	Recent:   recent.Get,
	OnSelect: func(e base.Emoji) { insert(e.Emoji) },
	Style:    core.Style{Width: core.Pt(320), Height: core.Pt(360)},
}
```

`ui.EmojiPicker` — версия с темой.
