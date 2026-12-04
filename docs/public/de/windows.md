---
title: Fenster und Panels
description: Desktop-Fenster in Größe, Lage und Ebene steuern, Panels und Tray-Symbole öffnen, globale Tastenkürzel registrieren und Zeiger, Bildschirme und Vollbild lesen.
group: Plattformfunktionen
order: 65
---

## Größe und Lage

`desktop.SetWindowConstraints` begrenzt die Inhaltsgröße und steuert Größenänderung, Minimieren und Maximieren; setzen Sie `WindowOptions.Constraints` beim Öffnen eines Fensters oder verwenden Sie `nsgo.WindowConstraints` für das Hauptfenster. Linux wendet nicht feste Maxima unter X11 an und entfernt verbotene Minimieren-/Maximieren-Buttons aus der nativen Titelleiste von GTK unter X11 und Wayland. Wayland unterstützt als Obergrenze derzeit nur feste Größen.

Größenänderungen auf dem Desktop unter macOS, Windows und Linux warten bis zu 16 ms auf das neue Layout, bevor gezeichnet wird. Halten Sie reaktive Berechnungen und Event-Handler kurz, damit das Layout diese Frist einhalten kann; führen Sie langsame I/O auf einer Goroutine aus und übermitteln Sie Ergebnisse über `cx.Post`. Eine ausgelastete App setzt die Größenänderung fort und zeigt ihr Layout, sobald sie aufholt.

`desktop.SetWindowFrame` verschiebt ein Fenster, wenn `WindowFrame.Move` true ist, und verwendet dabei `X` und `Y` in Punkten von der oberen linken Ecke des Hauptbildschirms. Nicht gesetzte Abmessungen behalten ihre aktuellen Größen. Prüfen Sie `desktop.CanPlaceWindows`: macOS, Windows und Linux unter X11 unterstützen die Positionierung; ein gewöhnliches Wayland-Toplevel behält die Position des Compositors. `desktop.Frame` folgt auf diesen Desktops der Position des nativen Fensters.

Unter macOS und Windows lässt `WindowFrame{Animated: true}` ein sichtbares Panel sanft in seinen neuen Rahmen übergehen, einschließlich der Größe eines angedockten Panels. Verborgene Panels und reduzierte Bewegung wenden den neuen Rahmen sofort an. Gewöhnliche macOS-Fenster verwenden die Animation von AppKit.

