---
title: nsgo.yaml
description: "Il file di progetto che ogni compilazione legge: destinazioni, flag e tag di compilazione, versioni minime dei sistemi, icone e schermata di avvio."
group: Compilazione e rilascio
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

## Destinazioni

Un semplice nome del sistema operativo in `targets` — o in `nsgo build -target` e `nsgo check -target` — indica le sue architetture (`windows` equivale a `windows_arm64` e `windows_x64`; `android` è solo `android_arm64`, poiché la build x86_64 richiede un NDK). `macos_universal`, che `macos` e `all` tralasciano, compila entrambe le architetture macOS e le unisce in un'unica app, incluse le sue librerie e i suoi widget. Il canale Steam usa il bundle universale dell'app. Le build con installer lo racchiudono in un'unica immagine disco, con un solo feed Sparkle sul canale diretto. `nsgo test -target` accetta anche il nome dell'architettura per cui vengono eseguiti i suoi test: quella della macchina corrente per un sistema operativo desktop e `arm64` per Android, quindi `windows_x64` esegue il target `windows` su una macchina Windows x64, mentre un'architettura per cui il target non può essere eseguito viene rifiutata indicando il nome da usare.

## Flag, tag e flag del linker

I flag sostituiscono i valori che nominano, come `-target`, `-version` o `-output`; `-h` li elenca tutti.

`build.ldflags` contiene i flag del linker propri dell'app, ciascuno scritto nella forma accettata da `-ldflags` di `go build`, come `-X main.releaseDate=2026-11-17` o `-X 'main.channel=beta builds'`. Ogni build che effettua il link dell'app li utilizza: `dev` e i suoi ricaricamenti, `build` anche con `-embed` e `test` anche con `-target`, su ogni target. `-ldflags` su `build` e `test` si aggiunge a essi anziché sostituirli, e può essere ripetuto per aggiungerne altri. Vengono inseriti prima dei flag `-X` dello strumento stesso e il linker conserva l'ultimo valore per ciascuna variabile, così nome, ID e versione in `core.App` restano quelli di `nsgo.yaml`. Lo strumento passa a Go il proprio `-ldflags`, che sostituisce quello eventualmente presente in `GOFLAGS`, quindi i flag del linker vanno inseriti qui; in un `test` headless il flag `-ldflags` dopo la directory appartiene a `go test` e li sostituisce tutti.

Ogni comando `go` eseguito dallo strumento per l'app utilizza `build.tags`, in `dev` e nei suoi ricaricamenti, in `build` anche con `-embed`, in `test` anche con `-target` e in `check`, su ogni target. I tag propri di NSGo, come `nsgodev` in `dev` o `nsgotest` nei test sui target, vengono aggiunti a essi, così come i tag di `-tags` in `GOFLAGS`, che altrimenti verrebbero sostituiti; il resto di `GOFLAGS` si applica così com'è.

Ogni build accetta anche i flag propri di NSGo all'avvio, come `--nsgo-fps` ([Esecuzione e debug](../debugging.md#flag-di-ogni-build)). In `nsgo dev`, Comando/Control+R ricarica da ogni finestra aperta e resta disponibile dopo la chiusura della vista principale quando un'altra finestra mantiene attiva una funzione dell'app.

## Versioni minime dei sistemi

`apple.info.LSMinimumSystemVersion` innalza la versione minima del pacchetto macOS, e `apple.info.MinimumOSVersion` innalza quella del pacchetto iOS, tvOS o watchOS selezionato. Scrivi stringhe di versione tra virgolette, come `"14.2"` o `"18.0"`, con da una a tre componenti numeriche. I limiti minimi del runtime sono macOS 13.0 (Go 1.27), iOS 15.0, tvOS 17.0 e watchOS 26.0; valori inferiori o malformati fanno fallire la build. La chiave mobile deve soddisfare la soglia minima di ogni target mobile selezionato. Le App Clip mantengono la propria chiave `app_clip.minimum`. I valori raggiungono i metadati del pacchetto, la compilazione degli asset, i progetti di firma e il linker dell'app; anche i framework iOS incorporati li utilizzano, con Mac Catalyst almeno alla versione 16.0 per il runtime macOS 13 di Go.

## Icone

`icon.windows` e `icon.linux` selezionano PNG quadrati per i rispettivi pacchetti dell'app, la grafica degli installer e i loghi negli store. Come valore predefinito usano `assets/IconWindows.png` e `assets/IconLinux.png`, poi ripiegano su `icon.png`; `dev.icon` accetta le stesse impostazioni e file predefiniti `-dev`. `icon.android.png` seleziona una bitmap Android in modo indipendente, anche quando non sono configurati livelli adattivi. Gli altri target mantengono il fallback condiviso `icon.png`.

