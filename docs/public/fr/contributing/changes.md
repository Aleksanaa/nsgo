---
title: Faire un changement
description: "Ce qu'il faut à une pull request vers NSGo : chaque backend, des tests, la documentation et une ligne de changelog."
group: Contribuer
order: 112
---

## Avant de commencer

Ouvrez une issue ou une discussion pour tout ce qui dépasse un correctif, afin de vous accorder d'abord sur la conception. Les questions ouvertes se décident dans [ARCHITECTURE.md](https://github.com/nsgo-dev/nsgo/blob/main/ARCHITECTURE.md#open-questions).

## Chaque backend

Un changement dans un backend a généralement sa place dans les autres. Faites-le sur chaque cible, ou notez le manque dans la [feuille de route](https://github.com/nsgo-dev/nsgo/blob/main/docs/roadmap.md).

## Vérifications

```sh
go tool nsgo check   # vet every package
go tool nsgo test    # every package's tests
```

Ajoutez un test pour ce que vous changez, et lancez la [galerie](../contributing.md#la-galerie) sur les plateformes touchées. Formatez avec `gofmt` ; la CI échoue sur les fichiers non formatés.

## La pull request

1. Titrez-la comme un Conventional Commit, comme `fix(linux): keep the caret after a paste` ; il devient le commit squash.
2. Remplissez le modèle : cibles touchées, captures avant et après, vérifications lancées.
3. Remplissez le bloc `Local CI` : le commit poussé, sa base `main`, chaque commande avec son code de sortie en `→ N`, le résultat, et ce qu'une exécution locale ne couvre pas.

Un bot étiquette la pull request `local-ci-pass`, `local-ci-fail` ou `local-ci-skipped` d'après ce bloc. Les vérifications requises décident toujours de la fusion.

## Documentation et changelog

- Mettez à jour le document dont les faits changent : `docs/architecture/` pour le fonctionnement de NSGo, `docs/public/` pour son usage par les applications ([Documentation et site web](docs.md)).
- Gardez `README.md` et `docs/readme/README.zh-CN.md` équivalents.
- Notez ce que voient les utilisateurs en une ligne, comme `(#12 by @you)`, dans un fichier à lui dans `changelog.d/` sous son titre, comme `### Fixed` ([format](https://github.com/nsgo-dev/nsgo/blob/main/changelog.d/README.md)).
- Placez sous `### Breaking` les changements qui obligent les applications à modifier leur code, en disant comment mettre à jour.
