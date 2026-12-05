---
title: Publication et mises à jour
description: Publier sur GitHub et itch.io, et laisser les applications se mettre à jour via des canaux et des déploiements progressifs.
group: Compilation et publication
order: 86
---

## Publier sur GitHub

Une compilation de bureau écrit `install.sh` et `install.ps1` dans `dist/releases`, qui installent depuis le dépôt GitHub de `release.github`, ou le remote Git `origin`. Téléversez les fichiers de la version :

```sh
gh release create v1.2.0 dist/releases/*.*
```

Les utilisateurs installent ou mettent à jour en une ligne, qu'affiche la compilation :

```sh
curl -fsSL https://github.com/me/hello/releases/latest/download/install.sh | sh    # macOS and Linux
```

```powershell
irm https://github.com/me/hello/releases/latest/download/install.ps1 | iex         # Windows
```

Les scripts vérifient les sommes de contrôle, puis utilisent l'image disque, le gestionnaire de paquets Linux ou l'installeur Windows silencieux. `HELLO_VERSION=1.1.0` (le nom de votre application en majuscules) choisit une version.

## Publier sur itch.io

```yaml
itch:
  project: example/my-game
  channels:
    macos_arm64: osx-arm64-beta
```

Avec `BUTLER_API_KEY` défini, compilez et téléversez :

```sh
nsgo build -channel none -installers=false -target web,macos_arm64
nsgo publish itch -target web,macos_arm64
```

Après le premier téléversement web, réglez le type de jeu sur HTML sur itch.io ([Butler](https://itch.io/docs/butler/pushing.html)).

## Mises à jour

`updates` fait que l'application se met à jour elle-même, à la façon de chaque plateforme :

```yaml
updates:
  key: zE0hx2FZwwHy6X7LbEP3GjTTE3KWfCAp5gsaBysC+vg=  # the public key nsgo keygen prints
  # channel: store                    # direct, store, steam or none; direct by default with a key, none without
  # feed: https://example.com/hello/  # where the appcasts and installers are; by default the latest GitHub release
  # automatic: false                  # check only when asked; true by default
  # automatic_downloads: true          # Sparkle downloads automatically; false by default, macOS only
```

1. Lancez `nsgo keygen`. Commitez la clé publique en `updates.key` ; gardez la clé secrète dans `NSGO_UPDATES_KEY` là où se compilent les versions, comme un secret de CI.
2. Chaque compilation directe signe ses installeurs et écrit `appcast-<target>.xml`, un flux [Sparkle](https://sparkle-project.org). Téléversez-les avec les installeurs.
3. `-release-notes notes.md` ajoute des notes de version à l'invite de mise à jour.

| Plateforme | Comment elle se met à jour |
| --- | --- |
| macOS | Sparkle télécharge, vérifie et installe la nouvelle image disque ; le menu de l'application reçoit Rechercher des mises à jour… |
| Windows | WinSparkle lance le nouvel installeur en silence |
| Linux, Android | L'application télécharge et vérifie le paquet, puis l'installe avec le consentement de l'utilisateur |
| iOS | L'App Store la met à jour |
| Web | `updater.Check` propose de recharger une nouvelle version |

### Canaux de publication et déploiements progressifs

- `-release-channel beta` ne propose une version qu'aux utilisateurs inscrits avec `updater.SetChannel(cx, "beta")`. Maintenez un `feed` qui fusionne les éléments des canaux.
- `-phased-rollout 24h` atteint un septième d'utilisateurs de plus chaque jour ; une vérification manuelle l'obtient tout de suite. Windows n'a pas de déploiements progressifs.

### Canaux

Le canal décide qui met à jour l'application. `-channel` remplace `updates.channel` :

| Canal | Pour | Mises à jour |
| --- | --- | --- |
| `direct` | GitHub, votre site web, Homebrew et winget | L'application se met à jour elle-même |
| `store` | Les stores d'applications et Flathub | Le store s'en charge ([paquets de store](stores.md)) |
| `steam` | Steam | Steam s'en charge ([dépôts](stores.md#dépôts-steam)) |
| `none` | Distributions Linux et réempaqueteurs | Rien |

Ne téléversez jamais une compilation directe sur un store. Les publications directes écrivent aussi un cask Homebrew et un manifeste winget dans `dist/releases`. Une application installée par un store, Flatpak ou TestFlight lui laisse les mises à jour.

### Vérifier depuis l'application

- `updater.Check(cx)` vérifie maintenant, comme l'élément de menu ; `updater.CheckInBackground(cx)` ne parle que s'il y a du nouveau ; `updater.CheckDaily(cx)` au plus une fois par jour.
- `updater.Status(cx)` suit l'état, y compris la progression du téléchargement sur Linux et Android.
- `updater.SetAutomaticChecks` et `updater.SetChannel` gardent les choix de l'utilisateur.
- `updater.CapabilityOf(cx)` dit comment cette copie se met à jour, sans requête réseau.

Les compilations de développement ne se mettent jamais à jour.
