---
title: Tabs
description: Списки вкладок, сегментированные элементы и панели вкладок.
group: Компоненты
order: 50
---

`ui.Tabs` выбирает одно из нескольких значений, как сегментированный элемент или список вкладок. Приложение показывает содержимое для выбранного значения.

```go preview=tabs/basic
section := core.NewSignal(cx, "overview")
ui.Tabs[string]{
	Options: []ui.Option[string]{
		{Value: "overview", Label: "Overview"},
		{Value: "activity", Label: "Activity"},
		{Value: "settings", Label: "Settings"},
	},
	Value:    section.Get,
	OnChange: section.Set,
	Label:    "Sections",
}
```

## Варианты и размеры

- `Variant`: `TabsSegmented` (по умолчанию) или `TabsUnderline`.
- `Size`: `SizeDefault`, `SizeSmall` или `SizeLarge`.
- `Equal` делает вкладки одинаковой ширины.
- У варианта может быть `Icon`, `Disabled` или свой `Content`.

```go preview=tabs/underline
ui.Tabs[string]{Variant: ui.TabsUnderline, Equal: true, Size: ui.SizeSmall, Options: tabs, Value: section.Get, OnChange: section.Set}
```

## Панели вкладок

`ui.TabShell` держит разделы верхнего уровня приложения рядом с панелью вкладок, снизу или сбоку. С системными иконками он использует системную панель на iOS и Android и рисует свою в других местах. При переключении каждый раздел сохраняет своё состояние.

`mobile.TabBar` — просто системная панель вкладок на iOS и Android; в других местах она не занимает места.

См. [Навигация](../navigation.md#вкладки).

## Клавиатура

Список вкладок — одна остановка Tab; стрелки переключают вкладки.

Нужно своё оформление? Используйте [`base.Tabs`](../authoring/base.md#tabs).
