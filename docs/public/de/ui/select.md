---
title: Select
description: Ein Wert aus einer Liste, in einem Dropdown oder Sheet.
group: Komponenten
order: 46
---

`ui.Select` wählt einen Wert aus einer Liste. `Presentation: base.PresentSheet` öffnet die Liste stattdessen als Sheet.

```go preview=select/basic height=280
size := core.NewSignal(cx, "m")
ui.Select[string]{
	Options: []ui.Option[string]{{Value: "s", Label: "Small"}, {Value: "m", Label: "Medium"}, {Value: "l", Label: "Large"}},
	Value:   size.Get,
	OnChange: size.Set,
	Label:   "Size",
}
```

## Optionen und Suche

- Jede `ui.Option` hat einen `Value` und ein `Label`, optional eine `Group`, ein `Icon` oder `Disabled`.
- `OptionsFunc` folgt einem Signal.
- `Searchable` filtert beim Tippen; `OnClear` fügt einen Löschen-Button hinzu.

```go preview=select/searchable height=400
ui.Select[string]{
	Options:  languages,
	Value:    language.Get,
	OnChange: language.Set,
	Searchable: true,
	SearchPlaceholder: "Search languages",
	OnClear:  func() { language.Set("") },
	Placeholder: "Choose a language",
}
```

## Größe

Ein Select ist 200 Punkte breit, sofern `Style` nichts anderes sagt. Höhe und Schrift folgen `Style`, sodass es neben einem kleinen Button ausgerichtet werden kann:

```go
ui.Select[string]{Options: sizes, Value: size.Get, OnChange: size.Set, Label: "Size",
	Style: core.Style{Height: core.Pt(ui.SizeSmall.Height()), FontSize: 12}}
```

## Tastatur

Return, Leertaste und Pfeiltasten öffnen es; Tippen springt zu einer Option. Escape schließt es ohne Änderung.

Brauchst du einen eigenen Auslöser oder ein eigenes Aussehen? Nutze [`base.Select`](../authoring/base.md#select).
