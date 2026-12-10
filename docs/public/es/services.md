---
title: Servicios de plataforma
description: Alertas, portapapeles, enlaces y archivos, menús, ciclo de vida de la app, batería, orientación y gestos.
group: Funciones de plataforma
order: 62
---

## Alertas y portapapeles

`cx.ShowAlert` muestra la alerta u hoja de acciones del sistema y responde con el índice de la acción pulsada:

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

Lee y escribe el portapapeles; las lecturas responden de forma asíncrona:

```go
cx.ReadClipboard(func(text string) { pasted.Set(text) })
cx.SetClipboard("Hello")
```

- `SetClipboardImage` y `ReadClipboardImage` manejan imágenes.
- En escritorio, `WriteClipboardFiles` copia archivos como lo hace un gestor de archivos:

```go
cx.WriteClipboardFiles([]string{exported}, func(err error) {
	if err != nil {
		status.Set(err.Error())
	}
})
```

- En macOS y Windows, `ReadClipboardItems` y `WriteClipboardItems` guardan y restauran todos los formatos del portapapeles; `ClipboardChangeCount` detecta una copia nueva.

## Abrir enlaces y archivos

`cx.OpenURL` abre un enlace en el navegador o en la app que le corresponda. `core.CheckURL` indica si una URL es aceptable:

```go
if err := core.CheckURL(url); err == nil {
	cx.OpenURL(url, func(opened bool) {
		if !opened {
			status.Set("No app opens that link.")
		}
	})
}
```

- `cx.OpenFile` abre un archivo en su app predeterminada.
- `cx.Share` muestra la hoja para compartir archivos o texto:

```go
cx.Share(core.ShareOptions{
	Files: []core.SharedFile{{Path: path, Name: "Notes.txt"}},
	Text:  "A note from NSGo",
}, func(shown bool, err error) {})
```

- `mobile.OnShared` recibe lo que otras apps comparten con la tuya ([recibir contenido compartido](building/integration.md#recibir-contenido-compartido-en-ios)).
- En escritorio, `desktop.RevealFile` muestra un archivo en Finder o el Explorador, y `desktop.TrashFile` lo mueve a la papelera.
- `desktop.QuickLook` previsualiza archivos en macOS, Windows y GNOME:

```go
if desktop.CanQuickLook(cx) {
	desktop.QuickLook(cx, []string{reportPath, sourcePath}, 0)
}
```

- `desktop.LookUp` muestra el diccionario de macOS para el texto seleccionado:

```go
var area core.Ref
var selected core.TextSelection
core.View{Ref: &area, Selectable: true, OnTextSelection: func(s core.TextSelection) { selected = s }, Children: subtitles}
// From a menu item or a shortcut:
if desktop.CanLookUp(cx) {
	desktop.LookUp(cx, selected.Text, &area, selected.Bounds)
}
```

## Iconos en menús nativos

`desktop.MenuItem.Icon` muestra un icono en los menús de aplicación, Dock, bandeja y emergentes. Un SVG de un solo color sigue el color del texto del menú.

```go
desktop.SetApplicationMenu(cx, []desktop.MenuItem{{
	Label: "File",
	Items: []desktop.MenuItem{
		{Label: "Open Folder…", Icon: desktop.MenuIcon{SVG: lucide.Folder()}, OnSelect: openFolder},
		{Label: "Export", Icon: desktop.MenuIcon{Data: exportPNG, Template: true}, OnSelect: exportFile},
	},
}})
```

## Ciclo de vida y dispositivo

- `cx.Env().Lifecycle()` dice si la app está activa, inactiva o en segundo plano.
- `cx.OnQuit` guarda el trabajo al salir la app, con 200 ms para terminar:

```go
cx.OnQuit(func(ctx context.Context) { saveDraft(ctx) })
```

- `desktop.OnQuitRequest` puede cancelar o retrasar la salida, por ejemplo para preguntar por cambios sin guardar. `Forced()` es true al cerrar sesión y cuando un instalador o desinstalador de Windows cierra la app, cuando no puede esperar.
- `cx.OnKey` vincula un atajo de teclado; `core.KeyOptions` fija dónde funciona.
- `cx.OnOpenFiles` recibe los documentos abiertos con la app.
- `desktop.FrontmostApp` dice qué app está delante, para mascotas de escritorio y registros de tiempo.
- `cx.Env().DeviceName()` y `DeviceModel()` identifican el dispositivo.
- `cx.Env().ThermalState()` y `LowPowerMode()` ayudan a la app a aligerar su trabajo.

## Batería

`cx.Env().Battery()` da la carga de 0 a 1 y si está cargando; `cx.OnBatteryChange` recibe los cambios.

```go
battery := cx.Env().Battery()
if battery.State == core.BatteryUnplugged && battery.Level >= 0 && battery.Level <= 0.2 {
	// Offer to wait for a charger.
}
cx.OnBatteryChange(func(b core.Battery) { log.Printf("battery %v %v", b.Level, b.State) })
```

## Mantener la pantalla encendida

`cx.KeepAwake("Playing video", core.KeepAwakeOptions{Display: true})` mantiene la pantalla encendida hasta que llamas a la función de liberación que devuelve, o termina el scope.

## Orientación de la interfaz

`cx.RequestOrientation(core.OrientationLandscape)` pide horizontal, por ejemplo para un reproductor a pantalla completa, hasta que termina su scope. En un navegador, entra primero en pantalla completa con `desktop.ToggleFullScreen(cx)` desde una pulsación.

## Gestos de borde del sistema

Un juego con controles en el borde de la pantalla puede pedir al sistema que aplace sus gestos de borde mientras están activos:

```go
release := mobile.DeferSystemGestures(cx, mobile.SystemGestureOptions{
	IOSEdges: mobile.GestureEdgeBottom,
	AndroidRects: []core.Bounds{{
		Origin: core.Point{Y: 120},
		Size:   core.Size{Width: 24, Height: 96},
	}},
})
```

## Superposiciones en Android

`mobile.OpenOverlay` muestra una vista sobre otras apps en Android, como un marcador flotante. Necesita `SYSTEM_ALERT_WINDOW` en `android.permissions`, concedido en los ajustes del sistema:

```go
mobile.RequestOverlayPermission(cx, func(p core.OverlayPermission) {
	if p == mobile.OverlayGranted {
		mobile.OpenOverlay(cx, mobile.OverlayOptions{Width: 200, Height: 80}, Score)
	}
})
```
