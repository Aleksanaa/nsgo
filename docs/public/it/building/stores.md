---
title: App store
description: Compilare pacchetti per gli store, pubblicare su Google Play e App Store Connect, scrivere le schede degli store e distribuire asset pack e depot Steam.
group: Compilazione e rilascio
order: 35
---

`-channel store`, oppure `updates.channel: store`, compila i target desktop e Android per i rispettivi store, che provvedono ad aggiornarli, al posto degli installer e degli script di installazione:

| Target | Pacchetto per lo store |
| --- | --- |
| macOS | `<name>-<version>-macos-<arch>.pkg` per il Mac App Store: l'app nell'App Sandbox, firmata con l'identità del profilo di provisioning e impacchettata con l'identità installer del tuo team |
| Windows | `<name>-<version>-windows-<arch>.msix` per il Microsoft Store, che lo firma al momento della pubblicazione |
| Linux | `<name>-<version>-linux-<arch>.flatpak` installabile, più un `.tar.gz` con AppStream e `flatpak/<id>.yml` per Flathub o flatpak-builder sul runtime di GNOME |
| Android | `<name>-<version>-android-<arch>.aab`, un App Bundle per Google Play firmato con `sign.keystore`, la chiave di upload |

L'MSIX legge il nome visualizzato di ciascuna lingua dalla voce `appName` dei cataloghi, ripiegando sulla lingua sorgente. I suoi loghi per Start, barra delle applicazioni e Store includono varianti al 100%, 125%, 150%, 200% e 400%. Lo strumento scrive il relativo indice delle risorse su macOS; non è necessario alcun Windows SDK.

`-target macos` seleziona entrambe le architetture macOS sul canale store e scrive un unico `<name>-<version>-macos-universal.pkg`, proprio come `-target macos_universal`. Seleziona `-target android_arm64,android_x64` per ottenere un unico `<name>-<version>-android-universal.aab` contenente `arm64-v8a` e `x86_64`. La slice `x86_64` richiede un NDK Android.

```yaml
macos:
  category: public.app-category.productivity  # LSApplicationCategoryType, which the Mac App Store requires
  # entitlements: { com.apple.security.files.downloads.read-write: true }  # beyond the network, the files the user picks and what apple.info explains
windows:
  store:                               # as Partner Center's Product identity lists them
    identity: 12345Example.Hello
    publisher: CN=00000000-0000-0000-0000-000000000000
    publisher_name: Example
  # device_capabilities: [microphone, webcam]  # the devices the app uses, which Windows asks the user for
linux:
  summary: Says hello                  # one line for software centers
  license: MIT                         # an SPDX expression; LicenseRef-proprietary by default
  # flatpak_runtime: "51"              # GNOME's runtime version
android:
  target_sdk: 36                       # the targetSdkVersion Google Play requires
sign:
  macos_profile: assets/MacAppStore.provisionprofile  # the Mac App Store's profile
  # installer: "3rd Party Mac Developer Installer: Example (ABCDE12345)"  # by default the keychain's of the profile's team
```

