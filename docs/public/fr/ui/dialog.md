---
title: Dialog
description: Modales, feuilles et alertes.
group: Composants
order: 51
---

`ui.Dialog` affiche une surface par-dessus l'application, ou une feuille depuis le bas dans les petites fenêtres avec [`ui.SetAdapt`](../ui.md).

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

## Ouvrir et fermer

L'application garde l'état ouvert. `OnOpenChange` entend chaque demande de fermeture, avec une raison, comme Échap ou un appui à l'extérieur.

- `NoCloseOnEscape` et `NoCloseOnBackdropPress` le gardent ouvert.
- `Title`, `Description` et `Footer` le remplissent ; `Bare` laisse toute la surface à `Children`.
- `Leading` et `Trailing` placent des boutons, comme Annuler et OK, à côté du titre.
- `Style` et `StyleFunc` restylent la surface.

## Feuilles

`ui.Sheet` est un panneau depuis le bas. Un appui à l'extérieur, Échap ou retour appelle `OnClose` ; `CloseOnSwipe` ajoute un balayage vers le bas.

```go preview=dialog/sheet height=320
ui.Sheet{Open: filters.Get, OnClose: func() { filters.Set(false) }, Children: filterControls}
```

## Alertes

`ui.AlertDialog` demande à l'utilisateur de confirmer. Chaque action le ferme ; un appui à l'extérieur, non.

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

- `Role: core.AlertCancel` s'exécute avec Échap ou retour.
- `Default: true` s'exécute avec Entrée et prend le focus.

Pour l'alerte du système, utilisez `cx.ShowAlert` ([services de la plateforme](../services.md#alertes-et-presse-papiers)).

## Accessibilité

Les dialogues lisent leur titre et leur description à l'ouverture. Le focus y entre et revient à leur fermeture.

Besoin de votre propre apparence, ou des présentations d'iOS ? Utilisez [`base.Dialog` et `base.Sheet`](../authoring/base.md#dialog).
