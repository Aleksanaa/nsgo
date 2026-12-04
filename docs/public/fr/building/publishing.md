---
title: Publication et mises à jour
description: Publier sur GitHub et itch.io, et laisser les apps se mettre à jour via des canaux de version et des déploiements progressifs.
group: Compilation et publication
order: 36
---

## Publier sur GitHub

Lorsque la compilation comporte une cible macOS, Windows ou Linux, `dist/releases` contient également `install.sh` et `install.ps1`, qui installent l'application depuis les publications du dépôt GitHub nommé par `release.github`, sinon celui sur lequel pointe le dépôt distant Git `origin` de l'application ; sans l'un ni l'autre, `build` n'en écrit aucun et le signale. Téléversez ses fichiers — ceux du premier niveau sans `miniprogram/` — vers la publication taguée `v<version>` (`release.tag_prefix` remplace `v` ; les scripts encodent les caractères d'URL réservés dans ce préfixe) :

```sh
gh release create v1.2.0 dist/releases/*.*
```

Les utilisateurs installent ou mettent ensuite l'application à jour en une ligne, affichée par la compilation :

```sh
curl -fsSL https://github.com/me/hello/releases/latest/download/install.sh | sh    # macOS and Linux
```

```powershell
irm https://github.com/me/hello/releases/latest/download/install.ps1 | iex         # Windows
```

Sous macOS, le script copie l'application depuis l'image disque vers `/Applications`, ou `~/Applications` s'il ne peut pas y écrire ; sous Linux, il installe le paquet Arch avec `pacman`, sinon le paquet Debian avec `apt-get` ou `dpkg`, via `sudo` ; sous Windows, il exécute l'installateur silencieusement, ce qui installe là où l'application se trouve déjà. Chacun vérifie d'abord le fichier par rapport à sa somme de contrôle. `<NAME>_VERSION`, le nom de l'application en majuscules, par exemple `HELLO_VERSION=1.1.0`, installe une autre version, et `<NAME>_DOWNLOAD_URL` télécharge depuis un miroir.

## Publier sur itch.io

Définissez `itch.project` sur le slug `owner/game` de votre jeu itch.io dans `nsgo.yaml`. Pour surcharger les noms de canaux, définissez `itch.channels` par cible de compilation. Les valeurs par défaut sont `html5` pour le web, `osx-<arch>` pour macOS, `windows-<arch>` pour Windows et `linux-<arch>` pour Linux.

```yaml
itch:
  project: example/my-game
  channels:
    macos_arm64: osx-arm64-beta
```

Avec `BUTLER_API_KEY` configuré comme secret en CI, compilez et téléversez les cibles.

```sh
go tool nsgo build -channel none -installers=false -target web,macos_arm64
go tool nsgo publish itch -target web,macos_arm64
```

Utilisez les mêmes options `-output` et `-version` sur les deux commandes si vous les surchargez. Le téléversement prend le répertoire de paquet de chaque cible et attribue la version de la compilation à sa version itch.io. NSGo utilise `butler` présent sur `PATH` ou télécharge une copie épinglée depuis itch.io. Après le premier envoi web, réglez le type de jeu itch.io sur HTML et marquez l'envoi comme jouable dans le navigateur. [Documentation Butler](https://itch.io/docs/butler/pushing.html)

## Mises à jour

`updates` permet à l'application de se maintenir à jour selon les modalités de sa plateforme et du canal par lequel les utilisateurs l'obtiennent :

```yaml
updates:
  key: zE0hx2FZwwHy6X7LbEP3GjTTE3KWfCAp5gsaBysC+vg=  # the public key nsgo keygen prints
  # channel: store                    # direct, store, steam or none; direct by default with a key, none without
  # feed: https://example.com/hello/  # where the appcasts and installers are; by default the latest GitHub release
  # automatic: false                  # check only when asked; true by default
  # automatic_downloads: true          # Sparkle downloads automatically; false by default, macOS only
```

