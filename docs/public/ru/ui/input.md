---
title: Input
description: Текстовое поле платформы с фокусом и клавиатурой.
group: Компоненты
order: 43
---

`ui.Input` — текстовое поле платформы. С `Value` и `OnChange` его текст хранит приложение.

```go preview=input/basic
name := core.NewSignal(cx, "")
ui.Input{
	Value:       name.Get,
	OnChange:    name.Set,
	Placeholder: "Your name",
	TestID:      "name",
}
```

`OnSubmit` срабатывает по Return. Установите значение `""`, чтобы очистить поле:

```go preview=input/submit
draft := core.NewSignal(cx, "")
ui.Input{Value: draft.Get, OnChange: draft.Set, Placeholder: "New task",
	OnSubmit: func(string) { add(); draft.Set("") }}
```

С `DefaultValue` вместо `Value` поле хранит свой текст само.

## Параметры

- `Multiline` переносит строки и растёт; `Masked` скрывает символы.
- `Readonly` позволяет выделять, но не править; `Disabled` отключает поле.
- `MaxLength` ограничивает длину.
- `KeyboardType`, `ReturnKeyType` и `AutoComplete` настраивают клавиатуру телефона и автозаполнение.
- `InputSource` переключает раскладку клавиатуры, пока поле в фокусе, например на английскую для поля с кодом.

```go
ui.Input{Masked: true, Value: password.Get, OnChange: password.Set,
	AutoComplete: core.AutoCompletePassword}
```

## Стиль

`Style` заменяет только то, что задаёт: высоту, шрифт, цвета. `ui.Field` — поле без своей рамки, для текста, который выглядит простым, но редактируется:

```go
ui.Input{Placeholder: "Filter", Style: core.Style{Height: core.Pt(ui.SizeSmall.Height()), FontSize: 12}}
ui.Field{DefaultValue: "Untitled", Style: core.Style{FontSize: 24, FontWeight: ui.Bold,
	Background: core.Transparent, BorderWidth: core.Zero}}
```

## Фокус и события

`Ref` ставит и снимает фокус. `OnFocus`, `OnBlur`, `OnKeyPress`, `OnPaste` и `OnSelectionChange` следят за действиями пользователя.

```go
email := &core.Ref{}
ui.Input{Ref: email, Placeholder: "you@example.com"}
email.Focus()
```

Держите содержимое над клавиатурой телефона через `core.EnvKeyboard` ([Формы](../forms.md#фокус-и-клавиатура)).

## Проверка

Правила принадлежат приложению ([Формы](../forms.md#проверка)):

```go preview=input/validation
err := core.NewSignal(cx, "")
core.View{Style: core.Style{Gap: 4}, Children: []core.Node{
	ui.Input{Value: email.Get, OnChange: email.Set, Label: "Email",
		OnSubmit: func(string) {
			if !strings.Contains(email.Get(), "@") {
				err.Set("Enter an email address.")
			} else {
				err.Set("")
			}
		}},
	ui.Textf(err.Get, 12, ui.Regular, colors.Danger),
}}
```

## Доступность

Дайте `Label` полю без видимой подписи: плейсхолдер — не подпись.
