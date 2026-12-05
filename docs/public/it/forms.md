---
title: Moduli
description: Campi di testo, focus, tastiera, scelte e validazione.
group: Concetti chiave
order: 28
---

## Campi di testo

`ui.Input` è il campo di testo della piattaforma. Con `Value` e `OnChange`, il testo lo tiene l'app:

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

- `Masked` nasconde i caratteri; `Multiline` va a capo e cresce.
- `Readonly` permette di selezionare ma non di modificare; `Disabled` lo disattiva.
- `KeyboardType` sceglie la tastiera del telefono, come `core.KeyboardEmail`.
- `AutoComplete` dice al sistema cosa compilare automaticamente.
- `MaxLength` limita la lunghezza.
- `OnKeyPress` e `OnPaste` ascoltano tasti e incollature.
- `Suggest` con una `ui.SuggestList` offre completamenti dopo `@` o un altro attivatore.

## Focus e tastiera

`Ref.Focus()` dà il focus a un campo; `cx.DismissKeyboard()` chiude la tastiera del telefono. `OnFocus` e `OnBlur` seguono il focus.

```go
email := &core.Ref{}
ui.Input{Ref: email, Placeholder: "you@example.com"}
email.Focus()
```

Tieni il contenuto sopra la tastiera del telefono con `core.EnvKeyboard`; si muove con l'animazione della tastiera:

```go
core.View{Style: core.Style{
	Padding:    core.All(16),
	PaddingEnv: core.EnvEdges{Bottom: core.EnvKeyboard},
	Gap:        12,
}, Children: form}
```

Una vista scorrevole può nascondere la tastiera al trascinamento:

```go
core.Scroll{Behavior: core.ScrollBehavior{
	KeyboardDismissMode:       core.KeyboardDismissOnDrag,
	KeyboardShouldPersistTaps: core.KeyboardTapsHandled,
}, Children: []core.Node{form}}
```

## Scelte

- `ui.Switch`: un'impostazione che si applica subito.
- `ui.Checkbox`: selezionato, deselezionato o misto.
- `ui.RadioGroup` e `ui.Radio`: uno tra pochi.
- `ui.Select`: uno tra molti, in un menu a tendina o un foglio.
- `ui.NumberInput`: un numero con `Min`, `Max`, `Step` e `Precision`.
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

## Righe raggruppate

`ui.FormSection` mette le righe su una scheda, con un titolo sopra, un piè di pagina sotto e un separatore tra le righe. `ui.FormRow` è una riga: un titolo, un dettaglio, un'icona o un controllo.

- `CardStyle` modifica la scheda; `DividerInset` regola i separatori.
- `LeadingWidth`, `TileSize` e `MinHeight` dimensionano una riga.
- Per una scelta singola, avvolgi la sezione in `base.RadioGroup` e dai alle righe `Role: core.RoleRadio`.

## Validazione

Le regole sono dell'app: tieni l'errore in un segnale, impostalo in `OnSubmit` o `OnBlur` e mostralo con `core.Show`:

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

`cx.AnimateLayout` anima la comparsa del messaggio.
