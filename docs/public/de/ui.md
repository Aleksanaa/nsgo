---
title: Komponentenreferenz
description: Die meistgenutzten Komponenten, ihre Varianten, Zustände und Barrierefreiheit.
group: Komponenten
order: 40
---

Das sind die Komponenten von `ui`: gestylt, mit Theme und barrierefrei. Jede Seite beginnt mit dem kürzesten Beispiel. Die [Galerie](https://nsgo.dev/gallery/) zeigt jede Komponente im Browser.

## An Geräte und Fenster anpassen

Komponenten haben auf jedem Gerät dieselbe Größe, Form und Optik. `ui.SetAdapt` an der Wurzel passt sie an, jede Art für sich:

```go
func Root(cx *core.Scope) core.Node {
	ui.SetAdapt(cx, ui.Adapt{Touch: ui.TouchAuto, Compact: ui.CompactAuto, System: ui.SystemAuto})
	// ...
}
```

- `Touch` lässt Buttons, die Auslöser von Menüs und Popovers und die Felder von Pickern Tipps auf 44 Punkten annehmen, ohne zu wachsen, und macht Formularzeilen mindestens 48 Punkte hoch. `ui.TouchAuto` wendet es auf Touchscreens an, auch im Browser eines Smartphones.
- `Compact` öffnet Dialoge, Menüs und Picker als Sheets von unten. `ui.CompactAuto` wendet es an, solange das Fenster schmaler als 600 Punkte ist.
- `System` zeigt den eigenen Schalter der Plattform. `ui.SystemAuto` wendet es auf macOS und iOS an; `ui.SystemOn` nimmt Android hinzu.
- Jede Art ist aus, bis sie gesetzt wird; `ui.TouchOn` und `ui.CompactOn` wenden sie auf jedem Gerät an. Ein tieferes `SetAdapt` gilt für seinen Teilbaum; um eine Art zu ändern, ändert man `ui.AdaptOf(cx)`.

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
