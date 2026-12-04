---
title: nsgo.yaml
description: "Die Projektdatei, die jeder Build liest: Ziele, Build-Flags und -Tags, minimale Systemversionen, Symbole und der Startbildschirm."
group: Erstellen und veröffentlichen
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

## Ziele

Ein reiner Betriebssystemname in `targets` – oder in `nsgo build -target` sowie `nsgo check -target` – steht für dessen Architekturen (`windows` bedeutet `windows_arm64` und `windows_x64`; `android` nur `android_arm64`, da der x86_64-Build ein NDK erfordert). `macos_universal`, das von `macos` und `all` ausgelassen wird, baut beide macOS-Architekturen und fügt sie zu einer einzigen App zusammen, einschließlich ihrer Bibliotheken und Widgets. Der Steam-Kanal nutzt das Universal-App-Bundle. Installer-Builds verpacken es in ein einziges Disk-Image mit einem Sparkle-Feed auf dem Direct-Kanal. `nsgo test -target` nimmt ebenfalls den Namen der Architektur entgegen, für die die Tests laufen: bei einem Desktop-OS auf der Architektur dieser Maschine und bei Android auf `arm64`, sodass `windows_x64` das `windows`-Ziel auf einer x64-Windows-Maschine ausführt, während eine Architektur, für die das Ziel nicht läuft, mit dem zu verwendenden Namen abgelehnt wird.

## Flags, Tags und Linker-Flags

Flags ersetzen die jeweils benannten Werte wie `-target`, `-version` oder `-output`; `-h` listet alle auf.

`build.ldflags` enthält die eigenen Linker-Flags der App, jeweils so geschrieben, wie `go build -ldflags` sie entgegennimmt, etwa `-X main.releaseDate=2026-11-17` oder `-X 'main.channel=beta builds'`. Jeder Build, der die App linkt, übernimmt sie: `dev` samt seinen Reloads, `build` (auch mit `-embed`) und `test` (auch mit `-target`) auf jeder Zielplattform. `-ldflags` bei `build` und `test` ergänzt sie statt sie zu ersetzen – mehrfach angegeben für weitere Flags. Sie stehen vor den eigenen `-X`-Flags des Werkzeugs, und der Linker behält den letzten Wert einer Variable bei, sodass Name, ID und Version in `core.App` die aus `nsgo.yaml` bleiben. Das Werkzeug übergibt `go` seine eigenen `-ldflags`, was ein Flag in `GOFLAGS` ersetzt – Linker-Flags gehören daher hierher; ein `-ldflags` nach dem Verzeichnis bei einem Headless-`test` gehört zu `go test` und ersetzt alle.

Jeder `go`-Befehl, den das Werkzeug für die App ausführt, übernimmt `build.tags` – in `dev` samt seinen Reloads, in `build` (auch mit `-embed`), in `test` (auch mit `-target`) und in `check`, auf jeder Zielplattform. NSGos eigene Tags wie `nsgodev` in `dev` oder `nsgotest` in Zielplattform-Tests werden hinzugefügt, ebenso wie die Tags aus `-tags` in `GOFLAGS`, die sonst ersetzt würden; der Rest von `GOFLAGS` gilt unverändert.

