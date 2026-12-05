---
title: Formulários
description: Campos de texto, foco, teclado, escolhas e validação.
group: Conceitos principais
order: 28
---

## Campos de texto

`ui.Input` é o campo de texto da plataforma. Com `Value` e `OnChange`, o app guarda o texto:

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

- `Masked` oculta caracteres; `Multiline` quebra linhas e cresce.
- `Readonly` permite selecionar, mas não editar; `Disabled` o desativa.
- `KeyboardType` escolhe o teclado do celular, como `core.KeyboardEmail`.
- `AutoComplete` diz ao sistema o que preencher automaticamente.
- `MaxLength` limita o tamanho.
- `OnKeyPress` e `OnPaste` ouvem teclas e colagens.
- `Suggest` com uma `ui.SuggestList` oferece sugestões depois de `@` ou outro gatilho.

## Foco e teclado

`Ref.Focus()` foca um campo; `cx.DismissKeyboard()` fecha o teclado do celular. `OnFocus` e `OnBlur` acompanham o foco.

```go
email := &core.Ref{}
ui.Input{Ref: email, Placeholder: "you@example.com"}
email.Focus()
```

Mantenha o conteúdo acima do teclado do celular com `core.EnvKeyboard`; ele acompanha a animação do teclado:

```go
core.View{Style: core.Style{
	Padding:    core.All(16),
	PaddingEnv: core.EnvEdges{Bottom: core.EnvKeyboard},
	Gap:        12,
}, Children: form}
```

Uma scroll view pode esconder o teclado ao arrastar:

```go
core.Scroll{Behavior: core.ScrollBehavior{
	KeyboardDismissMode:       core.KeyboardDismissOnDrag,
	KeyboardShouldPersistTaps: core.KeyboardTapsHandled,
}, Children: []core.Node{form}}
```

## Escolhas

- `ui.Switch`: uma configuração que vale na hora.
- `ui.Checkbox`: marcado, desmarcado ou misto.
- `ui.RadioGroup` e `ui.Radio`: uma entre poucas.
- `ui.Select`: uma entre muitas, em um menu suspenso ou sheet.
- `ui.NumberInput`: um número com `Min`, `Max`, `Step` e `Precision`.
- `ui.DatePicker`, `ui.TimeField`, `ui.ColorPicker`, `ui.TagInput` e `ui.OtpInput`.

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

## Linhas agrupadas

`ui.FormSection` coloca linhas em um cartão, com um título em cima, um rodapé embaixo e um divisor entre as linhas. `ui.FormRow` é uma linha: um título, um detalhe, um ícone ou um controle.

- `CardStyle` muda o cartão; `DividerInset` ajusta os divisores.
- `LeadingWidth`, `TileSize` e `MinHeight` dimensionam uma linha.
- Para uma escolha única, envolva a seção em `base.RadioGroup` e dê às linhas `Role: core.RoleRadio`.

## Validação

O app é dono das regras: guarde o erro em um sinal, defina-o em `OnSubmit` ou `OnBlur` e mostre-o com `core.Show`:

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

`cx.AnimateLayout` anima a entrada da mensagem.
