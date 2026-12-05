---
title: Librerie
description: Aggiungi e rimuovi librerie Go con nsgo add e nsgo remove.
group: Strumenti
order: 57
---

## Aggiungere librerie

`nsgo add` è un `go get` che mostra prima il suo piano:

```sh
nsgo add -list                           # list libraries and components in NSGo's built-in index
nsgo add -list icons flags               # filter case-insensitively by words across name, description and tags
nsgo add media                           # resolve a short name in NSGo's built-in index
nsgo add github.com/acme/chart           # its newest release, unless go.mod has it already
nsgo add github.com/acme/chart@v1.3.0    # this version, even one below go.mod's
nsgo add -dry-run github.com/acme/chart  # print the plan and write nothing
```

Il piano mostra versione, proprietario e licenze di ogni modulo, le sue librerie native e le righe che riceverebbero `go.mod` e `go.sum`:

```text
github.com/acme/chart
  module     github.com/acme/chart v1.3.0, published 2026-11-20
  owner      github.com/acme, the first module from it in go.mod
  licenses   github.com/acme/chart: MIT
             example.com/units: MIT
  next       import "github.com/acme/chart"

example.com/hello
  go.mod     + require github.com/acme/chart v1.3.0 // indirect
             + require example.com/units v1.0.0 // indirect
             ~ require github.com/nsgo-dev/nsgo v0.4.0 => v0.4.2, a release
  go.sum     + 6 lines
  tools      go tool nsgo then runs v0.4.2, and so does an installed nsgo here
Apply these changes? [y/N]
```

- Chiede prima di scrivere; `-y` applica senza chiedere.
- I nomi brevi, come `media`, vengono dall'indice integrato di NSGo.
- Rifiuta una libreria la cui licenza viola la politica `licenses` dell'app, una che richiede un Go più recente, e lo spostamento di NSGo fuori dalle versioni rilasciate.
- Se interrotto, non scrive nulla.

### Registri personalizzati

Indica le librerie del tuo team in `nsgo.yaml`:

```yaml
registries:
  "@acme": https://nsgo.acme.example/registry.yaml
  "@team": tools/registry.yaml
```

```sh
nsgo add @acme/chart                 # resolve chart in @acme; bare names never check custom registries
nsgo add @acme/chart@v1.3.0          # pin a specific version
nsgo add -list                       # list NSGo's index and every configured registry's items (with their @prefix)
nsgo add -list @acme charts          # filter one registry by words across name, description and tags
```

Un registro è un file YAML di `items`, ognuno con `name`, `module`, `description` e `license`. Quelli remoti vengono messi in cache per l'uso offline.

## Rimuovere librerie

Quando nulla importa più una libreria, rimuovila:

```sh
nsgo remove media                           # resolve a bare name in NSGo's built-in index
nsgo remove @acme/chart                     # resolve a name in a configured custom registry
nsgo remove github.com/acme/chart           # show what go mod tidy drops and ask before writing
nsgo remove -dry-run github.com/acme/chart  # print the plan and write nothing
nsgo remove -y github.com/acme/chart        # apply without asking
```

Mostra in anteprima `go mod tidy` e rifiuta finché un package importa ancora la libreria.

## Librerie dai pacchetti Go

Le app si compilano senza cgo. Una libreria che ha bisogno di una libreria nativa la fornisce precompilata tramite `nsgo-natives.yaml`, e NSGo la copia, la firma e la impacchetta senza passaggi per l'autore dell'app ([Librerie native](native-libraries.md)).
