---
title: Навигация
description: Стеки навигации, заголовки, модальные окна, меню и панели вкладок.
group: Основные концепции
order: 27
---

## Стек

`base.NewNav` хранит стек страниц: `Push` открывает страницу, `Pop` возвращает назад, `PopToRoot` — к первой, `Replace` заменяет верхнюю. Страницы под ней остаются смонтированными со своим состоянием. `ui.NavPage` даёт странице фон и `ui.NavHeader`.

```go
nav := base.NewNav(cx, "inbox")

return nav.Stack(core.Style{FlexGrow: 1}, func(cx *core.Scope, route string, depth func() int) base.NavPage {
	if route == "inbox" {
		return ui.NavPage(cx, base.NavPage{Title: "Inbox", Children: []core.Node{
			ui.Button{Text: "Open a message", OnPress: func() { nav.Push("message") }},
		}}, ui.NavHeader{})
	}
	return ui.NavPage(cx, base.NavPage{Title: "Message"}, ui.NavHeader{
		OnBack: func() { nav.Pop(1) }, BackLabel: "Inbox",
		Trailing: []core.Node{ui.IconButton{Icon: lucide.Archive, Label: "Archive", Variant: ui.IconButtonGhost, OnPress: archive}},
	})
})
```

На iOS и Android заголовок, его кнопку «назад» и переход рисует система. В других местах его рисует `ui`.

- Собственный `Header` страницы заменяет заголовок, например полем поиска.
- `HeaderLargeTitle` показывает большой заголовок, который сворачивается при прокрутке страницы.
- `HeaderTitleStyle` задаёт шрифт заголовка.
- `cx.OnBackPress` выполняется перед возвратом, для несохранённых изменений. `NoPopOnSwipe` отключает жест «назад» в iOS.

## Полноэкранный режим

`mobile.Immersive(cx, true)` скрывает системные панели на телефонах, а `false` возвращает их. Страница или диалог могут запросить это на время показа через `StatusBar: core.StatusBarSetting{Immersive: core.ToggleOn}`.

## Модальные окна

`ui.Dialog` показывает поверхность поверх приложения; `ui.Sheet` выдвигает панель снизу. Оба закрываются по Escape или нажатию снаружи.

```go
ui.Dialog{
	Open:         dialog.Get,
	OnOpenChange: func(open bool, _ base.Reason) { dialog.Set(open) },
	Title:        "Rename",
	Description:  "The new name shows everywhere.",
	Children:     []core.Node{ui.Input{Value: name.Get, OnChange: name.Set}},
	Footer: []core.Node{
		ui.Button{Text: "Cancel", Variant: ui.ButtonSecondary, OnPress: func() { dialog.Set(false) }},
		ui.Button{Text: "Save", OnPress: save},
	},
}
```

`ui.AlertDialog` просит подтверждения, а `cx.ShowAlert` показывает системное оповещение ([Dialog](ui/dialog.md)).

## Меню

`ui.Menu` открывает пункты от кнопки. `ui.ContextMenu` открывает их по правому клику или долгому нажатию. `ui.Popover`, `ui.HoverCard` и `ui.Tooltip` показывают другое содержимое рядом с элементом.

```go
ui.Menu{Trigger: ui.Button{Text: "Actions", Variant: ui.ButtonSecondary}, Children: []core.Node{
	ui.MenuItem{Text: "Rename", OnSelect: rename},
	ui.MenuItem{Text: "Duplicate", OnSelect: duplicate},
	ui.MenuItem{Text: "Delete", Variant: ui.MenuItemDanger, OnSelect: remove},
}}
```

`OnPress` поповера может вернуть false, чтобы остаться закрытым, — для действия, которое лишь иногда сначала спрашивает:

```go
ui.Popover{Trigger: ui.Button{Text: "Ship", Disabled: nothingToShip}, OnPress: func() bool {
	if !protected() {
		ship()
	}
	return protected()
}, Children: []core.Node{confirmShip}}
```

## Вкладки

- `ui.Tabs` — сегментированный элемент или список вкладок.
- `ui.Sidebar` содержит разделы боковой панели компьютерного приложения.
- `ui.TabShell` держит разделы верхнего уровня рядом с панелью вкладок. С системными иконками он использует системную панель на iOS и Android и рисует свою в других местах. `BarHidden` скрывает её на страницах подробностей.
- `mobile.TabBar` — системная панель вкладок на iOS и Android в стиле Liquid Glass или Material. `Badge` показывает число или точку.

```go
mobile.TabBar{
	Items: []mobile.TabBarItem{{Title: "Home", Icon: "house"}, {Title: "Search", Icon: "magnifyingglass"}},
	Selected: func() int { return tab.Get() },
	OnChange: func(i int) { tab.Set(i) },
}
```

`mobile.IsAvailable(cx)` сообщает, показывается ли системная панель; в других местах используйте `ui.Tabs`.
