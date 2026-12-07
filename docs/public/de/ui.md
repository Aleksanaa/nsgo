---
title: Komponentenreferenz
description: Die meistgenutzten Komponenten, ihre Varianten, Zustände und Barrierefreiheit.
group: Komponenten
order: 40
---

Das sind die Komponenten von `ui`: gestylt, mit Theme und barrierefrei. Jede Seite beginnt mit dem kürzesten Beispiel. Die [Galerie](https://nsgo.dev/gallery/) zeigt jede Komponente im Browser.

## Touch-Größen und -Formen

Komponenten haben auf jedem Gerät dieselbe Größe und Form. `ui.SetAdapt` an der Wurzel gibt Touch-Geräten größere Bedienelemente und Sheets:

```go
func Root(cx *core.Scope) core.Node {
	ui.SetAdapt(cx, ui.AdaptAuto)
	// ...
}
```

- `ui.AdaptNone`, der Standard, behält überall die Desktop-Form; `ui.AdaptAuto` nimmt die Touch-Form auf Smartphones und Tablets, auch im Browser; `ui.AdaptTouch` auf jedem Gerät.
- Die Touch-Form macht Buttons 40, 44 und 48 Punkte hoch, Felder so hoch wie einen Standard-Button und Formularzeilen mindestens 48 Punkte hoch, und öffnet Dialoge, Menüs und Picker als Sheets von unten.
- Ein tieferes `SetAdapt` gilt für seinen eigenen Teilbaum.

## Aktionen

- [Button](ui/button.md): Buttons, Icon-Buttons und Links.

## Text und Eingabe

- [Text](ui/text.md): Absätze, Spans und Links.
- [Input](ui/input.md): Textfelder.
- [Checkbox](ui/checkbox.md), [Switch](ui/switch.md), [Select](ui/select.md) und [Slider](ui/slider.md).

## Sammlungen

- [List](ui/list.md): beliebig viele Zeilen, mit Auswahl.
- [Scroll](ui/scroll.md): Scroll-Views mit Paging, Einrasten, Zoom und Aktualisieren.

## Navigation

- [Tabs](ui/tabs.md): Tab-Listen, segmentierte Steuerelemente und die System-Tab-Leiste.

## Überlagerungen

- [Dialog](ui/dialog.md): Modale, Sheets und Hinweise.
- [Menu](ui/menu.md): Menüs und Kontextmenüs.

## Toasts

`ui.Toaster` zeigt kurze Meldungen, die von selbst verschwinden. `Limit` reiht sie ein, `ToastContent.Action` fügt einen Button hinzu, und `Toasts.Style` gestaltet alle neu.

## Mehr in der Galerie

Tabellen, Diagramme, ein Code-Editor, Rich Text, ein Terminal, ein Dock, eine Befehlspalette sowie Farb-, Datums- und Emoji-Auswahl.

Einige größere Komponenten lassen sich zum Bearbeiten in deine App kopieren: Chat, Code-Editor, Commit-Graph, Diff-Ansicht, Dateiauswahl, Flussdiagramm, Rich-Editor und Terminal. Siehe [Komponenten kopieren](copying-components.md).
