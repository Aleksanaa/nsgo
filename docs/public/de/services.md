---
title: Plattformdienste
description: Hinweisdialoge, die Zwischenablage, Links und Dateien öffnen, Menüsymbole, der Lebenszyklus der App, der Akku, die Ausrichtung und Systemgesten.
group: Plattformfunktionen
order: 64
---

## Hinweisdialoge und die Zwischenablage

`cx.ShowAlert` zeigt den Hinweisdialog oder das Aktionsblatt der Plattform. Seine `Actions` kommen über ihren Index zurück, und eine Rolle zeichnet die Abbrechen- und destruktiven Buttons so, wie es die Plattform tut. Unter macOS verwenden Hinweisdialoge und Dateiauswahldialoge ein Sheet, solange ihr Fenster sichtbar ist. Ein ausgeblendetes, minimiertes oder außerhalb des Bildschirms liegendes Fenster oder eine Tray-App ohne Fenster öffnet den Dialog stattdessen separat. Das Schließen des anfordernden Fensters bricht seine Dialoge ab.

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

`SetClipboard` schreibt Text und `SetClipboardImage` ein Bild. `ReadClipboard`, `ReadClipboardImage` und `ReadClipboardFiles` antworten asynchron, und `HasClipboardText` und `HasClipboardImage` lesen, was die Zwischenablage enthält, ohne einen Einfügehinweis. `core.FileFromURL` öffnet die URLs, die `ReadClipboardFiles` und `View.OnFileDrop` liefern, als `core.File`: `file:`-URLs und im Web `blob:`-URLs.

tvOS hat keine öffentliche Zwischenablage. Schreibvorgänge in die Zwischenablage werden ignoriert, Lesevorgänge liefern keinen Inhalt, und Prüfungen auf vorhandene Inhalte ergeben false.

```go
cx.ReadClipboard(func(text string) { pasted.Set(text) })
cx.SetClipboard("Hello")
```

Unter macOS und Windows liefert `ReadClipboardItems` eine Momentaufnahme aller verfügbaren Byte-Darstellungen bis zu 48 MiB. Jedes Element enthält geordnete `ClipboardRepresentation`-Werte mit einem nativen `Type` und seinen Rohdaten `Data`, einschließlich Formaten, die nur ihr Vorhandensein anzeigen und leere Daten haben. `ClipboardFormats` listet native Formatnamen auf, ohne ihre Nutzdaten zu kopieren. Um eine Momentaufnahme wiederherzustellen, übergeben Sie sie an `WriteClipboardItems`, zusammen mit einem optionalen Callback, der den Schreibfehler erhält. Ein leerer Slice leert die Zwischenablage. Vergleichen Sie Werte von `ClipboardChangeCount` auf Gleichheit, um einen neuen Kopiervorgang zu erkennen, auch wenn der kopierte Text identisch ist.

macOS behält die Elementgrenzen und die Typnamen der Zwischenablage bei. Windows verwendet ein einziges Element und bewahrt bytebasierte Win32-Namen wie `CF_HDROP` und registrierte Formate wie `Rich Text Format`. Beim Schreiben fasst es Elemente mit unterschiedlichen Formaten zusammen und verwendet für leere Nutzdaten ein Null-Byte. GDI-Handles, Owner-Display-Formate und private numerische Format-IDs werden ausgelassen. Auf anderen Plattformen erhalten die Lese- und Schreib-Callbacks `CodeUnavailable` und der Zähler-Callback `-1`.

## Links und Dateien öffnen

`cx.OpenURL` öffnet eine URL im Browser oder in der App des Systems, und `core.CheckURL` sagt, was es ablehnt: kein Schema, mehr als 16 KiB, Leerzeichen, eine Webadresse ohne Host sowie `javascript:`, `data:`, `blob:`, `file:`, `about:` und `asset:`.

```go
if err := core.CheckURL(url); err == nil {
	cx.OpenURL(url, func(opened bool) {
		if !opened {
			status.Set("No app opens that link.")
		}
	})
}
```

