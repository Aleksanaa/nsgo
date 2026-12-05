---
title: Erweiterungen und Plugins
description: nsgo um Befehle erweitern, sich mit Plugins in seine Builds einklinken und das nsgo ausführen, das ein Modul festlegt.
group: Toolchain
order: 60
---

## Erweiterungen

`nsgo X` führt eine Erweiterung aus, wenn `X` kein eingebauter Befehl ist, wie bei git und cargo:

1. Ein Tool namens `X` oder `nsgo-X` im `go.mod` des Moduls, in der verlangten Version.
2. Sonst ein Programm `nsgo-X` im `PATH`.

Eine Bibliothek liefert eine als Go-main-Paket, benannt nach dem Befehl. Apps fügen sie mit `go get -tool example.com/maps/cmd/maps@latest` hinzu und führen dann `nsgo maps` aus. `nsgo help` listet die gefundenen Erweiterungen.

## Plugins

Ein Plugin klinkt sich in `nsgo build`, `dev`, `check` und `test` ein: Es kann Builds Dateien hinzufügen, eigene Dateien neu laden und Prüfungen und Tests ergänzen. [NSGo TSX](https://github.com/nsgo-dev/nsgo-tsx) ist eines. Füge es dem Modul hinzu und aktiviere es in `nsgo.yaml`:

```sh
go get -tool github.com/nsgo-dev/nsgo-tsx/cmd/nsgo-tsx
```

```yaml
plugins:
  github.com/nsgo-dev/nsgo-tsx/cmd/nsgo-tsx:
    limits: default
```

`-plugin tsx.limits=default` setzt eine Einstellung für einen Lauf. Schreibe ein Plugin mit dem Paket `toolplugin`, dessen `Handle` die JSON-Anfragen von `nsgo` beantwortet.

## Das nsgo des Moduls

`go.mod` legt das NSGo des Projekts fest. Im Projekt führt ein installiertes `nsgo` einer anderen Version das festgelegte aus, sodass alle gleich bauen. `nsgo version` sagt, welches lief. `NSGO_NO_DELEGATE=1` führt stattdessen das installierte aus.
