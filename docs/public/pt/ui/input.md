---
title: Input
description: O campo de texto da plataforma, com foco e teclado.
group: Componentes
order: 43
---

`ui.Input` é o campo de texto da plataforma. Com `Value` e `OnChange`, o app guarda seu texto.

```go preview=input/basic
name := core.NewSignal(cx, "")
ui.Input{
	Value:       name.Get,
	OnChange:    name.Set,
	Placeholder: "Your name",
	TestID:      "name",
}
```

`OnSubmit` roda com Return. Defina o valor como `""` para limpar o campo:

```go preview=input/submit
draft := core.NewSignal(cx, "")
ui.Input{Value: draft.Get, OnChange: draft.Set, Placeholder: "New task",
	OnSubmit: func(string) { add(); draft.Set("") }}
```

Com `DefaultValue` em vez de `Value`, o campo guarda o próprio texto.

## Opções

- `Multiline` quebra linhas e cresce; `Masked` oculta caracteres.
- `Readonly` permite selecionar, mas não editar; `Disabled` o desativa.
- `MaxLength` limita o tamanho.
- `KeyboardType`, `ReturnKeyType` e `AutoComplete` ajustam o teclado do celular e o preenchimento automático.
- `InputSource` troca o layout do teclado enquanto focado, como para inglês em um campo de código.

```go
ui.Input{Masked: true, Value: password.Get, OnChange: password.Set,
	AutoComplete: core.AutoCompletePassword}
```

## Estilo

`Style` substitui só o que define: altura, fonte, cores. `ui.Field` é um campo sem moldura própria, para texto que parece simples mas é editável:

```go
ui.Input{Placeholder: "Filter", Style: core.Style{Height: core.Pt(ui.SizeSmall.Height()), FontSize: 12}}
ui.Field{DefaultValue: "Untitled", Style: core.Style{FontSize: 24, FontWeight: ui.Bold,
	Background: core.Transparent, BorderWidth: core.Zero}}
```

## Foco e eventos

`Ref` foca e desfoca o campo. `OnFocus`, `OnBlur`, `OnKeyPress`, `OnPaste` e `OnSelectionChange` acompanham o que o usuário faz.

```go
email := &core.Ref{}
ui.Input{Ref: email, Placeholder: "you@example.com"}
email.Focus()
```

Mantenha o conteúdo acima do teclado do celular com `core.EnvKeyboard` ([Formulários](../forms.md#foco-e-teclado)).

## Validação

O app é dono das regras ([Formulários](../forms.md#validação)):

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

## Acessibilidade

Dê um `Label` a um campo sem rótulo visível: um placeholder não é um rótulo.
