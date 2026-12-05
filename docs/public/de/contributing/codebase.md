---
title: Die Codebasis
description: Wo jeder Teil von NSGo liegt und welche Dokumente erklären, warum.
group: Mitwirken
order: 111
---

NSGo ist ein Go-Modul. Apps importieren seine Pakete von oben; das Backend jeder Plattform sitzt unten und macht aus Änderungen native Views.

## Pakete

| Paket | Was es enthält |
| --- | --- |
| `nsgo` (die Wurzel) | `nsgo.Run` und `nsgo.NewView` |
| `core` | Die API der App: Elemente, Stile, Signale und Dienste; Layout und Text |
| `base` | Ungestylte Komponenten |
| `ui` | Die Komponenten von `base` mit Aussehen |
| `mobile`, `desktop` | Was nur Telefone oder nur Desktops haben |
| `nsgotest` | Tests, die wie ein Nutzer handeln |
| `internal/engine`, `internal/driver`, `internal/layout` | Die Engine, das Mount-Protokoll und das Layout |
| `internal/platform/<target>` | Das Backend eines Ziels |
| `cmd/nsgo` | Das Werkzeug `nsgo` |
| `examples/` | Die Galerie und andere Apps |

Pakete importieren nur nach unten; `internal/moduletest/layering_test.go` prüft das.

## Design-Dokumente

[ARCHITECTURE.md](https://github.com/nsgo-dev/nsgo/blob/main/ARCHITECTURE.md) beschreibt Pakete, Threads und Datenfluss und listet die Themen in `docs/architecture/`. Lies zuerst das Thema dessen, was du änderst.

[AGENTS.md](https://github.com/nsgo-dev/nsgo/blob/main/AGENTS.md) enthält die Regeln, denen jede Änderung folgt. Die wichtigsten:

- Jede API hat ein Zuhause: `core`, `base`, `ui`, `mobile` oder `desktop`.
- `base` hat kein Aussehen; eine `ui`-Komponente ist ihre `base`-Form mit Aussehen.
- In `core` und `base` ändert sich nichts von selbst nach Gerät.
- Native Views, gleich auf jeder Plattform: Was eine hat, ahmen die anderen nach.
- Kein handgeschriebenes C, und nur macOS, Xcode und Go zum Bauen.

Was fehlt, steht in der [Roadmap](https://github.com/nsgo-dev/nsgo/blob/main/docs/roadmap.md).
