---
title: Scroll
description: Прокручиваемое представление платформы с постраничной прокруткой, привязкой, масштабом и обновлением.
group: Компоненты
order: 49
---

`core.Scroll` — собственное прокручиваемое представление платформы. Оно заполняет контейнер, а его содержимое прокручивается.

```go preview=scroll/basic height=240
core.Scroll{Style: core.Style{FlexGrow: 1}, Children: []core.Node{
	core.View{Style: core.Style{Padding: core.All(16), Gap: 12}, Children: rows},
}}
```

Ставьте отступы на содержимое, чтобы полоса прокрутки оставалась у края.

## Поведение

`Behavior` задаёт постраничную прокрутку, привязку, отскок и момент скрытия клавиатуры:

```go preview=scroll/paging height=240
core.Scroll{
	Behavior: core.ScrollBehavior{
		Paging:                    true,
		KeyboardDismissMode:       core.KeyboardDismissOnDrag,
		KeyboardShouldPersistTaps: core.KeyboardTapsHandled,
	},
	Children: pages,
}
```

- `Horizontal` прокручивает горизонтально.
- `MinZoomScale` и `MaxZoomScale` разрешают масштабирование щипком.
- `HideIndicator` скрывает полосу прокрутки; `Bar` рисует свою.

## Потянуть для обновления

Задайте `OnRefresh` и `Refreshing`, пока идёт работа:

```go
refreshing := core.NewSignal(cx, false)
core.Scroll{
	Refreshing: refreshing.Get,
	OnRefresh:  func() { refreshing.Set(true); reload(cx) },
	Children:   content,
}
```

## Прокрутка из кода

`Ref` прокручивает через `ScrollTo` и `ScrollToEnd`. `ScrollBy` сдвигает смещение на разницу, не останавливая перетаскивание или инерцию, — например, чтобы учесть строку выше, оказавшуюся выше оценки. Представление внутри само прокручивается в зону видимости через `Reveal`:

```go
row.Reveal(core.RevealOptions{Vertical: core.ScrollAlignCenter, Animated: true})
```

`OnScroll` сообщает смещение; `OffsetValues` следит за ним каждый кадр, для заголовка, который сворачивается при прокрутке.

`AnchorContent` сохраняет место читателя, когда сверху добавляется содержимое, например при загрузке старых сообщений чата.

## Края

Каждая платформа сохраняет свой эффект края: резинку на macOS и iOS, растяжение на Android, остановку на Windows и Linux.
