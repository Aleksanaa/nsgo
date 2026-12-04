---
title: nsgo.yaml
description: "Le fichier de projet que lit chaque compilation : cibles, options et étiquettes de compilation, versions minimales des systèmes, icônes et écran de lancement."
group: Compilation et publication
order: 31
---

```yaml
name: Hello
id: dev.example.hello   # the bundle ID; without it, dev.nsgo. and the name's letters and digits
version: 0.1.0
build_number: 1         # CFBundleVersion and Android's versionCode; else from version
# copyright: © 2026 Example  # the Windows executable's details and installer, and the macOS About panel
# appearance: dark      # light or dark whatever the system's
# i18n: { dir: locales, source: en }  # the app's catalogs and the language they are written in
icon:
  apple: assets/AppIcon.icon  # macOS, iOS and watchOS, or an .icns for macOS
  windows: assets/IconWindows.png  # optional Windows artwork
  linux: assets/IconLinux.png      # optional Linux artwork
  png: assets/Icon.png        # every other target
  tvos: assets/AppIconTV.brandassets  # the Apple TV's layered icon and top shelf art, or a wide PNG
  watchos: assets/AppIconWatch.icon   # the Apple Watch's own, drawn in circles, or a square PNG
  android:
    png: assets/IconAndroid.png  # optional bitmap; valid without adaptive layers
    foreground: assets/IconForeground.png  # Android's adaptive icon: 432 px, the logo within the center 264 px
    background: "#1F1F1F"                 # a color or a square PNG
    monochrome: assets/IconMonochrome.png  # optional: the shape Android 13's themed icons tint
dev:
  target: native        # native, web, ios, ios_simulator, tvos, tvos_simulator, watchos, watchos_simulator, android, harmonyos or miniprogram_<platform>
  hot_reload: true      # false builds once, watching no files
  # icon: { png: assets/Icon-dev.png }  # replaces icon's files in dev's builds; defaults to assets/*-dev.*
build:
  output: dist
  tags: []              # Go build tags every build, test and check of the app takes, such as timetzdata
  ldflags: []           # the app's own linker flags, such as -X main.releaseDate=2026-11-17
  open: false           # true opens the output directory after building
  installers: true      # false leaves out the disk image, the Windows installer and the Linux packages
  jobs: 0               # how many targets build at once; 0 is half the CPUs, 1 one after another
  targets: [macos_arm64, macos_x64, windows_arm64, windows_x64, linux_arm64, linux_x64, ios, ios_simulator, tvos, tvos_simulator, watchos, watchos_simulator, android_arm64, web]
# apple: { sign_in_with_apple: true }  # the Sign in with Apple entitlement, for iOS, tvOS and Mac App Store builds
# apple: { purchases: true }  # StoreKit's library, which in-app purchases go through, in macOS, iOS and tvOS packages
# apple: { privacy: { accessed_apis: { NSPrivacyAccessedAPICategoryDiskSpace: [E174.1] }, tracking: false } }  # add required-reason APIs and tracking declarations to PrivacyInfo.xcprivacy
# apple: { requires_full_screen: false }  # let an iPad run the app in Split View, Slide Over and Stage Manager, in all four orientations
# apple: { orientations: [portrait, landscape_left] }  # the orientations a full-screen app takes on an iPad
# apple: { multiple_scenes: true }  # let an iPad open more than one window of the app, each showing the main view with its own state
# apple: { info: { UIBackgroundModes: [audio] } }  # background playback for iOS Picture in Picture
# android: { permissions: [REQUEST_INSTALL_PACKAGES] }  # manifest permissions beyond the runtime's
# android: { recording: true }  # the microphone service microphone.RecordWAV records in, with RECORD_AUDIO, the foreground-service permissions and POST_NOTIFICATIONS, which RecordWAV asks for so its notification shows from Android 13; a refusal still records
# android: { uses_cleartext_traffic: true }  # allow plain HTTP to any host in the APK and App Bundle
# android: { background_downloads: true }  # dataSync foreground service for cx.Download
# android: { background_motion: true }  # explicit finite motion shortService; streams also need a notification title
# android: { loopback_cleartext: true }  # allow plain HTTP to loopback in the APK and App Bundle
# commands: [{ name: hello-cli, package: ./cmd/hello-cli }]  # command-line programs the desktop packages ship beside the app: see Commands
# windows: { command_line: true }  # add <name>.com, a console companion that forwards arguments and streams to <name>.exe; not in store builds
# windows: { path: true }  # the installer puts the app's folder on the user's Path, so consoles find its commands
# windows: { publisher: Example Ltd }  # the company the Windows executable's details, its installer and the uninstall entry name; else windows.store.publisher_name
# linux: { maintainer: "Jane Doe <jane@example.com>" }  # the Linux packages' maintainer, else the app's name
# linux: { categories: [Office, Dictionary] }  # the freedesktop menu categories of the app's desktop entry, at least one a main category such as Office, Utility or Game, else menus file it under Other; your own start with X-
# linux: { share: packaging/share }  # files the .deb and Arch package install under /usr/share and the AppImage in its usr/share, such as metainfo/<id>.metainfo.xml or bash-completion/completions/<command>
# linux: { depends: { deb: [gstreamer1.0-plugins-good], arch: [gst-plugins-good] }, recommends: { deb: [gstreamer1.0-libav], arch: ["gst-libav: H.264 and AAC video"] } }  # packages the .deb and Arch package also depend on and recommend, after GTK 4 and WebKitGTK 6, each as dpkg or pacman writes it
# release: { github: me/hello }  # the GitHub repository the install scripts and updates install from, else the Git remote origin's; tag_prefix: v by default
# updates: { key: <public key> }  # how the app updates, by platform and channel: see Updates
# store: { dir: store }           # store listings directory (YAML and Markdown per language)
# miniprogram: { appid: { wechat: wx0123456789abcdef, alipay: "2021000000000000" }, custom_navigation: false }  # the mini programs'
```

