---
title: Compilation
description: Compiler des paquets de publication pour chaque cible et trouver quoi distribuer.
group: Compilation et publication
order: 80
---

## Compiler

```sh
nsgo build
```

`build` écrit un paquet de publication pour chaque cible de `build.targets` dans `nsgo.yaml`.

- `-target` en choisit d'autres ; `all` désigne chaque cible qui ne demande que Go et Xcode.
- Cibles expérimentales : `miniprogram` et les [mini-programmes](mini-programs.md), `minigame` et les [mini-jeux](mini-games.md), et `harmonyos` pour [HarmonyOS](harmonyos.md). `android_x64` demande un NDK Android.
- `-run` lance la compilation sur cette machine, ou l'installe sur l'appareil que choisit `-device`.

## Quoi distribuer

Tout va dans `dist/releases` :

| Dans `dist/releases` | Quoi |
| --- | --- |
| `*.dmg`, `*-setup.exe`, `*.deb`, `*.pkg.tar.gz`, `*.AppImage` | Les [installeurs](installers.md) pour macOS, Windows et Linux |
| `*.AppImage.zsync` | Les contrôles de mise à jour delta pour AppImageUpdate et les lanceurs compatibles |
| `*-ios.ipa`, `*-tvos.ipa`, `*-watchos.ipa`, `*.apk` | Les paquets iOS, tvOS, watchOS et Android, pour les stores ou les appareils |
| `*.pkg`, `*.msix`, `*.aab`, `*.flatpak`, `*.tar.gz` et `flatpak/` | Les [paquets de store](stores.md) d'une compilation `store` |
| `install.sh`, `install.ps1` | Les scripts qui installent l'application depuis les [versions GitHub](publishing.md#publier-sur-github) |
| `appcast-<target>.xml` | Les flux que lisent les applications pour se [mettre à jour](publishing.md#mises-à-jour) |
| `homebrew/<name>.rb`, `winget/` | Les [manifestes cask Homebrew et winget](publishing.md#canaux) de publication directe |
| `*-web.zip` | Le site, à décompresser et servir tel quel |
| `miniprogram/<platform>/` | Le projet de chaque mini-programme, à téléverser depuis son outil de développement |
| `minigame/<platform>/` | Le projet de chaque mini-jeu, à téléverser depuis son outil de développement |

Les fichiers sont nommés `<name>-<version>-<system>-<arch>`, comme `hello-1.2.0-windows-x64-setup.exe`, chacun avec un `.sha256` à côté. Une compilation d'une autre version vide d'abord le dossier.

La version web inclut des `.wasm.br` et `.wasm.gz` précompressés ; voir [Publier sur le web](../web.md) pour les servir.

## Téléchargements d'empaquetage figés

`nsgo fetch -target linux_x64,macos_arm64,windows_x64` liste les fichiers que `build` télécharge pour empaqueter, avec leurs URL et sommes de contrôle. Pour une CI hors ligne, placez-les dans un dossier et pointez `NSGO_DOWNLOADS_DIR` dessus. Cela ne couvre pas les modules Go ni les [fichiers natifs des bibliothèques](../libraries.md#bibliothèques-issues-de-packages-go).

## Terminal

`nsgo dev -target tui` lance l'application dans un terminal, et `nsgo build -target tui_macos_arm64` (ou une autre cible `tui_`) compile un exécutable console. Une cellule fait 8 sur 16 points. Texte, bordures, défilement, focus et édition fonctionnent ; canevas, images, médias et animation pas encore. Tant que `dev` occupe le terminal, les journaux vont dans `.nsgo/tui.log`. Voir `examples/tui`.

## Mentions de licence

`build` place `THIRD_PARTY_NOTICES.txt` dans le paquet, avec les licences de tout ce que l'application lie. `core.ThirdPartyNotices()` le renvoie, pour un écran de crédits.

Une licence inconnue fait échouer la compilation et une licence copyleft avertit. Changez les règles, ou autorisez un module que vous avez examiné :

```yaml
licenses:
  unknown: error
  copyleft: warn
  allow: [example.org/reviewed-module]
```

## Intégrer dans une autre application

`-embed` empaquette l'application pour votre propre application iOS ou Android, en XCFramework ou AAR. Voir [Intégration](../embedding.md).
