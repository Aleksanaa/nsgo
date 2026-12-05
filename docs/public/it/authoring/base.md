---
title: Componenti senza stile
description: I controlli di NSGo senza aspetto, da stilizzare parte per parte o su cui costruire una libreria stilizzata.
group: Scrivere componenti
order: 103
---

`base` contiene ogni controllo di `ui`, con comportamento, stato e accessibilità ma senza aspetto. Ogni parte accetta un `Class`, uno `Style` e una `StyleFunc` ([Parti e stati](parts.md)), così puoi dargli il tuo design, o avvolgerlo come fa `ui` ([Aspetti e temi](looks.md)). La galleria mostra ognuno accanto alla sua forma `ui`.

I controlli accettano `Invalid` per seguire un segnale di validazione, stilizzato con `aria-invalid:`.

## Button

`base.Button` prende l'aspetto da `Style` e il contenuto da `Children`:

```go
base.Button{
	Label:   "Save",
	OnPress: func(core.PressEvent) { save() },
	Style: core.Style{Background: core.RGB(0x007aff), Padding: core.Symmetric(8, 14), CornerRadius: 8, AlignSelf: core.AlignStart,
		Active: &core.Style{Opacity: core.Alpha(0.85)}},
	Children: []core.Node{core.Text{Content: "Save", Style: core.Style{Color: core.RGB(0xffffff)}}},
}
```

`Disabled`, `Busy`, `Selected` ed `Expanded` riportano lo stato agli stili e agli screen reader. `OnPressDown` e `OnPressUp` danno un riscontro alla pressione.

## Checkbox

Uno stile per la casella, uno per l'indicatore, e il tuo segno:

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

Le classi `checked:` arrivano all'indicatore. `OnChangeEvent` riceve anche i tasti modificatori della pressione, per la selezione di intervalli con Maiusc.

## Switch

Una traccia e un cursore, poi l'etichetta:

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

`base.Slider` accetta `base.SingleValue(v)` o `base.RangeValue(low, high)`, e dà stile separatamente a traccia, indicatore e cursori:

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

`Axis` lo mette in verticale, `Marks` aggiunge tacche, e `OnChangeEnd` segnala la fine di un trascinamento.

## Rating

`base.Rating` disegna ogni stella in base a quanto è piena, da 0 a 1:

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

`Half` permette le mezze stelle. È una sola fermata del Tab regolabile.

## Select

`base.Select` accetta voci e un valore `*string`, `nil` per nessuno. Dai stile ad attivatore, popup e righe:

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

Le voci con lo stesso `Group` condividono un'intestazione; `SearchField` aggiunge la ricerca; `Cleanable` un pulsante per svuotare.

## Tabs

`base.Tabs` contiene `base.Tab` e disegna l'indicatore da `IndicatorStyle`:

```go
base.Tabs{Label: "Sections", IndicatorStyle: core.Style{Height: core.Pt(2), Background: core.RGB(0x007aff)}, Children: []core.Node{
	base.Tab{Label: "Overview", Selected: func() bool { return section.Get() == "overview" },
		OnPress: func(core.PressEvent) { section.Set("overview") }, Children: []core.Node{core.Text{Content: "Overview"}}},
	base.Tab{Label: "Activity", Selected: func() bool { return section.Get() == "activity" },
		OnPress: func(core.PressEvent) { section.Set("activity") }, Children: []core.Node{core.Text{Content: "Activity"}}},
}}
```

## Dialog

`base.Dialog` accetta stili di sfondo, livello e popup, un'`Animation` o un `TransitionShader`, e i tuoi figli. `OnConfirm` viene eseguito con Invio. `Presentation` sceglie una presentazione iOS. `base.Sheet` scorre da qualsiasi bordo; `base.Popover` si ancora a un attivatore. `base.ShowAlertDialog` mostra l'avviso del sistema:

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

`base.Menu` apre voci dal tuo attivatore, e `base.ContextMenu` al puntatore. `Checked` rende una voce selezionabile, e `Indicator` disegna il suo segno:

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

`base.EmojiPicker` cerca ogni emoji per nome nelle lingue dell'app, con categorie, recenti e tonalità della pelle:

```go
base.EmojiPicker{
	Recent:   recent.Get,
	OnSelect: func(e base.Emoji) { insert(e.Emoji) },
	Style:    core.Style{Width: core.Pt(320), Height: core.Pt(360)},
}
```

`ui.EmojiPicker` è la forma con tema.
