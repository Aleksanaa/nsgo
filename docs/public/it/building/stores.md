---
title: Store di app
description: Compila pacchetti per gli store, pubblica su Google Play e App Store Connect, scrivi le schede e distribuisci pacchetti di risorse e depot di Steam.
group: Compilazione e rilascio
order: 85
---

## Pacchetti per gli store

`-channel store` (o `updates.channel: store`) compila pacchetti per gli store, che gestiscono gli aggiornamenti, invece degli installer:

| Target | Pacchetto |
| --- | --- |
| macOS | Un `.pkg` in sandbox per il Mac App Store |
| Windows | Un `.msix` per il Microsoft Store, che lo firma |
| Linux | Un `.flatpak`, più un manifest per Flathub |
| Android | Un App Bundle `.aab` per Google Play, firmato con la tua chiave di caricamento |

Ogni store richiede qualche impostazione:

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

- Google Play richiede l'API 36, quella predefinita.
- Firma il pacchetto Mac con `sign.macos_profile`. Con i widget, aggiungi un `sign.widgets_profile` macOS che condivide `apple.app_group`.
- `-target macos` scrive un `.pkg` universale; `-target android_arm64,android_x64` un `.aab` universale.
- Carica il `.msix` in Partner Center e l'`.aab` in Play Console, o pubblica come sotto. Invia `flatpak/<id>.yml` a Flathub.

## Pubblicare su Google Play

Dai a un account di servizio l'accesso ai rilasci in Play Console ([configurazione](https://developers.google.com/android-publisher/getting_started)), poi:

```sh
nsgo build -target android -channel store
nsgo publish -target android -track internal
```

- Le credenziali vengono da `NSGO_PLAY_SERVICE_ACCOUNT`, un file di chiave o il suo JSON, altrimenti dalle Application Default Credentials di Google, come Workload Identity Federation in CI.
- `-track` è `internal`, `production` o un test chiuso.
- `-rollout 0.1` avvia un rilascio graduale:

```sh
nsgo publish -target android -track production -rollout 0.1 \
  -release-name "1.4" -in-app-update-priority 3
```

Gestisci il rilascio più tardi senza ricaricare:

```sh
nsgo publish -target android -track production -rollout-action increase -rollout 0.25
nsgo publish -target android -track production -rollout-action halt
nsgo publish -target android -track production -rollout-action resume
nsgo publish -target android -track production -rollout-action complete
```

## Schede degli store

Tieni titoli, descrizioni, note di rilascio e screenshot nel repository, in `store/`:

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

```sh
nsgo publish -store all -dry-run                  # validate lengths, locales and media without uploading
nsgo publish -store appstore,play                 # validate and upload to App Store Connect and Google Play
nsgo publish -store play -track production -version-code 10400
```

`-dry-run` verifica lunghezze, lingue e media senza caricare. App Store Connect usa `NSGO_APP_STORE_KEY`, `NSGO_APP_STORE_KEY_ID` e `NSGO_APP_STORE_ISSUER`, o la chiave di notarizzazione.

### Conformità agli store

Tieni traccia dei questionari di ogni store; una build per gli store ti ricorda quelli ancora a `false`:

```yaml
compliance:
  app_store: { age_rating: false }
  google_play: { data_safety: false }
  steam: { content_survey: false }
```

Compila le risposte di Apple su [classificazione per età](https://developer.apple.com/help/app-store-connect/manage-app-information/set-an-app-age-rating), [privacy](https://developer.apple.com/help/app-store-connect/manage-app-information/manage-app-privacy) e [crittografia](https://developer.apple.com/help/app-store-connect/manage-app-information/determine-and-upload-app-encryption-documentation), la [Sicurezza dei dati](https://support.google.com/googleplay/android-developer/answer/10787469) di Google e il [Content Survey](https://partner.steamgames.com/doc/gettingstarted/contentsurvey) di Steam. `apple.info.ITSAppUsesNonExemptEncryption` risponde alla domanda sulla crittografia nella build.

## App Store Connect

Firma un IPA iOS con un profilo App Store, o un `.pkg` macOS con la tua identità di installer, poi carica:

```sh
nsgo publish ios path/to/Hello.ipa
nsgo publish macos path/to/Hello.pkg
```

Lo strumento verifica il numero di build e riporta l'elaborazione per TestFlight. Aumenta `build_number` a ogni caricamento. Invia in revisione in App Store Connect.

Buono a sapersi:

- Ogni bundle Apple porta un manifest della privacy; `apple.privacy` aggiunge le dichiarazioni della tua app.
- Gli effetti ai bordi dello scorrimento e alcune sfocature di sfondo usano API private di Core Animation, come i controlli di Apple stessa; la revisione dell'App Store potrebbe obiettare.
- `apple.multiple_scenes: true` permette agli utenti iPad di aprire più finestre dell'app.

## Pacchetti di risorse degli store

Le risorse grandi possono scaricarsi separatamente dall'app di base, su Android e iOS:

```yaml
mobile:
  asset_packs:
    - {name: levels, dir: resources/levels, delivery: install-time}
    - {name: voices, dir: large-assets/voices, delivery: fast-follow}
```

- `install-time` arriva con l'app; `fast-follow` subito dopo.
- Leggile da una goroutine con `mobile.AssetPackReady` e `mobile.OpenAssetPackFile`.
- iOS richiede Xcode 26, un App Group e `sign.asset_packs_profile`; carica i file `.aar` con l'IPA ([guida di Apple](https://developer.apple.com/documentation/backgroundassets/creating-managed-asset-packs)).

## Depot di Steam

```sh
nsgo build -channel steam -target macos_universal,windows_x64,linux_x64
```

Carica ogni cartella `dist/<name>-<version>-<target>` nel suo depot. Steam gestisce gli aggiornamenti. I depot Linux x64 portano GTK 4 per lo Steam Linux Runtime; tieni `nsgo-gtk/` accanto al launcher. Per i test locali, imposta `steam: {app_id: 480}` con il tuo App ID.
