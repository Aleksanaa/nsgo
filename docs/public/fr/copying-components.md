---
title: Copier des composants
description: Copier des composants comme chat et file-picker dans votre application avec nsgo add, et les garder à jour.
group: Composants
order: 53
---

Quand vous devez modifier un composant plutôt que le configurer, copiez-le dans votre application. La copie devient alors votre propre code Go.

## En copier un

```sh
nsgo add -list chat                              # find chat in NSGo's built-in index
nsgo add chat                                    # copy ui/chat into components/chat
nsgo add file-picker                             # copy ui/filepicker into components/filepicker
nsgo add -dir internal/components/chat chat      # place chat at another path in the module
nsgo add -tests=false file-picker                # omit _test.go files and testdata/
nsgo add -dry-run -diff chat                     # preview the plan and every copied file
```

Les composants copiables de NSGo sont `chat`, `code-editor`, `commit-graph`, `diff-view`, `file-picker`, `flow-diagram`, `rich-editor` et `terminal`. Tout module peut déclarer les siens dans `nsgo-module.yaml` ; copiez-les avec `nsgo add <module>#<component>`.

Les copies vont dans `components/<package>` à côté de `nsgo.yaml`. Changez le dossier dans `nsgo.yaml` :

```yaml
components:
  dir: ui/components
```

`nsgo add` montre son plan avant d'écrire. Il vérifie le téléchargement, refuse le code risqué, réécrit les imports vers le chemin de la copie, génère ses traductions et ajoute ce qu'il lui faut à `go.mod`.

## Voir ce que vous avez changé

```sh
nsgo diff                              # list each copy, its version, and edited/unedited status
nsgo diff chat                         # unified diff of local edits against the recorded version
nsgo diff components/chat              # target a copy by directory path
nsgo diff chat@v0.5.0                  # unified diff from the recorded version to v0.5.0
nsgo diff chat@upgrade                 # unified diff from the recorded version to the newest release
nsgo diff -stat chat                   # changed lines per file (also lists modified files for Apache-2.0 §4(b))
nsgo diff -exit-code chat              # exit with status 1 when there are differences
```

Chaque copie contient un `nsgo-copy.yaml` qui note sa provenance, à laquelle `nsgo diff` compare.

## Mettre une copie à jour

```sh
nsgo add chat@v0.5.0                  # update by component name from nsgo-copy.yaml
nsgo add chat@upgrade                 # update to the newest release
nsgo add chat@v0.4.0                  # downgrade to an earlier version
nsgo add components/chat@v0.5.0       # disambiguate by directory when two copies share a name
nsgo add -dry-run chat@v0.5.0         # preview per-file actions without writing
```

`nsgo add` garde vos modifications : les fichiers que seul l'auteur a changés sont mis à jour, ceux que vous seul avez changés restent. Quand vous avez tous deux changé un fichier, il s'arrête sans écrire ; reportez vos modifications à la main :

1. `nsgo diff chat > chat.patch` enregistre vos modifications.
2. Annulez vos modifications du fichier en conflit.
3. `nsgo add chat@v0.5.0` prend la nouvelle version.
4. Réappliquez `chat.patch`, puis lancez `nsgo diff chat` et `nsgo check`.

## Quand NSGo évolue

Une copie peut ne plus compiler après un changement d'API de NSGo. `nsgo add` avertit avant une mise à niveau qui casserait une copie. `nsgo check` avertit quand la version d'une copie diffère de celle que requiert `go.mod`, et nomme la copie quand elle ne compile pas, avec les commandes pour la mettre à jour.

## Licences

Les fichiers de licence voyagent avec la copie, et `nsgo build` liste la copie dans `THIRD_PARTY_NOTICES.txt`. Pour les composants Apache-2.0 comme `chat`, signalez les fichiers que vous modifiez ; `nsgo diff -stat` les liste.
