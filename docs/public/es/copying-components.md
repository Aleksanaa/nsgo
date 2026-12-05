---
title: Copiar componentes
description: Copia componentes como chat y file-picker en tu app con nsgo add, y mantenlos al día.
group: Componentes
order: 53
---

Cuando necesites cambiar un componente en vez de configurarlo, cópialo en tu app. La copia pasa a ser tu propio código Go.

## Copiar uno

```sh
nsgo add -list chat                              # find chat in NSGo's built-in index
nsgo add chat                                    # copy ui/chat into components/chat
nsgo add file-picker                             # copy ui/filepicker into components/filepicker
nsgo add -dir internal/components/chat chat      # place chat at another path in the module
nsgo add -tests=false file-picker                # omit _test.go files and testdata/
nsgo add -dry-run -diff chat                     # preview the plan and every copied file
```

Los componentes copiables de NSGo son `chat`, `code-editor`, `commit-graph`, `diff-view`, `file-picker`, `flow-diagram`, `rich-editor` y `terminal`. Cualquier módulo puede declarar los suyos en `nsgo-module.yaml`; cópialos con `nsgo add <module>#<component>`.

Las copias van a `components/<package>` junto a `nsgo.yaml`. Cambia la carpeta en `nsgo.yaml`:

```yaml
components:
  dir: ui/components
```

`nsgo add` muestra su plan antes de escribir. Verifica la descarga, rechaza código arriesgado, reescribe los imports a la ruta de la copia, genera sus traducciones y añade a `go.mod` lo que necesita.

## Ver lo que cambiaste

```sh
nsgo diff                              # list each copy, its version, and edited/unedited status
nsgo diff chat                         # unified diff of local edits against the recorded version
nsgo diff components/chat              # target a copy by directory path
nsgo diff chat@v0.5.0                  # unified diff from the recorded version to v0.5.0
nsgo diff chat@upgrade                 # unified diff from the recorded version to the newest release
nsgo diff -stat chat                   # changed lines per file (also lists modified files for Apache-2.0 §4(b))
nsgo diff -exit-code chat              # exit with status 1 when there are differences
```

Cada copia tiene un `nsgo-copy.yaml` que registra su origen, con el que compara `nsgo diff`.

## Actualizar una copia

```sh
nsgo add chat@v0.5.0                  # update by component name from nsgo-copy.yaml
nsgo add chat@upgrade                 # update to the newest release
nsgo add chat@v0.4.0                  # downgrade to an earlier version
nsgo add components/chat@v0.5.0       # disambiguate by directory when two copies share a name
nsgo add -dry-run chat@v0.5.0         # preview per-file actions without writing
```

`nsgo add` conserva tus cambios: los archivos que solo cambió el autor se actualizan, y los que solo cambiaste tú se quedan. Si ambos cambiasteis un archivo, se detiene sin escribir; traslada tus cambios a mano:

1. `nsgo diff chat > chat.patch` guarda tus cambios.
2. Deshaz tus cambios en el archivo en conflicto.
3. `nsgo add chat@v0.5.0` toma la versión nueva.
4. Vuelve a aplicar `chat.patch` y ejecuta `nsgo diff chat` y `nsgo check`.

## Al actualizar NSGo

Una copia puede dejar de compilar si NSGo cambia su API. `nsgo add` avisa antes de una actualización que rompería una copia. `nsgo check` avisa cuando la versión de una copia difiere de la que pide `go.mod`, y nombra la copia cuando falla al compilar, con los comandos para actualizarla.

## Licencias

Los archivos de licencia viajan con la copia, y `nsgo build` la incluye en `THIRD_PARTY_NOTICES.txt`. En componentes Apache-2.0 como `chat`, marca los archivos que cambies; `nsgo diff -stat` los lista.
