---
title: Estensioni e plugin
description: Aggiungi comandi a nsgo, partecipa alle sue build con i plugin ed esegui il nsgo che un modulo fissa.
group: Strumenti
order: 60
---

## Estensioni

`nsgo X` esegue un'estensione quando `X` non è un comando integrato, come fanno git e cargo:

1. Uno strumento chiamato `X` o `nsgo-X` nel `go.mod` del modulo, alla versione richiesta.
2. Altrimenti un programma `nsgo-X` nel `PATH`.

Una libreria ne distribuisce una come package main Go con il nome del comando. Le app la aggiungono con `go get -tool example.com/maps/cmd/maps@latest`, poi eseguono `nsgo maps`. `nsgo help` elenca le estensioni trovate.

## Plugin

Un plugin partecipa a `nsgo build`, `dev`, `check` e `test`: può aggiungere file alle build, ricaricare i propri file e aggiungere verifiche e test. [NSGo TSX](https://github.com/nsgo-dev/nsgo-tsx) è uno di questi. Aggiungilo al modulo e abilitalo in `nsgo.yaml`:

```sh
go get -tool github.com/nsgo-dev/nsgo-tsx/cmd/nsgo-tsx
```

```yaml
plugins:
  github.com/nsgo-dev/nsgo-tsx/cmd/nsgo-tsx:
    limits: default
```

`-plugin tsx.limits=default` imposta un'opzione per un'esecuzione. Scrivi un plugin con il package `toolplugin`, il cui `Handle` risponde alle richieste JSON di `nsgo`.

## Il nsgo del modulo

`go.mod` fissa il NSGo del progetto. Dentro il progetto, un `nsgo` installato di un'altra versione esegue quello fissato, così tutti compilano allo stesso modo. `nsgo version` dice quale è stato eseguito. `NSGO_NO_DELEGATE=1` esegue invece quello installato.
