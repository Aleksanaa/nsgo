---
title: Uygulama mağazaları
description: Mağaza paketleri derleyin, Google Play ve App Store Connect'te yayınlayın, mağaza sayfalarını yazın, varlık paketleri ve Steam depoları dağıtın.
group: Derleme ve yayınlama
order: 85
---

## Mağaza paketleri

`-channel store` (veya `updates.channel: store`), yükleyiciler yerine güncellemeleri üstlenen mağazalar için paketler derler:

| Hedef | Paket |
| --- | --- |
| macOS | Mac App Store için korumalı alanlı bir `.pkg` |
| Windows | Onu imzalayan Microsoft Store için bir `.msix` |
| Linux | Bir `.flatpak` ve Flathub için bir manifest |
| Android | Yükleme anahtarınızla imzalanmış, Google Play için bir `.aab` App Bundle |

Her mağaza birkaç ayar gerektirir:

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

- Google Play, varsayılan olan API 36'yı şart koşar.
- Mac paketini `sign.macos_profile` ile imzalayın. Widget'larla birlikte `apple.app_group`'u paylaşan bir macOS `sign.widgets_profile` ekleyin.
- `-target macos` tek bir evrensel `.pkg`; `-target android_arm64,android_x64` tek bir evrensel `.aab` yazar.
- `.msix`'i Partner Center'a, `.aab`'yi Play Console'a yükleyin ya da aşağıdaki gibi yayınlayın. `flatpak/<id>.yml`'yi Flathub'a gönderin.

## Google Play'de yayınlamak

Play Console'da bir hizmet hesabına yayın erişimi verin ([kurulum](https://developers.google.com/android-publisher/getting_started)), sonra:

```sh
nsgo build -target android -channel store
nsgo publish -target android -track internal
```

- Kimlik bilgileri `NSGO_PLAY_SERVICE_ACCOUNT`'tan (bir anahtar dosyası veya JSON'u), yoksa CI'daki Workload Identity Federation gibi Google'ın Application Default Credentials'ından gelir.
- `-track`; `internal`, `production` veya kapalı bir testtir.
- `-rollout 0.1` aşamalı bir dağıtım başlatır:

```sh
nsgo publish -target android -track production -rollout 0.1 \
  -release-name "1.4" -in-app-update-priority 3
```

Dağıtımı daha sonra yeniden yüklemeden yönetin:

```sh
nsgo publish -target android -track production -rollout-action increase -rollout 0.25
nsgo publish -target android -track production -rollout-action halt
nsgo publish -target android -track production -rollout-action resume
nsgo publish -target android -track production -rollout-action complete
```

## Mağaza sayfaları

Başlıkları, açıklamaları, sürüm notlarını ve ekran görüntülerini depoda, `store/` altında tutun:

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

`-dry-run` yüklemeden uzunlukları, dilleri ve medyayı denetler. App Store Connect `NSGO_APP_STORE_KEY`, `NSGO_APP_STORE_KEY_ID` ve `NSGO_APP_STORE_ISSUER` veya noter onayı anahtarını kullanır.

### Mağaza uyumluluğu

Her mağazanın anketlerini izleyin; bir mağaza derlemesi size hâlâ `false` olanları hatırlatır:

```yaml
compliance:
  app_store: { age_rating: false }
  google_play: { data_safety: false }
  steam: { content_survey: false }
```

Apple'ın [yaş derecelendirmesi](https://developer.apple.com/help/app-store-connect/manage-app-information/set-an-app-age-rating), [gizlilik](https://developer.apple.com/help/app-store-connect/manage-app-information/manage-app-privacy) ve [şifreleme](https://developer.apple.com/help/app-store-connect/manage-app-information/determine-and-upload-app-encryption-documentation) yanıtlarını, Google'ın [Veri güvenliği](https://support.google.com/googleplay/android-developer/answer/10787469) bölümünü ve Steam'in [Content Survey](https://partner.steamgames.com/doc/gettingstarted/contentsurvey) anketini tamamlayın. `apple.info.ITSAppUsesNonExemptEncryption`, şifreleme sorusunu derlemede yanıtlar.

## App Store Connect

Bir iOS IPA'sını App Store profiliyle veya bir macOS `.pkg`'sini yükleyici kimliğinizle imzalayın, sonra yükleyin:

```sh
nsgo publish ios path/to/Hello.ipa
nsgo publish macos path/to/Hello.pkg
```

Araç derleme numarasını denetler ve TestFlight işlemesini bildirir. Her yüklemede `build_number`'ı artırın. İncelemeye App Store Connect'te gönderin.

Bilmekte fayda var:

- Her Apple paketi bir gizlilik manifesti taşır; `apple.privacy` uygulamanızın bildirimlerini ekler.
- Kaydırma kenar efektleri ve bazı arka plan bulanıklıkları, Apple'ın kendi denetimleri gibi özel Core Animation API'leri kullanır; App Review itiraz edebilir.
- `apple.multiple_scenes: true`, iPad kullanıcılarının uygulamanın birkaç penceresini açmasına izin verir.

## Mağaza varlık paketleri

Büyük varlıklar Android ve iOS'ta temel uygulamadan ayrı indirilebilir:

```yaml
mobile:
  asset_packs:
    - {name: levels, dir: resources/levels, delivery: install-time}
    - {name: voices, dir: large-assets/voices, delivery: fast-follow}
```

- `install-time` uygulamayla gelir; `fast-follow` hemen ardından.
- Onları bir goroutine'den `mobile.AssetPackReady` ve `mobile.OpenAssetPackFile` ile okuyun.
- iOS, Xcode 26, bir App Group ve `sign.asset_packs_profile` gerektirir; `.aar` dosyalarını IPA ile birlikte yükleyin ([Apple'ın kılavuzu](https://developer.apple.com/documentation/backgroundassets/creating-managed-asset-packs)).

## Steam depoları

```sh
nsgo build -channel steam -target macos_universal,windows_x64,linux_x64
```

Her `dist/<name>-<version>-<target>` klasörünü kendi deposuna yükleyin. Güncellemeleri Steam üstlenir. Linux x64 depoları Steam Linux Runtime için GTK 4 getirir; `nsgo-gtk/`'yi başlatıcının yanında tutun. Yerel test için App ID'nizle `steam: {app_id: 480}` ayarlayın.