`nsgo keygen` affiche une paire de clés sans écrire aucun fichier : placez la clé publique dans `updates.key` et validez-la dans le dépôt, et conservez la clé secrète hors du dépôt, dans un gestionnaire de mots de passe et dans `NSGO_UPDATES_KEY` là où sont compilées les versions, par exemple un secret GitHub Actions. Chaque compilation directe signe les installateurs avec la clé secrète et écrit `appcast-<target>.xml` à côté d'eux, un flux au format de [Sparkle](https://sparkle-project.org) que l'application lit sous `feed` : téléversez les fichiers appcast avec les installateurs. Sans la clé secrète, `build` n'écrit aucun appcast macOS ni Windows, car ceux-ci n'installent que des installateurs signés, et les applications Linux et Android lisant un appcast non signé ouvrent la page de la version au lieu d'installer son paquet.

`-release-notes notes.md` intègre un fichier Markdown contenant les notes de la version, tel que sa section de changelog, dans chaque appcast, rendu en HTML sans le HTML brut du fichier lui-même. Sparkle et WinSparkle l'affichent dans leurs fenêtres de mise à jour, et l'invite sous Linux et Android l'affiche en texte sous la version, jusqu'à 1 500 caractères ; les applications le lisent via `core.UpdateCheck.Notes`.