L'icona di Apple TV è una scheda a livelli, non un quadrato: `tvos` accetta il formato `.brandassets` di Xcode, i suoi stack `App Icon` e le immagini top shelf, oppure un'immagine larga ad esempio 1280×768, che lo strumento disegna adattandola alla scheda sopra il colore dei bordi e centra nelle immagini top shelf. In assenza di entrambi, il PNG occupa tre quarti dell'altezza della scheda. Apple Watch maschera la propria icona in un cerchio, quindi `watchos` accetta un `.icon` disegnato per i cerchi di watchOS o un PNG quadrato; senza di esso l'app usa `apple`, poi `png`. Entrambi ripiegano su `assets/AppIconTV.*` e `assets/AppIconWatch.*`, come fanno `apple` e `png`.

Su Android, `icon.android.foreground` e `background` rendono adattiva l'icona del launcher, così i launcher la mascherano nella propria forma e la spostano a piacere anziché rimpicciolire `png` su una base propria. Ogni livello è un quadrato di 108 dp, un PNG scalato a 432 px; il launcher mostra i 72 dp centrali, 288 px, e li maschera secondo una forma che può tagliare tutto ciò che si trova fuori dai 66 dp centrali, 264 px, quindi mantieni il logo all'interno di quel cerchio e lascia che lo sfondo riempia l'intero quadrato. `background` è un PNG o un colore come `"#1F1F1F"`. `monochrome`, una forma di cui conta soltanto il canale alfa, è ciò che Android 13 e versioni successive colorano quando l'utente attiva le icone a tema; senza di essa l'icona mantiene i propri colori. Il pacchetto conserva `icon.android.png`, oppure `icon.png`, come semplice icona bitmap, che nessun launcher di Android 9 o successivo (la versione più vecchia su cui gira NSGo) sceglie al posto di quella adattiva; senza `png`, lo strumento la disegna sovrapponendo il primo piano allo sfondo. Senza livelli adattivi, il launcher mostra la bitmap Android o il `png` condiviso.

## Schermata di avvio

Imposta `launch_screen` per mostrare uno sfondo opaco, un PNG centrato o entrambi su iOS e Android 12 o versioni successive. I percorsi delle immagini sono relativi a `nsgo.yaml`. L'immagine si adatta proporzionalmente all'interno di 128 × 128 punti o dp. Un PNG trasparente con il lato più lungo di almeno 512 pixel la mantiene nitida sugli schermi ad alta densità.

```yaml
launch_screen:
  background: "#F5F1EA"
  image: assets/Launch.png
  dark:
    background: "#201C26"
    image: assets/LaunchDark.png
```

Il sistema seleziona l'aspetto a meno che `appearance` non lo fissi. Ometti uno dei campi `dark` per riutilizzare il valore corrispondente. Uno sfondo o un'immagine omessi mantengono il valore predefinito della piattaforma. Le app incorporate ottengono la propria schermata di avvio dall'host.

## HTTP in chiaro su Android

`android.uses_cleartext_traffic: true` abilita per un APK o App Bundle l'HTTP in chiaro verso qualsiasi host, impostando sia il flag del manifest sia la relativa politica di sicurezza di rete. Senza questa abilitazione esplicita, `android.loopback_cleartext: true` consente l'HTTP in chiaro solo da `localhost`, `127.0.0.1` e `::1`, ad esempio per video serviti dall'app stessa. La politica solo loopback nega il traffico in chiaro verso altri host; l'abilitazione per tutti gli host prevale quando entrambe le impostazioni sono vere. Per un AAR incorporato, configura la politica di sicurezza di rete Android dell'app host.

## Classi native Android

Elenca le classi Android precompilate nel file `nsgo.yaml` dell'app per usare una `View` personalizzata da `core.Native`.

```yaml
android:
  classes: [java/BadgeView.jar, java/Helpers.dex]
```

I percorsi sono relativi a `nsgo.yaml` a meno che non siano assoluti. Ciascun percorso indica un file `.dex` o un JAR contenente `classes.dex` alla radice, `classes2.dex` e gli shard successivi di D8. Prepara questi file con D8 usando `--min-api 28`. Su arm64, NSGo compila l'APK o l'App Bundle da questi file precompilati usando il solo Go. Le sessioni di sviluppo Android ricompilano quando un file elencato cambia. Per un AAR incorporato, la build Android dell'host fornisce le proprie dipendenze Java. [Documentazione di D8](https://developer.android.com/tools/d8)

L'[esempio nativo Android](https://github.com/nsgo-dev/nsgo/tree/main/examples/android-native) registra una classe con un costruttore pubblico `Context` e la configura tramite una prop Go.
