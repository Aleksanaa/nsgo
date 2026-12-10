---
title: Servizi della piattaforma
description: Avvisi, appunti, link e file, menu, ciclo di vita dell'app, batteria, orientamento e gesti.
group: Funzionalità di piattaforma
order: 62
---

## Avvisi e appunti

`cx.ShowAlert` mostra l'avviso o il foglio di azioni del sistema, e risponde con l'indice dell'azione premuta:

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

Leggi e scrivi gli appunti; le letture rispondono in modo asincrono:

```go
cx.ReadClipboard(func(text string) { pasted.Set(text) })
cx.SetClipboard("Hello")
```

- `SetClipboardImage` e `ReadClipboardImage` gestiscono le immagini.
- Su desktop, `WriteClipboardFiles` copia file come un file manager:

```go
cx.WriteClipboardFiles([]string{exported}, func(err error) {
	if err != nil {
		status.Set(err.Error())
	}
})
```

- Su macOS e Windows, `ReadClipboardItems` e `WriteClipboardItems` salvano e ripristinano ogni formato degli appunti; `ClipboardChangeCount` rileva una nuova copia.

## Aprire link e file

`cx.OpenURL` apre un link nel browser o nell'app adatta. `core.CheckURL` dice se un URL è accettabile:

```go
if err := core.CheckURL(url); err == nil {
	cx.OpenURL(url, func(opened bool) {
		if !opened {
			status.Set("No app opens that link.")
		}
	})
}
```

- `cx.OpenFile` apre un file nella sua app predefinita.
- `cx.Share` mostra il foglio di condivisione per file o testo:

```go
cx.Share(core.ShareOptions{
	Files: []core.SharedFile{{Path: path, Name: "Notes.txt"}},
	Text:  "A note from NSGo",
}, func(shown bool, err error) {})
```

- `mobile.OnShared` riceve ciò che altre app condividono con la tua ([condivisioni in arrivo](building/integration.md#condivisioni-in-arrivo-su-ios)).
- Su desktop, `desktop.RevealFile` mostra un file nel Finder o in Esplora risorse, e `desktop.TrashFile` lo sposta nel Cestino.
- `desktop.QuickLook` mostra l'anteprima dei file su macOS, Windows e GNOME:

```go
if desktop.CanQuickLook(cx) {
	desktop.QuickLook(cx, []string{reportPath, sourcePath}, 0)
}
```

- `desktop.LookUp` mostra il dizionario di macOS per il testo selezionato:

```go
var area core.Ref
var selected core.TextSelection
core.View{Ref: &area, Selectable: true, OnTextSelection: func(s core.TextSelection) { selected = s }, Children: subtitles}
// From a menu item or a shortcut:
if desktop.CanLookUp(cx) {
	desktop.LookUp(cx, selected.Text, &area, selected.Bounds)
}
```

## Icone nei menu nativi

`desktop.MenuItem.Icon` mostra un'icona nei menu dell'app, del Dock, della barra di sistema e contestuali. Un SVG a un colore segue il colore del testo del menu.

```go
desktop.SetApplicationMenu(cx, []desktop.MenuItem{{
	Label: "File",
	Items: []desktop.MenuItem{
		{Label: "Open Folder…", Icon: desktop.MenuIcon{SVG: lucide.Folder()}, OnSelect: openFolder},
		{Label: "Export", Icon: desktop.MenuIcon{Data: exportPNG, Template: true}, OnSelect: exportFile},
	},
}})
```

## Ciclo di vita e dispositivo

- `cx.Env().Lifecycle()` dice se l'app è attiva, inattiva o in background.
- `cx.OnQuit` salva il lavoro quando l'app si chiude, con 200 ms per finire:

```go
cx.OnQuit(func(ctx context.Context) { saveDraft(ctx) })
```

- `desktop.OnQuitRequest` può annullare o ritardare la chiusura, per esempio per chiedere delle modifiche non salvate. `Forced()` è true al logout e quando un installer o disinstallatore Windows chiude l'app, quando non può aspettare.
- `cx.OnKey` collega una scorciatoia da tastiera; `core.KeyOptions` imposta dove funziona.
- `cx.OnOpenFiles` riceve i documenti aperti con l'app.
- `desktop.FrontmostApp` dice quale app è in primo piano, per animaletti da scrivania e contatori di tempo.
- `cx.Env().DeviceName()` e `DeviceModel()` identificano il dispositivo.
- `cx.Env().ThermalState()` e `LowPowerMode()` aiutano un'app ad alleggerire il lavoro.

## Batteria

`cx.Env().Battery()` dà la carica da 0 a 1 e se sta caricando; `cx.OnBatteryChange` ascolta i cambiamenti.

```go
battery := cx.Env().Battery()
if battery.State == core.BatteryUnplugged && battery.Level >= 0 && battery.Level <= 0.2 {
	// Offer to wait for a charger.
}
cx.OnBatteryChange(func(b core.Battery) { log.Printf("battery %v %v", b.Level, b.State) })
```

## Tenere acceso lo schermo

`cx.KeepAwake("Playing video", core.KeepAwakeOptions{Display: true})` tiene acceso lo schermo finché non chiami la funzione di rilascio che restituisce, o finché lo scope non termina.

## Orientamento dell'interfaccia

`cx.RequestOrientation(core.OrientationLandscape)` chiede l'orizzontale, per esempio per un player a schermo intero, finché il suo scope non termina. In un browser, entra prima a schermo intero con `desktop.ToggleFullScreen(cx)` da una pressione.

## Gesti ai bordi del sistema

Un gioco con controlli al bordo dello schermo può chiedere al sistema di rimandare i suoi gesti ai bordi mentre sono attivi:

```go
release := mobile.DeferSystemGestures(cx, mobile.SystemGestureOptions{
	IOSEdges: mobile.GestureEdgeBottom,
	AndroidRects: []core.Bounds{{
		Origin: core.Point{Y: 120},
		Size:   core.Size{Width: 24, Height: 96},
	}},
})
```

## Sovrapposizioni su Android

`mobile.OpenOverlay` mostra una vista sopra le altre app su Android, come un punteggio fluttuante. Richiede `SYSTEM_ALERT_WINDOW` in `android.permissions`, concesso nelle impostazioni di sistema:

```go
mobile.RequestOverlayPermission(cx, func(p core.OverlayPermission) {
	if p == mobile.OverlayGranted {
		mobile.OpenOverlay(cx, mobile.OverlayOptions{Width: 200, Height: 80}, Score)
	}
})
```
