---
title: Ungestylte Komponenten
description: Die Steuerelemente von NSGo ohne Aussehen, um sie Teil für Teil zu stylen oder eine gestylte Bibliothek darauf zu bauen.
group: Komponenten schreiben
order: 103
---

`base` enthält jedes Steuerelement von `ui`, mit Verhalten, Zustand und Barrierefreiheit, aber ohne Aussehen. Jeder Teil nimmt ein `Class`, einen `Style` und eine `StyleFunc` ([Teile und Zustände](parts.md)), sodass du ihm dein eigenes Design geben oder ihn wie `ui` umschließen kannst ([Aussehen und Themes](looks.md)). Die Galerie zeigt jedes neben seiner `ui`-Form.

Steuerelemente nehmen `Invalid`, um einem Validierungssignal zu folgen, gestylt mit `aria-invalid:`.

## Button

`base.Button` nimmt sein Aussehen aus `Style` und seinen Inhalt aus `Children`:

```go
base.Button{
	Label:   "Save",
	OnPress: func(core.PressEvent) { save() },
	Style: core.Style{Background: core.RGB(0x007aff), Padding: core.Symmetric(8, 14), CornerRadius: 8, AlignSelf: core.AlignStart,
		Active: &core.Style{Opacity: core.Alpha(0.85)}},
	Children: []core.Node{core.Text{Content: "Save", Style: core.Style{Color: core.RGB(0xffffff)}}},
}
```

`Disabled`, `Busy`, `Selected` und `Expanded` melden den Zustand an Stile und Screenreader. `OnPressDown` und `OnPressUp` geben Druck-Feedback.

## Checkbox

Ein Stil für das Kästchen, einer für den Indikator, und dein Zeichen:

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

`checked:`-Klassen erreichen den Indikator. `OnChangeEvent` bekommt auch die Modifikatortasten des Drucks, für eine Bereichsauswahl mit Umschalt.

## Switch

Eine Spur und ein Daumen, dann das Label:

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

`base.Slider` nimmt `base.SingleValue(v)` oder `base.RangeValue(low, high)` und stylt Spur, Indikator und Daumen getrennt:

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

`Axis` macht ihn vertikal, `Marks` fügt Markierungen hinzu, und `OnChangeEnd` meldet das Ende eines Ziehens.

## Rating

`base.Rating` zeichnet jeden Stern danach, wie voll er ist, von 0 bis 1:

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

`Half` erlaubt halbe Sterne. Es ist ein einstellbarer Tab-Stopp.

## Select

`base.Select` nimmt Einträge und einen `*string`-Wert, `nil` für keinen. Style Auslöser, Popup und Zeilen:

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

Einträge mit derselben `Group` teilen sich eine Überschrift; `SearchField` fügt eine Suche hinzu; `Cleanable` einen Löschen-Button.

## Tabs

`base.Tabs` hält `base.Tab`s und zeichnet den Indikator aus `IndicatorStyle`:

```go
base.Tabs{Label: "Sections", IndicatorStyle: core.Style{Height: core.Pt(2), Background: core.RGB(0x007aff)}, Children: []core.Node{
	base.Tab{Label: "Overview", Selected: func() bool { return section.Get() == "overview" },
		OnPress: func(core.PressEvent) { section.Set("overview") }, Children: []core.Node{core.Text{Content: "Overview"}}},
	base.Tab{Label: "Activity", Selected: func() bool { return section.Get() == "activity" },
		OnPress: func(core.PressEvent) { section.Set("activity") }, Children: []core.Node{core.Text{Content: "Activity"}}},
}}
```

## Dialog

`base.Dialog` nimmt Stile für Hintergrund, Ebene und Popup, eine `Animation` oder einen `TransitionShader` und deine Kinder. `OnConfirm` läuft bei Return. `Presentation` wählt eine iOS-Präsentation. `base.Sheet` gleitet von jeder Kante; `base.Popover` hängt an einem Auslöser. `base.ShowAlertDialog` zeigt den Hinweis des Systems:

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

`base.Menu` öffnet Einträge von deinem Auslöser aus, und `base.ContextMenu` am Zeiger. `Checked` macht einen Eintrag abhakbar, und `Indicator` zeichnet sein Zeichen:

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

`base.EmojiPicker` sucht jedes Emoji nach seinen Namen in den Sprachen der App, mit Kategorien, zuletzt genutzten und Hauttönen:

```go
base.EmojiPicker{
	Recent:   recent.Get,
	OnSelect: func(e base.Emoji) { insert(e.Emoji) },
	Style:    core.Style{Width: core.Pt(320), Height: core.Pt(360)},
}
```

`ui.EmojiPicker` ist die Form mit Theme.