## Cibles

Un nom de système d'exploitation nu dans `targets` — ou dans `nsgo build -target` et `nsgo check -target` — désigne ses architectures (`windows` correspond à `windows_arm64` et `windows_x64` ; `android` correspond uniquement à `android_arm64`, car la compilation x86_64 nécessite un NDK). `macos_universal`, que `macos` et `all` omettent, compile les deux architectures macOS et les réunit en une seule application, bibliothèques et widgets compris. Le canal Steam utilise le paquet universel d'application. Les compilations avec installateur l'enveloppent dans une seule image disque, avec un seul flux Sparkle sur le canal direct. `nsgo test -target` accepte également le nom de l'architecture pour laquelle s'exécutent ses tests : celle d'un système de bureau sur l'architecture de cette machine et celle d'Android sur `arm64`, de sorte que `windows_x64` exécute la cible `windows` sur une machine Windows x64, tandis qu'une architecture pour laquelle la cible ne s'exécute pas est refusée en indiquant le nom à utiliser.

## Options, étiquettes et options de l’éditeur de liens

Les drapeaux remplacent les valeurs qu'ils nomment, comme `-target`, `-version` ou `-output` ; `-h` les liste tous.

`build.ldflags` contient les drapeaux d'éditeur de liens propres à l'application, chacun écrit tel que `-ldflags` de `go build` l'accepte, comme `-X main.releaseDate=2026-11-17` ou `-X 'main.channel=beta builds'`. Chaque compilation qui lie l'application les utilise : `dev` et ses rechargements, `build` avec `-embed` aussi et `test` avec `-target` aussi, sur chaque cible. `-ldflags` passé à `build` et `test` s'y ajoute au lieu de les remplacer, en répétant l'option si besoin. Ils précèdent les drapeaux `-X` propres à l'outil, et l'éditeur de liens conserve le dernier pour une variable donnée, de sorte que le nom, l'ID et la version dans `core.App` restent ceux de `nsgo.yaml`. L'outil passe à Go son propre `-ldflags`, qui remplace celui présent dans `GOFLAGS`, les drapeaux de liaison ont donc leur place ici ; un `-ldflags` passé à un `test` sans interface graphique après le répertoire appartient à `go test` et les remplace tous.

Chaque commande `go` exécutée par l'outil pour l'application reprend `build.tags`, dans `dev` et ses rechargements, `build` avec `-embed` aussi, `test` avec `-target` aussi et `check`, sur chaque cible. Les tags propres à NSGo, comme `nsgodev` dans `dev` ou `nsgotest` dans les tests cibles, s'y ajoutent, tout comme les tags de `-tags` dans `GOFLAGS`, qui seraient autrement remplacés ; le reste de `GOFLAGS` s'applique tel quel.

