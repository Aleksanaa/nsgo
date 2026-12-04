---
title: nsgo.yaml
description: "El archivo de proyecto que lee cada compilación: destinos, flags y etiquetas de compilación, versiones mínimas del sistema, iconos y la pantalla de inicio."
group: Compilación y publicación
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

## Destinos

Un nombre de sistema operativo sin arquitectura en `targets` —o en `nsgo build -target` y `nsgo check -target`— equivale a sus arquitecturas (`windows` es `windows_arm64` y `windows_x64`; `android` es solo `android_arm64`, ya que la compilación x86_64 necesita un NDK). `macos_universal`, que `macos` y `all` omiten, compila ambas arquitecturas de macOS y las une en una sola aplicación, incluidas sus bibliotecas y widgets. El canal de Steam usa el paquete de aplicación universal. Las compilaciones de instalador lo empaquetan en una sola imagen de disco, con un único feed de Sparkle en el canal directo. `nsgo test -target` también admite el nombre de la arquitectura para la que se ejecutan sus pruebas: la de un sistema de escritorio en la arquitectura de esta máquina y la de Android en `arm64`, de modo que `windows_x64` ejecuta el destino `windows` en una máquina Windows x64, mientras que una arquitectura para la que el destino no se ejecuta se rechaza indicando el nombre correcto.

## Flags, etiquetas y flags del enlazador

Las marcas reemplazan los valores que nombran, como `-target`, `-version` o `-output`; `-h` las enumera todas.

`build.ldflags` contiene las marcas de enlazador propias de la aplicación, escritas tal como las acepta `-ldflags` de go build, como `-X main.releaseDate=2026-11-17` o `-X 'main.channel=beta builds'`. Toda compilación que enlaza la aplicación las aplica: `dev` y sus recargas, `build` también con `-embed` y `test` también con `-target`, en todos los destinos. `-ldflags` en `build` y `test` se añade a ellas en lugar de reemplazarlas, y puede repetirse para añadir más. Van antes de las marcas `-X` propias de la herramienta, y el enlazador conserva la última de cada variable, de modo que el nombre, el ID y la versión en `core.App` sigan siendo los de `nsgo.yaml`. La herramienta pasa a Go su propio `-ldflags`, que reemplaza al de `GOFLAGS`, por lo que las marcas de enlazador pertenecen aquí; el `-ldflags` de un `test` sin interfaz gráfica después del directorio pertenece a go test y las reemplaza todas.

Cada comando de Go que ejecuta la herramienta para la aplicación usa `build.tags`, en `dev` y sus recargas, en `build` también con `-embed`, en `test` también con `-target` y en `check`, en todos los destinos. Se añaden las etiquetas propias de NSGo, como `nsgodev` en `dev` o `nsgotest` en pruebas de destino, así como las etiquetas de `-tags` en `GOFLAGS`, que de otro modo serían reemplazadas; el resto de `GOFLAGS` se aplica tal cual.

