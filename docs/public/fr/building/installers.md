---
title: Installeurs
description: Images disque, installeurs Windows et paquets Linux, et programmes en ligne de commande livrés avec l'application.
group: Compilation et publication
order: 83
---

## Ce qu'écrit build

Pour les cibles de bureau, `build` écrit des installeurs dans `dist/releases` :

| Système | Installeur |
| --- | --- |
| macOS | Un `.dmg` pour glisser l'application dans Applications, signé et [notarisé](signing.md#notariser) |
| Windows | Un `-setup.exe` qui installe pour l'utilisateur, avec un raccourci dans le menu Démarrer et un désinstalleur, [signé](signing.md#signer-les-paquets-windows) si configuré |
| Linux | Un `.deb`, un `.pkg.tar.gz` Arch qui s'installent dans `/opt/<slug>`, et un `.AppImage` qui tourne partout |

- `build.installers: false` (ou `-installers=false`) omet les installeurs ; `build.skip_installers: [macos]` omet un système, comme sur un Mac sans écran où le montage d'une image disque échoue.
- L'installeur Windows se compile avec Go seul, parle les langues de l'application, et accepte `/S` pour les installations silencieuses et `/D=<folder>` pour le dossier.
- L'AppImage demande FUSE et embarque un localisateur de mise à jour pour AppImageUpdate ; téléversez son `.zsync` à côté. `linux.appimage_update` le dirige ailleurs.

## Images et métadonnées

```yaml
macos:
  dmg_background: assets/DMGBackground.png  # the disk image's window, which takes its size in points
  dmg_icon: assets/DMGIcon.png              # the disk image's icon: an .icns or a square PNG
windows:
  installer_icon: assets/Setup.png          # the setup program's icon: an .ico or a square PNG
  uninstaller_icon: assets/Uninstall.png    # the uninstaller's
```

- Un jumeau `@2x` garde net le fond de l'image disque. Laissez de la place pour l'icône de l'application à un quart depuis la gauche et pour Applications à un quart depuis la droite.
- Les paquets Linux écrivent des métadonnées AppStream depuis `linux.summary` et `linux.license`, pour que les logithèques listent l'application. Les fichiers de `linux.share` s'installent sous `/usr/share`, comme les complétions de shell.

## Commandes

Livrez des programmes en ligne de commande à côté de l'application, chacun depuis un package main Go :

```yaml
commands:
  - name: hello-cli             # the file's name, hello-cli.exe on Windows
    package: ./cmd/hello-cli    # a main package, built for each desktop target with CGO_ENABLED=0 and build.tags
    ldflags: [-X main.channel=beta]  # its own linker flags, after build.ldflags
windows:
  path: true                    # the installer puts the app's folder on the user's Path
```

| Système | Où ils vont |
| --- | --- |
| macOS | Dans `Contents/MacOS`, signés ; le cask Homebrew les lie dans le `PATH` |
| Windows | À côté du `.exe` ; `windows.path` place le dossier dans le `Path` de l'utilisateur |
| Linux | Dans `/opt/<slug>`, liés depuis `/usr/bin` par le `.deb` et le paquet Arch |

`core.App()` donne aux commandes le nom et la version de l'application. Les mises à jour les remplacent avec l'application. Les paquets de store les omettent.
