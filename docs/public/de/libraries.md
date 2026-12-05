---
title: Bibliotheken
description: Go-Bibliotheken mit nsgo add und nsgo remove hinzufügen und entfernen.
group: Toolchain
order: 57
---

## Bibliotheken hinzufügen

`nsgo add` ist `go get`, das zuerst seinen Plan zeigt:

```sh
nsgo add -list                           # list libraries and components in NSGo's built-in index
nsgo add -list icons flags               # filter case-insensitively by words across name, description and tags
nsgo add media                           # resolve a short name in NSGo's built-in index
nsgo add github.com/acme/chart           # its newest release, unless go.mod has it already
nsgo add github.com/acme/chart@v1.3.0    # this version, even one below go.mod's
nsgo add -dry-run github.com/acme/chart  # print the plan and write nothing
```

Der Plan zeigt Version, Eigentümer und Lizenzen jedes Moduls, seine nativen Bibliotheken und die Zeilen, die `go.mod` und `go.sum` bekämen:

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

- Es fragt vor dem Schreiben; `-y` wendet ohne Nachfrage an.
- Kurznamen wie `media` kommen aus dem eingebauten Index von NSGo.
- Es lehnt eine Bibliothek ab, deren Lizenz die `licenses`-Richtlinie der App verletzt, eine, die ein neueres Go braucht, und das Verlassen der NSGo-Releases.
- Bei Abbruch schreibt es nichts.

### Eigene Registrys

Benenne die Bibliotheken deines Teams in `nsgo.yaml`:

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

Eine Registry ist eine YAML-Datei mit `items`, jedes mit `name`, `module`, `description` und `license`. Entfernte werden für die Offline-Nutzung gecacht.

## Bibliotheken entfernen

Sobald nichts mehr eine Bibliothek importiert, entferne sie:

```sh
nsgo remove media                           # resolve a bare name in NSGo's built-in index
nsgo remove @acme/chart                     # resolve a name in a configured custom registry
nsgo remove github.com/acme/chart           # show what go mod tidy drops and ask before writing
nsgo remove -dry-run github.com/acme/chart  # print the plan and write nothing
nsgo remove -y github.com/acme/chart        # apply without asking
```

Es zeigt `go mod tidy` vorab und lehnt ab, solange ein Paket die Bibliothek noch importiert.

## Bibliotheken aus Go-Paketen

Apps bauen ohne cgo. Eine Bibliothek, die eine native Bibliothek braucht, liefert sie vorgebaut über `nsgo-natives.yaml`, und NSGo kopiert, signiert und paketiert sie ohne Schritt für den App-Autor ([Native Bibliotheken](native-libraries.md)).
