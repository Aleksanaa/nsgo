---
title: Formulaires
description: Champs de texte, focus, clavier, choix et validation.
group: Concepts clés
order: 28
---

## Champs de texte

`ui.Input` est le champ de texte de la plateforme. Avec `Value` et `OnChange`, l'application garde le texte :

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

- `Masked` cache les caractères ; `Multiline` passe à la ligne et s'agrandit.
- `Readonly` permet de sélectionner sans modifier ; `Disabled` le désactive.
- `KeyboardType` choisit le clavier du téléphone, comme `core.KeyboardEmail`.
- `AutoComplete` dit au système quoi remplir automatiquement.
- `MaxLength` plafonne la longueur.
- `OnKeyPress` et `OnPaste` entendent les touches et les collages.
- `Suggest` avec une `ui.SuggestList` propose des complétions après `@` ou un autre déclencheur.

## Focus et clavier

`Ref.Focus()` donne le focus à un champ ; `cx.DismissKeyboard()` ferme le clavier du téléphone. `OnFocus` et `OnBlur` suivent le focus.

```go
email := &core.Ref{}
ui.Input{Ref: email, Placeholder: "you@example.com"}
email.Focus()
```

Gardez le contenu au-dessus du clavier du téléphone avec `core.EnvKeyboard` ; il suit l'animation du clavier :

```go
core.View{Style: core.Style{
	Padding:    core.All(16),
	PaddingEnv: core.EnvEdges{Bottom: core.EnvKeyboard},
	Gap:        12,
}, Children: form}
```

Une vue défilante peut cacher le clavier quand on fait glisser :

```go
core.Scroll{Behavior: core.ScrollBehavior{
	KeyboardDismissMode:       core.KeyboardDismissOnDrag,
	KeyboardShouldPersistTaps: core.KeyboardTapsHandled,
}, Children: []core.Node{form}}
```

## Choix

- `ui.Switch` : un réglage qui s'applique tout de suite.
- `ui.Checkbox` : coché, décoché ou mixte.
- `ui.RadioGroup` et `ui.Radio` : un parmi quelques-uns.
- `ui.Select` : un parmi beaucoup, dans une liste déroulante ou une feuille.
- `ui.NumberInput` : un nombre avec `Min`, `Max`, `Step` et `Precision`.
- `ui.DatePicker`, `ui.TimeField`, `ui.ColorPicker`, `ui.TagInput` et `ui.OtpInput`.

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

## Lignes groupées

`ui.FormSection` place des lignes sur une carte, avec un titre au-dessus, un pied en dessous et un séparateur entre les lignes. `ui.FormRow` est une ligne : un titre, un détail, une icône ou un contrôle.

- `CardStyle` modifie la carte ; `DividerInset` ajuste les séparateurs.
- `LeadingWidth`, `TileSize` et `MinHeight` dimensionnent une ligne.
- Pour un choix unique, enveloppez la section dans `base.RadioGroup` et donnez aux lignes `Role: core.RoleRadio`.

## Validation

L'application possède les règles : gardez l'erreur dans un signal, fixez-la dans `OnSubmit` ou `OnBlur`, et affichez-la avec `core.Show` :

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

`cx.AnimateLayout` anime l'apparition du message.
