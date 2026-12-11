---
title: Dialog
description: Modale, Sheets und Hinweise.
group: Komponenten
order: 51
---

`ui.Dialog` zeigt eine Fläche über der App, in kleinen Fenstern mit [`ui.SetAdapt`](../ui.md) als Sheet von unten.

```go preview=dialog/basic height=360
open := core.NewSignal(cx, false)
ui.Dialog{
	Open:         open.Get,
	OnOpenChange: func(v bool, _ base.Reason) { open.Set(v) },
	Title:        "Rename the file",
	Description:  "The new name shows everywhere.",
	Children:     []core.Node{ui.Input{Value: name.Get, OnChange: name.Set}},
	Footer: []core.Node{
		ui.Button{Text: "Cancel", Variant: ui.ButtonSecondary, OnPress: func() { open.Set(false) }},
		ui.Button{Text: "Save", OnPress: save},
	},
}
```

## Öffnen und schließen

Die App hält, ob er offen ist. `OnOpenChange` hört jede Anfrage zum Schließen, mit einem Grund, etwa Escape oder ein Druck außerhalb.

- `NoCloseOnEscape` und `NoCloseOnBackdropPress` halten ihn offen.
- `Title`, `Description` und `Footer` füllen ihn; `Bare` überlässt die ganze Fläche `Children`.
- `Leading` und `Trailing` setzen Buttons wie Abbrechen und Fertig neben den Titel.
- `Style` und `StyleFunc` gestalten die Fläche neu.

## Sheets

`ui.Sheet` ist ein Panel von unten. Ein Druck außerhalb, Escape oder Zurück ruft `OnClose` auf; `CloseOnSwipe` fügt ein Wischen nach unten hinzu.

```go preview=dialog/sheet height=320
ui.Sheet{Open: filters.Get, OnClose: func() { filters.Set(false) }, Children: filterControls}
```

## Hinweise

`ui.AlertDialog` bittet den Nutzer um Bestätigung. Jede Aktion schließt ihn; ein Druck außerhalb nicht.

```go preview=dialog/alert height=320
ui.AlertDialog{
	Open:         confirm.Get,
	OnOpenChange: func(v bool, _ base.Reason) { confirm.Set(v) },
	Title:        "Delete the note?",
	Description:  "This cannot be undone.",
	Actions: []ui.AlertAction{
		{Text: "Cancel", Variant: ui.ButtonSecondary, Role: core.AlertCancel},
		{Text: "Delete", Variant: ui.ButtonDanger, Role: core.AlertDestructive, Default: true, OnPress: remove},
	},
}
```

- `Role: core.AlertCancel` läuft bei Escape oder Zurück.
- `Default: true` läuft bei Return und nimmt den Fokus.

Für den eigenen Hinweis des Systems nutze `cx.ShowAlert` ([Plattformdienste](../services.md#hinweise-und-zwischenablage)).

## Barrierefreiheit

Dialoge lesen beim Öffnen Titel und Beschreibung vor. Der Fokus wandert hinein und kehrt beim Schließen zurück.

Brauchst du ein eigenes Aussehen oder die Präsentationen von iOS? Nutze [`base.Dialog` und `base.Sheet`](../authoring/base.md#dialog).
