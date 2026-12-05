---
title: Komponenten schreiben
description: Komponenten bauen, die andere in ihre Apps setzen, so wie base und ui von NSGo gebaut sind.
group: Komponenten schreiben
order: 100
---

Diese Seiten richten sich an Autoren von Komponentenbibliotheken, Designsystemen oder einer komplexen View, die Apps als Go-Paket importieren. Lies zuerst [Komponenten und Zustand](../components.md) und [Stile und Themes](../styles.md).

## Eine Komponente

Eine Komponente ist ein Typ mit einer `Render`-Methode. Mache den Nullwert jedes Felds zum üblichen Fall, da Apps Felder ungesetzt lassen:

```go
package chips

import "github.com/nsgo-dev/nsgo/core"

// Chip is a short label in a pill.
type Chip struct {
	Text string
}

// Render implements core.Node.
func (c Chip) Render(*core.Scope) core.Node {
	return core.View{Class: "self-start rounded-full px-3 py-1", Children: []core.Node{
		core.Text{Content: c.Text, Class: "text-sm"},
	}}
}
```

Eine App nutzt sie wie jedes Element: `chips.Chip{Text: "New"}`.

## Verhalten und Aussehen

NSGo hält jedes Steuerelement in zwei Schichten, und eine Bibliothek kann das auch:

- Eine **ungestylte** Komponente besitzt Drücke, Tastatur, Fokus und Barrierefreiheit und nimmt den Stil jedes Teils von der App, wie `base.Switch` ([Teile und Zustände](parts.md)).
- Eine **gestylte** Komponente umschließt sie und wählt nur Stile aus dem Theme, wie `ui.Switch` ([Aussehen und Themes](looks.md)).

Eine Komponente ohne Verhalten, etwa ein Badge, kann allein gestylt existieren.

## Ein Paket

- Eine Komponente pro Datei, nach ihr benannt (`chip.go`).
- Eine komplexe Komponente bekommt ein eigenes Paket, dessen API ihren Namen weglässt, wie `dock.Area` in `base/dock`.
- Wörter gehören in das `locales/` des Pakets ([Wörter, Tests und Veröffentlichung](shipping.md)).
- Ändere nichts von dir aus nach Gerät: Eine Größe für Telefone ist ein Feld, das die App setzt.
