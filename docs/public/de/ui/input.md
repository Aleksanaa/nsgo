---
title: Input
description: Das Textfeld der Plattform, mit Fokus und Tastatur.
group: Komponenten
order: 43
---

`ui.Input` ist das Textfeld der Plattform. Mit `Value` und `OnChange` hält die App seinen Text.

```go preview=input/basic
name := core.NewSignal(cx, "")
ui.Input{
	Value:       name.Get,
	OnChange:    name.Set,
	Placeholder: "Your name",
	TestID:      "name",
}
```

`OnSubmit` läuft bei Return. Setze den Wert auf `""`, um das Feld zu leeren:

```go preview=input/submit
draft := core.NewSignal(cx, "")
ui.Input{Value: draft.Get, OnChange: draft.Set, Placeholder: "New task",
	OnSubmit: func(string) { add(); draft.Set("") }}
```

Mit `DefaultValue` statt `Value` behält das Feld seinen eigenen Text.

## Optionen

- `Multiline` bricht um und wächst; `Masked` verbirgt Zeichen.
- `Readonly` erlaubt Auswählen, aber nicht Bearbeiten; `Disabled` schaltet es ab.
- `MaxLength` begrenzt die Länge.
- `KeyboardType`, `ReturnKeyType` und `AutoComplete` stimmen Telefontastatur und automatisches Ausfüllen ab.
- `InputSource` wechselt das Tastaturlayout, solange fokussiert, etwa auf Englisch für ein Codefeld.

```go
ui.Input{Masked: true, Value: password.Get, OnChange: password.Set,
	AutoComplete: core.AutoCompletePassword}
```

## Stil

`Style` ersetzt nur, was es setzt: Höhe, Schrift, Farben. `ui.Field` ist ein Feld ohne eigenen Rahmen, für Text, der schlicht aussieht, aber bearbeitbar ist:

```go
ui.Input{Placeholder: "Filter", Style: core.Style{Height: core.Pt(ui.SizeSmall.Height()), FontSize: 12}}
ui.Field{DefaultValue: "Untitled", Style: core.Style{FontSize: 24, FontWeight: ui.Bold,
	Background: core.Transparent, BorderWidth: core.Zero}}
```

## Fokus und Ereignisse

`Ref` fokussiert das Feld und hebt den Fokus auf. `OnFocus`, `OnBlur`, `OnKeyPress`, `OnPaste` und `OnSelectionChange` verfolgen, was der Nutzer tut.

```go
email := &core.Ref{}
ui.Input{Ref: email, Placeholder: "you@example.com"}
email.Focus()
```

Halte Inhalt mit `core.EnvKeyboard` über der Telefontastatur ([Formulare](../forms.md#fokus-und-tastatur)).

## Validierung

Die App besitzt die Regeln ([Formulare](../forms.md#validierung)):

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

## Barrierefreiheit

Gib einem Feld ohne sichtbares Label ein `Label`: Ein Platzhalter ist kein Label.
