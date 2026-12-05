---
title: Bibliotecas
description: Añade y quita bibliotecas Go con nsgo add y nsgo remove.
group: Herramientas
order: 57
---

## Añadir bibliotecas

`nsgo add` es `go get` mostrando antes su plan:

```sh
nsgo add -list                           # list libraries and components in NSGo's built-in index
nsgo add -list icons flags               # filter case-insensitively by words across name, description and tags
nsgo add media                           # resolve a short name in NSGo's built-in index
nsgo add github.com/acme/chart           # its newest release, unless go.mod has it already
nsgo add github.com/acme/chart@v1.3.0    # this version, even one below go.mod's
nsgo add -dry-run github.com/acme/chart  # print the plan and write nothing
```

El plan muestra la versión, el propietario y las licencias de cada módulo, sus bibliotecas nativas y las líneas que recibirían `go.mod` y `go.sum`:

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

- Pregunta antes de escribir; `-y` aplica sin preguntar.
- Los nombres cortos, como `media`, vienen del índice integrado de NSGo.
- Rechaza una biblioteca cuya licencia no cumpla la política `licenses` de la app, una que necesite un Go más nuevo y sacar a NSGo de sus versiones publicadas.
- Si se interrumpe, no escribe nada.

### Registros propios

Nombra las bibliotecas de tu equipo en `nsgo.yaml`:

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

Un registro es un archivo YAML de `items`, cada uno con `name`, `module`, `description` y `license`. Los remotos se guardan en caché para usarlos sin conexión.

## Quitar bibliotecas

Cuando nada importe ya una biblioteca, quítala:

```sh
nsgo remove media                           # resolve a bare name in NSGo's built-in index
nsgo remove @acme/chart                     # resolve a name in a configured custom registry
nsgo remove github.com/acme/chart           # show what go mod tidy drops and ask before writing
nsgo remove -dry-run github.com/acme/chart  # print the plan and write nothing
nsgo remove -y github.com/acme/chart        # apply without asking
```

Previsualiza `go mod tidy` y se niega mientras algún paquete la siga importando.

## Código nativo en bibliotecas Go

Las apps se compilan sin cgo. Una biblioteca que necesita una biblioteca nativa la distribuye precompilada mediante `nsgo-natives.yaml`, y NSGo la copia, firma y empaqueta sin ningún paso para el autor de la app ([Bibliotecas nativas](native-libraries.md)).