Quando `android.target_sdk` non è impostato, il runtime ha come target l'API 36. Una build Android App Bundle fallisce al di sotto dell'API 36, richiesta da [Google Play](https://support.google.com/googleplay/android-developer/answer/11926878) per le nuove app mobili e per gli aggiornamenti a partire dal 31 agosto 2026. Una build APK autonoma emette un avviso e prosegue.

Imposta `sign.macos_profile` per firmare il pacchetto Mac per il caricamento. Senza widget, il pacchetto non firmato gira comunque nella sandbox, consentendoti di testare l'accesso al container dell'app, alla rete e ai file scelti dall'utente. Una build per lo store con widget richiede sia `sign.macos_profile` per `<id>` sia un `sign.widgets_profile` macOS per `<id>.widgets`, appartenenti allo stesso team e che concedano `apple.app_group` (predefinito `group.<id>`). Entrambi i bundle usano quel container condiviso; non viene aggiunta alcuna eccezione per la directory home. `-installers=false` mantiene la sandbox e le firme del profilo omettendo il `.pkg` e la relativa identità installer. Carica l'`.msix` nel Partner Center e l'`.aab` in Play Console. Invia `flatpak/<id>.yml` a Flathub una volta che la release contiene gli archivi nominati al suo interno. Anche `flatpak-builder` lo compila in locale. Installa un bundle con `flatpak install --user ./<name>-<version>-linux-<arch>.flatpak`; il runtime corrispondente di GNOME deve essere installato o disponibile da un remote configurato. Le build scrivono il bundle in Go senza bisogno di una toolchain Linux. I pacchetti per gli store usano un'icona trasparente quando manca la grafica e `Utility` quando `linux.categories` non è impostato. Per l'installazione al di fuori dello Store, imposta [`sign.certificate`](signing.md#firmare-i-pacchetti-windows) per firmare l'MSIX; il soggetto del certificato deve corrispondere a `windows.store.publisher` e la macchina destinataria deve considerare attendibile il certificato. Senza impostazioni di firma, è lo Store a firmare il pacchetto caricato.

## Pubblicare su Google Play

Abilita la Google Play Developer API e concedi a un account di servizio l'autorizzazione per rilasciare l'app sul canale (track) scelto. Imposta `NSGO_PLAY_SERVICE_ACCOUNT` sulla chiave JSON dell'account o sul percorso del relativo file chiave. [Configurazione dell'API Google Play](https://developers.google.com/android-publisher/getting_started)

```sh
go tool nsgo build -target android -channel store
go tool nsgo publish -target android -track internal
```

Il comando trova l'App Bundle per la versione del progetto in `build.output/releases`. Passa un percorso `.aab` dopo i flag per selezionare un file quando sono presenti più build. Usa `internal`, `production` oppure l'ID del track di un test chiuso. Il comando legge il pacchetto e il codice di versione dal bundle, richiede un codice superiore a ogni release su quel track, quindi carica il bundle ed effettua il commit della release.

## Schede sugli store

I metadati per gli store (titoli, sottotitoli, descrizioni, parole chiave, note di rilascio, URL, screenshot e anteprime) risiedono nel repository come testo semplice YAML e Markdown sotto `store/` (o `store.dir` in `nsgo.yaml`):

```text
store/
  listing.yaml              # version: 1, default_locale, app_store and google_play settings
  en-US/
    listing.yaml            # version: 1, title, subtitle, short_description, keywords, URLs, media
    description.md          # full description (optional file in place of YAML description)
    release_notes.md        # what's new (optional file in place of YAML release_notes)
    promotional_text.md     # App Store promotional text (optional file)
    screenshots/
  zh-Hans/
    listing.yaml
    description.md
    release_notes.md
    screenshots/
```

Entrambi i file `listing.yaml` richiedono `version: 1` e rifiutano chiavi sconosciute. Le directory di localizzazione canoniche come `zh-Hans` vengono mappate automaticamente al codice di ciascuno store (`zh-Hans` su App Store Connect, `zh-CN` su Google Play) a meno che non vengano sovrascritte per singolo store con `app_store.locale` o `google_play.locale`.

```sh
go tool nsgo publish -store all -dry-run                  # validate lengths, locales and media without uploading
go tool nsgo publish -store appstore,play                 # validate and upload to App Store Connect and Google Play
go tool nsgo publish -store play -track production        # also update release notes on the named Play track
```

La validazione viene eseguita prima di leggere le credenziali o di effettuare qualsiasi richiesta HTTP, verificando campi obbligatori, codici di localizzazione, schemi URL, file multimediali e conteggi (fino a 10 screenshot e 3 anteprime per tipo di display App Store; fino a 8 screenshot per tipo di immagine Google Play) e limiti di caratteri (App Store: titolo 30, sottotitolo 30, parole chiave 100, testo promozionale 170, descrizione 4000, note di rilascio 4000; Google Play: titolo 30, descrizione breve 80, descrizione 4000, note di rilascio 500).

Le credenziali di caricamento provengono esclusivamente dall'ambiente: `NSGO_APP_STORE_KEY`, `NSGO_APP_STORE_KEY_ID` e `NSGO_APP_STORE_ISSUER` (ripiegando sulla chiave di notarizzazione `NSGO_NOTARY_KEY`, `NSGO_NOTARY_KEY_ID` e `NSGO_NOTARY_ISSUER`) per App Store Connect, e `NSGO_PLAY_SERVICE_ACCOUNT` (percorso del file JSON dell'account di servizio o testo JSON) per Google Play.

### Conformità agli store

Usa `nsgo.yaml` per tenere traccia dello stato di ciascun questionario di rilascio.

```yaml
compliance:
  app_store: { age_rating: false }
  google_play: { data_safety: false }
  steam: { content_survey: false }
```

Imposta una voce su `true` dopo aver completato il relativo questionario. Una build corrispondente `-channel store` o `-channel steam` ti ricorda le voci impostate su `false`. Ometti qualsiasi voce che non tracci nel file YAML.

