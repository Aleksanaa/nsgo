---
title: Installeurs
description: Images disque, installeurs Windows et paquets Linux pour le bureau, et les programmes en ligne de commande livrés avec l’app.
group: Compilation et publication
order: 33
---

Pour les cibles de bureau, `build` écrit ce à partir de quoi les utilisateurs installent l'application dans `dist/releases`, chacun accompagné d'une somme de contrôle `.sha256` :

| Cible | Installateur |
| --- | --- |
| macOS | `<name>-<version>-macos-<arch>.dmg`, une image disque présentant l'application, une flèche et un lien vers Applications où la glisser, signée avec `sign.identity` et [notarisée](signing.md#notariser) |
| Windows | `<name>-<version>-windows-<arch>-setup.exe`, un installateur Windows natif qui installe pour l'utilisateur, à nouveau dans le dossier choisi précédemment, en fermant l'application si elle tourne, avec un raccourci dans le menu Démarrer, un raccourci facultatif sur le Bureau et un désinstallateur ne supprimant que ce qu'il a installé, [signé avec `sign.certificate`](signing.md#signer-les-paquets-windows) là où l'application signe les paquets Windows ; `windows.command_line` installe aussi le compagnon `.com` et ajoute le dossier de l'application au `Path` de l'utilisateur, afin que les consoles ouvertes après installation exécutent la commande de l'application, tandis que Win+R, qui trouve aussi le compagnon, démarre l'application et ferme la console ouverte ; le désinstallateur ne retire le dossier du `Path` que si un installateur l'a ajouté, jamais une entrée que vous aviez déjà |
| Linux | `<name>-<version>-linux-<arch>.deb` pour Debian et Ubuntu, et `<name>-<version>-linux-<arch>.pkg.tar.gz` pour Arch Linux, qui installent l'application dans `/opt/<slug>` avec une commande, des liens vers ses [commandes](#commandes), son entrée desktop et son icône (le paquet Arch inclut `.MTREE` pour `pacman -Qkk`), ainsi que `<name>-<version>-linux-<arch>.AppImage`, qui s'exécute sur toute distribution sans installation |

L'installateur et le désinstallateur Windows se compilent avec Go seul, sur n'importe quel système, et utilisent les boîtes de dialogue natives de Windows. Ils parlent les langues des catalogues de l'application pour lesquelles ils ont une traduction, chinois simplifié et traditionnel inclus, en choisissant la langue de l'interface du système ; `/LANG=<LCID>` en impose une le temps d'une exécution, par exemple `/LANG=2052` pour le chinois simplifié. `/S` installe ou désinstalle en silence, un `/D=<folder>` final choisit le dossier, espaces compris, et `/RELAUNCH` ouvre l'application après une mise à jour. Sans `/D`, une mise à niveau s'installe dans le dossier de l'installation qu'elle remplace. `-installers=false` ou `build.installers: false` compile uniquement les paquets.

Les installateurs reprennent vos propres images et icônes ; sinon, chacun utilise l'icône de l'application ou l'image intégrée :

```yaml
macos:
  dmg_background: assets/DMGBackground.png  # the disk image's window, which takes its size in points
  dmg_icon: assets/DMGIcon.png              # the disk image's icon: an .icns or a square PNG
windows:
  installer_icon: assets/Setup.png          # the setup program's icon: an .ico or a square PNG
  uninstaller_icon: assets/Uninstall.png    # the uninstaller's
```

Un PNG d'arrière-plan doté d'un jumeau deux fois plus grand, tel que `DMGBackground@2x.png`, reste net sur les écrans Retina. L'icône de l'application se place à un quart depuis la gauche, Applications à un quart depuis la droite, chacun avec son nom centré de haut en bas, là où l'image intégrée dessine sa flèche ; laissez-leur de la place dans un arrière-plan personnalisé. Les paquets Linux n'ont pas d'images propres ; ils installent l'icône de l'application.