`desktop.SetWindowLevel` lässt ein Fenster über den anderen schweben, und `desktop.SetWindowWorkspaces(cx, desktop.WindowWorkspacesAll)` oder `WindowOptions.Workspaces` hält es auf jedem Arbeitsbereich, wie es bei einem Desktop-Haustier, einem HUD oder einem Timer der Fall ist: unter macOS auf jedem Space und über den Vollbild-Spaces anderer Apps, außerhalb von Cmd-`, und unter Linux auf jedem virtuellen Desktop eines X11-Fenstermanagers. Windows und Wayland lassen es auf dem Arbeitsbereich, auf dem es geöffnet wurde, und `desktop.CanSetWindowWorkspaces` sagt, ob es wirkt: true unter macOS und unter einem X11-Fenstermanager, der `_NET_WM_DESKTOP` unterstützt. Ein Hauptfenster kommt auf jeden Arbeitsbereich, indem `desktop.SetWindowWorkspaces` aus seinem Inhalt aufgerufen wird. In Tests listet `nsgotest.App.Window` die Anfragen auf, und `nsgotest.Environment` setzt `CanSetWindowWorkspaces`.

Setzen Sie `desktop.WindowOptions.Parent` auf ein geöffnetes Fenster der App, um beide zu schließen, wenn das übergeordnete Fenster geschlossen wird. Auf Desktops bleibt das untergeordnete Fenster über seinem übergeordneten und folgt ihm, wenn es ausgeblendet oder minimiert wird; ein ausdrücklich ausgeblendetes untergeordnetes Fenster bleibt ausgeblendet, wenn das übergeordnete zurückkehrt. Unter macOS wird es außerdem über seinem übergeordneten Fenster zentriert, wenn `Frame` nicht gesetzt ist, und folgt ihm in den Vollbildmodus.

`WindowOptions.NoShadow` und `desktop.SetWindowShadow(cx, false)` entfernen auch den Schatten eines Windows-Fensters, dessen Titelleiste ausgeblendet ist und das seine eigene Fensterdekoration zeichnet; ein Fenster mit der Titelleiste des Systems behält seinen Rahmen und Schatten, ebenso ein Linux-Fenster, das sein Fenstermanager dekoriert, wo `NoShadow` nur den Schatten der eigenen Dekorationen von GTK entfernt.

## Titelleisten

Mit `desktop.TitleBarHidden` bieten Windows und Linux das Anwendungsmenü als Popup an, wenn Alt allein gedrückt und losgelassen wird, oder mit F10. Alt mit dem ersten Buchstaben oder der ersten Ziffer einer Beschriftung der obersten Ebene öffnet dieses Untermenü oder wählt diesen Befehl, in der Schrift der Beschriftung. App-Bindungen behalten ihre Tasten; Shift+F10 bleibt die Kontextmenütaste, und andere Alt-Kombinationen bleiben beim System. Escape schließt das Popup und stellt den Tastaturfokus wieder her.

## Fenster, die den Zeiger durchlassen

`desktop.SetWindowPointerEvents` lässt den Zeiger durch ein Fenster zu den Fenstern darunter durch, von jeder beliebigen App: `WindowPointerNone` überall, wie es ein Head-up-Display tut, und `WindowPointerPainted` überall dort, wo keine View etwas zeichnet oder den Zeiger hört, wie rund um ein Desktop-Haustier, das auf sich selbst dennoch Drücken, Ziehen und Rechtsklicks annimmt; die Titelleiste, die das System zeichnet, gilt als nicht gezeichnet. `WindowOptions.PointerEvents` und `PanelOptions.PointerEvents` öffnen ein Fenster auf diese Weise. Eine `Desktop.WindowDrag`-Region zieht auch innerhalb eines drückbaren Vorfahren; ein näheres drückbares oder bearbeitendes Steuerelement behält seine eigene Eingabe, anstatt das Fenster zu ziehen. Ein Fenster, das keinen Zeiger annimmt, hört kein Drücken, also gibt die App ihn über ein Tastenkürzel, ein Tray-Symbol oder ein anderes Fenster zurück. Code, den ein `Access` hält, benötigt `core.AccessOverlay`.

```go
desktop.OpenPanel(cx, desktop.PanelOptions{Width: 600, Height: 400, PointerEvents: desktop.WindowPointerPainted}, Pet)
```

Unter macOS und Windows kann ein Bild in einem gezeichneten Fenster `Image.HitTestAlpha` auf einen Wert über 0 und höchstens 1 setzen. Zum Beispiel nimmt 0.5 den Zeiger auf Bildpixeln an, die mindestens zur Hälfte deckend sind. Der Schwellenwert gilt auch für `OnPress` des Bildes. Ein View-Hintergrund oder -Rahmen gilt weiterhin als gezeichnet. Null verwendet die gesamte Bild-View, ebenso Bilder unter Linux.

In einem gezeichneten macOS-Fenster wendet `Video.HitTestAlpha` denselben Schwellenwert auf dekodierte Videoframes an. Es funktioniert mit ausgeschalteten `Controls` und einer nicht transformierten Videospur, etwa HEVC mit Alpha für ein Desktop-Haustier. Null, ein nicht verfügbarer Frame und die anderen Desktop-Hosts verwenden die Grenzen der Video-View.

## Panels

`desktop.OpenPanel` öffnet ein Panel, wie es ein solches Tastenkürzel oder ein Tray-Symbol zeigt: ein randloses Fenster über den anderen. Wie `desktop.OpenWindow`, `desktop.NewTray`, `mobile.OpenOverlay`, `audio.NewPlayer`, `audio.LoadSound` und `core.NewHolder` gehört es direkt zu dem `cx`, das Sie übergeben, und nicht zum Besitzer des laufenden Handlers, sodass das Übergeben des Scopes der App aus dem `OnPress` eines Buttons das Fenster, das Panel oder den Player am Leben hält, nachdem der Scope dieses Buttons endet; reaktive Primitive (`Effect`, `Cleanup`, `AfterFunc`, `OnKey`) gehören dagegen zum laufenden Besitzer, den `cx.Run` wechselt. Eine Popup-Karte zeichnet sich selbst auf einem Panel mit `Transparent`, das keinen eigenen Hintergrund, Rahmen oder Schatten hat, sodass die abgerundeten Ecken und der `BoxShadow` der Karte alles sind, was sichtbar ist, mit Platz für den Schatten innerhalb des Panels; `FitContent` passt die Größe des Panels an seinen Inhalt an, bis zu `Width` und `Height`, bevor es zum ersten Mal angezeigt wird und wenn sich der Inhalt ändert. `desktop.Transparent` sagt, ob das Panel jetzt nichts Eigenes zeichnet, wie bei einem transparenten Fenster, während `desktop.CanMakeWindowsTransparent` nur sagt, ob ein Fenster es sein könnte: Wo es false ist, etwa unter Linux ohne Compositor, geben Sie dem Inhalt einen Hintergrund.

Unter macOS verwendet ein Panel ohne `Transparent` eckige Ecken, wenn eine der beiden Abmessungen unter 24 Punkten liegt, und stellt bei normalen Größen seine abgerundeten Ecken wieder her.

```go
lookup := desktop.OpenPanel(cx, desktop.PanelOptions{Width: 380, Height: 520, Transparent: true, FitContent: true, HideOnBlur: true}, Card)
desktop.RegisterHotKey(cx, "alt+space", lookup.Toggle)
```

`PanelOptions.Dock` hält ein Panel über `Show`, `Focus`, `Toggle` und Größenänderungen des Inhalts hinweg zentriert an einer nutzbaren Kante eines Bildschirms. Setzen Sie `Edge` auf `core.PlaceTop`, `PlaceBottom`, `PlaceLeft` oder `PlaceRight`, `Display` auf eine `Env.Displays`-ID (leer für den primären Bildschirm) und `Margin` auf den Abstand von dieser Kante in Punkten. Ein angedocktes Panel kann `ShowAt` oder `MoveTo` nicht verwenden; `SetWindowFrame` ändert nur seine Größe. Ein Tray-Symbol zeigt es an seinem Andockplatz statt unter dem Symbol.

```go
panel := desktop.OpenPanel(cx, desktop.PanelOptions{
	Width: 320, Height: 80, NoActivate: true,
	Dock: desktop.PanelDock{Edge: core.PlaceBottom, Margin: 12},
}, Candidates)
panel.OnPlacementError(cx, func(err error) { /* offer another presentation */ })
panel.Show()
```

`desktop.CanDockPanels(cx)` meldet die Unterstützung für das Andocken getrennt von der freien Platzierung von Fenstern. macOS, Windows und X11 unterstützen es; Wayland benötigt die optionale Laufzeitbibliothek `libgtk4-layer-shell.so.0` und einen Compositor, der `zwlr_layer_shell_v1` implementiert. NSGo lädt diese Bibliothek vor GTK; ein einbettender Host, der Wayland bereits geladen hat, muss gtk4-layer-shell vor dem Start des Hosts vorladen. Eine fehlende Bibliothek, ein fehlendes Protokoll oder ein fehlender ausgewählter Bildschirm lässt das Panel verborgen und ruft `OnPlacementError` auf. Ein Wayland-Dock verwendet die oberste Ebene, ohne Arbeitsfläche zu reservieren: `NoActivate` lässt die Tastatur beim aktuellen Fenster, während ein Panel ohne diese Option exklusiven Tastaturfokus übernimmt, bis es verborgen wird. Gewöhnliche Wayland-Fenster behalten ihre übliche Platzierung durch den Compositor.

## Tray-Symbole

`desktop.NewTray` kann unter macOS, Windows und Linux mit `TrayOptions.View` ein lebendes Symbol zeichnen. Windows passt die transparente Darstellung der View an die Symbolgröße des Infobereichs an, und Linux zeichnet sie in den Symbolgrößen von StatusNotifierItem-Hosts wie KDE Plasma und der AppIndicator-Erweiterung von GNOME; beide aktualisieren sie, wenn sich die View ändert oder ein Bild fertig geladen ist. Verwenden Sie `TrayOptions.OnClick`, `Panel` und `Menu` für seine Aktionen.

`desktop.NewTray` zeigt unter macOS `TrayOptions.Title` neben seinem Bild oder seiner gezeichneten View. Für ein eigenes Popup lesen Sie `tray.ClickBounds()` innerhalb von `OnClick` oder `Menu` und übergeben das verfügbare Rechteck an `panel.ShowAt(bounds, core.PlaceBottom)`. Es verwendet dieselben Bildschirmpunkte wie `Env.Displays` und schließt den Titel ein. Die Grenzen sind vor dem ersten Klick, nach dem Entfernen, unter Linux und dann nicht verfügbar, wenn die Windows-Shell sie nicht liefern kann. Jeder Klick ersetzt die vorherigen Grenzen, sodass ein nicht verfügbares Ergebnis niemals ein altes Rechteck wiederverwendet. Das Setzen von `TrayOptions.Panel` behält stattdessen das eingebaute Umschalten per Klick bei.

## Globale Tastenkürzel

`desktop.RegisterHotKey` bindet ein globales Tastenkürzel, das wirkt, während eine beliebige App im Vordergrund ist, unter macOS, unter Linux und in einer Windows-App, die mit `nsgo.Run(App)` ausgeführt wird. Der `State` seines Handles sagt, ob das System es angenommen hat: `HotKeyPending`, bis es antwortet, dann `HotKeyRegistered`, `HotKeyTaken`, wenn eine andere Registrierung die Kombination hält, oder `HotKeyUnsupported` für eine Taste oder eine Plattform ohne globale Tastenkürzel, sodass ein Kürzel-Rekorder nach einer anderen Kombination fragen kann. Unter macOS gilt eine Kombination nur dann als belegt, wenn die App sie bereits hält oder eine andere App sie exklusiv registriert hat. Unter Wayland bittet der Compositor den Benutzer, das Tastenkürzel zu binden: Es ist registriert, sobald er das getan hat, und belegt, wenn er oder der Compositor es auslassen. In Tests lassen `nsgotest.HotKeyTaken` und `nsgotest.HotKeyUnsupported` Kombinationen entsprechend antworten.

```go
shortcut := desktop.RegisterHotKey(cx, "alt+space", launcher.Toggle)
warning := core.Text{ContentFunc: func() string {
	if shortcut.State() == desktop.HotKeyTaken {
		return "Another app uses Alt+Space"
	}
	return ""
}}
```

## Der Zeiger und die Leerlaufzeit

`desktop.CursorPoint(cx, func(p core.Point, available bool) { ... })` liest den Zeiger unter macOS, Windows und X11 auch außerhalb der Fenster der App. Es nimmt pro Aufruf eine Stichprobe. Der Punkt liegt in denselben Bildschirmkoordinaten wie `desktop.Monitors(cx)` und `Window.ShowAt`. Unter Wayland und auf anderen nicht unterstützten Zielen oder wenn dem Scope `core.AccessCursorPoint` fehlt, ist `available` false.

## Vollbild

`desktop.SetFullScreen(cx, true, displayID)` füllt unter macOS, Windows und Linux den Bildschirm, der durch `cx.Env().Displays()` benannt wird. Lassen Sie die ID weg, um den aktuellen Bildschirm des Fensters zu verwenden. Eine unbekannte ID lässt das Fenster, wo es ist. Das Wiederholen derselben Anfrage hat keine Wirkung. `desktop.SetFullScreen(cx, false)` verlässt den Vollbildmodus und stellt den vorherigen Rahmen des Fensters wieder her. Im Web wechseln Sie aus einem Press-Handler in den Vollbildmodus. Der Browser wählt den Bildschirm, und `cx.Env().FullScreen()` folgt dem Ein- und Austritt, einschließlich Esc.

## Bildschirme

`cx.Env().Display()` gibt die aktuelle `core.DisplayInfo` des Fensters zurück und aktualisiert Bindings, wenn das Fenster auf einen anderen Bildschirm wechselt. `cx.Env().Displays()` listet die Bildschirme auf, die die Plattform meldet. `RefreshRate` und `MaxRefreshRate` sind in Hz angegeben, mit null für eine nicht verfügbare Rate. iOS meldet das Maximum des Displays. HarmonyOS meldet den Bildschirm des Fensters, seine aktuelle Rate und seine höchste unterstützte Rate. Das Web meldet den aktuellen Bildschirm und kennzeichnet seine Messung über Frame-Callbacks mit `RefreshRateEstimated`. In Tests setzen Sie `Displays` und `DisplayID` über `nsgotest.Environment`.
