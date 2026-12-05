---
title: Input
description: Le champ de texte de la plateforme, avec focus et clavier.
group: Composants
order: 43
---

`ui.Input` est le champ de texte de la plateforme. Avec `Value` et `OnChange`, l'application garde son texte.

```go preview=input/basic
name := core.NewSignal(cx, "")
ui.Input{
	Value:       name.Get,
	OnChange:    name.Set,
	Placeholder: "Your name",
	TestID:      "name",
}
```

`OnSubmit` s'exécute avec Entrée. Mettez la valeur à `""` pour vider le champ :

```go preview=input/submit
draft := core.NewSignal(cx, "")
ui.Input{Value: draft.Get, OnChange: draft.Set, Placeholder: "New task",
	OnSubmit: func(string) { add(); draft.Set("") }}
```

Avec `DefaultValue` au lieu de `Value`, le champ garde son propre texte.

## Options

- `Multiline` passe à la ligne et s'agrandit ; `Masked` cache les caractères.
- `Readonly` permet de sélectionner sans modifier ; `Disabled` le désactive.
- `MaxLength` plafonne la longueur.
- `KeyboardType`, `ReturnKeyType` et `AutoComplete` règlent le clavier du téléphone et le remplissage automatique.
- `InputSource` change la disposition du clavier pendant le focus, par exemple en anglais pour un champ de code.

```go
ui.Input{Masked: true, Value: password.Get, OnChange: password.Set,
	AutoComplete: core.AutoCompletePassword}
```

## Style

`Style` ne remplace que ce qu'il fixe : hauteur, police, couleurs. `ui.Field` est un champ sans cadre propre, pour un texte qui semble simple mais se modifie :

```go
ui.Input{Placeholder: "Filter", Style: core.Style{Height: core.Pt(ui.SizeSmall.Height()), FontSize: 12}}
ui.Field{DefaultValue: "Untitled", Style: core.Style{FontSize: 24, FontWeight: ui.Bold,
	Background: core.Transparent, BorderWidth: core.Zero}}
```

## Focus et événements

`Ref` donne et retire le focus au champ. `OnFocus`, `OnBlur`, `OnKeyPress`, `OnPaste` et `OnSelectionChange` suivent ce que fait l'utilisateur.

```go
email := &core.Ref{}
ui.Input{Ref: email, Placeholder: "you@example.com"}
email.Focus()
```

Gardez le contenu au-dessus du clavier du téléphone avec `core.EnvKeyboard` ([Formulaires](../forms.md#focus-et-clavier)).

## Validation

L'application possède les règles ([Formulaires](../forms.md#validation)) :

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

## Accessibilité

Donnez un `Label` à un champ sans étiquette visible : un texte indicatif n'est pas une étiquette.
