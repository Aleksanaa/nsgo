---
title: App-Adressen
description: Die Adresse einer Web-App über den Browserverlauf lesen und aktualisieren.
group: Kernkonzepte
order: 34
---

## Die Adresse lesen und setzen

`cx.AppURL()` liest die Adresse der App, etwa `/films/42`. Im Web ist es die URL der Seite, sodass ein Neuladen oder ein geteilter Link dieselbe Ansicht öffnen kann. Die App entscheidet, welche Ansicht eine Adresse zeigt.

```go
func Root(cx *core.Scope) core.Node {
    return core.View{Children: []core.Node{
        core.Text{ContentFunc: cx.AppURL},
        base.Button{Label: "Open film", OnPress: func(core.PressEvent) {
            if err := cx.SetAppURL("/films/42", core.AppURLOptions{
                History: core.HistoryPush,
            }); err != nil {
                // Show the error in the app's usual way.
            }
        }},
    }}
}
```

- `SetAppURL` ersetzt den aktuellen Browser-Eintrag; `HistoryPush` fügt einen hinzu.
- `cx.OnAppURLChange` hört Zurück, Vor und Änderungen an der Adresse.
- Der Zurück-Button des Browsers schließt weiterhin Modale und nimmt Seiten vom Stapel.

Auf anderen Plattformen hält `AppURL` den letzten Link, mit dem die App geöffnet wurde.

## Deep Links ausliefern

Für Pfade wie `/films/42` gib an, wo die App bereitgestellt ist, und lass den Server App-Routen mit `index.html` beantworten:

```yaml
web:
  base: /        # /my-app/ when deployed below that directory
```
