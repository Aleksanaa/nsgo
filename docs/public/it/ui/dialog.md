---
title: Dialog
description: Modali, fogli e avvisi.
group: Componenti
order: 51
---

`ui.Dialog` mostra una superficie sopra l'app, o un foglio dal basso nelle finestre piccole con [`ui.SetAdapt`](../ui.md).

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

## Aprire e chiudere

È l'app a tenere se è aperto. `OnOpenChange` ascolta ogni richiesta di chiusura, con un motivo, come Esc o una pressione all'esterno.

- `NoCloseOnEscape` e `NoCloseOnBackdropPress` lo tengono aperto.
- `Title`, `Description` e `Footer` lo riempiono; `Bare` lascia l'intera superficie a `Children`.
- `Leading` e `Trailing` mettono pulsanti, come Annulla e Fine, accanto al titolo.
- `Style` e `StyleFunc` ristilano la superficie.

## Fogli

`ui.Sheet` è un pannello dal basso. Una pressione all'esterno, Esc o indietro chiama `OnClose`; `CloseOnSwipe` aggiunge uno scorrimento verso il basso.

```go preview=dialog/sheet height=320
ui.Sheet{Open: filters.Get, OnClose: func() { filters.Set(false) }, Children: filterControls}
```

## Avvisi

`ui.AlertDialog` chiede all'utente di confermare. Ogni azione lo chiude; una pressione all'esterno no.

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

- `Role: core.AlertCancel` viene eseguito con Esc o indietro.
- `Default: true` viene eseguito con Invio e prende il focus.

Per l'avviso del sistema usa `cx.ShowAlert` ([servizi della piattaforma](../services.md#avvisi-e-appunti)).

## Accessibilità

I dialoghi leggono titolo e descrizione all'apertura. Il focus entra e torna indietro alla chiusura.

Ti serve un aspetto tuo, o le presentazioni di iOS? Usa [`base.Dialog` e `base.Sheet`](../authoring/base.md#dialog).
