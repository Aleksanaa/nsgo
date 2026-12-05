---
title: Scrivere componenti
description: Crea componenti che altri mettono nelle loro app, come sono fatti base e ui di NSGo.
group: Scrivere componenti
order: 100
---

Queste pagine sono per chi scrive librerie di componenti, design system o una vista complessa che le app importano come package Go. Leggi prima [Componenti e stato](../components.md) e [Stili e temi](../styles.md).

## Un componente

Un componente è un tipo con un metodo `Render`. Fai del valore zero di ogni campo il caso comune, perché le app lasciano campi non impostati:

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

Un'app lo usa come qualsiasi elemento: `chips.Chip{Text: "New"}`.

## Comportamento e aspetto

NSGo tiene ogni controllo su due livelli, e una libreria può fare lo stesso:

- Un componente **senza stile** gestisce pressioni, tastiera, focus e accessibilità, e prende dall'app lo stile di ogni parte, come `base.Switch` ([Parti e stati](parts.md)).
- Un componente **stilizzato** lo avvolge e sceglie solo stili dal tema, come `ui.Switch` ([Aspetti e temi](looks.md)).

Un componente senza comportamento, come un badge, può esistere solo stilizzato.

## Un package

- Un componente per file, con il suo nome (`chip.go`).
- Un componente complesso ha il proprio package, la cui API omette il suo nome, come `dock.Area` in `base/dock`.
- Le parole vanno nella cartella `locales/` del package ([Parole, test e pubblicazione](shipping.md)).
- Non cambiare nulla da te in base al dispositivo: una dimensione per i telefoni è un campo che imposta l'app.