Les paquets Linux installent aussi les métadonnées AppStream de l'application, `/usr/share/metainfo/<id>.metainfo.xml`, d'après lesquelles les logithèques la répertorient, rédigées à partir de `linux.summary`, `linux.license` (s'il est défini) et des noms de l'application, avec `Utility` comme catégorie lorsque `linux.categories` n'en nomme aucune ; l'AppImage les conserve dans le `usr/share` de son AppDir, à côté d'un lien vers son entrée desktop dans `usr/share/applications`, mentionnée par les métadonnées. Les fichiers que le système lit depuis `/usr/share`, tels que des métadonnées plus riches, d'autres entrées desktop, des complétions shell ou des pages de manuel, vont dans le répertoire nommé par `linux.share`, relatif à `nsgo.yaml` : les paquets `.deb` et Arch installent son arborescence sous `/usr/share`, et l'AppImage sous le `usr/share` de son AppDir. Son `metainfo/<id>.metainfo.xml` remplace celui écrit par NSGo, et un fichier situé à un chemin que le paquet génère lui-même, comme l'entrée desktop ou l'icône de l'application, fait échouer la compilation. Les fichiers de `resources/`, quel que soit leur nom, restent à côté de l'exécutable dans `/opt/<slug>`, et les Flatpak des compilations de boutique n'utilisent que les métadonnées de NSGo.

L'AppImage nécessite FUSE, présent sur la plupart des distributions, et utilise le GTK 4 du système, comme les paquets ; son environnement d'exécution est téléchargé une fois dans le cache utilisateur.

Les AppImage embarquent un localisateur `gh-releases-zsync` utilisant `release.github` ou le dépôt distant GitHub `origin`, en sélectionnant la dernière version stable et l'architecture de cette application. Téléversez chaque `.AppImage` avec son fichier `.AppImage.zsync` généré. Pour un autre hébergeur, définissez `linux.appimage_update` sur `zsync|https://example.com/latest.AppImage.zsync`, une URL stable servie avec prise en charge des plages d'octets HTTP ; il accepte également `gh-releases-zsync|owner|repo|latest-pre|name-*-linux-x64.AppImage.zsync` pour un canal de préversion. Une chaîne vide explicite désactive la découverte intégrée ; sans dépôt GitHub ni localisateur configuré, elle est également vide. Le fichier `.zsync` est tout de même généré, séparément du flux appcast signé.

## Commandes

Une application peut embarquer des programmes en ligne de commande à côté de son exécutable de bureau, comme une interface CLI agissant sur les données de l'application. Listez-les sous `commands`, chacun compilé à partir d'un paquet Go `main` :

```yaml
commands:
  - name: hello-cli             # the file's name, hello-cli.exe on Windows
    package: ./cmd/hello-cli    # a main package, built for each desktop target with CGO_ENABLED=0 and build.tags
    ldflags: [-X main.channel=beta]  # its own linker flags, after build.ldflags
windows:
  path: true                    # the installer puts the app's folder on the user's Path
```

Un nom ne comporte que lettres, chiffres, `-` et `_`, et ne peut être ni celui de l'exécutable de l'application, ni sa commande Linux, ni `Uninstall`, ni `AppRun`, ni celui d'une autre commande quelle que soit la casse. `macos_universal` fusionne les deux compilations macOS de chaque commande, comme elle fusionne celle de l'application.

Un paquet est lié avec `build.ldflags` et `-ldflags`, puis ses propres `ldflags` dont les valeurs `-X` l'emportent, puis l'identité de l'application, de sorte que `core.App()` fournisse à la commande le nom, l'ID, la version et le numéro de build de `nsgo.yaml`, comme à l'application. Une commande qui n'importe pas `core` reçoit la version via `-X`, par exemple `-ldflags "-X main.version=1.2.0"` passé à `build`, que l'application et ses commandes reçoivent toutes deux.

| Paquet | Commandes |
| --- | --- |
| macOS | Dans `Contents/MacOS`, signées avant l'application telle quelle, sous `<id>.<command>` : ad hoc, ou avec `sign.identity`, le runtime renforcé (*hardened runtime*) et un horodatage, afin que l'application soit [notarisée](signing.md#notariser), mais sans les droits (*entitlements*) de l'application. L'image disque ne place rien dans `PATH` ; le [cask Homebrew](publishing.md#canaux) lie chaque commande, et l'utilisateur peut lier `/Applications/<name>.app/Contents/MacOS/<command>` lui-même |
| Windows | `<command>.exe` à côté de `<name>.exe`, [signé](signing.md#signer-les-paquets-windows) comme l'application, installé par l'installateur et supprimé par son désinstallateur ; avec `windows.path`, l'installateur ajoute aussi le dossier au `Path` de l'utilisateur, comme le fait `windows.command_line`, afin que les consoles ouvertes après installation trouvent les commandes. Une commande renommée ou retirée lors d'une mise à jour reste dans le dossier, comme tout fichier que l'application ne fournit plus, car le désinstallateur ne supprime que ce que sa version a installé |
| Linux | Dans `/opt/<slug>` avec un lien `/usr/bin/<command>` détenu par les paquets `.deb` et Arch, si bien que la suppression du paquet le retire, et que dpkg et pacman refusent de s'installer par-dessus celui d'un autre paquet ; l'AppImage les conserve à côté de l'application et ne place rien dans `PATH` |

Les installateurs, leurs sommes de contrôle et les flux appcast de [mise à jour](publishing.md#mises-à-jour) transportent les commandes comme les autres fichiers de l'application, de sorte qu'une mise à jour les remplace avec l'application. Les [paquets de boutique](stores.md) les omettent, car le bac à sable du Mac App Store, le MSIX et le Flatpak n'exécutent que l'exécutable propre de l'application.