`cx.OpenFile` öffnet eine Datei, die die App besitzt, in der App, die ihrem Typ zugeordnet ist, und `cx.Share` zeigt das Teilen-Menü des Systems für Dateien, Text oder beides unter macOS, iOS, Android, Windows, Linux (über das Desktop-Portal oder den Dateimanager) und im Web (`navigator.share`). Eine `core.SharedFile` ist ein Pfad auf der Festplatte – oder, für `Share` im Web und überall dort, wo eine Datei im Speicher gehalten wird, ihre `Data`-Bytes – mit dem Namen und Typ, den die andere App sieht. Auf Desktops zeigt `desktop.RevealFile` eine Datei oder einen Ordner ausgewählt im Finder, im Explorer oder im Dateimanager, und `desktop.TrashFile` verschiebt sie in den Papierkorb; es löscht niemals endgültig, sondern antwortet mit `core.ErrNoTrash` und lässt das Element an seinem Platz, wenn das Volume keinen Papierkorb hat oder der Papierkorb es nicht aufnehmen würde, etwa eine Datei, die größer ist als der Papierkorb.

```go
cx.Share(core.ShareOptions{
	Files: []core.SharedFile{{Path: path, Name: "Notes.txt"}},
	Text:  "A note from NSGo",
}, func(shown bool, err error) {})
```

