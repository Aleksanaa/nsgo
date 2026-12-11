---
title: Dialog
description: Модальные окна, листы и оповещения.
group: Компоненты
order: 51
---

`ui.Dialog` показывает поверхность поверх приложения, а в маленьких окнах с [`ui.SetAdapt`](../ui.md) — лист снизу.

```go preview=dialog/basic height=360
open := core.NewSignal(cx, false)
ui.Dialog{
	Open:         open.Get,
	OnOpenChange: func(v bool, _ base.Reason) { open.Set(v) },
	Title:        "Rename the file",
	Description:  "The new name shows everywhere.",
	Children:     []core.Node{ui.Input{Value: name.Get, OnChange: name.Set}},
	Footer: []core.Node{
		ui.Button{Text: "Cancel", Variant: ui.ButtonSecondary, OnPress: func() { open.Set(false) }},
		ui.Button{Text: "Save", OnPress: save},
	},
}
```

## Открытие и закрытие

Открыт ли диалог, хранит приложение. `OnOpenChange` слышит каждый запрос на закрытие с причиной, например Escape или нажатие снаружи.

- `NoCloseOnEscape` и `NoCloseOnBackdropPress` не дают ему закрыться.
- `Title`, `Description` и `Footer` наполняют его; `Bare` отдаёт всю поверхность `Children`.
- `Leading` и `Trailing` ставят кнопки, например «Отмена» и «Готово», рядом с заголовком.
- `Style` и `StyleFunc` меняют стиль поверхности.

## Листы

`ui.Sheet` — панель снизу. Нажатие снаружи, Escape или «назад» вызывают `OnClose`; `CloseOnSwipe` добавляет свайп вниз.

```go preview=dialog/sheet height=320
ui.Sheet{Open: filters.Get, OnClose: func() { filters.Set(false) }, Children: filterControls}
```

## Оповещения

`ui.AlertDialog` просит пользователя подтвердить. Любое действие закрывает его; нажатие снаружи — нет.

```go preview=dialog/alert height=320
ui.AlertDialog{
	Open:         confirm.Get,
	OnOpenChange: func(v bool, _ base.Reason) { confirm.Set(v) },
	Title:        "Delete the note?",
	Description:  "This cannot be undone.",
	Actions: []ui.AlertAction{
		{Text: "Cancel", Variant: ui.ButtonSecondary, Role: core.AlertCancel},
		{Text: "Delete", Variant: ui.ButtonDanger, Role: core.AlertDestructive, Default: true, OnPress: remove},
	},
}
```

- `Role: core.AlertCancel` срабатывает по Escape или «назад».
- `Default: true` срабатывает по Return и получает фокус.

Для системного оповещения используйте `cx.ShowAlert` ([сервисы платформы](../services.md#оповещения-и-буфер-обмена)).

## Доступность

При открытии диалоги читают свой заголовок и описание. Фокус переходит внутрь и возвращается при закрытии.

Нужно своё оформление или презентации iOS? Используйте [`base.Dialog` и `base.Sheet`](../authoring/base.md#dialog).