Toda compilación acepta también las marcas propias de NSGo al iniciarse, como `--nsgo-fps` ([Ejecución y depuración](../debugging.md#banderas-de-todas-las-compilaciones)). En `nsgo dev`, Comando/Control+R recarga desde cualquier ventana abierta y sigue disponible después de cerrar la vista principal cuando otra ventana mantiene en ejecución una función de la aplicación.

## Versiones mínimas del sistema

`apple.info.LSMinimumSystemVersion` eleva la versión mínima del paquete macOS, y `apple.info.MinimumOSVersion` eleva la del paquete iOS, tvOS o watchOS seleccionado. Escribe cadenas de versión entre comillas, como `"14.2"` o `"18.0"`, con una a tres partes numéricas. Los mínimos del entorno de ejecución son macOS 13.0 (Go 1.27), iOS 15.0, tvOS 17.0 y watchOS 26.0; valores inferiores o mal formados producen un error. La clave móvil debe cumplir el mínimo de cada destino móvil seleccionado. Los App Clips conservan su propio `app_clip.minimum`. Los valores llegan a los metadatos del paquete, la compilación de activos, los proyectos de firma y el enlazador de la aplicación; los frameworks incrustados de iOS también los utilizan, con Mac Catalyst al menos en 16.0 para el entorno de ejecución de macOS 13 de Go.

## Iconos

`icon.windows` e `icon.linux` seleccionan archivos PNG cuadrados para sus paquetes de aplicación, material gráfico de instaladores y logotipos de tienda. Sus valores predeterminados son `assets/IconWindows.png` y `assets/IconLinux.png`, y si no existen recurren a `icon.png`; `dev.icon` acepta la misma configuración y archivos predeterminados `-dev`. `icon.android.png` selecciona un mapa de bits de Android de forma independiente, incluso cuando no hay capas adaptativas configuradas. Los demás destinos conservan el recurso alternativo compartido `icon.png`.

El icono de Apple TV es una tarjeta por capas, no un cuadrado: `tvos` acepta el `.brandassets` de Xcode, sus pilas `App Icon` e imágenes de estante superior, o una imagen ancha como 1280×768, que la herramienta dibuja ajustada a la tarjeta sobre el color de sus bordes y centrada en las imágenes del estante superior. Sin ninguno de los dos, el PNG se sitúa a tres cuartos de la altura de la tarjeta. Apple Watch recorta su icono en círculo, por lo que `watchos` acepta un `.icon` diseñado para los círculos de watchOS o un PNG cuadrado; sin él, la aplicación usa `apple` y luego `png`. Ambos recurren por defecto a `assets/AppIconTV.*` y `assets/AppIconWatch.*`, igual que hacen `apple` y `png`.

En Android, `icon.android.foreground` y `background` crean un icono de lanzador adaptativo, de modo que los lanzadores lo enmascaran con su forma y lo mueven como prefieran en lugar de reducir `png` dentro de un marco propio. Cada capa es un cuadrado de 108 dp, un PNG escalado a 432 px; el lanzador muestra los 72 dp centrales (288 px) y los recorta con una forma que puede invadir todo lo que quede fuera de los 66 dp centrales (264 px), así que mantén el logotipo dentro de ese círculo y deja que el fondo rellene todo el cuadrado. `background` es un PNG o un color como `"#1F1F1F"`. `monochrome`, una silueta en la que solo cuenta el canal alfa, es lo que Android 13 y posteriores tiñen cuando el usuario activa los iconos temáticos; sin ella, el icono conserva allí sus colores. El paquete conserva `icon.android.png`, o en su defecto `icon.png`, como icono de mapa de bits plano, que ningún lanzador de Android 9 o posterior —la versión más antigua en la que funciona NSGo— elige por encima del adaptativo; sin `png`, la herramienta lo dibuja superponiendo el primer plano sobre el fondo. Sin capas adaptativas, el lanzador muestra el mapa de bits de Android o el `png` compartido.

## Pantalla de inicio

Configura `launch_screen` para mostrar un fondo opaco, un PNG centrado o ambos en iOS y Android 12 o posterior. Las rutas de imagen son relativas a `nsgo.yaml`. La imagen se ajusta proporcionalmente dentro de 128 × 128 puntos o dp. Un PNG transparente con un lado mayor de al menos 512 píxeles se mantiene nítido en pantallas de alta densidad.

```yaml
launch_screen:
  background: "#F5F1EA"
  image: assets/Launch.png
  dark:
    background: "#201C26"
    image: assets/LaunchDark.png
```

El sistema elige la apariencia salvo que `appearance` la fije. Omite cualquiera de los campos de `dark` para reutilizar el valor correspondiente. Un fondo o una imagen omitidos conservan el valor predeterminado de la plataforma. Las aplicaciones incrustadas obtienen su pantalla de inicio del anfitrión.

## HTTP sin cifrar en Android

`android.uses_cleartext_traffic: true` habilita HTTP plano hacia cualquier host en un APK o App Bundle, estableciendo tanto la marca del manifiesto como su política de seguridad de red. Sin esa habilitación, `android.loopback_cleartext: true` permite HTTP plano únicamente desde `localhost`, `127.0.0.1` y `::1`, como un vídeo servido por la propia aplicación. La política exclusiva de loopback deniega el tráfico en claro a otros hosts; la habilitación para todos los hosts tiene prioridad cuando ambos ajustes son verdaderos. Para un AAR incrustado, configura la política de seguridad de red de Android de la aplicación anfitriona.

## Clases nativas de Android

Enumera clases de Android precompiladas en el `nsgo.yaml` de la aplicación para usar una `View` personalizada desde `core.Native`.

```yaml
android:
  classes: [java/BadgeView.jar, java/Helpers.dex]
```

Las rutas son relativas a `nsgo.yaml` salvo que sean absolutas. Cada ruta designa un archivo `.dex` o un JAR que contenga el `classes.dex` raíz, `classes2.dex` y fragmentos posteriores de D8. Prepara esos archivos con D8 usando `--min-api 28`. En arm64, NSGo compila el APK o App Bundle a partir de estos archivos precompilados solo con Go. Las sesiones de desarrollo en Android recompilan cuando cambia alguno de los archivos listados. Para un AAR incrustado, la compilación Android del anfitrión aporta sus dependencias Java. [Documentación de D8](https://developer.android.com/tools/d8)

El [ejemplo nativo de Android](https://github.com/nsgo-dev/nsgo/tree/main/examples/android-native) registra una clase con un constructor público `Context` y la configura mediante una propiedad de Go.
