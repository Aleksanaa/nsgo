---
title: Изображения и иконки
description: Показывайте изображения из URL, ресурсов, байтов или пикселей и рисуйте иконки.
group: Основные концепции
order: 24
---

## Изображение

`core.Image` показывает растровое изображение или SVG из URL, файла, ресурсов приложения или байтов. Платформа загружает, декодирует и кэширует его в фоне.

```go
core.Image{
	Source: core.Src("https://example.com/cover.jpg"),
	ResizeMode: core.Cover,
	Style: core.Style{Width: core.Pt(160), Height: core.Pt(100), CornerRadius: 12},
}
```

- `ResizeMode`: `core.Cover` заполняет и обрезает, `core.Contain` вписывает, `core.Center` сохраняет естественный размер.
- `TintColor` перекрашивает, `BlurRadius` размывает, `ObjectPosition` выравнивает.
- `Sampling: core.ImageSamplingNearest` сохраняет чёткость пиксель-арта.
- Задайте изображению размер или размер в источнике: без него оно 0 на 0.
- Анимации GIF и WebP воспроизводятся; SVG остаются чёткими при любом размере.

## Ресурсы

Файлы в `resources/` поставляются с приложением. Загрузите файл через `asset:`; `Scales` выбирает файлы `@2x` и `@3x` для экрана:

```go
core.Image{Source: core.ImageSource{
	URI:    "asset:images/cover.png",
	Scales: core.ScalesOf(1, 2, 3),
}}
```

- `Placeholder` показывается во время загрузки, а `FadeDuration` плавно проявляет изображение.
- `OnLoad` и `OnError` следят за загрузкой.
- `cx.PrefetchImage` загружает заранее; `cx.ImageSize` читает размер без показа.
- `cx.SetImageCacheLimit` задаёт кэш в памяти, по умолчанию 32 МиБ.

## Кадры, которые рисует приложение

`Pixels` показывает `*image.RGBA`, которое пишет приложение, например кадры видеодекодера или эмулятора, без кодирования. Пишите в тот же буфер и увеличивайте `Version` для каждого кадра:

```go
frame := image.NewRGBA(image.Rect(0, 0, 960, 540))
version := core.NewSignal(cx, uint64(0))
var tick func(time.Time)
tick = func(at time.Time) {
	if decoder.WriteDue(at, frame) { // writes the next frame into frame.Pix
		version.Set(version.Get() + 1)
	}
	cx.RequestAnimationFrame(tick)
}
cx.RequestAnimationFrame(tick)

core.Image{ResizeMode: core.Contain, SourceFunc: func() core.ImageSource {
	return core.ImageSource{Pixels: frame, Version: version.Get()}
}}
```

`core.Canvas` и `core.Shader` принимают пиксели так же.

## Снимок представления

`cx.Capture(&ref, done)` даёт байты PNG смонтированного представления или всего окна с `nil`. Это включает холсты, шейдеры и нативные представления на всех платформах, кроме мини-программ, HarmonyOS и watchOS. Чтобы поделиться, запишите его в файл в папке кэша и передайте в `core.ShareOptions.Files`.

`Ref.Snapshot(core.WebSnapshot{FullPage: true}, done)` веб-представления отрисовывает всю страницу, даже вне экрана.

## Иконки

`core.Icon` рисует SVG текущим цветом текста, высотой в размер шрифта:

```go
core.Icon{SVG: lucide.Search, Style: core.Style{FontSize: 20}, Label: "Search"}
```

В `icons/lucide` есть все иконки Lucide, например `lucide.ArrowUpRight`. Иконка скрыта от экранных дикторов, если её не называет `Label`.

## Стилизованное изображение

`ui.Image` помещает изображение в скруглённую рамку, с заглушкой во время загрузки и иконкой при ошибке:

```go
ui.Image{
	Source:      core.Src("asset:images/cover.png"),
	Label:       "Cover",
	ResizeMode:  core.Cover,
	AspectRatio: 16.0 / 9.0,
	Placeholder: ui.Skeleton{Style: core.Style{Height: core.Pt(180)}},
}
```
