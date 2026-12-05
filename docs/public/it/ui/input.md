---
title: Input
description: Il campo di testo della piattaforma, con focus e tastiera.
group: Componenti
order: 43
---

`ui.Input` è il campo di testo della piattaforma. Con `Value` e `OnChange`, il testo lo tiene l'app.

```go preview=input/basic
name := core.NewSignal(cx, "")
ui.Input{
	Value:       name.Get,
	OnChange:    name.Set,
	Placeholder: "Your name",
	TestID:      "name",
}
```

`OnSubmit` viene eseguito con Invio. Imposta il valore a `""` per svuotare il campo:

```go preview=input/submit
draft := core.NewSignal(cx, "")
ui.Input{Value: draft.Get, OnChange: draft.Set, Placeholder: "New task",
	OnSubmit: func(string) { add(); draft.Set("") }}
```

Con `DefaultValue` al posto di `Value`, il campo tiene il proprio testo.

## Opzioni

- `Multiline` va a capo e cresce; `Masked` nasconde i caratteri.
- `Readonly` permette di selezionare ma non di modificare; `Disabled` lo disattiva.
- `MaxLength` limita la lunghezza.
- `KeyboardType`, `ReturnKeyType` e `AutoComplete` regolano la tastiera del telefono e la compilazione automatica.
- `InputSource` cambia il layout della tastiera finché il campo ha il focus, per esempio in inglese per un campo di codice.

```go
ui.Input{Masked: true, Value: password.Get, OnChange: password.Set,
	AutoComplete: core.AutoCompletePassword}
```

## Stile

`Style` sostituisce solo ciò che imposta: altezza, font, colori. `ui.Field` è un campo senza cornice propria, per testo che sembra semplice ma si modifica:

```go
ui.Input{Placeholder: "Filter", Style: core.Style{Height: core.Pt(ui.SizeSmall.Height()), FontSize: 12}}
ui.Field{DefaultValue: "Untitled", Style: core.Style{FontSize: 24, FontWeight: ui.Bold,
	Background: core.Transparent, BorderWidth: core.Zero}}
```

## Focus ed eventi

`Ref` dà e toglie il focus al campo. `OnFocus`, `OnBlur`, `OnKeyPress`, `OnPaste` e `OnSelectionChange` seguono ciò che fa l'utente.

```go
email := &core.Ref{}
ui.Input{Ref: email, Placeholder: "you@example.com"}
email.Focus()
```

Tieni il contenuto sopra la tastiera del telefono con `core.EnvKeyboard` ([Moduli](../forms.md#focus-e-tastiera)).

## Validazione

Le regole sono dell'app ([Moduli](../forms.md#validazione)):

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

## Accessibilità

Dai una `Label` a un campo senza etichetta visibile: un segnaposto non è un'etichetta.