Jeder Build akzeptiert beim Start zudem NSGos eigene Flags wie `--nsgo-fps` ([Ausführen und Debuggen](../debugging.md#flags-jedes-builds)). In `nsgo dev` lädt Command/Control+R aus jedem offenen Fenster neu und bleibt auch nach dem Schließen der Haupt-View verfügbar, solange ein anderes Fenster eine App-Funktion aktiv hält.

## Minimale Systemversionen

`apple.info.LSMinimumSystemVersion` hebt das Minimum des macOS-Pakets an, und `apple.info.MinimumOSVersion` hebt das des gewählten iOS-, tvOS- oder watchOS-Pakets an. Schreiben Sie in Anführungszeichen gesetzte Versionszeichenketten wie `"14.2"` oder `"18.0"` mit ein bis drei numerischen Teilen. Die Laufzeit-Untergrenzen sind macOS 13.0 (Go 1.27), iOS 15.0, tvOS 17.0 und watchOS 26.0; niedrigere oder fehlerhafte Werte schlagen fehl. Der Mobile-Schlüssel muss die Untergrenze jedes ausgewählten mobilen Ziels erfüllen. App Clips behalten ihr eigenes `app_clip.minimum`. Die Werte gelangen in Paket-Metadaten, Asset-Kompilierung, Signaturprojekte und den Linker der App; eingebettete iOS-Frameworks nutzen sie ebenfalls, mit Mac Catalyst mindestens 16.0 für Gos macOS-13-Laufzeit.

## Symbole

`icon.windows` und `icon.linux` wählen quadratische PNGs für die jeweiligen App-Pakete, Installer-Grafiken und Store-Logos. Standardmäßig nutzen sie `assets/IconWindows.png` und `assets/IconLinux.png` und fallen sonst auf `icon.png` zurück; `dev.icon` akzeptiert dieselben Einstellungen sowie `-dev`-Standarddateien. `icon.android.png` wählt unabhängig eine Android-Bitmap aus, auch wenn keine adaptiven Ebenen konfiguriert sind. Andere Zielplattformen behalten den gemeinsamen Fallback `icon.png`.

Das Icon eines Apple TV ist eine mehrschichtige Karte, kein Quadrat: `tvos` akzeptiert Xcodes `.brandassets` mit seinen `App Icon`-Stapeln und Top-Shelf-Bildern oder ein breites Bild wie 1280×768, das das Werkzeug über seine Randfarbe passend in die Karte einpasst und auf den Top-Shelf-Bildern zentriert. Fehlt beides, sitzt das PNG auf drei Vierteln der Kartenhöhe. Eine Apple Watch maskiert ihr Icon kreisförmig, sodass `watchos` eine speziell für die Kreise von watchOS gestaltete `.icon`-Datei oder ein quadratisches PNG erwartet; ohne sie verwendet die App `apple`, dann `png`. Beide fallen wie `apple` und `png` auf `assets/AppIconTV.*` und `assets/AppIconWatch.*` zurück.

Auf Android machen `icon.android.foreground` und `background` das Launcher-Icon adaptiv, sodass Launcher es in ihre eigene Form maskieren und nach Belieben bewegen, statt `png` auf eine eigene Grundplatte zu schrumpfen. Jede Ebene ist 108 dp quadratisch, ein auf 432 px skaliertes PNG; der Launcher zeigt die mittleren 72 dp (288 px) und maskiert auf eine Form, die alles außerhalb der mittleren 66 dp (264 px) abschneiden kann – halten Sie das Logo also innerhalb dieses Kreises und lassen Sie den Hintergrund das gesamte Quadrat ausfüllen. `background` ist ein PNG oder eine Farbe wie `"#1F1F1F"`. `monochrome`, eine Form, bei der allein der Alpha-Kanal zählt, färben Android 13 und neuer ein, wenn Nutzende thematisierte Icons aktivieren; ohne sie behält das Icon dort seine Farben. Das Paket behält `icon.android.png`, sonst `icon.png`, als einfaches Bitmap-Icon, das kein Launcher ab Android 9 – der ältesten von NSGo unterstützten Version – gegenüber dem adaptiven vorzieht; ohne `png` rendert das Werkzeug es aus Vorder- über Hintergrund. Ohne adaptive Ebenen zeigt der Launcher das Android-Bitmap oder das gemeinsame `png`.

## Startbildschirm

Setzen Sie `launch_screen`, um auf iOS sowie ab Android 12 einen deckenden Hintergrund, ein zentriertes PNG oder beides anzuzeigen. Bildpfade sind relativ zu `nsgo.yaml`. Das Bild passt sich proportional in 128 × 128 Punkte bzw. dp ein. Ein transparentes PNG mit einer längsten Seite von mindestens 512 Pixeln bleibt auf hochauflösenden Bildschirmen scharf.

```yaml
launch_screen:
  background: "#F5F1EA"
  image: assets/Launch.png
  dark:
    background: "#201C26"
    image: assets/LaunchDark.png
```

Das System wählt das Erscheinungsbild, sofern `appearance` es nicht festlegt. Lassen Sie ein Feld unter `dark` weg, um den entsprechenden hellen Wert wiederzuverwenden. Ein weggelassener Hintergrund oder ein weggelassenes Bild behält den Standard der Plattform bei. Eingebettete Apps erhalten ihren Startbildschirm vom Host.

## Unverschlüsseltes HTTP unter Android

`android.uses_cleartext_traffic: true` erlaubt einer APK oder einem App Bundle unverschlüsseltes HTTP zu jedem Host und setzt sowohl das Manifest-Flag als auch die Netzwerksicherheitsrichtlinie. Ohne diese Freigabe erlaubt `android.loopback_cleartext: true` unverschlüsseltes HTTP nur zu `localhost`, `127.0.0.1` und `::1`, etwa für von der App selbst bereitgestellte Videos. Die reine Loopback-Richtlinie untersagt Klartextverbindungen zu anderen Hosts; die Freigabe für alle Hosts hat Vorrang, wenn beide Einstellungen wahr sind. Bei einem eingebetteten AAR konfigurieren Sie die Netzwerksicherheitsrichtlinie der Host-App.

## Native Android-Klassen

Listen Sie vorkompilierte Android-Klassen in der `nsgo.yaml` der App auf, um eine eigene View über `core.Native` zu verwenden.

```yaml
android:
  classes: [java/BadgeView.jar, java/Helpers.dex]
```

Pfade sind relativ zu `nsgo.yaml`, sofern nicht absolut angegeben. Jeder Pfad benennt eine `.dex`-Datei oder ein JAR mit den von D8 erzeugten `classes.dex`, `classes2.dex` und weiteren Shards auf oberster Ebene. Bereiten Sie diese Dateien mit D8 unter Angabe von `--min-api 28` vor. Auf arm64 baut NSGo die APK oder das App Bundle aus diesen vorkompilierten Dateien allein mit Go. Android-Entwicklungssitzungen bauen neu, sobald sich eine aufgeführte Datei ändert. Bei einem eingebetteten AAR stellt der Android-Build des Hosts seine Java-Abhängigkeiten bereit. [D8-Dokumentation](https://developer.android.com/tools/d8)

Das [Android-Native-Beispiel](https://github.com/nsgo-dev/nsgo/tree/main/examples/android-native) registriert eine Klasse mit einem öffentlichen `Context`-Konstruktor und konfiguriert sie über eine Go-Prop.
