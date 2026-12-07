---
title: Select
description: Одно значение из списка, в выпадающем списке или листе.
group: Компоненты
order: 46
---

`ui.Select` выбирает одно значение из списка, а в маленьких окнах с [`ui.SetAdapt`](../ui.md) открывает его листом.

```go preview=select/basic height=280
size := core.NewSignal(cx, "m")
ui.Select[string]{
	Options: []ui.Option[string]{{Value: "s", Label: "Small"}, {Value: "m", Label: "Medium"}, {Value: "l", Label: "Large"}},
	Value:   size.Get,
	OnChange: size.Set,
	Label:   "Size",
}
```

## Варианты и поиск

- У каждого `ui.Option` есть `Value` и `Label`, а также при желании `Group`, `Icon` или `Disabled`.
- `OptionsFunc` следует сигналу.
- `Searchable` фильтрует по мере ввода; `OnClear` добавляет кнопку очистки.

```go preview=select/searchable height=400
ui.Select[string]{
	Options:  languages,
	Value:    language.Get,
	OnChange: language.Set,
	Searchable: true,
	SearchPlaceholder: "Search languages",
	OnClear:  func() { language.Set("") },
	Placeholder: "Choose a language",
}
```

## Размер

Select шириной 200 точек, если `Style` не говорит иначе. Его высота и шрифт следуют `Style`, чтобы он вставал в ряд с маленькой кнопкой:

```go
ui.Select[string]{Options: sizes, Value: size.Get, OnChange: size.Set, Label: "Size",
	Style: core.Style{Height: core.Pt(ui.SizeSmall.Height()), FontSize: 12}}
```

## Клавиатура

Return, пробел и стрелки открывают его; ввод текста переходит к варианту. Escape закрывает его без изменений.

Нужен свой триггер или оформление? Используйте [`base.Select`](../authoring/base.md#select).
