---
title: Composants sans style
description: Les contrôles de NSGo sans apparence, à styler partie par partie ou sur lesquels bâtir une bibliothèque stylée.
group: Écrire des composants
order: 103
---

`base` contient chaque contrôle de `ui`, avec comportement, état et accessibilité mais sans apparence. Chaque partie prend un `Class`, un `Style` et un `StyleFunc` ([Parties et états](parts.md)), pour que vous lui donniez votre propre design, ou l'enveloppiez comme `ui` ([Apparences et thèmes](looks.md)). La galerie montre chacun à côté de sa forme `ui`.

Les contrôles prennent `Invalid` pour suivre un signal de validation, stylé avec `aria-invalid:`.

## Button

`base.Button` prend son apparence de `Style` et son contenu de `Children` :

```go
base.Button{
	Label:   "Save",
	OnPress: func(core.PressEvent) { save() },
	Style: core.Style{Background: core.RGB(0x007aff), Padding: core.Symmetric(8, 14), CornerRadius: 8, AlignSelf: core.AlignStart,
		Active: &core.Style{Opacity: core.Alpha(0.85)}},
	Children: []core.Node{core.Text{Content: "Save", Style: core.Style{Color: core.RGB(0xffffff)}}},
}
```

`Disabled`, `Busy`, `Selected` et `Expanded` signalent l'état aux styles et aux lecteurs d'écran. `OnPressDown` et `OnPressUp` donnent un retour d'appui.

## Checkbox

Un style pour la case, un pour l'indicateur, et votre coche :

```go
base.Checkbox{
	Checked:        done.Get,
	OnChange:       done.Set,
	Label:          "Remember me",
	Style:          core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 8},
	IndicatorStyle: core.Style{Width: core.Pt(18), Height: core.Pt(18), BorderWidth: 1, CornerRadius: 5},
	Indicator:      core.Icon{SVG: lucide.Check(), Style: core.Style{FontSize: 14}},
	Children:       []core.Node{core.Text{Content: "Remember me"}},
}
```

Les classes `checked:` atteignent l'indicateur. `OnChangeEvent` reçoit aussi les touches de modification de l'appui, pour la sélection de plage avec Maj.

## Switch

Un rail et un curseur, puis l'étiquette :

```go
base.Switch{
	Checked:    dark.Get,
	OnChange:   dark.Set,
	Label:      "Dark appearance",
	Style:      core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 8},
	TrackStyle: core.Style{Width: core.Pt(38), Height: core.Pt(22), CornerRadius: 11},
	ThumbStyle: core.Style{Width: core.Pt(18), Height: core.Pt(18), CornerRadius: 9},
}
```

## Slider

`base.Slider` prend `base.SingleValue(v)` ou `base.RangeValue(low, high)`, et style séparément le rail, l'indicateur et les curseurs :

```go
level := core.NewSignal(cx, 3.0)
base.Slider{
	Value:      func() base.SliderValue { return base.SingleValue(level.Get()) },
	OnChange:   func(v base.SliderValue) { level.Set(v.End) },
	Min:        func() float64 { return 0 },
	Max:        func() float64 { return 10 },
	Step:       func() float64 { return 1 },
	Label:      "Level",
	Style:      core.Style{Height: core.Pt(28)},
	TrackStyle: core.Style{Height: core.Pt(4), CornerRadius: 2},
	ThumbStyle: core.Style{Width: core.Pt(18), Height: core.Pt(18), CornerRadius: 9},
}
```

`Axis` le met à la verticale, `Marks` ajoute des graduations, et `OnChangeEnd` signale la fin d'un glissement.

## Rating

`base.Rating` dessine chaque étoile selon son remplissage, de 0 à 1 :

```go
base.Rating{
	Value:    score.Get,
	OnChange: score.Set,
	Half:     true,
	Label:    "Rating",
	Star: func(i int, fill func() float64) core.Node {
		return core.Icon{SVGFunc: func() *core.SVG { return starOf(fill()) }}
	},
}
```

`Half` autorise les demi-étoiles. C'est un seul arrêt de Tab ajustable.

## Select

`base.Select` prend des éléments et une valeur `*string`, `nil` pour aucune. Stylez le déclencheur, le popup et les lignes :

```go
choice := core.NewSignal[*string](cx, nil)
base.Select{
	Items: func() []base.SelectItem {
		return []base.SelectItem{{Value: "s", Title: "Small"}, {Value: "m", Title: "Medium"}}
	},
	Value:      choice.Get,
	OnChange:   choice.Set,
	Label:      "Size",
	Style:      core.Style{Height: core.Pt(28), Padding: core.Symmetric(4, 10), BorderWidth: 1, CornerRadius: 6},
	PopupStyle: core.Style{Padding: core.All(4), CornerRadius: 8},
	ItemStyle:  core.Style{Padding: core.Symmetric(4, 8), CornerRadius: 4},
}
```

Les éléments de même `Group` partagent un en-tête ; `SearchField` ajoute une recherche ; `Cleanable` un bouton d'effacement.

## Tabs

`base.Tabs` contient des `base.Tab` et dessine l'indicateur depuis `IndicatorStyle` :

```go
base.Tabs{Label: "Sections", IndicatorStyle: core.Style{Height: core.Pt(2), Background: core.RGB(0x007aff)}, Children: []core.Node{
	base.Tab{Label: "Overview", Selected: func() bool { return section.Get() == "overview" },
		OnPress: func(core.PressEvent) { section.Set("overview") }, Children: []core.Node{core.Text{Content: "Overview"}}},
	base.Tab{Label: "Activity", Selected: func() bool { return section.Get() == "activity" },
		OnPress: func(core.PressEvent) { section.Set("activity") }, Children: []core.Node{core.Text{Content: "Activity"}}},
}}
```

## Dialog

`base.Dialog` prend des styles de fond, de calque et de popup, une `Animation` ou un `TransitionShader`, et vos enfants. `OnConfirm` s'exécute avec Entrée. `Presentation` choisit une présentation iOS. `base.Sheet` glisse depuis n'importe quel bord ; `base.Popover` s'ancre à un déclencheur. `base.ShowAlertDialog` affiche l'alerte du système :

```go
base.ShowAlertDialog(cx, base.AlertDialog{
	Title: "Delete the note?",
	Actions: []core.AlertAction{
		{Label: "Cancel", Role: core.AlertCancel},
		{Label: "Delete", Role: core.AlertDestructive},
	},
}, func(label string) {
	if label == "Delete" {
		remove()
	}
})
```

## Menu

`base.Menu` ouvre des éléments depuis votre déclencheur, et `base.ContextMenu` au pointeur. `Checked` rend un élément cochable, et `Indicator` dessine sa coche :

```go
base.Menu{Trigger: core.Text{Content: "Actions"}, Children: []core.Node{
	base.MenuItem{Label: "Show sidebar", Checked: sidebar.Get, OnSelect: func() { sidebar.Set(!sidebar.Get()) }},
	base.Submenu{Label: "Share", Children: []core.Node{
		base.MenuItem{Label: "Copy link", OnSelect: copyLink},
		base.MenuItem{Label: "Email", OnSelect: emailLink},
	}},
}}
```

## EmojiPicker

`base.EmojiPicker` cherche chaque emoji par ses noms dans les langues de l'application, avec catégories, récents et tons de peau :

```go
base.EmojiPicker{
	Recent:   recent.Get,
	OnSelect: func(e base.Emoji) { insert(e.Emoji) },
	Style:    core.Style{Width: core.Pt(320), Height: core.Pt(360)},
}
```

`ui.EmojiPicker` est la forme thématisée.
