---
title: Il codice
description: Dove vive ogni parte di NSGo, e i documenti che spiegano perché.
group: Contribuire
order: 111
---

NSGo è un unico modulo Go. Le app importano i suoi package dall'alto; il backend di ogni piattaforma sta in basso e trasforma le modifiche in viste native.

## Package

| Package | Cosa contiene |
| --- | --- |
| `nsgo` (la radice) | `nsgo.Run` e `nsgo.NewView` |
| `core` | L'API dell'app: elementi, stili, segnali e servizi; layout e testo |
| `base` | Componenti senza stile |
| `ui` | I componenti di `base` con un aspetto |
| `mobile`, `desktop` | Ciò che hanno solo i telefoni o solo i desktop |
| `nsgotest` | Test che agiscono come un utente |
| `internal/engine`, `internal/driver`, `internal/layout` | Il motore, il protocollo di montaggio e il layout |
| `internal/platform/<target>` | Il backend di un target |
| `cmd/nsgo` | Lo strumento `nsgo` |
| `examples/` | La galleria e altre app |

I package importano solo verso il basso; `internal/moduletest/layering_test.go` lo verifica.

## Documenti di design

[ARCHITECTURE.md](https://github.com/nsgo-dev/nsgo/blob/main/ARCHITECTURE.md) descrive package, thread e flusso dei dati, ed elenca gli argomenti in `docs/architecture/`. Leggi prima l'argomento di ciò che modifichi.

[AGENTS.md](https://github.com/nsgo-dev/nsgo/blob/main/AGENTS.md) contiene le regole che segue ogni modifica. Le principali:

- Ogni API ha una sola casa: `core`, `base`, `ui`, `mobile` o `desktop`.
- `base` non ha aspetto; un componente `ui` è la sua forma `base` con un aspetto.
- In `core` e `base` nulla cambia da sé in base al dispositivo.
- Viste native, uguali su ogni piattaforma: ciò che ha una, le altre lo imitano.
- Niente C scritto a mano, e solo macOS, Xcode e Go per compilare.

Ciò che manca è nella [roadmap](https://github.com/nsgo-dev/nsgo/blob/main/docs/roadmap.md).