`mobile.OnShared(cx, func(items []mobile.SharedItem) { ... })` empfängt Text und Dateien für [`android.share_types`](building/integration.md#eingehende-freigaben-unter-android) oder [`apple.share_types`](building/integration.md#eingehende-freigaben-unter-ios). Geteilte Inhalte unter Android können die App starten; iOS stellt sie in einer App Group in eine Warteschlange, bis die App aktiv ist oder der Benutzer sie das nächste Mal öffnet. Ausstehende geteilte Inhalte warten auf den ersten Handler. iOS behält den Stapel im Posteingang, bis der Callback zurückkehrt; die Zustellung erfolgt über ein Prozessende hinweg mindestens einmal. Text kommt in `Text` an, und Dateien kommen als lesbare Cache-Kopien mit `Path`, `Name` und `MIME` an. Verschieben oder kopieren Sie eine Datei in dauerhaften Speicher, wenn sie den Cache überdauern soll.

`desktop.LookUp` zeigt das Wörterbuch-Panel des Systems für einen Text, wie es ein Tippen mit drei Fingern unter macOS tut, gezeichnet über einem Rechteck in einer View: den Text und das Rechteck einer Auswahl mit der `Ref` ihrer `Selectable`-View. `desktop.CanLookUp` sagt, ob das möglich ist, in einem Fenster unter macOS; Windows, Linux und das Web haben kein solches Panel. In Tests listet `nsgotest.App.LookUps` die angezeigten Panels auf, wenn `nsgotest.Environment` `CanLookUp` setzt.

```go
var area core.Ref
var selected core.TextSelection
core.View{Ref: &area, Selectable: true, OnTextSelection: func(s core.TextSelection) { selected = s }, Children: subtitles}
// From a menu item or a shortcut:
if desktop.CanLookUp(cx) {
	desktop.LookUp(cx, selected.Text, &area, selected.Bounds)
}
```

`desktop.QuickLook` fordert Dateivorschauen an, beginnend bei einem Index, und aktualisiert die Dateien, wenn es erneut aufgerufen wird, während das Panel geöffnet ist. `desktop.CanQuickLook` meldet die Verfügbarkeit in einem eigenen Fenster der App unter macOS und Windows sowie unter Linux, wenn die Sitzung den laufenden oder aktivierbaren D-Bus-Dienst von GNOME Sushi bereitstellt. Windows verwendet den registrierten Vorschau-Handler des Dateityps; welche Formate unterstützt werden, hängt von den installierten Handlern bzw. der Vorschau ab. Ein Ergebnis true bedeutet, dass die Plattform angefragt wurde, nicht dass sie die Datei dargestellt hat.

Leertaste oder Escape schließt das Panel. Pfeiltasten wählen Dateien der Anfrage unter Windows aus sowie in Sushi-Versionen, die Auswahl und Besitzer unter X11 melden. Unter Wayland öffnet Linux derzeit eine Vorschau ohne übergeordnetes Fenster; automatisches Schließen mit dem Besitzer und Auswahl per Pfeiltasten sind nicht verfügbar. KDE-spezifische Vorschauprogramme und das Web werden nicht unterstützt.

```go
if desktop.CanQuickLook(cx) {
	desktop.QuickLook(cx, []string{reportPath, sourcePath}, 0)
}
```

## Native Menüsymbole

`desktop.MenuItem.Icon` zeigt ein Symbol neben einem Eintrag in Anwendungs-, Dock-, Tray- und Popup-Menüs unter macOS, Windows und Linux. Ein `desktop.MenuIcon` nimmt ein geparstes Vektorsymbol (`SVG`, etwa `lucide.Folder()`), kodierte Bildbytes (`Data`, PNG, JPEG, GIF, WebP oder SVG) oder eine lokale/Asset-/Pixel-`core.ImageSource` (`Source`). Das Setzen von `Template` färbt ein einfarbiges Bild mit der Textfarbe des Menüs ein und folgt dabei der hellen und dunklen Darstellung (und unter macOS dem Hervorhebungszustand); einfarbige `SVG`-Symbole werden standardmäßig als Templates behandelt.

```go
desktop.SetApplicationMenu(cx, []desktop.MenuItem{{
	Label: "File",
	Items: []desktop.MenuItem{
		{Label: "Open Folder…", Icon: desktop.MenuIcon{SVG: lucide.Folder()}, OnSelect: openFolder},
		{Label: "Export", Icon: desktop.MenuIcon{Data: exportPNG, Template: true}, OnSelect: exportFile},
	},
}})
```

Symbole werden synchron aus lokalen Quellen geladen; entfernte URLs und ungültige Bilder lassen den Eintrag ohne Symbol. Menübeschriftungen, Tastenkürzel und Häkchen-/Optionsindikatoren behalten ihr natives Verhalten.

In Tests zeichnet `nsgotest.MenuItem.Icon` das Symbol jedes Eintrags in `app.Menu`, `app.DockMenu` und `app.PopupMenu` auf.

## Lebenszyklus und Gerät

`cx.Env().Lifecycle()` sagt, ob die App aktiv, inaktiv oder im Hintergrund ist: auf Desktops das Fenster, in dem sich `cx` befindet, sodass der Inhalt eines minimierten Fensters pausieren kann, während ein anderes Fenster angezeigt wird, und im eigenen Scope der App alle ihre Fenster zusammen. `desktop.Minimized(cx)` sagt, ob dieses Fenster minimiert ist, und `desktop.FrontmostApp(cx)`, welche Anwendung auf dem Desktop im Vordergrund ist, die App selbst eingeschlossen, und ob ihr Fenster im Vollbild ist, so wie ein Desktop-Haustier oder ein Zeiterfassungsprogramm ihr folgt; `desktop.CanReadFrontmostApp(cx)` sagt, ob ihr gefolgt wird, unter macOS, Windows, X11 und unterstützten Wayland-Compositoren. `cx.OnQuit` räumt beim Beenden auf, wie auch immer das geschieht, mit 200 ms für seine Arbeit. `desktop.OnQuitRequest` kann einen Menüeintrag „Beenden“ auf dem Desktop oder `desktop.RequestQuit(cx)` abbrechen oder aufschieben. Unter macOS, Windows und Linux läuft es außerdem nach `OnClosing`, wenn das Schließen eines Fensters die App beenden würde. `desktop.RequestRestart(cx)` fragt dieselben Handler vor einem Neustart; `desktop.Restart(cx)` bleibt sofortig. Neustarts durch den Updater unter Linux und Windows fragen ebenfalls, sodass das Speichern sie abbrechen oder aufschieben kann. Wenn das System Abmelden, Neustart oder Herunterfahren meldet, ist `q.Forced()` true, und die App fährt über `OnQuit` fort. Prüfen Sie `Forced()`, bevor Sie den Benutzer um eine Entscheidung bitten. `cx.SetAppearance` erzwingt hell oder dunkel, `cx.SetLocale` wählt die Sprache, `cx.OnKey` bindet ein Tastenkürzel, das ruht, solange das, was sein Besitzer zeigt, verborgen ist oder unter einem Dialog liegt, sofern `core.KeyOptions{OverModals: true}` es nicht aktiv hält, das seine Taste vor dem Anwendungsmenü erhält, sofern `YieldsToMenu` sie nicht einem aktivierten Menüeintrag überlässt, der dasselbe Kürzel dort nimmt, wo der Fokus liegt (während ein Textfeld oder eine Web-View den Fokus hat, überlässt ein `MenuNotEditing`-Eintrag der Bindung ihre Taste und hält die Taste von späteren Einträgen mit demselben Kürzel fern, und das Menü unter Linux nimmt keine Taste, die ohne Control, Alt oder eine Logo-Taste gedrückt wird, sodass die Bindung eine solche Taste dort behält), das in dem Fenster wirkt, in dem sich `cx` befindet, sofern `AllSurfaces` es nicht für ein app-weites Tastenkürzel in jedem Fenster und Panel der App bindet, auch in später geöffneten, das in all diesen ruht, solange das, was sein Besitzer zeigt, in dem Fenster verborgen ist, in dem es gebunden ist, und das einem fokussierten Steuerelement die Tasten lässt, die es verwendet, einem Button sein Return und seine Leertaste und einem Schieberegler, einer Tab-Leiste oder einer Optionsgruppe ihre Pfeiltasten, sofern es nicht mit `core.KeyAlways` oder `core.KeyNotEditing` gebunden ist; `cx.OnOpenFiles` hört Dokumente, die unter macOS, Windows, Linux und iOS geöffnet werden. iOS importiert reguläre Dateien in temporären Speicher, der der App gehört; verschieben Sie sie nach `cx.DataDir()`, um sie zu behalten. Unter macOS stellt das Schließen des Fensters, das das Anwendungsmenü geliefert hat, das Menü des zuletzt verbliebenen Fensters wieder her oder das Standardmenü, wenn keines mehr übrig ist.

```go
cx.OnQuit(func(ctx context.Context) { saveDraft(ctx) })
```

Unter Wayland erfordert die Verfolgung der App im Vordergrund Version 2 oder höher des wlr-foreign-toplevel-Protokolls des Compositors; andere Compositoren melden `CanReadFrontmostApp` als false. Ihre ID ist die Wayland-Anwendungs-ID, ihr Name stammt, sofern verfügbar, aus dem Desktop-Eintrag, und ihre PID ist 0. Paketierte Windows-Apps verwenden ihre AUMID anstelle eines Frame-Host-Pfads. macOS folgt dem Vollbild-Darstellungszustand von AppKit, anstatt ihn aus der Fenstergröße abzuleiten.

`cx.Env().DeviceName()` ist der Name, den der Benutzer dem Gerät gegeben hat, und `cx.Env().DeviceModel()` sein Hardwaremodell, etwa `Mac15,7`, `iPhone15,2` oder `Google Pixel 8`, sodass eine App zwei gekoppelte Geräte unterscheiden kann. macOS, Android, Windows und Linux liefern beides; iOS liefert das Modell und den Namen nur einer App mit Apples Entitlement für den vom Benutzer vergebenen Gerätenamen. watchOS liefert seine Hardwarekennung, HarmonyOS seinen Marktnamen oder sein Produktmodell und Miniprogramme die Marke und das Modell der Plattform; diese Ziele lassen den vom Benutzer vergebenen Namen leer. Das Web liefert keines von beiden. Tests setzen sie mit `nsgotest.Environment`.

`cx.Env().ThermalState()` meldet `core.ThermalNominal`, `ThermalFair`, `ThermalSerious` oder `ThermalCritical` auf Apple-Plattformen und unter Android ab API 29. `cx.Env().LowPowerMode()` meldet `core.LowPowerOn` oder `LowPowerOff` auf Apple-Plattformen, unter Android, Windows und in Linux-Sitzungen mit power-profiles-daemon. Wo das System keinen Wert liefert, geben die Lesevorgänge `ThermalUnknown` und `LowPowerUnknown` zurück. Jeder Lesevorgang folgt Änderungen unabhängig, sodass eine App ihre Arbeitslast anpassen kann, während sie läuft. In Tests setzen Sie `ThermalState` und `LowPowerMode` in `core.Environment` über `nsgotest.Environment` oder `app.SetEnvironment`.

## Den Bildschirm wach halten

`cx.KeepAwake("Playing video", core.KeepAwakeOptions{Display: true})` hält den Bildschirm eingeschaltet, bis die zurückgegebene Freigabefunktion ausgeführt oder der aktuelle Scope verworfen wird. Unter Android gilt das Halten, solange die App sichtbar ist. Im Web funktioniert es in einem sicheren Kontext mit Unterstützung für Screen Wake Lock, und die Seite fordert die Sperre erneut an, wenn sie sichtbar wird. Safari kann ein Drücken oder eine Taste verlangen, bevor es die erste Anfrage gewährt. Halten nur für den Rechner hat auf diesen beiden Plattformen keine Wirkung.

## Ausrichtung der Oberfläche

Rufen Sie `cx.RequestOrientation(core.OrientationLandscape)` im Scope eines Vollbild-Players auf, um iOS, Android, HarmonyOS oder den Browser um Querformat zu bitten. Die neueste Anfrage, deren Scope lebt, wird wirksam. Wenn dieser Scope endet, wird die vorherige Anfrage fortgesetzt oder die App kehrt zu ihrer üblichen Ausrichtungsrichtlinie zurück.

Unter iOS 16 und später kann die Anfrage die Oberfläche sofort drehen. Unter älteren iOS-Versionen schränkt sie die nächste Systemdrehung ein. Die `IOS.SupportedOrientations` eines präsentierten modalen Dialogs haben Vorrang. Unter Android und HarmonyOS wird eine Mischung aus Hoch- und Querformatrichtungen, die das System nicht darstellen kann, auf eine erlaubte Richtung reduziert, wobei die bereits angezeigte bevorzugt wird. Android kann Ausrichtungsanfragen in Großbild- oder Mehrfenstermodi ignorieren.

In einer Web-App rufen Sie `desktop.ToggleFullScreen(cx)` aus einem Press-Handler auf, der den Scope des Players öffnet. Der Browser wechselt durch das Drücken in den Vollbildmodus, dann wendet NSGo die Ausrichtungsanfrage des Players an. Das Verlassen des Vollbildmodus hebt die Sperre auf. Die Browserkonsole meldet nicht unterstützte Operationen und Ablehnungen.

`nsgotest.App.Orientation` zeichnet die zuletzt angeforderte Maske auf, mit null für die übliche Ausrichtungsrichtlinie.

## Systemgesten am Rand

Ein Spiel mit Touch-Steuerelementen am Bildschirmrand kann `mobile.DeferSystemGestures` aufrufen, während die Steuerelemente aktiv sind. Verwenden Sie die zurückgegebene Funktion, um die Anfrage vorzeitig freizugeben. Sie endet auch, wenn ihr Scope aufgeräumt wird. Anfragen aus mehreren Scopes im selben Fenster werden kombiniert.

```go
release := mobile.DeferSystemGestures(cx, mobile.SystemGestureOptions{
	IOSEdges: mobile.GestureEdgeBottom,
	AndroidRects: []core.Bounds{{
		Origin: core.Point{Y: 120},
		Size:   core.Size{Width: 24, Height: 96},
	}},
})
```

iOS verwendet physische Bildschirmränder. Android 10 und später verwenden Rechtecke in Oberflächenpunkten, gemessen von oben links. Halten Sie die Rechtecke um die Steuerelemente herum, die sie benötigen. Android reserviert seine Home-Geste und begrenzt die Fläche, die eine App von der Zurück-Geste ausnehmen kann. `nsgotest.App.SystemGestures` gibt Tests die aktuelle kombinierte Anfrage auf ihrer Hauptoberfläche. Verwenden Sie `Surface.SystemGestures()` für ein anderes Fenster.

## Overlays unter Android

`mobile.OpenOverlay` zeigt unter Android eine View der App über anderen Apps, einen eigenen Baum, der die Signals der App teilt, und ein Vordergrunddienst hält die App am Laufen, solange es angezeigt wird. Die App führt `SYSTEM_ALERT_WINDOW` unter `android.permissions` auf, und der Benutzer gewährt sie in den Systemeinstellungen, die `mobile.RequestOverlayPermission` öffnet; ohne sie endet das Overlay sofort, und `OnEnd` erfährt den Grund. Es nimmt Berührungen an, überlässt aber die Tasten und die Berührungen um es herum der App im Vordergrund, es sei denn, es ist `Focusable` oder `Passive`, und es bewegt sich mit `desktop.SetWindowFrame` aus seinem Inhalt. Andere Plattformen öffnen keines.

```go
mobile.RequestOverlayPermission(cx, func(p core.OverlayPermission) {
	if p == mobile.OverlayGranted {
		mobile.OpenOverlay(cx, mobile.OverlayOptions{Width: 200, Height: 80}, Score)
	}
})
```

## Weiter

- [Benachrichtigungen](notifications.md): Berechtigung, Badges und Drücken.
- [Formulare](forms.md): Textfelder und die Tastatur.
- [Einbetten](embedding.md): Dienste, die eine Host-App ihrer eingebetteten App bereitstellt.
- [Bauen und Ausliefern](building/index.md): die Berechtigungen und Dateien, die ein Paket benötigt.
