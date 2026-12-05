---
title: Écrire des composants
description: Créer des composants que d'autres mettent dans leurs applications, comme sont faits base et ui de NSGo.
group: Écrire des composants
order: 100
---

Ces pages s'adressent aux auteurs de bibliothèques de composants, de systèmes de design ou d'une vue complexe que les applications importent comme package Go. Lisez d'abord [Composants et état](../components.md) et [Styles et thèmes](../styles.md).

## Un composant

Un composant est un type avec une méthode `Render`. Faites de la valeur zéro de chaque champ le cas habituel, car les applications laissent des champs vides :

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

Une application l'utilise comme tout élément : `chips.Chip{Text: "New"}`.

## Comportement et apparence

NSGo garde chaque contrôle en deux couches, et une bibliothèque le peut aussi :

- Un composant **sans style** gère les appuis, le clavier, le focus et l'accessibilité, et prend de l'application le style de chaque partie, comme `base.Switch` ([Parties et états](parts.md)).
- Un composant **stylé** l'enveloppe et ne fait que choisir des styles du thème, comme `ui.Switch` ([Apparences et thèmes](looks.md)).

Un composant sans comportement, comme un badge, peut n'exister que stylé.

## Un package

- Un composant par fichier, nommé d'après lui (`chip.go`).
- Un composant complexe a son propre package, dont l'API omet son nom, comme `dock.Area` dans `base/dock`.
- Les mots vont dans le `locales/` du package ([Mots, tests et publication](shipping.md)).
- Ne changez rien selon l'appareil de vous-même : une taille pour téléphone est un champ que fixe l'application.
