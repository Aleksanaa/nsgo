---
title: Extensions et plugins
description: Ajouter des commandes à nsgo, rejoindre ses compilations avec des plugins, et exécuter le nsgo que fixe un module.
group: Chaîne d’outils
order: 60
---

## Extensions

`nsgo X` exécute une extension quand `X` n'est pas une commande intégrée, comme git et cargo :

1. Un outil nommé `X` ou `nsgo-X` dans le `go.mod` du module, à la version qu'il requiert.
2. Sinon, un programme `nsgo-X` dans le `PATH`.

Une bibliothèque en livre une sous forme de package main Go nommé d'après la commande. Les applications l'ajoutent avec `go get -tool example.com/maps/cmd/maps@latest`, puis lancent `nsgo maps`. `nsgo help` liste les extensions trouvées.

## Plugins

Un plugin rejoint `nsgo build`, `dev`, `check` et `test` : il peut ajouter des fichiers aux compilations, recharger ses propres fichiers et ajouter des vérifications et des tests. [NSGo TSX](https://github.com/nsgo-dev/nsgo-tsx) en est un. Ajoutez-le au module et activez-le dans `nsgo.yaml` :

```sh
go get -tool github.com/nsgo-dev/nsgo-tsx/cmd/nsgo-tsx
```

```yaml
plugins:
  github.com/nsgo-dev/nsgo-tsx/cmd/nsgo-tsx:
    limits: default
```

`-plugin tsx.limits=default` fixe un réglage pour une exécution. Écrivez un plugin avec le package `toolplugin`, dont `Handle` répond aux requêtes JSON de `nsgo`.

## Le nsgo du module

`go.mod` fixe le NSGo du projet. Dans le projet, un `nsgo` installé d'une autre version exécute la version fixée, pour que tout le monde compile pareil. `nsgo version` dit laquelle a tourné. `NSGO_NO_DELEGATE=1` exécute plutôt celle installée.
