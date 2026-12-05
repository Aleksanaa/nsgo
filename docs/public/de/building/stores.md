---
title: App-Stores
description: Store-Pakete bauen, bei Google Play und App Store Connect veröffentlichen, Einträge schreiben und Asset-Packs und Steam-Depots ausliefern.
group: Erstellen und veröffentlichen
order: 85
---

## Store-Pakete

`-channel store` (oder `updates.channel: store`) baut statt Installern Pakete für die Stores, die Updates übernehmen:

| Ziel | Paket |
| --- | --- |
| macOS | Ein `.pkg` in der Sandbox für den Mac App Store |
| Windows | Ein `.msix` für den Microsoft Store, der es signiert |
| Linux | Ein `.flatpak`, plus ein Manifest für Flathub |
| Android | Ein `.aab`-App-Bundle für Google Play, signiert mit deinem Upload-Schlüssel |

Jeder Store braucht einige Einstellungen:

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

- Google Play verlangt API 36, die Vorgabe.
- Signiere das Mac-Paket mit `sign.macos_profile`. Mit Widgets füge ein macOS-`sign.widgets_profile` hinzu, das `apple.app_group` teilt.
- `-target macos` schreibt ein universelles `.pkg`; `-target android_arm64,android_x64` ein universelles `.aab`.
- Lade das `.msix` im Partner Center und das `.aab` in der Play Console hoch, oder veröffentliche wie unten. Reiche `flatpak/<id>.yml` bei Flathub ein.

## Bei Google Play veröffentlichen

Gib einem Dienstkonto in der Play Console Release-Zugriff ([Einrichtung](https://developers.google.com/android-publisher/getting_started)), dann:

```sh
nsgo build -target android -channel store
nsgo publish -target android -track internal
```

- Zugangsdaten kommen aus `NSGO_PLAY_SERVICE_ACCOUNT`, einer Schlüsseldatei oder ihrem JSON, sonst aus den Application Default Credentials von Google, etwa Workload Identity Federation in CI.
- `-track` ist `internal`, `production` oder ein geschlossener Test.
- `-rollout 0.1` startet einen gestaffelten Rollout:

```sh
nsgo publish -target android -track production -rollout 0.1 \
  -release-name "1.4" -in-app-update-priority 3
```

Steuere den Rollout später, ohne erneut hochzuladen:

```sh
nsgo publish -target android -track production -rollout-action increase -rollout 0.25
nsgo publish -target android -track production -rollout-action halt
nsgo publish -target android -track production -rollout-action resume
nsgo publish -target android -track production -rollout-action complete
```

## Store-Einträge

Halte Titel, Beschreibungen, Versionshinweise und Screenshots im Repository, unter `store/`:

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

`-dry-run` prüft Längen, Sprachen und Medien, ohne hochzuladen. App Store Connect nutzt `NSGO_APP_STORE_KEY`, `NSGO_APP_STORE_KEY_ID` und `NSGO_APP_STORE_ISSUER` oder den Notarisierungsschlüssel.

### Store-Konformität

Verfolge die Fragebögen jedes Stores; ein Store-Build erinnert dich an die, die noch `false` sind:

```yaml
compliance:
  app_store: { age_rating: false }
  google_play: { data_safety: false }
  steam: { content_survey: false }
```

Fülle die Antworten von Apple zu [Altersfreigabe](https://developer.apple.com/help/app-store-connect/manage-app-information/set-an-app-age-rating), [Datenschutz](https://developer.apple.com/help/app-store-connect/manage-app-information/manage-app-privacy) und [Verschlüsselung](https://developer.apple.com/help/app-store-connect/manage-app-information/determine-and-upload-app-encryption-documentation) aus, die [Datensicherheit](https://support.google.com/googleplay/android-developer/answer/10787469) von Google und den [Content Survey](https://partner.steamgames.com/doc/gettingstarted/contentsurvey) von Steam. `apple.info.ITSAppUsesNonExemptEncryption` beantwortet die Verschlüsselungsfrage im Build.

## App Store Connect

Signiere eine iOS-IPA mit einem App-Store-Profil oder ein macOS-`.pkg` mit deiner Installer-Identität, dann lade hoch:

```sh
nsgo publish ios path/to/Hello.ipa
nsgo publish macos path/to/Hello.pkg
```

Das Tool prüft die Build-Nummer und meldet die Verarbeitung für TestFlight. Erhöhe `build_number` bei jedem Upload. Reiche in App Store Connect zur Prüfung ein.

Gut zu wissen:

- Jedes Apple-Bundle trägt ein Datenschutz-Manifest; `apple.privacy` ergänzt die Angaben deiner App.
- Scroll-Randeffekte und einige Hintergrund-Unschärfen nutzen private APIs von Core Animation, wie die Steuerelemente von Apple selbst; die App-Prüfung könnte Einwände haben.
- `apple.multiple_scenes: true` lässt iPad-Nutzer mehrere Fenster der App öffnen.

## Store-Asset-Packs

Große Assets lassen sich getrennt von der Basis-App laden, auf Android und iOS:

```yaml
mobile:
  asset_packs:
    - {name: levels, dir: resources/levels, delivery: install-time}
    - {name: voices, dir: large-assets/voices, delivery: fast-follow}
```

- `install-time` kommt mit der App; `fast-follow` direkt danach.
- Lies sie aus einer Goroutine mit `mobile.AssetPackReady` und `mobile.OpenAssetPackFile`.
- iOS braucht Xcode 26, eine App Group und `sign.asset_packs_profile`; lade die `.aar`-Dateien mit der IPA hoch ([Anleitung von Apple](https://developer.apple.com/documentation/backgroundassets/creating-managed-asset-packs)).

## Steam-Depots

```sh
nsgo build -channel steam -target macos_universal,windows_x64,linux_x64
```

Lade jeden Ordner `dist/<name>-<version>-<target>` in sein Depot hoch. Steam übernimmt Updates. Linux-x64-Depots bringen GTK 4 für die Steam Linux Runtime mit; halte `nsgo-gtk/` neben dem Launcher. Für lokale Tests setze `steam: {app_id: 480}` mit deiner App-ID.
