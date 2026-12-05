---
title: Copiare componenti
description: Copia componenti come chat e file-picker nella tua app con nsgo add, e tienili aggiornati.
group: Componenti
order: 53
---

Quando devi modificare un componente invece di configurarlo, copialo nella tua app. La copia diventa allora codice Go tuo.

## Copiarne uno

```sh
nsgo add -list chat                              # find chat in NSGo's built-in index
nsgo add chat                                    # copy ui/chat into components/chat
nsgo add file-picker                             # copy ui/filepicker into components/filepicker
nsgo add -dir internal/components/chat chat      # place chat at another path in the module
nsgo add -tests=false file-picker                # omit _test.go files and testdata/
nsgo add -dry-run -diff chat                     # preview the plan and every copied file
```

I componenti copiabili di NSGo sono `chat`, `code-editor`, `commit-graph`, `diff-view`, `file-picker`, `flow-diagram`, `rich-editor` e `terminal`. Qualsiasi modulo può dichiarare i propri in `nsgo-module.yaml`; copiali con `nsgo add <module>#<component>`.

Le copie vanno in `components/<package>` accanto a `nsgo.yaml`. Cambia la cartella in `nsgo.yaml`:

```yaml
components:
  dir: ui/components
```

`nsgo add` mostra il suo piano prima di scrivere. Verifica il download, rifiuta il codice rischioso, riscrive gli import sul percorso della copia, genera le sue traduzioni e aggiunge a `go.mod` ciò che le serve.

## Vedere cosa hai cambiato

```sh
nsgo diff                              # list each copy, its version, and edited/unedited status
nsgo diff chat                         # unified diff of local edits against the recorded version
nsgo diff components/chat              # target a copy by directory path
nsgo diff chat@v0.5.0                  # unified diff from the recorded version to v0.5.0
nsgo diff chat@upgrade                 # unified diff from the recorded version to the newest release
nsgo diff -stat chat                   # changed lines per file (also lists modified files for Apache-2.0 §4(b))
nsgo diff -exit-code chat              # exit with status 1 when there are differences
```

Ogni copia contiene un `nsgo-copy.yaml` che registra da dove viene, con cui confronta `nsgo diff`.

## Aggiornare una copia

```sh
nsgo add chat@v0.5.0                  # update by component name from nsgo-copy.yaml
nsgo add chat@upgrade                 # update to the newest release
nsgo add chat@v0.4.0                  # downgrade to an earlier version
nsgo add components/chat@v0.5.0       # disambiguate by directory when two copies share a name
nsgo add -dry-run chat@v0.5.0         # preview per-file actions without writing
```

`nsgo add` mantiene le tue modifiche: i file cambiati solo dall'autore vengono aggiornati, quelli cambiati solo da te restano. Quando avete cambiato entrambi un file, si ferma senza scrivere; riporta le tue modifiche a mano:

1. `nsgo diff chat > chat.patch` salva le tue modifiche.
2. Annulla le tue modifiche al file in conflitto.
3. `nsgo add chat@v0.5.0` prende la nuova versione.
4. Applica di nuovo `chat.patch`, poi esegui `nsgo diff chat` e `nsgo check`.

## Quando NSGo cambia

Una copia può smettere di compilare dopo che NSGo cambia la sua API. `nsgo add` avvisa prima di un aggiornamento che romperebbe una copia. `nsgo check` avvisa quando la versione di una copia differisce da quella richiesta in `go.mod`, e nomina la copia quando non compila, con i comandi per aggiornarla.

## Licenze

I file di licenza viaggiano con la copia, e `nsgo build` elenca la copia in `THIRD_PARTY_NOTICES.txt`. Per i componenti Apache-2.0 come `chat`, segnala i file che modifichi; `nsgo diff -stat` li elenca.
