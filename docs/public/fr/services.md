---
title: Services de la plateforme
description: Alertes, presse-papiers, liens et fichiers, menus, cycle de vie de l'application, batterie, orientation et gestes.
group: Fonctionnalités plateforme
order: 62
---

## Alertes et presse-papiers

`cx.ShowAlert` affiche l'alerte ou la feuille d'actions du système, et répond avec l'index de l'action choisie :

```go
cx.ShowAlert(core.AlertConfig{
	Title:   "Delete the file?",
	Message: "This cannot be undone.",
	Actions: []core.AlertAction{
		{Label: "Cancel", Role: core.AlertCancel},
		{Label: "Delete", Role: core.AlertDestructive},
	},
}, func(index int) {
	if index == 1 {
		remove()
	}
})
```

Lisez et écrivez le presse-papiers ; les lectures répondent de façon asynchrone :

```go
cx.ReadClipboard(func(text string) { pasted.Set(text) })
cx.SetClipboard("Hello")
```

- `SetClipboardImage` et `ReadClipboardImage` gèrent les images.
- Sur ordinateur, `WriteClipboardFiles` copie des fichiers comme un gestionnaire de fichiers :

```go
cx.WriteClipboardFiles([]string{exported}, func(err error) {
	if err != nil {
		status.Set(err.Error())
	}
})
```

- Sur macOS et Windows, `ReadClipboardItems` et `WriteClipboardItems` enregistrent et restaurent tous les formats du presse-papiers ; `ClipboardChangeCount` détecte une nouvelle copie.

## Ouvrir des liens et des fichiers

`cx.OpenURL` ouvre un lien dans le navigateur ou l'application concernée. `core.CheckURL` dit si une URL est acceptable :

```go
if err := core.CheckURL(url); err == nil {
	cx.OpenURL(url, func(opened bool) {
		if !opened {
			status.Set("No app opens that link.")
		}
	})
}
```

- `cx.OpenFile` ouvre un fichier dans son application par défaut.
- `cx.Share` affiche la feuille de partage pour des fichiers ou du texte :

```go
cx.Share(core.ShareOptions{
	Files: []core.SharedFile{{Path: path, Name: "Notes.txt"}},
	Text:  "A note from NSGo",
}, func(shown bool, err error) {})
```

- `mobile.OnShared` reçoit ce que d'autres applications partagent avec la vôtre ([partages entrants](building/integration.md#partages-entrants-sur-ios)).
- Sur ordinateur, `desktop.RevealFile` montre un fichier dans le Finder ou l'Explorateur, et `desktop.TrashFile` le met à la corbeille.
- `desktop.QuickLook` prévisualise des fichiers sur macOS, Windows et GNOME :

```go
if desktop.CanQuickLook(cx) {
	desktop.QuickLook(cx, []string{reportPath, sourcePath}, 0)
}
```

- `desktop.LookUp` affiche le dictionnaire de macOS pour le texte sélectionné :

```go
var area core.Ref
var selected core.TextSelection
core.View{Ref: &area, Selectable: true, OnTextSelection: func(s core.TextSelection) { selected = s }, Children: subtitles}
// From a menu item or a shortcut:
if desktop.CanLookUp(cx) {
	desktop.LookUp(cx, selected.Text, &area, selected.Bounds)
}
```

## Icônes des menus natifs

`desktop.MenuItem.Icon` affiche une icône dans les menus de l'application, du Dock, de la barre d'état et contextuels. Un SVG monochrome suit la couleur du texte du menu.

```go
desktop.SetApplicationMenu(cx, []desktop.MenuItem{{
	Label: "File",
	Items: []desktop.MenuItem{
		{Label: "Open Folder…", Icon: desktop.MenuIcon{SVG: lucide.Folder()}, OnSelect: openFolder},
		{Label: "Export", Icon: desktop.MenuIcon{Data: exportPNG, Template: true}, OnSelect: exportFile},
	},
}})
```

## Cycle de vie et appareil

- `cx.Env().Lifecycle()` dit si l'application est active, inactive ou en arrière-plan.
- `cx.OnQuit` enregistre le travail quand l'application quitte, avec 200 ms pour finir :

```go
cx.OnQuit(func(ctx context.Context) { saveDraft(ctx) })
```

- `desktop.OnQuitRequest` peut annuler ou retarder la fermeture, par exemple pour demander à propos des modifications non enregistrées. `Forced()` vaut true à la déconnexion et quand un installeur ou désinstalleur Windows ferme l'application, quand il ne peut pas attendre.
- `cx.OnKey` lie un raccourci clavier ; `core.KeyOptions` fixe où il fonctionne.
- `cx.OnOpenFiles` reçoit les documents ouverts avec l'application.
- `desktop.FrontmostApp` dit quelle application est au premier plan, pour les compagnons de bureau et les suivis de temps.
- `cx.Env().DeviceName()` et `DeviceModel()` identifient l'appareil.
- `cx.Env().ThermalState()` et `LowPowerMode()` aident une application à alléger son travail.

## Batterie

`cx.Env().Battery()` donne la charge de 0 à 1 et si elle est en charge ; `cx.OnBatteryChange` entend les changements.

```go
battery := cx.Env().Battery()
if battery.State == core.BatteryUnplugged && battery.Level >= 0 && battery.Level <= 0.2 {
	// Offer to wait for a charger.
}
cx.OnBatteryChange(func(b core.Battery) { log.Printf("battery %v %v", b.Level, b.State) })
```

## Garder l'écran allumé

`cx.KeepAwake("Playing video", core.KeepAwakeOptions{Display: true})` garde l'écran allumé jusqu'à ce que vous appeliez la fonction de libération qu'il renvoie, ou que le scope se termine.

## Orientation de l'interface

`cx.RequestOrientation(core.OrientationLandscape)` demande le paysage, par exemple pour un lecteur plein écran, jusqu'à la fin de son scope. Dans un navigateur, passez d'abord en plein écran avec `desktop.ToggleFullScreen(cx)` depuis un appui.

## Gestes de bord du système

Un jeu avec des contrôles au bord de l'écran peut demander au système de différer ses gestes de bord pendant qu'ils sont actifs :

```go
release := mobile.DeferSystemGestures(cx, mobile.SystemGestureOptions{
	IOSEdges: mobile.GestureEdgeBottom,
	AndroidRects: []core.Bounds{{
		Origin: core.Point{Y: 120},
		Size:   core.Size{Width: 24, Height: 96},
	}},
})
```

## Superpositions sur Android

`mobile.OpenOverlay` affiche une vue par-dessus les autres applications sur Android, comme un score flottant. Elle demande `SYSTEM_ALERT_WINDOW` dans `android.permissions`, accordé dans les réglages du système :

```go
mobile.RequestOverlayPermission(cx, func(p core.OverlayPermission) {
	if p == mobile.OverlayGranted {
		mobile.OpenOverlay(cx, mobile.OverlayOptions{Width: 200, Height: 80}, Score)
	}
})
```
