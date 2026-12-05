---
title: Komponenten kopieren
description: Komponenten wie chat und file-picker mit nsgo add in deine App kopieren und aktuell halten.
group: Komponenten
order: 53
---

Wenn du eine Komponente ändern statt konfigurieren musst, kopiere sie in deine App. Die Kopie ist dann dein eigener Go-Code.

## Eine kopieren

```sh
nsgo add -list chat                              # find chat in NSGo's built-in index
nsgo add chat                                    # copy ui/chat into components/chat
nsgo add file-picker                             # copy ui/filepicker into components/filepicker
nsgo add -dir internal/components/chat chat      # place chat at another path in the module
nsgo add -tests=false file-picker                # omit _test.go files and testdata/
nsgo add -dry-run -diff chat                     # preview the plan and every copied file
```

Die kopierbaren Komponenten von NSGo sind `chat`, `code-editor`, `commit-graph`, `diff-view`, `file-picker`, `flow-diagram`, `rich-editor` und `terminal`. Jedes Modul kann eigene in `nsgo-module.yaml` deklarieren; kopiere sie mit `nsgo add <module>#<component>`.

Kopien landen in `components/<package>` neben `nsgo.yaml`. Ändere den Ordner in `nsgo.yaml`:

```yaml
components:
  dir: ui/components
```

`nsgo add` zeigt seinen Plan vor dem Schreiben. Es prüft den Download, lehnt riskanten Code ab, schreibt Imports auf den Pfad der Kopie um, erzeugt ihre Übersetzungen und fügt `go.mod` hinzu, was sie braucht.

## Sehen, was du geändert hast

```sh
nsgo diff                              # list each copy, its version, and edited/unedited status
nsgo diff chat                         # unified diff of local edits against the recorded version
nsgo diff components/chat              # target a copy by directory path
nsgo diff chat@v0.5.0                  # unified diff from the recorded version to v0.5.0
nsgo diff chat@upgrade                 # unified diff from the recorded version to the newest release
nsgo diff -stat chat                   # changed lines per file (also lists modified files for Apache-2.0 §4(b))
nsgo diff -exit-code chat              # exit with status 1 when there are differences
```

Jede Kopie enthält eine `nsgo-copy.yaml`, die ihre Herkunft festhält, mit der `nsgo diff` vergleicht.

## Eine Kopie aktualisieren

```sh
nsgo add chat@v0.5.0                  # update by component name from nsgo-copy.yaml
nsgo add chat@upgrade                 # update to the newest release
nsgo add chat@v0.4.0                  # downgrade to an earlier version
nsgo add components/chat@v0.5.0       # disambiguate by directory when two copies share a name
nsgo add -dry-run chat@v0.5.0         # preview per-file actions without writing
```

`nsgo add` behält deine Änderungen: Dateien, die nur der Autor geändert hat, werden aktualisiert, Dateien, die nur du geändert hast, bleiben. Habt ihr beide eine Datei geändert, stoppt es ohne zu schreiben; übertrage deine Änderungen von Hand:

1. `nsgo diff chat > chat.patch` sichert deine Änderungen.
2. Mache deine Änderungen an der Konfliktdatei rückgängig.
3. `nsgo add chat@v0.5.0` übernimmt die neue Version.
4. Wende `chat.patch` wieder an, dann führe `nsgo diff chat` und `nsgo check` aus.

## Wenn NSGo sich ändert

Eine Kopie kann nach einer API-Änderung von NSGo nicht mehr kompilieren. `nsgo add` warnt vor einem Upgrade, das eine Kopie brechen würde. `nsgo check` warnt, wenn die Version einer Kopie von der in `go.mod` verlangten abweicht, und nennt die Kopie, wenn sie nicht baut, mit den Befehlen zum Aktualisieren.

## Lizenzen

Lizenzdateien reisen mit der Kopie, und `nsgo build` listet die Kopie in `THIRD_PARTY_NOTICES.txt`. Bei Apache-2.0-Komponenten wie `chat` kennzeichne die Dateien, die du änderst; `nsgo diff -stat` listet sie.
