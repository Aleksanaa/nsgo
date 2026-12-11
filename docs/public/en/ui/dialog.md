---
title: Dialog
description: Modals, sheets and alerts.
group: Components
order: 51
---

`ui.Dialog` shows a surface over the app, or a sheet from the bottom in small windows with [`ui.SetAdapt`](../ui.md#adapt-to-devices-and-windows).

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

## Opening and closing

The app holds whether it is open. `OnOpenChange` hears each request to close, with a reason, such as Escape or a press outside.

- `NoCloseOnEscape` and `NoCloseOnBackdropPress` keep it open.
- `Title`, `Description` and `Footer` fill it; `Bare` leaves the whole surface to `Children`.
- `Leading` and `Trailing` put buttons, such as Cancel and Done, beside the title.
- `Style` and `StyleFunc` restyle the surface; `BackdropStyle` and `BackdropStyleFunc` restyle the backdrop.

## Sheets

`ui.Sheet` is a panel from the bottom. A press outside, Escape or back calls `OnClose`; `CloseOnSwipe` adds a downward swipe.

```go preview=dialog/sheet height=320
ui.Sheet{Open: filters.Get, OnClose: func() { filters.Set(false) }, Children: filterControls}
```

## Alerts

`ui.AlertDialog` asks the user to confirm. Each action closes it; a press outside does not.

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

- `Role: core.AlertCancel` runs on Escape or back.
- `Default: true` runs on Return and takes focus.

For the system's own alert, use `cx.ShowAlert` ([platform services](../services.md#alerts-and-the-clipboard)).

## Accessibility

Dialogs read their title and description as they open. Focus moves in and returns when they close.

Need your own look, or iOS's presentations? Use [`base.Dialog` and `base.Sheet`](../authoring/base.md#dialog).
