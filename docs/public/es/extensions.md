---
title: Extensiones y plugins
description: Añade comandos a nsgo, únete a sus compilaciones con plugins y ejecuta el nsgo que fija un módulo.
group: Herramientas
order: 60
---

## Extensiones

`nsgo X` ejecuta una extensión cuando `X` no es un comando integrado, como hacen git y cargo:

1. Una herramienta llamada `X` o `nsgo-X` en el `go.mod` del módulo, en la versión que requiere.
2. Si no, un programa `nsgo-X` en el `PATH`.

Una biblioteca incluye una como paquete main de Go con el nombre del comando. Las apps la añaden con `go get -tool example.com/maps/cmd/maps@latest` y ejecutan `nsgo maps`. `nsgo help` lista las extensiones que encuentra.

## Plugins

Un plugin se une a `nsgo build`, `dev`, `check` y `test`: puede añadir archivos a las compilaciones, recargar sus propios archivos y añadir comprobaciones y pruebas. [NSGo TSX](https://github.com/nsgo-dev/nsgo-tsx) es uno. Añádelo al módulo y actívalo en `nsgo.yaml`:

```sh
go get -tool github.com/nsgo-dev/nsgo-tsx/cmd/nsgo-tsx
```

```yaml
plugins:
  github.com/nsgo-dev/nsgo-tsx/cmd/nsgo-tsx:
    limits: default
```

`-plugin tsx.limits=default` fija un ajuste para una ejecución. Escribe un plugin con el paquete `toolplugin`, cuyo `Handle` responde a las peticiones JSON de `nsgo`.

## El nsgo del módulo

`go.mod` fija el NSGo del proyecto. Dentro del proyecto, un `nsgo` instalado de otra versión ejecuta el fijado, así todos compilan igual. `nsgo version` dice cuál se ejecutó. `NSGO_NO_DELEGATE=1` ejecuta el instalado en su lugar.