| Cible | Fonctionnement des mises à jour d'une compilation directe |
| --- | --- |
| macOS | Sparkle, que `build` intègre à l'application, vérifie chaque jour, propose la nouvelle version, télécharge l'image disque, vérifie sa signature, l'installe et redémarre l'application ; le menu d'application par défaut comporte *Rechercher des mises à jour…*, qu'une application définissant son propre menu ajoute avec `updater.Check` |
| Windows | WinSparkle, à côté de l'exécutable, fait de même dans la langue affichée par l'application au démarrage, lorsque WinSparkle en dispose, et lance silencieusement l'installateur, qui démarre la nouvelle version |
| Linux, Android | L'application lit son appcast et, dès que l'utilisateur choisit Mettre à jour, télécharge en flux et vérifie le paquet signé directement sur disque avec suivi de progression (`updater.Status` et l'indicateur de progression de tâche de la plateforme), puis l'installe via `pkexec dpkg`, `pkexec pacman` (`.pkg.tar.gz`/`.pkg.tar.zst`), remplacement atomique d'AppImage (avec redémarrage sous Linux), ou l'installateur de paquets d'Android ; les installations hors de ces formats ou un appcast non signé proposent plutôt la page de la version |
| iOS | L'application interroge l'App Store, qui la met à jour, et propose sa page sur la boutique |

Pour une application web autonome publiée, `updater.Check(cx)` compare la version en cours d'exécution avec un `nsgo.json` frais et propose de recharger après confirmation. Elle détecte aussi les fichiers de compilation modifiés sous une même étiquette de version. Elle ne nécessite aucune clé d'appcast ; les canaux explicites `none`/`steam` désactivent toujours les vérifications, et les hôtes intégrés gèrent leurs propres rechargements. Les mini-programmes utilisent le gestionnaire de mises à jour de leur plateforme et ne redémarrent qu'une fois la mise à jour téléchargée prête. Ces cibles vérifient lorsque l'application appelle l'outil de mise à jour ; la planification du téléchargement et de la vérification des mini-programmes appartient à l'hôte. Elles n'exposent aucun modificateur de préférence de vérification automatique. Un gestionnaire personnalisé `cx.CheckForUpdates` utilise `UpdateCheck.Restart` pour une mise à jour préparée dont l'étiquette de version peut être absente.

### Canaux

Le canal détermine qui met à jour l'application. `-channel` remplace `updates.channel` le temps d'une compilation, afin qu'un même projet compile pour chacun :

| Canal | Pour | Les paquets |
| --- | --- | --- |
| `direct` | GitHub, un site web, les casks Homebrew et winget, qui installent les propres fichiers de la version | Se mettent à jour eux-mêmes comme indiqué ci-dessus |
| `store` | L'App Store, le Mac App Store, le Microsoft Store, Google Play, Flathub et d'autres boutiques | Sont les [paquets de boutique](stores.md) et n'embarquent aucun auto-updater ; iOS et macOS interrogent leur App Store sans clé, et une installation Google Play peut utiliser le flux de mise à jour natif de Play |
| `steam` | Steam | Produisent des [répertoires de dépôt](stores.md#dépôts-steam) mis à jour par Steam |
| `none` | Les distributions Linux et quiconque réempaquette l'application | Ne vérifient rien |

Les boutiques rejettent les applications qui se mettent à jour elles-mêmes ; téléversez donc une compilation `store`, jamais une compilation `direct`. Chaque publication directe comportant des installateurs macOS ou Windows génère aussi un cask Homebrew (`dist/releases/homebrew/<name>.rb`, déclarant `auto_updates true`, les sommes de contrôle et les URL de téléchargement des images disque compilées, ainsi qu'un lien `binary` vers chacune des [commandes](installers.md#commandes) de l'application) et un manifeste winget multifichier (`dist/releases/winget/<id>.yaml`, `<id>.installer.yaml` et `<id>.locale.en-US.yaml` pour les installateurs NSIS compilés). Partout où le système indique qui a installé l'application, celle-ci le vérifie également : une application Android issue d'une autre boutique, un Flatpak ou Snap, et une compilation TestFlight laissent les mises à jour à cette boutique. Un appel manuel à `updater.Check` dans une installation Google Play demande à Play In-App Updates de proposer son flux immédiat lorsque c'est autorisé ; Play gère le consentement, le téléchargement, l'installation et le redémarrage. Les compilations de développement n'entrent jamais dans ce flux. Les paquets Android autonomes embarquent le SDK ; les [hôtes d'intégration](../embedding.md#android) le fournissent via Gradle.

### Vérification depuis l'application

`updater.Check(cx)` vérifie comme le fait un élément de menu *Rechercher des mises à jour…*, et affiche ce qu'elle trouve ; `updater.CheckInBackground(cx)` n'affiche qu'une version plus récente, et `updater.CheckDaily(cx)` ne le fait qu'au plus une fois par jour. `updater.Status(cx)` lit la progression en direct du téléchargement et de l'installation sous Linux et Android. Tant que `automatic` est activé, l'application vérifie ainsi sous Linux, sur les compilations Android directes et sur les compilations Apple App Store au démarrage et chaque fois que l'utilisateur y revient ; une vérification qui échoue, par exemple hors ligne, est retentée une heure plus tard. Les compilations de développement ne se mettent jamais à jour. Dans les compilations Steam, ces trois fonctions ne font rien.

`updater.CapabilityOf(cx)` signale comment cette copie se met à jour sans requête réseau : `ManagedSelf`, `ManagedPage`, `ManagedDevelopment`, `ManagedChannel`, `ManagedStore` (avec son nom `Store`), ou `ManagedUnavailable`. Une compilation de développement, un canal désactivé ou une installation par boutique produit une explication spécifique à la raison lors de la vérification ; `core.UpdateCheck.Err` est réservé aux échecs tels qu'un flux invalide ou un programme de mise à jour embarqué impossible à charger.

Lisez `updater.Status(cx)` dans une liaison pour suivre `Capability`, `AutomaticChecks`, `AutomaticDownloads`, `Available`, `Notes` et `LastCheck`, et sous Linux et Android les champs `Phase`, `Loaded` et `Total` d'une mise à jour (`Fraction()` pour une barre de progression). `updater.SetAutomaticChecks(cx, on)` enregistre le choix de l'utilisateur et modifie le planificateur quotidien à l'exécution. Sparkle et WinSparkle gèrent leurs propres préférences ; Linux, Android et iOS conservent le choix dans une partition de stockage privée. `updater.SetAutomaticDownloads(cx, on)` n'est pris en charge que sous macOS, avec `updates.automatic_downloads` par défaut ; les autres plateformes renvoient `false` et ignorent le modificateur. Les compilations non prises en charge ou gérées en externe renvoient `false` pour les deux réglages. WinSparkle signale les métadonnées de mise à jour trouvée en lisant l'appcast après son rappel de découverte ; il garde toutefois le contrôle de l'installation. Linux résout l'appartenance à un paquet Debian ou Arch ainsi que l'identité AppImage au lancement ; ces copies signalent `ManagedSelf`, tandis que d'autres copies non empaquetées signalent `ManagedPage` avant toute vérification.
