---
title: Extensions and plugins
description: Add commands to nsgo, join its builds with plugins, and run the nsgo a module pins.
group: Toolchain
order: 60
---

## Extensions

`nsgo X` runs an extension when `X` is not a built-in command, as git and cargo do:

1. A tool named `X` or `nsgo-X` in the module's `go.mod`, at the version it requires.
2. Otherwise an `nsgo-X` program on `PATH`.

A library ships one as a Go main package named after the command. Apps add it with `go get -tool example.com/maps/cmd/maps@latest`, then run `nsgo maps`. `nsgo help` lists the extensions it finds.

## Plugins

A plugin joins `nsgo build`, `dev`, `check` and `test`: it can add files to builds, reload its own files and add checks and tests. [NSGo TSX](https://github.com/nsgo-dev/nsgo-tsx) is one. Add it to the module and enable it in `nsgo.yaml`:

```sh
go get -tool github.com/nsgo-dev/nsgo-tsx/cmd/nsgo-tsx
```

```yaml
plugins:
  github.com/nsgo-dev/nsgo-tsx/cmd/nsgo-tsx:
    limits: default
```

`-plugin tsx.limits=default` sets a setting for one run. Write a plugin with package `toolplugin`, whose `Handle` answers `nsgo`'s JSON requests.

## The module's nsgo

`go.mod` pins the project's NSGo. Inside the project, an installed `nsgo` of another version runs the pinned one, so everyone builds alike. `nsgo version` says which ran. `NSGO_NO_DELEGATE=1` runs the installed one instead.
