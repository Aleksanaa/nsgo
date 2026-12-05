---
title: Le code
description: Où vit chaque partie de NSGo, et les documents qui expliquent pourquoi.
group: Contribuer
order: 111
---

NSGo est un seul module Go. Les applications importent ses packages par le haut ; le backend de chaque plateforme est en bas et transforme les changements en vues natives.

## Packages

| Package | Ce qu'il contient |
| --- | --- |
| `nsgo` (la racine) | `nsgo.Run` et `nsgo.NewView` |
| `core` | L'API de l'application : éléments, styles, signaux et services ; mise en page et texte |
| `base` | Les composants sans style |
| `ui` | Les composants de `base` avec une apparence |
| `mobile`, `desktop` | Ce que seuls les téléphones ou les ordinateurs ont |
| `nsgotest` | Des tests qui agissent comme un utilisateur |
| `internal/engine`, `internal/driver`, `internal/layout` | Le moteur, le protocole de montage et la mise en page |
| `internal/platform/<target>` | Le backend d'une cible |
| `cmd/nsgo` | L'outil `nsgo` |
| `examples/` | La galerie et d'autres applications |

Les packages n'importent que vers le bas ; `internal/moduletest/layering_test.go` le vérifie.

## Documents de conception

[ARCHITECTURE.md](https://github.com/nsgo-dev/nsgo/blob/main/ARCHITECTURE.md) décrit les packages, les threads et le flux de données, et liste les sujets de `docs/architecture/`. Lisez d'abord le sujet de ce que vous changez.

[AGENTS.md](https://github.com/nsgo-dev/nsgo/blob/main/AGENTS.md) contient les règles que suit chaque changement. Les principales :

- Chaque API a un seul foyer : `core`, `base`, `ui`, `mobile` ou `desktop`.
- `base` n'a pas d'apparence ; un composant `ui` est sa forme `base` avec une apparence.
- Rien ne change de soi-même selon l'appareil dans `core` ou `base`.
- Des vues natives, identiques sur chaque plateforme : ce qu'une plateforme a, les autres l'imitent.
- Pas de C écrit à la main, et seulement macOS, Xcode et Go pour compiler.

Ce qui manque est dans la [feuille de route](https://github.com/nsgo-dev/nsgo/blob/main/docs/roadmap.md).