Chaque compilation accepte également les drapeaux propres à NSGo au démarrage, tels que `--nsgo-fps` ([Exécution et débogage](../debugging.md#drapeaux-de-toute-compilation)). Dans `nsgo dev`, Commande/Contrôle+R recharge depuis n'importe quelle fenêtre ouverte et reste disponible après la fermeture de la vue principale lorsqu'une autre fenêtre maintient une fonction d'application active.

## Versions minimales des systèmes

`apple.info.LSMinimumSystemVersion` relève la version minimale du paquet macOS, et `apple.info.MinimumOSVersion` relève celle du paquet iOS, tvOS ou watchOS sélectionné. Écrivez des chaînes de version entre guillemets, comme `"14.2"` ou `"18.0"`, avec une à trois composantes numériques. Les planchers d'exécution sont macOS 13.0 (Go 1.27), iOS 15.0, tvOS 17.0 et watchOS 26.0 ; les valeurs inférieures ou mal formées échouent. La clé mobile doit satisfaire le plancher de chaque cible mobile sélectionnée. Les App Clips conservent leur propre `app_clip.minimum`. Les valeurs atteignent les métadonnées du paquet, la compilation des ressources, les projets de signature et l'éditeur de liens de l'application ; les frameworks iOS intégrés les utilisent aussi, avec Mac Catalyst au moins à 16.0 pour le runtime macOS 13 de Go.

## Icônes

`icon.windows` et `icon.linux` sélectionnent des PNG carrés pour leurs paquets d'application, visuels d'installateur et logos de boutique. Ils utilisent par défaut `assets/IconWindows.png` et `assets/IconLinux.png`, puis se rabattent sur `icon.png` ; `dev.icon` accepte les mêmes réglages et les fichiers par défaut `-dev`. `icon.android.png` sélectionne un bitmap Android indépendamment, y compris lorsqu'aucune couche adaptative n'est configurée. Les autres cibles conservent le repli partagé sur `icon.png`.

L'icône d'une Apple TV est une carte en couches, pas un carré : `tvos` prend le `.brandassets` de Xcode, ses piles `App Icon` et images de rayon supérieur (*top shelf*), ou une image large telle que 1280×768, que l'outil redimensionne pour remplir la carte sur sa couleur de bord et centre sur les images de rayon supérieur. Sans l'un ni l'autre, le PNG occupe les trois quarts de la hauteur de la carte. Une Apple Watch masque son icône en cercle ; `watchos` accepte donc un `.icon` dessiné pour les cercles de watchOS ou un PNG carré ; à défaut, l'application utilise `apple`, puis `png`. Les deux se rabattent sur `assets/AppIconTV.*` et `assets/AppIconWatch.*`, comme le font `apple` et `png`.

Sur Android, `icon.android.foreground` et `background` rendent l'icône du lanceur adaptative, de sorte que les lanceurs la découpent selon leur forme et la déplacent à leur guise au lieu de réduire `png` sur une plaque propre. Chaque couche fait 108 dp de côté, soit un PNG mis à l'échelle à 432 px ; le lanceur affiche les 72 dp centraux (288 px) et la masque selon une forme susceptible d'entamer tout ce qui sort du cercle central de 66 dp (264 px) ; gardez donc le logo dans ce cercle et laissez l'arrière-plan remplir tout le carré. `background` est un PNG ou une couleur telle que `"#1F1F1F"`. `monochrome`, une forme dont seul l'alpha compte, est ce qu'Android 13 et ultérieur teintent lorsque l'utilisateur active les icônes thématisées ; sans elle, l'icône y conserve ses couleurs. Le paquet garde `icon.android.png`, sinon `icon.png`, comme icône bitmap simple, qu'aucun lanceur d'Android 9 ou ultérieur — la plus ancienne version prise en charge par NSGo — ne préfère à l'icône adaptative ; sans `png`, l'outil la génère à partir du premier plan sur l'arrière-plan. Sans couches adaptatives, le lanceur affiche le bitmap Android ou le `png` partagé.

## Écran de lancement

Définissez `launch_screen` pour afficher un arrière-plan opaque, un PNG centré ou les deux sur iOS et Android 12 ou ultérieur. Les chemins d'images sont relatifs à `nsgo.yaml`. L'image s'inscrit proportionnellement dans 128 × 128 points ou dp. Un PNG transparent dont le côté le plus long mesure au moins 512 pixels reste net sur les écrans haute densité.

```yaml
launch_screen:
  background: "#F5F1EA"
  image: assets/Launch.png
  dark:
    background: "#201C26"
    image: assets/LaunchDark.png
```

Le système sélectionne l'apparence à moins que `appearance` ne la fixe. Omettez l'un ou l'autre champ `dark` pour réutiliser la valeur correspondante. Un arrière-plan ou une image omis conserve le réglage par défaut de la plateforme. Les applications intégrées reçoivent leur écran de lancement de l'hôte.

## HTTP en clair sur Android

`android.uses_cleartext_traffic: true` autorise le HTTP en clair vers n'importe quel hôte dans un APK ou App Bundle, en définissant à la fois l'attribut du manifeste et sa politique de sécurité réseau. Sans cette option, `android.loopback_cleartext: true` autorise le HTTP en clair uniquement depuis `localhost`, `127.0.0.1` et `::1`, par exemple pour une vidéo servie par l'application elle-même. La politique limitée au bouclage interdit le trafic en clair vers d'autres hôtes ; l'option globale prévaut lorsque les deux réglages sont vrais. Pour un AAR intégré, configurez la politique de sécurité réseau Android de l'application hôte.

## Classes natives Android

Listez les classes Android précompilées dans le fichier `nsgo.yaml` de l'application pour utiliser une `View` personnalisée depuis `core.Native`.

```yaml
android:
  classes: [java/BadgeView.jar, java/Helpers.dex]
```

Les chemins sont relatifs à `nsgo.yaml` sauf s'ils sont absolus. Chaque chemin désigne un fichier `.dex` ou un JAR contenant le `classes.dex` racine, `classes2.dex` et les fragments suivants générés par D8. Préparez ces fichiers avec D8 en utilisant `--min-api 28`. Sur arm64, NSGo assemble l'APK ou l'App Bundle à partir de ces fichiers précompilés avec Go seul. Les sessions de développement Android recompilent lorsqu'un fichier listé change. Pour un AAR intégré, la compilation Android de l'hôte fournit ses dépendances Java. [Documentation D8](https://developer.android.com/tools/d8)

L'[exemple natif Android](https://github.com/nsgo-dev/nsgo/tree/main/examples/android-native) enregistre une classe dotée d'un constructeur public `Context` et la configure avec une prop Go.
