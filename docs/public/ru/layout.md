---
title: Раскладка
description: Flexbox, grid, размеры и позиции, с безопасной зоной и клавиатурой.
group: Основные концепции
order: 21
---

## Блоки

Каждый элемент — блок во flexbox, по умолчанию колонка, как в React Native.

```go
core.View{
	Style: core.Style{Direction: core.Row, Gap: 12, Padding: core.All(16), AlignItems: core.AlignCenter},
	Children: []core.Node{
		core.Text{Content: "One"},
		core.Text{Content: "Two"},
	},
}
```

- `Direction`: `Column`, `Row` или их формы `Reverse`; `Wrap` переносит детей на новые строки.
- `JustifyContent` размещает детей вдоль оси, `AlignItems` — поперёк, `AlignSelf` — для одного ребёнка.
- `Gap` разделяет их. `Padding` и `Margin` принимают `core.All`, `core.Symmetric` или `core.Edges`.

## Размеры

`Width`, `Height` и их `Min` и `Max` принимают `core.Pt` в точках или `core.Pct` в процентах от родителя. `FlexGrow` забирает свободное место.

```go
core.View{Style: core.Style{Direction: core.Row, Gap: 16}, Children: []core.Node{
	core.View{Style: core.Style{Width: core.Pt(220)}},
	core.View{Style: core.Style{FlexGrow: 1}},
}}
```

- Без размера блок берёт размер содержимого.
- Растущий блок также сжимается, как и прокручиваемые представления и блоки вокруг них, поэтому список прокручивается, как бы глубоко он ни был.
- Чтобы текст в строке переносился, дайте ему `FlexGrow: 1` или `FlexShrink: core.Shrink(1)`.
- `AspectRatio` — ширина к высоте. `AutoMargin` прижимает блок к одной стороне.
- Экран, заполняющий окно, использует `FlexGrow: 1`.

## Grid

`DisplayGrid` использует CSS grid с синтаксисом дорожек CSS:

```go
core.View{Style: core.Style{
	Display: core.DisplayGrid,
	GridTemplateColumns: "repeat(3, 1fr)",
	GridAutoRows: "44px",
	Gap: 12,
}, Children: []core.Node{
	core.View{Style: core.Style{GridColumn: core.GridLines{Start: core.GridSpan(2)}}},
}}
```

`repeat(auto-fill, minmax(160px, 1fr))` делает столько колонок, сколько помещается.

## Позиция

`Absolute` вынимает блок из потока и размещает его через `Top`, `Right`, `Bottom` и `Left` в ближайшем позиционированном предке. `Fixed` размещает его в окне, что бы ни прокручивалось; `Sticky` закрепляет его внутри ближайшего прокручиваемого представления.

```go
core.View{Style: core.Style{Position: core.Absolute, Top: core.Pt(8), Right: core.Pt(8)}}
```

`ZIndex` упорядочивает соседей по слоям. `Overflow` обрезает детей. `DisplayNone` убирает блок из раскладки.

## Безопасная зона и клавиатура

`PaddingEnv` добавляет к стороне безопасную зону или клавиатуру, чтобы содержимое обходило вырезы и оставалось над клавиатурой при её движении.

```go
core.View{Style: core.Style{
	Padding: core.All(16),
	PaddingEnv: core.EnvEdges{Top: core.EnvSafeArea, Bottom: core.EnvSafeArea},
}}
```

`core.EnvAll(core.EnvSafeArea)` охватывает все стороны. `cx.Env().SafeArea()` и `cx.Env().KeyboardHeight()` читают значения в коде.

На складных устройствах `cx.Env().Geometry()` перечисляет области, на которые сгиб делит окно, и насколько устройство раскрыто. Ничего не меняется само: приложение выбирает свои панели.

## Справа налево

`LayoutDirection` раскладывает поддерево справа налево. Лево и право в отступах и позициях означают начало и конец и поэтому меняются местами; `PhysicalEdges` оставляет их на месте.

## Классы Tailwind

`Class` принимает классы Tailwind с точками останова, которые следуют окну:

```go
core.View{Class: "flex flex-col gap-3 p-4 md:flex-row md:gap-6 dark:bg-zinc-900 rtl:flex-row-reverse"}
```

`sm:`–`2xl:` действуют при ширине от 40 до 96 rem. `dark:`, `rtl:`, `portrait:`, `ios:`, `android:`, `web:` и другие следуют окружению. Классы сливаются под `Style`.
