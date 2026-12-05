---
title: Toko aplikasi
description: Build paket toko, terbitkan ke Google Play dan App Store Connect, tulis listing, dan kirim asset pack serta depot Steam.
group: Build dan rilis
order: 85
---

## Paket toko

`-channel store` (atau `updates.channel: store`) mem-build paket untuk toko, yang mengurus pembaruan, alih-alih installer:

| Target | Paket |
| --- | --- |
| macOS | `.pkg` dalam sandbox untuk Mac App Store |
| Windows | `.msix` untuk Microsoft Store, yang menandatanganinya |
| Linux | `.flatpak`, plus manifest untuk Flathub |
| Android | App Bundle `.aab` untuk Google Play, ditandatangani dengan kunci unggah Anda |

Setiap toko butuh beberapa pengaturan:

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

- Google Play mewajibkan API 36, nilai bawaannya.
- Tandatangani paket Mac dengan `sign.macos_profile`. Dengan widget, tambahkan `sign.widgets_profile` macOS yang berbagi `apple.app_group`.
- `-target macos` menulis satu `.pkg` universal; `-target android_arm64,android_x64` satu `.aab` universal.
- Unggah `.msix` di Partner Center dan `.aab` di Play Console, atau terbitkan seperti di bawah. Kirim `flatpak/<id>.yml` ke Flathub.

## Menerbitkan ke Google Play

Beri akun layanan akses rilis di Play Console ([penyiapan](https://developers.google.com/android-publisher/getting_started)), lalu:

```sh
nsgo build -target android -channel store
nsgo publish -target android -track internal
```

- Kredensial berasal dari `NSGO_PLAY_SERVICE_ACCOUNT`, file kunci atau JSON-nya, atau dari Application Default Credentials Google, seperti Workload Identity Federation di CI.
- `-track` adalah `internal`, `production`, atau tes tertutup.
- `-rollout 0.1` memulai rilis bertahap:

```sh
nsgo publish -target android -track production -rollout 0.1 \
  -release-name "1.4" -in-app-update-priority 3
```

Kelola rilisnya nanti tanpa mengunggah lagi:

```sh
nsgo publish -target android -track production -rollout-action increase -rollout 0.25
nsgo publish -target android -track production -rollout-action halt
nsgo publish -target android -track production -rollout-action resume
nsgo publish -target android -track production -rollout-action complete
```

## Listing toko

Simpan judul, deskripsi, catatan rilis, dan tangkapan layar di repositori, di bawah `store/`:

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

`-dry-run` memeriksa panjang, bahasa, dan media tanpa mengunggah. App Store Connect memakai `NSGO_APP_STORE_KEY`, `NSGO_APP_STORE_KEY_ID`, dan `NSGO_APP_STORE_ISSUER`, atau kunci notarisasi.

### Kepatuhan toko

Lacak kuesioner setiap toko; build toko mengingatkan Anda tentang yang masih `false`:

```yaml
compliance:
  app_store: { age_rating: false }
  google_play: { data_safety: false }
  steam: { content_survey: false }
```

Lengkapi jawaban Apple tentang [rating usia](https://developer.apple.com/help/app-store-connect/manage-app-information/set-an-app-age-rating), [privasi](https://developer.apple.com/help/app-store-connect/manage-app-information/manage-app-privacy), dan [enkripsi](https://developer.apple.com/help/app-store-connect/manage-app-information/determine-and-upload-app-encryption-documentation), [Keamanan data](https://support.google.com/googleplay/android-developer/answer/10787469) Google, dan [Content Survey](https://partner.steamgames.com/doc/gettingstarted/contentsurvey) Steam. `apple.info.ITSAppUsesNonExemptEncryption` menjawab pertanyaan enkripsi di dalam build.

## App Store Connect

Tandatangani IPA iOS dengan profil App Store, atau `.pkg` macOS dengan identitas installer Anda, lalu unggah:

```sh
nsgo publish ios path/to/Hello.ipa
nsgo publish macos path/to/Hello.pkg
```

Alat ini memeriksa nomor build dan melaporkan pemrosesan untuk TestFlight. Naikkan `build_number` di setiap unggahan. Kirim untuk ditinjau di App Store Connect.

Perlu diketahui:

- Setiap bundle Apple membawa manifest privasi; `apple.privacy` menambahkan deklarasi aplikasi Anda.
- Efek tepi gulir dan sebagian blur latar memakai API privat Core Animation, seperti kontrol Apple sendiri; App Review bisa keberatan.
- `apple.multiple_scenes: true` memungkinkan pengguna iPad membuka beberapa jendela aplikasi.

## Asset pack toko

Aset besar bisa diunduh terpisah dari aplikasi dasar, di Android dan iOS:

```yaml
mobile:
  asset_packs:
    - {name: levels, dir: resources/levels, delivery: install-time}
    - {name: voices, dir: large-assets/voices, delivery: fast-follow}
```

- `install-time` tiba bersama aplikasi; `fast-follow` tepat setelahnya.
- Baca dari goroutine dengan `mobile.AssetPackReady` dan `mobile.OpenAssetPackFile`.
- iOS butuh Xcode 26, App Group, dan `sign.asset_packs_profile`; unggah file `.aar` bersama IPA ([panduan Apple](https://developer.apple.com/documentation/backgroundassets/creating-managed-asset-packs)).

## Depot Steam

```sh
nsgo build -channel steam -target macos_universal,windows_x64,linux_x64
```

Unggah setiap folder `dist/<name>-<version>-<target>` ke depotnya. Steam mengurus pembaruan. Depot Linux x64 membawa GTK 4 untuk Steam Linux Runtime; simpan `nsgo-gtk/` di samping launcher. Untuk pengujian lokal, atur `steam: {app_id: 480}` dengan App ID Anda.
