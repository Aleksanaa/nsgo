---
title: App-Stores
description: Store-Pakete bauen, bei Google Play und App Store Connect veröffentlichen, Store-Einträge schreiben und Asset-Packs und Steam-Depots ausliefern.
group: Erstellen und veröffentlichen
order: 35
---

`-channel store` oder `updates.channel: store` baut die Desktop- und Android-Ziele für deren Stores, die auch die Updates übernehmen, anstelle der Installer und Installationsskripte:

| Zielplattform | Store-Paket |
| --- | --- |
| macOS | `<name>-<version>-macos-<arch>.pkg` für den Mac App Store: die App in der App-Sandbox, signiert mit der Identität des Provisioning-Profils und paketiert mit der Installer-Identität Ihres Teams |
| Windows | `<name>-<version>-windows-<arch>.msix` für den Microsoft Store, der es bei der Veröffentlichung signiert |
| Linux | Installierbares `<name>-<version>-linux-<arch>.flatpak`, plus ein AppStream-tragendes `.tar.gz` und `flatpak/<id>.yml` für Flathub oder `flatpak-builder` auf der GNOME-Laufzeit |
| Android | `<name>-<version>-android-<arch>.aab`, ein App Bundle für Google Play, signiert mit `sign.keystore`, dem Upload-Schlüssel |

Das MSIX liest den Anzeigenamen jeder Sprache aus `appName` der Kataloge und fällt auf die Ausgangssprache zurück. Seine Start-, Taskleisten- und Store-Logos umfassen 100%-, 125%-, 150%-, 200%- und 400%-Varianten. Das Werkzeug schreibt deren Ressourcenindex unter macOS; ein Windows SDK wird nicht benötigt.

`-target macos` wählt auf dem Store-Kanal beide macOS-Architekturen aus und schreibt ein `<name>-<version>-macos-universal.pkg`, genau wie `-target macos_universal`. Wählen Sie `-target android_arm64,android_x64` für ein gemeinsames `<name>-<version>-android-universal.aab` mit `arm64-v8a` und `x86_64`. Der x86_64-Slice erfordert ein Android NDK.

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

