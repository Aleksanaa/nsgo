---
title: Plattformdienste
description: Hinweise, Zwischenablage, Links und Dateien, Menüs, Lebenszyklus der App, Akku, Ausrichtung und Gesten.
group: Plattformfunktionen
order: 62
---

## Hinweise und Zwischenablage

`cx.ShowAlert` zeigt den Hinweis oder das Aktionsblatt des Systems und antwortet mit dem Index der gedrückten Aktion:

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

Lies und schreibe die Zwischenablage; Lesevorgänge antworten asynchron:

```go
cx.ReadClipboard(func(text string) { pasted.Set(text) })
cx.SetClipboard("Hello")
```

- `SetClipboardImage` und `ReadClipboardImage` verarbeiten Bilder.
- Auf Desktops kopiert `WriteClipboardFiles` Dateien wie ein Dateimanager:

```go
cx.WriteClipboardFiles([]string{exported}, func(err error) {
	if err != nil {
		status.Set(err.Error())
	}
})
```

- Auf macOS und Windows sichern und stellen `ReadClipboardItems` und `WriteClipboardItems` jedes Format der Zwischenablage wieder her; `ClipboardChangeCount` erkennt eine neue Kopie.

## Links und Dateien öffnen

`cx.OpenURL` öffnet einen Link im Browser oder der zuständigen App. `core.CheckURL` sagt, ob eine URL zulässig ist:

```go
if err := core.CheckURL(url); err == nil {
	cx.OpenURL(url, func(opened bool) {
		if !opened {
			status.Set("No app opens that link.")
		}
	})
}
```

- `cx.OpenFile` öffnet eine Datei in ihrer Standard-App.
- `cx.Share` zeigt das Teilen-Menü für Dateien oder Text:

```go
cx.Share(core.ShareOptions{
	Files: []core.SharedFile{{Path: path, Name: "Notes.txt"}},
	Text:  "A note from NSGo",
}, func(shown bool, err error) {})
```

- `mobile.OnShared` empfängt, was andere Apps mit deiner teilen ([eingehende Freigaben](building/integration.md#eingehende-freigaben-unter-ios)).
- Auf Desktops zeigt `desktop.RevealFile` eine Datei im Finder oder Explorer, und `desktop.TrashFile` legt sie in den Papierkorb.
- `desktop.QuickLook` zeigt Dateivorschauen auf macOS, Windows und GNOME:

```go
if desktop.CanQuickLook(cx) {
	desktop.QuickLook(cx, []string{reportPath, sourcePath}, 0)
}
```

- `desktop.LookUp` zeigt das Wörterbuch von macOS für ausgewählten Text:

```go
var area core.Ref
var selected core.TextSelection
core.View{Ref: &area, Selectable: true, OnTextSelection: func(s core.TextSelection) { selected = s }, Children: subtitles}
// From a menu item or a shortcut:
if desktop.CanLookUp(cx) {
	desktop.LookUp(cx, selected.Text, &area, selected.Bounds)
}
```

## Native Menü-Icons

`desktop.MenuItem.Icon` zeigt ein Icon in App-, Dock-, Tray- und Popup-Menüs. Ein einfarbiges SVG folgt der Textfarbe des Menüs.

```go
desktop.SetApplicationMenu(cx, []desktop.MenuItem{{
	Label: "File",
	Items: []desktop.MenuItem{
		{Label: "Open Folder…", Icon: desktop.MenuIcon{SVG: lucide.Folder()}, OnSelect: openFolder},
		{Label: "Export", Icon: desktop.MenuIcon{Data: exportPNG, Template: true}, OnSelect: exportFile},
	},
}})
```

## Lebenszyklus und Gerät

- `cx.Env().Lifecycle()` sagt, ob die App aktiv, inaktiv oder im Hintergrund ist.
- `cx.OnQuit` sichert Arbeit beim Beenden der App, mit 200 ms zum Abschließen:

```go
cx.OnQuit(func(ctx context.Context) { saveDraft(ctx) })
```

- `desktop.OnQuitRequest` kann ein Beenden abbrechen oder verzögern, etwa um nach ungesicherten Änderungen zu fragen. `Forced()` ist true beim Abmelden und wenn ein Windows-Setup oder -Deinstallationsprogramm die App schließt, wenn es nicht warten kann.
- `cx.OnKey` bindet ein Tastaturkürzel; `core.KeyOptions` legt fest, wo es wirkt.
- `cx.OnOpenFiles` empfängt Dokumente, die mit der App geöffnet wurden.
- `desktop.FrontmostApp` sagt, welche App vorne ist, für Desktop-Haustiere und Zeiterfassungen.
- `cx.Env().DeviceName()` und `DeviceModel()` identifizieren das Gerät.
- `cx.Env().ThermalState()` und `LowPowerMode()` helfen einer App, ihre Arbeit zu drosseln.

## Akku

`cx.Env().Battery()` liefert die Ladung von 0 bis 1 und ob geladen wird; `cx.OnBatteryChange` hört Änderungen.

```go
battery := cx.Env().Battery()
if battery.State == core.BatteryUnplugged && battery.Level >= 0 && battery.Level <= 0.2 {
	// Offer to wait for a charger.
}
cx.OnBatteryChange(func(b core.Battery) { log.Printf("battery %v %v", b.Level, b.State) })
```

## Bildschirm wach halten

`cx.KeepAwake("Playing video", core.KeepAwakeOptions{Display: true})` hält den Bildschirm an, bis du die zurückgegebene Freigabefunktion aufrufst oder der Scope endet.

## Ausrichtung der Oberfläche

`cx.RequestOrientation(core.OrientationLandscape)` verlangt Querformat, etwa für einen Vollbild-Player, bis sein Scope endet. In einem Browser gehe zuerst mit `desktop.ToggleFullScreen(cx)` aus einem Druck in den Vollbildmodus.

## Randgesten des Systems

Ein Spiel mit Steuerelementen am Bildschirmrand kann das System bitten, seine Randgesten zurückzustellen, solange sie aktiv sind:

```go
release := mobile.DeferSystemGestures(cx, mobile.SystemGestureOptions{
	IOSEdges: mobile.GestureEdgeBottom,
	AndroidRects: []core.Bounds{{
		Origin: core.Point{Y: 120},
		Size:   core.Size{Width: 24, Height: 96},
	}},
})
```

## Überlagerungen auf Android

`mobile.OpenOverlay` zeigt auf Android eine View über anderen Apps, etwa einen schwebenden Spielstand. Es braucht `SYSTEM_ALERT_WINDOW` in `android.permissions`, erteilt in den Systemeinstellungen:

```go
mobile.RequestOverlayPermission(cx, func(p core.OverlayPermission) {
	if p == mobile.OverlayGranted {
		mobile.OpenOverlay(cx, mobile.OverlayOptions{Width: 200, Height: 80}, Score)
	}
})
```
