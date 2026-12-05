---
title: Bibliothèques
description: Ajouter et retirer des bibliothèques Go avec nsgo add et nsgo remove.
group: Chaîne d’outils
order: 57
---

## Ajouter des bibliothèques

`nsgo add` est un `go get` qui montre d'abord son plan :

```sh
nsgo add -list                           # list libraries and components in NSGo's built-in index
nsgo add -list icons flags               # filter case-insensitively by words across name, description and tags
nsgo add media                           # resolve a short name in NSGo's built-in index
nsgo add github.com/acme/chart           # its newest release, unless go.mod has it already
nsgo add github.com/acme/chart@v1.3.0    # this version, even one below go.mod's
nsgo add -dry-run github.com/acme/chart  # print the plan and write nothing
```

Le plan montre la version, le propriétaire et les licences de chaque module, ses bibliothèques natives, et les lignes que recevraient `go.mod` et `go.sum` :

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

- Il demande avant d'écrire ; `-y` applique sans demander.
- Les noms courts, comme `media`, viennent de l'index intégré de NSGo.
- Il refuse une bibliothèque dont la licence échoue à la politique `licenses` de l'application, une qui demande un Go plus récent, et le fait de sortir NSGo de ses versions publiées.
- Il n'écrit rien s'il est interrompu.

### Registres personnalisés

Nommez les bibliothèques de votre équipe dans `nsgo.yaml` :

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

Un registre est un fichier YAML d'`items`, chacun avec un `name`, un `module`, une `description` et une `license`. Les registres distants sont mis en cache pour l'usage hors ligne.

## Retirer des bibliothèques

Une fois qu'aucun code n'importe une bibliothèque, retirez-la :

```sh
nsgo remove media                           # resolve a bare name in NSGo's built-in index
nsgo remove @acme/chart                     # resolve a name in a configured custom registry
nsgo remove github.com/acme/chart           # show what go mod tidy drops and ask before writing
nsgo remove -dry-run github.com/acme/chart  # print the plan and write nothing
nsgo remove -y github.com/acme/chart        # apply without asking
```

Il prévisualise `go mod tidy` et refuse tant qu'un package importe encore la bibliothèque.

## Bibliothèques issues de packages Go

Les applications se compilent sans cgo. Une bibliothèque qui a besoin d'une bibliothèque native la livre précompilée via `nsgo-natives.yaml`, et NSGo la copie, la signe et l'empaquette sans étape pour l'auteur de l'application ([Bibliothèques natives](native-libraries.md)).