Die Laufzeit zielt auf API 36, wenn `android.target_sdk` nicht gesetzt ist. Ein Android-App-Bundle-Build schlägt unterhalb von API 36 fehl, was [Google Play erfordert](https://support.google.com/googleplay/android-developer/answer/11926878) – für neue mobile Apps und Updates ab dem 31. August 2026. Ein eigenständiger APK-Build warnt und fährt fort.

Setzen Sie `sign.macos_profile`, um das Mac-Paket für den Upload zu signieren. Ohne Widgets läuft das unsignierte Paket dennoch in der Sandbox, sodass Sie den Zugriff auf den Container der App, das Netzwerk und von Nutzenden gewählte Dateien testen können. Ein Store-Build mit Widgets erfordert sowohl `sign.macos_profile` für `<id>` als auch ein macOS-`sign.widgets_profile` für `<id>.widgets` vom selben Team, das `apple.app_group` (standardmäßig `group.<id>`) gewährt. Beide Bundles nutzen diesen gemeinsamen Container; es wird keine Home-Verzeichnis-Ausnahme hinzugefügt. `-installers=false` behält Sandbox und Profilsignaturen bei, lässt aber `.pkg` und seine Installer-Identität weg. Laden Sie die `.msix` im Partner Center und das `.aab` in der Play Console hoch. Reichen Sie `flatpak/<id>.yml` bei Flathub ein, sobald das Release die darin genannten Archive enthält. `flatpak-builder` baut es auch lokal. Installieren Sie ein Bundle mit `flatpak install --user ./<name>-<version>-linux-<arch>.flatpak`; die passende GNOME-Laufzeit muss installiert oder über ein konfiguriertes Remote verfügbar sein. Builds schreiben das Bundle in Go ohne Linux-Toolchain. Store-Pakete verwenden ein transparentes Icon, wenn keine Grafik vorhanden ist, und `Utility`, wenn `linux.categories` nicht gesetzt ist. Für die Installation außerhalb des Stores setzen Sie [`sign.certificate`](signing.md#windows-pakete-signieren), um das MSIX zu signieren; dessen Zertifikat-Subjekt muss mit `windows.store.publisher` übereinstimmen, und der Zielrechner muss dem Zertifikat vertrauen. Ohne Signatur-Einstellungen signiert der Store das hochgeladene Paket.

## Bei Google Play veröffentlichen

Aktivieren Sie die Google Play Developer API und erteilen Sie einem Dienstkonto die Berechtigung, die App für den gewählten Track zu veröffentlichen. Setzen Sie `NSGO_PLAY_SERVICE_ACCOUNT` auf den JSON-Schlüssel des Kontos oder den Pfad zu dessen Schlüsseldatei. [Einrichtung der Google Play API](https://developers.google.com/android-publisher/getting_started)

```sh
go tool nsgo build -target android -channel store
go tool nsgo publish -target android -track internal
```

Der Befehl sucht das App Bundle für die Version des Projekts in `build.output/releases`. Übergeben Sie nach den Flags einen `.aab`-Pfad, um bei mehreren Builds eine Datei auszuwählen. Verwenden Sie `internal`, `production` oder die Track-ID eines geschlossenen Tests. Der Befehl liest Paketnamen und Versionscode aus dem Bundle, verlangt einen Code höher als jedes Release auf diesem Track, lädt das Bundle hoch und schließt das Release ab.

## Store-Einträge

Store-Metadaten (Titel, Untertitel, Beschreibungen, Schlüsselwörter, Versionshinweise, URLs, Screenshots und Vorschauen) liegen als Klartext-YAML und Markdown unter `store/` (oder `store.dir` in `nsgo.yaml`) im Repository:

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

Beide `listing.yaml`-Dateien erfordern `version: 1` und lehnen unbekannte Schlüssel ab. Kanonische Locale-Verzeichnisse wie `zh-Hans` werden automatisch auf den Code des jeweiligen Stores abgebildet (`zh-Hans` bei App Store Connect, `zh-CN` bei Google Play), sofern nicht pro Store über `app_store.locale` oder `google_play.locale` überschrieben.

```sh
go tool nsgo publish -store all -dry-run                  # validate lengths, locales and media without uploading
go tool nsgo publish -store appstore,play                 # validate and upload to App Store Connect and Google Play
go tool nsgo publish -store play -track production        # also update release notes on the named Play track
```

Die Validierung läuft vor dem Lesen von Zugangsdaten und vor jeder HTTP-Anfrage und prüft Pflichtfelder, Locale-Codes, URL-Schemas, Mediendateien und -anzahlen (bis zu 10 Screenshots und 3 Vorschauen pro App-Store-Anzeigetyp; bis zu 8 Screenshots pro Google-Play-Bildtyp) sowie Zeichenbegrenzungen (App Store: Titel 30, Untertitel 30, Schlüsselwörter 100, Werbetext 170, Beschreibung 4000, Versionshinweise 4000; Google Play: Titel 30, Kurzbeschreibung 80, Beschreibung 4000, Versionshinweise 500).

Upload-Zugangsdaten stammen ausschließlich aus der Umgebung: `NSGO_APP_STORE_KEY`, `NSGO_APP_STORE_KEY_ID` und `NSGO_APP_STORE_ISSUER` (mit Fallback auf den Notarisierungsschlüssel `NSGO_NOTARY_KEY`, `NSGO_NOTARY_KEY_ID` und `NSGO_NOTARY_ISSUER`) für App Store Connect sowie `NSGO_PLAY_SERVICE_ACCOUNT` (Pfad zur Service-Account-JSON-Datei oder JSON-Text) für Google Play.

### Store-Compliance

Verwenden Sie `nsgo.yaml`, um den Status jedes Release-Fragebogens festzuhalten.

```yaml
compliance:
  app_store: { age_rating: false }
  google_play: { data_safety: false }
  steam: { content_survey: false }
```

Setzen Sie einen Eintrag auf `true`, nachdem Sie seinen Fragebogen abgeschlossen haben. Ein passender `-channel store`- oder `-channel steam`-Build erinnert Sie an Einträge, die auf `false` stehen. Lassen Sie alle Einträge weg, die Sie nicht in YAML verfolgen.

- Füllen Sie den [Fragebogen zur Altersfreigabe](https://developer.apple.com/help/app-store-connect/manage-app-information/set-an-app-age-rating) und die [App-Datenschutzdetails](https://developer.apple.com/help/app-store-connect/manage-app-information/manage-app-privacy) in App Store Connect aus.
- Für Apples [Verschlüsselungsfragebogen](https://developer.apple.com/help/app-store-connect/manage-app-information/determine-and-upload-app-encryption-documentation) setzen Sie `apple.info.ITSAppUsesNonExemptEncryption` als YAML-Boolean auf die Antwort Ihrer App. Falls Apple einen Freigabecode sendet, tragen Sie ihn als String in `apple.info.ITSEncryptionExportComplianceCode` ein. Sie können die Schlüssel auch weglassen und beim Upload antworten. Apple-Store-Builds prüfen die Typen dieser Schlüssel sowie die Struktur des Privacy-Manifests im Bundle.
- Füllen Sie die [Datensicherheit](https://support.google.com/googleplay/android-developer/answer/10787469) in der Play Console aus. Apps, die ausschließlich über den internen Test-Track verteilt werden, sind davon ausgenommen.
- Füllen Sie die [Inhaltsumfrage](https://partner.steamgames.com/doc/gettingstarted/contentsurvey) in Steamworks aus, bevor Sie das Spiel zur Prüfung einreichen.

## App Store Connect

Erstellen Sie eine App in App Store Connect und signieren Sie eine iOS-Geräte-IPA mit einem App-Store-Distributionsprofil oder eine macOS-Store-PKG mit der Installer-Identität Ihres Teams. Auf einem Mac mit Xcode setzen Sie `NSGO_APP_STORE_KEY` auf die `.p8`-Datei Ihres App-Store-Connect-Team-Schlüssels oder deren Text, `NSGO_APP_STORE_KEY_ID` auf die Schlüssel-ID und `NSGO_APP_STORE_ISSUER` auf die Aussteller-ID; ohne diese wird wie bei den Store-Einträgen der Notarisierungsschlüssel (`NSGO_NOTARY_KEY`, `NSGO_NOTARY_KEY_ID`, `NSGO_NOTARY_ISSUER`) verwendet. Geben Sie diesem Schlüssel Zugriff auf die App und die Berechtigung zum Hochladen von Builds.

```sh
go tool nsgo publish ios path/to/Hello.ipa
go tool nsgo publish macos path/to/Hello.pkg
```

Das Werkzeug prüft vor dem Hochladen die Build-Nummer des Bundles und meldet anschließend Apples Verarbeitungsergebnis für TestFlight. Erhöhen Sie `build_number` für den nächsten Upload. macOS-Build-Nummern steigen über alle App-Versionen hinweg an, während iOS die Sequenz bei einer neuen Version neu starten kann. Reichen Sie einen verarbeiteten Build separat in App Store Connect für die App-Prüfung ein. [Apples Distributionsleitfaden](https://developer.apple.com/documentation/xcode/preparing-your-app-for-distribution)

Auf macOS und iOS zeichnen die Kanteneffekte einer Scroll-View (`Scroll.EdgeEffects`), macOS-Backdrop-Blurs ohne `IOS.BackdropMaterial` sowie Backdrop-Farbfilter (allein oder über einem Blur ohne `IOS.BackdropMaterial`) über Core Animations private Klassen `CABackdropLayer` und `CAFilter` – genau wie AppKits und UIKits eigene Materialien und Kanteneffekte, da keine öffentliche API mit einem Radius weichzeichnet, einen Blur über eine View variiert oder eine Backdrop-Farbmatrix anwendet. Die App-Store-Prüfung kann Apps ablehnen, die private APIs verwenden: NSGo ruft sie nur bei Scroll-Views mit Kantenleisten und jenen Backdrop-Filtern auf, aber jeder macOS- und iOS-Build enthält ihre Namen.

Jedes von `build` geschriebene Apple-Bundle – die App, ihre Widget-Erweiterung, ihr App Clip und ihre Apple-Watch-App sowie ein `-dynamic` `-embed`-Framework – trägt ein Privacy-Manifest `PrivacyInfo.xcprivacy`, das die von NSGo und Gos Laufzeit genutzten Required-Reason-APIs deklariert: User Defaults (`CA92.1`), Dateizeitstempel (`C617.1`) und Systemstartzeit (`35F9.1`). `apple.privacy` fügt die der App hinzu: `accessed_apis`, die Gründe jeder Kategorie, `tracking`, `tracking_domains` und `collected_data` – Einträge von `NSPrivacyCollectedDataTypes`, wie Apple sie benennt; eine `PrivacyInfo.xcprivacy` in `resources/` wird damit zusammengeführt statt ersetzt.

Die `Info.plist` jedes iOS-, tvOS- und watchOS-Bundles, das `build` für Geräte schreibt – das der App, ihrer Widget-Erweiterung und ihres App Clips –, enthält die von App Store Connect geprüften SDK- und Xcode-`DT`-Schlüssel, ausgelesen aus dem bauenden Xcode, sowie `UIRequiredDeviceCapabilities: [arm64]`; Simulator-Bundles lassen sie weg, und ein durch `apple.info` gesetzter Schlüssel behält seinen Wert. `apple.multiple_scenes: true` setzt `UIApplicationSupportsMultipleScenes` im Szenen-Manifest einer iOS-App, das standardmäßig falsch ist: Auf einem iPad können Nutzende dann mehr als ein Fenster der App öffnen, und jedes zeigt die Haupt-View der App neu an – mit eigenem Zustand sowie den gemeinsamen Signals und dem gemeinsamen Speicher der App –, bis die nutzende Person es schließt.

## Store-Asset-Packs

Deklarieren Sie große Asset-Verzeichnisse in `mobile.asset_packs`. Dateien in diesen Verzeichnissen werden getrennt vom Basis-Android-App-Bundle und der iOS-App ausgeliefert. Pack-Namen beginnen mit einem Kleinbuchstaben und dürfen Kleinbuchstaben, Ziffern sowie Unterstriche enthalten.

```yaml
mobile:
  asset_packs:
    - {name: levels, dir: resources/levels, delivery: install-time}
    - {name: voices, dir: large-assets/voices, delivery: fast-follow}
```

Erstellen Sie Android-Packs mit `go tool nsgo build -channel store -target android_arm64`. Verwenden Sie `bundletool build-apks --local-testing` und `bundletool install-apks`, um das Bundle auf einem Gerät zu testen. NSGo öffnet installierte `install-time`-Packs. Die `fast-follow`-Module werden für die Play-Auslieferung eingebunden; das Lesen dieser Packs über das Play Asset Delivery SDK steht noch aus.

Auf iOS bildet `go tool nsgo build -target ios` `install-time` auf Apples Essential-Richtlinie und `fast-follow` auf Prefetch ab – sowohl bei der Erstinstallation als auch bei Updates. Xcode 26 oder neuer baut den Background-Assets-Downloader. Verwenden Sie eine gemeinsame `apple.app_group` oder den Standard `group.<id>`. Sowohl `sign.profile` der App als auch `sign.asset_packs_profile` der Erweiterung `<id>.assetdownloader` benötigen diese Gruppe. Laden Sie die `.aar`-Dateien aus `dist/releases` zusammen mit der IPA über den Asset-Pack-Upload-Workflow von App Store Connect hoch. [Verwaltete Asset-Packs erstellen](https://developer.apple.com/documentation/backgroundassets/creating-managed-asset-packs)

Rufen Sie aus einer Goroutine `mobile.AssetPackReady(ctx, "levels")` auf, um die Bereitschaft zu prüfen, und `mobile.OpenAssetPackFile("levels", "intro.map")`, um eine Datei relativ zum deklarierten Verzeichnis zu öffnen. Schließen Sie den zurückgegebenen Reader nach Gebrauch. [Apple-Asset-Packs lokal testen](https://developer.apple.com/documentation/backgroundassets/testing-asset-packs-locally)

## Steam-Depots

```sh
go tool nsgo build -channel steam -target macos_universal,windows_x64,linux_x64
```

Setzen Sie `updates.channel: steam`, um den Kanal standardmäßig zu verwenden. Wählen Sie macOS-, Windows- und Linux-Ziele aus. Laden Sie jedes Verzeichnis `dist/<name>-<version>-<target>` in sein Steam-Depot hoch – mit dem App-Bundle unter macOS, der ausführbaren Datei unter Windows und Linux arm64 sowie `steam-launch.sh` unter Linux x64 als Startoption. Steam übernimmt die Updates. Die Verzeichnisse enthalten weder Installer noch einen Selbst-Updater oder `steam_appid.txt`.

Linux-x64-Depots enthalten GTK 4 und seine Abhängigkeiten für Steam Linux Runtime 3.0 und 4.0. Der Launcher nutzt sie nur, wenn auf dem System kein GTK 4.14 oder neuer vorhanden ist. Belassen Sie `nsgo-gtk/` neben dem Launcher: Sein `licenses/` enthält die Lizenzen der Bibliotheken, die Quellen, aus denen sie gebaut wurden, sowie das Build-Skript – was die LGPL für GLib, Pango und GTK vorschreibt. Linux arm64 benötigt GTK 4 in seiner Laufzeitumgebung.

Für lokale Tests außerhalb des Steam-Clients setzen Sie `steam: {app_id: 480}` in `nsgo.yaml`, wobei Sie 480 durch Ihre Steamworks-App-ID ersetzen. `go tool nsgo dev` schreibt die ID nach `steam_appid.txt` in sein natives Build-Verzeichnis und startet die App mit diesem Verzeichnis als Arbeitsverzeichnis. [Steamworks API](https://partner.steamgames.com/doc/api/steam_api), [SteamPipe](https://partner.steamgames.com/doc/sdk/uploading).
