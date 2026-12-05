---
title: Формы
description: Текстовые поля, фокус, клавиатура, выбор и проверка.
group: Основные концепции
order: 28
---

## Текстовые поля

`ui.Input` — текстовое поле платформы. С `Value` и `OnChange` текст хранит приложение:

```go
name, email := core.NewSignal(cx, ""), &core.Ref{}

ui.Input{
	Value:         name.Get,
	OnChange:      name.Set,
	Placeholder:   "Your name",
	ReturnKeyType: core.ReturnKeyNext,
	OnSubmit:      func(string) { email.Focus() },
}
```

- `Masked` скрывает символы; `Multiline` переносит строки и растёт.
- `Readonly` позволяет выделять, но не править; `Disabled` отключает поле.
- `KeyboardType` выбирает клавиатуру телефона, например `core.KeyboardEmail`.
- `AutoComplete` подсказывает системе, что заполнять автоматически.
- `MaxLength` ограничивает длину.
- `OnKeyPress` и `OnPaste` слышат клавиши и вставки.
- `Suggest` с `ui.SuggestList` предлагает варианты после `@` или другого триггера.

## Фокус и клавиатура

`Ref.Focus()` ставит фокус в поле; `cx.DismissKeyboard()` закрывает клавиатуру телефона. `OnFocus` и `OnBlur` следят за фокусом.

```go
email := &core.Ref{}
ui.Input{Ref: email, Placeholder: "you@example.com"}
email.Focus()
```

Держите содержимое над клавиатурой телефона через `core.EnvKeyboard`; оно движется вместе с анимацией клавиатуры:

```go
core.View{Style: core.Style{
	Padding:    core.All(16),
	PaddingEnv: core.EnvEdges{Bottom: core.EnvKeyboard},
	Gap:        12,
}, Children: form}
```

Прокручиваемое представление может прятать клавиатуру при перетаскивании:

```go
core.Scroll{Behavior: core.ScrollBehavior{
	KeyboardDismissMode:       core.KeyboardDismissOnDrag,
	KeyboardShouldPersistTaps: core.KeyboardTapsHandled,
}, Children: []core.Node{form}}
```

## Выбор

- `ui.Switch`: настройка, которая применяется сразу.
- `ui.Checkbox`: отмечено, не отмечено или смешанное состояние.
- `ui.RadioGroup` и `ui.Radio`: один из нескольких вариантов.
- `ui.Select`: один из многих, в выпадающем списке или листе.
- `ui.NumberInput`: число с `Min`, `Max`, `Step` и `Precision`.
- `ui.DatePicker`, `ui.TimeField`, `ui.ColorPicker`, `ui.TagInput` и `ui.OtpInput`.

```go
notifications := core.NewSignal(cx, true)
ui.Switch{Checked: notifications.Get, OnChange: notifications.Set, Label: "Notifications"}

size := core.NewSignal(cx, "m")
ui.Select[string]{
	Options:  []ui.Option[string]{{Value: "s", Label: "Small"}, {Value: "m", Label: "Medium"}, {Value: "l", Label: "Large"}},
	Value:    size.Get,
	OnChange: size.Set,
	Label:    "Size",
}
```

```go
gravity := core.NewSignal(cx, 9.81)
ui.NumberInput{Value: gravity.Get, OnChange: gravity.Set, Min: 0, Max: 100, Step: 0.1, Precision: 0.01, Label: "Gravity"}
```

## Сгруппированные строки

`ui.FormSection` кладёт строки на карточку с заголовком сверху, подписью снизу и разделителем между строками. `ui.FormRow` — одна строка: заголовок, подробность, иконка или элемент управления.

- `CardStyle` меняет карточку; `DividerInset` настраивает разделители.
- `LeadingWidth`, `TileSize` и `MinHeight` задают размеры строки.
- Для единственного выбора оберните раздел в `base.RadioGroup` и дайте строкам `Role: core.RoleRadio`.

## Проверка

Правила принадлежат приложению: храните ошибку в сигнале, задавайте её в `OnSubmit` или `OnBlur` и показывайте через `core.Show`:

```go
address := core.NewSignal(cx, "")
err := core.NewSignal(cx, "")
colors := ui.ColorsOf(cx)
core.View{Style: core.Style{Gap: 4}, Children: []core.Node{
	ui.Input{
		Value:    address.Get,
		OnChange: func(v string) { address.Set(v); err.Set("") },
		Label:    "Email",
		OnSubmit: func(string) {
			if !strings.Contains(address.Get(), "@") {
				err.Set("Enter an email address.")
			}
		},
	},
	core.Show{
		When: func() bool { return err.Get() != "" },
		Then: func(*core.Scope) core.Node { return ui.Textf(err.Get, 12, ui.Regular, colors.Danger) },
	},
}}
```

`cx.AnimateLayout` анимирует появление сообщения.
