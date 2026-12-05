---
title: Widgets
description: Die Views der App auf dem Home-Bildschirm, dem Sperrbildschirm, dem Mac-Schreibtisch und dem Android-Launcher zeigen.
group: Plattformfunktionen
order: 74
---

Widgets zeigen einen Blick auf die App, ob sie läuft oder nicht, auf iPhone, iPad, Mac und Android.

## Eine Widget-Art

Deklariere jede Art in `nsgo.yaml`:

```yaml
widgets:
  - kind: counter
    name: Counter                 # shown in the system's gallery of widgets
    description: Shows the count.
    families: [small, medium, circular]  # also large, extra_large, rectangular and inline
# apple: { app_group: group.dev.example.hello }  # the shared App Group, group.<id> by default
```

`build` kompiliert die Apple-Widget-Erweiterung mit dem Swift-Compiler von Xcode; Android zeichnet denselben Inhalt als App Widgets. `name` und `description` können Katalogschlüssel sein, um sie zu übersetzen.

Ein Mac-App-Store-Build braucht `apple.app_group` und die Profile `sign.macos_profile` und `sign.widgets_profile` ([Stores](building/stores.md)).

## Eine Zeitleiste

`widget.Update` legt fest, was eine Art zeigt, als Einträge, zwischen denen das System zu ihren Daten wechselt, ohne die App:

```go
err := widget.Update("counter", widget.Entry{
	View: widget.Column{Style: widget.Style{Gap: 4}, Children: []widget.View{
		widget.Text{Content: "Count", Style: widget.Style{TextStyle: widget.Caption, Color: widget.Secondary}},
		widget.Text{Content: strconv.Itoa(n), Style: widget.Style{FontSize: 44, FontWeight: core.FontWeightBold}},
	}},
})
```

- Ein `Date` mit Nullwert bedeutet jetzt.
- `Entry.Families` gibt einer Familie eine eigene View; `Entry.URL` öffnet die App beim Tippen.
- Im Hintergrund erlaubt iOS einige Dutzend Updates pro Tag.
- `widget.Available` sagt, ob Widgets funktionieren; es kann vor `nsgo.Run` laufen.

## Views

Widget-Views ordnen sich wie in SwiftUI an: `Text`, `Symbol`, `Image`, `Column`, `Row`, `Stack`, `Spacer`, `Divider`, `Rectangle`, `Progress`, `Gauge` und `Date`, dessen Formate `Timer` und `Relative` von selbst zählen:

```go
widget.Entry{
	View: widget.Column{Style: widget.Style{Gap: 4}, Children: []widget.View{
		widget.Text{Content: "Next hour in", Style: widget.Style{TextStyle: widget.Caption, Color: widget.Secondary}},
		widget.Date{Time: hour, Format: widget.Timer, Style: widget.Style{TextStyle: widget.Title2, FontVariant: core.FontTabularNums}},
		widget.Progress{Value: 0.4, Style: widget.Style{Color: widget.Accent}},
	}},
}
```

`widget.Primary`, `Secondary` und `Accent` folgen dem Erscheinungsbild.

## Buttons

`widget.Button` führt `widget.OnAction` aus, ohne die App zu öffnen, auf iOS 17 und macOS 14 und neuer. Registriere den Handler in `main`, vor `nsgo.Run`, und rufe `widget.Update` auf, bevor er zurückkehrt:

```go
widget.Button{Action: "refresh", Children: []widget.View{
    widget.Text{Content: "Refresh"},
}}
```

## Android

Der Launcher wählt eine Familie nach der Größe des Widgets. Links öffnen die App über ein Schema in `url_schemes`. Künftige Einträge können im Hintergrund verspätet ankommen. Nutze `Image` für Grafiken, da nur gängige Symbole gezeichnet werden. Eingebettete Hosts bekommen keine Widgets.