- Completa il [questionario sulla classificazione per età](https://developer.apple.com/help/app-store-connect/manage-app-information/set-an-app-age-rating) e i [dettagli sulla privacy dell'app](https://developer.apple.com/help/app-store-connect/manage-app-information/manage-app-privacy) in App Store Connect.
- Per il [questionario sulla crittografia](https://developer.apple.com/help/app-store-connect/manage-app-information/determine-and-upload-app-encryption-documentation) di Apple, imposta `apple.info.ITSAppUsesNonExemptEncryption` sulla risposta della tua app come booleano YAML. Se Apple invia un codice di approvazione, inseriscilo in `apple.info.ITSEncryptionExportComplianceCode` come stringa. Puoi omettere le chiavi e rispondere al momento del caricamento. Le build per gli store Apple verificano i tipi di queste chiavi e la struttura del manifest della privacy del bundle.
- Completa la sezione [Sicurezza dei dati](https://support.google.com/googleplay/android-developer/answer/10787469) in Play Console. Le app distribuite esclusivamente sul track di test interno sono esenti.
- Completa il [Sondaggio sui contenuti](https://partner.steamgames.com/doc/gettingstarted/contentsurvey) in Steamworks prima di inviare il gioco per la revisione.

## App Store Connect

Crea un'app in App Store Connect e firma un IPA per dispositivo iOS con un profilo di distribuzione App Store oppure un PKG store macOS con l'identità installer del tuo team. Su un Mac con Xcode, imposta `NSGO_APP_STORE_KEY` sul file `.p8` della chiave del tuo team App Store Connect o sul suo testo, `NSGO_APP_STORE_KEY_ID` sul relativo ID chiave e `NSGO_APP_STORE_ISSUER` sul relativo ID emittente; in loro assenza viene usata la chiave di notarizzazione (`NSGO_NOTARY_KEY`, `NSGO_NOTARY_KEY_ID`, `NSGO_NOTARY_ISSUER`), come per le schede sugli store. Concedi a quella chiave l'accesso all'app e l'autorizzazione a caricare le build.

```sh
go tool nsgo publish ios path/to/Hello.ipa
go tool nsgo publish macos path/to/Hello.pkg
```

Lo strumento verifica il numero di build del bundle prima del caricamento, quindi segnala l'esito dell'elaborazione di Apple per TestFlight. Incrementa `build_number` per il caricamento successivo. I numeri di build macOS crescono attraverso tutte le versioni dell'app, mentre su iOS la sequenza può ripartire per una nuova versione. Invia separatamente una build elaborata per l'App Review in App Store Connect. [Guida alla distribuzione di Apple](https://developer.apple.com/documentation/xcode/preparing-your-app-for-distribution)

Su macOS e iOS, gli effetti ai bordi di una vista scorrevole (`Scroll.EdgeEffects`), le sfocature dello sfondo su macOS senza `IOS.BackdropMaterial` e i filtri colore sullo sfondo (da soli o sopra una sfocatura senza `IOS.BackdropMaterial`) disegnano tramite `CABackdropLayer` e `CAFilter` privati di Core Animation, come fanno i materiali e gli effetti ai bordi propri di AppKit e UIKit, poiché nessuna API pubblica sfoca secondo un raggio, varia una sfocatura su una vista o applica una matrice colore allo sfondo. La revisione dell'App Store potrebbe rifiutare le app che usano API private: NSGo le richiama solo per le viste scorrevoli con barre ai bordi e per quei filtri sullo sfondo, ma ogni build macOS e iOS contiene i loro nomi.

Ogni bundle Apple scritto da `build` — l'app, la sua estensione widget, l'App Clip e l'app Apple Watch, nonché un framework `-dynamic` `-embed` — contiene un manifest per la privacy, `PrivacyInfo.xcprivacy`, che dichiara le API con motivazione obbligatoria utilizzate da NSGo e dal runtime Go: preferenze utente (`CA92.1`), timestamp dei file (`C617.1`) e tempo di avvio del sistema (`35F9.1`). `apple.privacy` aggiunge quelle dell'app: `accessed_apis`, i motivi di ciascuna categoria, `tracking`, `tracking_domains` e `collected_data`, voci di `NSPrivacyCollectedDataTypes` secondo la denominazione Apple; un eventuale file `PrivacyInfo.xcprivacy` in `resources/` viene unito a esse anziché sostituito.

Il file `Info.plist` di ogni bundle iOS, tvOS e watchOS scritto da `build` per i dispositivi — quello dell'app, della sua estensione widget e dell'App Clip — include le chiavi `DT` dell'SDK e di Xcode verificate da App Store Connect, lette dallo Xcode che esegue la compilazione, e `UIRequiredDeviceCapabilities: [arm64]`; i bundle per simulatore le omettono e una chiave impostata da `apple.info` mantiene il proprio valore. `apple.multiple_scenes: true` imposta `UIApplicationSupportsMultipleScenes` nel manifest delle scene di un'app iOS, che per impostazione predefinita è falso: su iPad l'utente può quindi aprire più finestre dell'app, e ciascuna mostra di nuovo la vista principale dell'app, con un proprio stato e con i segnali e lo spazio di archiviazione condivisi dell'app, finché l'utente non la chiude.

## Pacchetti di asset per gli store

Dichiara le directory di asset di grandi dimensioni in `mobile.asset_packs`. I file all'interno di tali directory vengono distribuiti separatamente dall'Android App Bundle di base e dall'app iOS. I nomi dei pacchetti iniziano con una lettera minuscola e possono contenere lettere minuscole, cifre e trattini bassi.

```yaml
mobile:
  asset_packs:
    - {name: levels, dir: resources/levels, delivery: install-time}
    - {name: voices, dir: large-assets/voices, delivery: fast-follow}
```

Compila i pacchetti Android con `go tool nsgo build -channel store -target android_arm64`. Usa `bundletool build-apks --local-testing` e `bundletool install-apks` per testare il bundle su un dispositivo. NSGo apre i pacchetti `install-time` installati. I moduli `fast-follow` sono inclusi per la distribuzione tramite Play, mentre la lettura di tali pacchetti dall'SDK Play Asset Delivery è ancora in sospeso.

Su iOS, `go tool nsgo build -target ios` mappa `install-time` sulla politica essential di Apple e `fast-follow` su prefetch, sia alla prima installazione sia agli aggiornamenti. Xcode 26 o successivo compila il downloader Background Assets. Usa un `apple.app_group` condiviso o il valore predefinito `group.<id>`. Sia `sign.profile` dell'app sia `sign.asset_packs_profile` dell'estensione `<id>.assetdownloader` necessitano di quel gruppo. Carica i file `.aar` da `dist/releases` insieme all'IPA usando il flusso di caricamento degli asset pack di App Store Connect. [Creazione di asset pack gestiti](https://developer.apple.com/documentation/backgroundassets/creating-managed-asset-packs)

Da una goroutine, chiama `mobile.AssetPackReady(ctx, "levels")` per verificare la disponibilità e `mobile.OpenAssetPackFile("levels", "intro.map")` per aprire un file relativo alla directory dichiarata. Chiudi il reader restituito dopo l'uso. [Test locale degli asset pack Apple](https://developer.apple.com/documentation/backgroundassets/testing-asset-packs-locally)

## Depot Steam

```sh
go tool nsgo build -channel steam -target macos_universal,windows_x64,linux_x64
```

Imposta `updates.channel: steam` per usare il canale come predefinito. Seleziona target macOS, Windows e Linux. Carica ogni directory `dist/<name>-<version>-<target>` nel rispettivo depot Steam, usando il bundle dell'app su macOS, l'eseguibile su Windows e Linux arm64 e `steam-launch.sh` su Linux x64 come opzione di avvio. Steam gestisce gli aggiornamenti. Le directory non contengono installer, programma di auto-aggiornamento né `steam_appid.txt`.

I depot Linux x64 includono GTK 4 e le relative dipendenze per Steam Linux Runtime 3.0 e 4.0. Il launcher li usa solo quando il sistema non dispone di GTK 4.14 o successivo. Mantieni `nsgo-gtk/` accanto al launcher: la sua directory `licenses/` contiene le licenze delle librerie, i sorgenti da cui sono state compilate e lo script di build, come richiesto dalla LGPL per GLib, Pango e GTK. Linux arm64 richiede la disponibilità di GTK 4 nel proprio runtime.

Per i test locali al di fuori del client Steam, imposta `steam: {app_id: 480}` in `nsgo.yaml`, sostituendo `480` con il tuo App ID Steamworks. `go tool nsgo dev` scrive l'ID in `steam_appid.txt` nella propria directory di build nativa e avvia l'app con quella directory come directory di lavoro. [API Steamworks](https://partner.steamgames.com/doc/api/steam_api), [SteamPipe](https://partner.steamgames.com/doc/sdk/uploading).
