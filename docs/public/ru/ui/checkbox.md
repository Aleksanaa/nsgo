---
title: Checkbox
description: "Флажок: отмечен, не отмечен или неопределён."
group: Компоненты
order: 44
---

`ui.Checkbox` — квадратик с подписью. Приложение хранит, отмечен ли он, и обновляет это в `OnChange`.

```go preview=checkbox/basic
done := core.NewSignal(cx, false)
ui.Checkbox{Checked: done.Get, OnChange: done.Set, Text: "Remember me"}
```

## Состояния

- `Indeterminate` показывает смешанное состояние, например «выбрать всё» при частичном выборе.
- `Disabled` блокирует нажатия и фокус.

```go preview=checkbox/indeterminate height=220
ui.Checkbox{
	Checked:       func() bool { return chosen.Get() == len(files) },
	Indeterminate: func() bool { return chosen.Get() > 0 && chosen.Get() < len(files) },
	OnChange:      chooseAll,
	Text:          "Select all",
}
```

## Shift для выбора диапазона

`OnChangeEvent` заменяет `OnChange` и получает ещё и нажатие с клавишами-модификаторами:

```go
ui.Checkbox{Checked: done.Get, Text: "Remember me", OnChangeEvent: func(next bool, press core.PressEvent) {
	if press.Modifiers.Shift {
		chooseRange(next)
		return
	}
	done.Set(next)
}}
```

## Доступность

Читается как флажок со своим состоянием, с именем из `Text` или `Label`. Пробел переключает его.

Нужно своё оформление? Используйте [`base.Checkbox`](../authoring/base.md#checkbox).
