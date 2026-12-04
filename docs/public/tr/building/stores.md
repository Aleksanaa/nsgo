---
title: Uygulama mağazaları
description: Mağaza paketleri derleyin, Google Play ve App Store Connect’te yayınlayın, mağaza sayfalarını yazın, varlık paketleri ve Steam depoları dağıtın.
group: Derleme ve yayınlama
order: 35
---

`-channel store` veya `updates.channel: store`, masaüstü ve Android hedeflerini yükleyiciler ve kurulum betikleri yerine onları güncelleyen kendi mağazaları için derler:

| Hedef | Mağaza paketi |
| --- | --- |
| macOS | Mac App Store için `<name>-<version>-macos-<arch>.pkg`: App Sandbox içindeki uygulama, sağlama profilinin kimliğiyle imzalanır ve ekibinizin yükleyici kimliğiyle paketlenir |
| Windows | Yayınlama sırasında imzalayan Microsoft Store için `<name>-<version>-windows-<arch>.msix` |
| Linux | Kurulabilir `<name>-<version>-linux-<arch>.flatpak`, ayrıca GNOME'un çalışma zamanı üzerinde Flathub veya flatpak-builder için AppStream taşıyan `.tar.gz` ve `flatpak/<id>.yml` |
| Android | Google Play için yükleme anahtarı olan `sign.keystore` ile imzalanmış bir App Bundle olan `<name>-<version>-android-<arch>.aab` |

MSIX, her dilin görünen adını katalogların `appName` alanından okur ve kaynak dile geri döner. Başlat, görev çubuğu ve Mağaza logoları %100, %125, %150, %200 ve %400 varyantlarını içerir. Araç kaynak dizinini macOS'ta yazar; Windows SDK gerekmez.

`-target macos` mağaza kanalında her iki macOS mimarisini seçer ve tıpkı `-target macos_universal` gibi tek bir `<name>-<version>-macos-universal.pkg` yazar. `arm64-v8a` ve `x86_64` içeren tek bir `<name>-<version>-android-universal.aab` için `-target android_arm64,android_x64` seçin. `x86_64` dilimi bir Android NDK gerektirir.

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

`android.target_sdk` ayarlanmadığında çalışma zamanı API 36'yı hedefler. Bir Android App Bundle derlemesi, [Google Play'in 31 Ağustos 2026'dan itibaren yeni mobil uygulamalar ve güncellemeler için zorunlu kıldığı](https://support.google.com/googleplay/android-developer/answer/11926878) API 36'nın altında başarısız olur. Bağımsız bir APK derlemesi uyarı verir ve devam eder.

Mac paketini yükleme için imzalamak üzere `sign.macos_profile` ayarlayın. Araç takımları olmadan imzasız paket yine de korumalı alanda (sandbox) çalışır; bu da uygulamanın kapsayıcısına, ağa ve kullanıcının seçtiği dosyalara erişimi test etmenizi sağlar. Araç takımları içeren bir mağaza derlemesi hem `<id>` için `sign.macos_profile` hem de aynı ekipten `<id>.widgets` için `apple.app_group` (varsayılan `group.<id>`) izni veren bir macOS `sign.widgets_profile` gerektirir. Her iki paket de o paylaşılan kapsayıcıyı kullanır; hiçbir ana dizin istisnası eklenmez. `-installers=false`, `.pkg` dosyasını ve yükleyici kimliğini dışarıda bırakırken korumalı alanı ve profil imzalarını korur. `.msix` dosyasını Partner Center'a ve `.aab` dosyasını Play Console'a yükleyin. Sürüm adlandırdığı arşivleri içerdiğinde `flatpak/<id>.yml` dosyasını Flathub'a gönderin. `flatpak-builder` bunu yerel olarak da derler. Bir paketi `flatpak install --user ./<name>-<version>-linux-<arch>.flatpak` ile kurun; GNOME'un eşleşen çalışma zamanı kurulu veya yapılandırılmış bir uzak depodan erişilebilir olmalıdır. Derlemeler paketi bir Linux araç zinciri olmadan Go içinde yazar. Mağaza paketleri görsel olmadığında saydam bir simge ve `linux.categories` ayarlanmadığında Utility kullanır. Mağaza dışında kurulum için MSIX'i imzalamak üzere [`sign.certificate`](signing.md#windows-paketlerini-imzalama) ayarlayın; sertifika konusu `windows.store.publisher` ile eşleşmeli ve alıcı makine sertifikaya güvenmelidir. İmzalama ayarları olmadan yüklenen paketi Mağaza imzalar.

## Google Play'de yayınlama

Google Play Developer API'yi etkinleştirin ve bir hizmet hesabına uygulamayı seçilen kanala (track) yayınlama izni verin. `NSGO_PLAY_SERVICE_ACCOUNT` değişkenini hesabın JSON anahtarına veya anahtar dosyasının yoluna ayarlayın. [Google Play API kurulumu](https://developers.google.com/android-publisher/getting_started)

```sh
go tool nsgo build -target android -channel store
go tool nsgo publish -target android -track internal
```

Komut, projenin sürümü için `build.output/releases` içinde App Bundle'ı bulur. Birden fazla derleme olduğunda bir dosya seçmek için bayraklardan sonra bir `.aab` yolu geçirin. `internal`, `production` veya kapalı bir testin kanal kimliğini kullanın. Komut paketi ve sürüm kodunu paketten okur, o kanaldaki her sürümden daha yüksek bir kod gerektirir, ardından paketi yükler ve sürümü işler (commit).

## Mağaza listelemeleri

Mağaza meta verileri (başlıklar, alt başlıklar, açıklamalar, anahtar sözcükler, sürüm notları, URL'ler, ekran görüntüleri ve önizlemeler) depoda `store/` (veya `nsgo.yaml` içindeki `store.dir`) altında düz metin YAML ve Markdown olarak yer alır:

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

Her iki `listing.yaml` dosyası da `version: 1` gerektirir ve bilinmeyen anahtarları reddeder. `zh-Hans` gibi kurallı yerel ayar dizinleri, mağaza başına `app_store.locale` veya `google_play.locale` ile geçersiz kılınmadıkça otomatik olarak her mağazanın koduna (App Store Connect'te `zh-Hans`, Google Play'de `zh-CN`) eşlenir.

```sh
go tool nsgo publish -store all -dry-run                  # validate lengths, locales and media without uploading
go tool nsgo publish -store appstore,play                 # validate and upload to App Store Connect and Google Play
go tool nsgo publish -store play -track production        # also update release notes on the named Play track
```

Doğrulama kimlik bilgilerini okumadan veya herhangi bir HTTP isteği yapmadan önce çalışır; gerekli alanları, yerel ayar kodlarını, URL şemalarını, medya dosyalarını ve sayıları (App Store ekran türü başına en fazla 10 ekran görüntüsü ve 3 önizleme; Google Play görüntü türü başına en fazla 8 ekran görüntüsü) ve karakter sınırlarını (App Store: başlık 30, alt başlık 30, anahtar sözcükler 100, tanıtım metni 170, açıklama 4000, sürüm notları 4000; Google Play: başlık 30, kısa açıklama 80, açıklama 4000, sürüm notları 500) denetler.

Yükleme kimlik bilgileri yalnızca ortamdan gelir: App Store Connect için `NSGO_APP_STORE_KEY`, `NSGO_APP_STORE_KEY_ID` ve `NSGO_APP_STORE_ISSUER` (noter onayı anahtarı `NSGO_NOTARY_KEY`, `NSGO_NOTARY_KEY_ID` ve `NSGO_NOTARY_ISSUER`'a geri döner) ve Google Play için `NSGO_PLAY_SERVICE_ACCOUNT` (hizmet hesabı JSON dosya yolu veya JSON metni).

### Mağaza uyumluluğu

Her sürüm anketinin durumunu izlemek için `nsgo.yaml` kullanın.

```yaml
compliance:
  app_store: { age_rating: false }
  google_play: { data_safety: false }
  steam: { content_survey: false }
```

Anketini tamamladıktan sonra bir girdiyi `true` olarak ayarlayın. Eşleşen bir `-channel store` veya `-channel steam` derlemesi size `false` olarak ayarlanmış girdileri hatırlatır. YAML'da izlemediğiniz herhangi bir girdiyi atlayın.

- App Store Connect'te [yaş derecelendirme anketini](https://developer.apple.com/help/app-store-connect/manage-app-information/set-an-app-age-rating) ve [Uygulama Gizliliği ayrıntılarını](https://developer.apple.com/help/app-store-connect/manage-app-information/manage-app-privacy) tamamlayın.
- Apple'ın [şifreleme anketi](https://developer.apple.com/help/app-store-connect/manage-app-information/determine-and-upload-app-encryption-documentation) için `apple.info.ITSAppUsesNonExemptEncryption` değerini uygulamanızın yanıtı olarak bir YAML mantıksal değeri şeklinde ayarlayın. Apple bir onay kodu gönderirse bunu dize olarak `apple.info.ITSEncryptionExportComplianceCode` içine koyun. Anahtarları dışarıda bırakıp yükleme sırasında yanıtlayabilirsiniz. Apple mağaza derlemeleri bu anahtarların türlerini ve paketin gizlilik bildiriminin yapısını denetler.
- Play Console'da [Veri güvenliği](https://support.google.com/googleplay/android-developer/answer/10787469) formunu tamamlayın. Yalnızca dahili test kanalında dağıtılan uygulamalar muaftır.
- Oyunu incelemeye göndermeden önce Steamworks'te [İçerik Anketini](https://partner.steamgames.com/doc/gettingstarted/contentsurvey) tamamlayın.

## App Store Connect

App Store Connect'te bir uygulama oluşturun ve bir iOS cihaz IPA'sını bir App Store dağıtım profiliyle veya bir macOS mağaza PKG'sini ekibinizin yükleyici kimliğiyle imzalayın. Xcode'lu bir Mac üzerinde `NSGO_APP_STORE_KEY` değişkenini App Store Connect ekip anahtarınızın `.p8` dosyasına veya metnine, `NSGO_APP_STORE_KEY_ID` değişkenini anahtar kimliğine ve `NSGO_APP_STORE_ISSUER` değişkenini veren (issuer) kimliğine ayarlayın; bunlar olmadan mağaza listelemelerinde olduğu gibi noter onayı anahtarı (`NSGO_NOTARY_KEY`, `NSGO_NOTARY_KEY_ID`, `NSGO_NOTARY_ISSUER`) kullanılır. Bu anahtara uygulamaya erişim ve derleme yükleme izni verin.

```sh
go tool nsgo publish ios path/to/Hello.ipa
go tool nsgo publish macos path/to/Hello.pkg
```

Araç yüklemeden önce paketin derleme numarasını denetler, ardından TestFlight için Apple'ın işleme sonucunu bildirir. Bir sonraki yükleme için `build_number` değerini artırın. macOS derleme numaraları tüm uygulama sürümleri boyunca artarken iOS yeni bir sürüm için diziyi yeniden başlatabilir. İşlenmiş bir derlemeyi App Store Connect'te App Review için ayrı olarak gönderin. [Apple'ın dağıtım kılavuzu](https://developer.apple.com/documentation/xcode/preparing-your-app-for-distribution)

macOS ve iOS'ta bir kaydırma görünümünün kenar efektleri (`Scroll.EdgeEffects`), `IOS.BackdropMaterial` içermeyen macOS arka plan bulanıklaştırmaları ve arka plan renk filtreleri (tek başına veya `IOS.BackdropMaterial` içermeyen bir bulanıklaştırmanın üzerinde), hiçbir genel API yarıçapa göre bulanıklaştırmadığı, bir görünüm boyunca bulanıklaştırmayı değiştirmediği veya bir arka plan renk matrisi uygulamadığı için tıpkı AppKit ve UIKit'in kendi materyalleri ve kenar efektleri gibi Core Animation'ın özel `CABackdropLayer` ve `CAFilter` sınıfları üzerinden çizilir. App Store incelemesi özel API kullanan uygulamaları reddedebilir: NSGo bunları yalnızca kenar çubuklu kaydırma görünümleri ve söz konusu arka plan filtreleri için çağırır, ancak her macOS ve iOS derlemesi bunların adlarını içerir.

`build` tarafından yazılan her Apple paketi — uygulama, araç takımı uzantısı, App Clip ve Apple Watch uygulaması ile bir `-dynamic` `-embed` çerçevesi — NSGo'nun ve Go çalışma zamanının kullandığı gerekli nedenli API'leri bildiren bir gizlilik bildirimi (`PrivacyInfo.xcprivacy`) taşır: kullanıcı varsayılanları (`CA92.1`), dosya zaman damgaları (`C617.1`) ve sistem açılış zamanı (`35F9.1`). `apple.privacy` uygulamanın kendininkileri ekler: `accessed_apis`, her kategorinin nedenleri, `tracking`, `tracking_domains` ve `collected_data` (Apple'ın adlandırdığı biçimiyle `NSPrivacyCollectedDataTypes` girdileri); `resources/` içindeki bir `PrivacyInfo.xcprivacy` değiştirilmek yerine bunlarla birleştirilir.

`build` tarafından cihazlar için yazılan her iOS, tvOS ve watchOS paketinin (uygulamanın, araç takımı uzantısının ve App Clip'in) `Info.plist` dosyası, App Store Connect'in denetlediği ve derleyen Xcode'dan okunan SDK ve Xcode `DT` anahtarlarını ve `UIRequiredDeviceCapabilities: [arm64]` değerini taşır; simülatör paketleri bunları dışarıda bırakır ve `apple.info`'nun ayarladığı bir anahtar değerini korur. `apple.multiple_scenes: true` bir iOS uygulamasının sahne bildiriminde varsayılan olarak false olan `UIApplicationSupportsMultipleScenes` değerini ayarlar: iPad üzerinde kullanıcı böylece uygulamanın birden fazla penceresini açabilir ve her biri kullanıcı kapatana kadar kendi durumu ve uygulamanın paylaşılan sinyalleri ile depolamasıyla uygulamanın ana görünümünü yeniden gösterir.

## Mağaza varlık paketleri

Büyük varlık dizinlerini `mobile.asset_packs` içinde bildirin. Bu dizinlerin içindeki dosyalar temel Android App Bundle ve iOS uygulamasından ayrı olarak teslim edilir. Paket adları küçük harfle başlar ve küçük harfler, rakamlar ve alt çizgiler içerebilir.

```yaml
mobile:
  asset_packs:
    - {name: levels, dir: resources/levels, delivery: install-time}
    - {name: voices, dir: large-assets/voices, delivery: fast-follow}
```

Android paketlerini `go tool nsgo build -channel store -target android_arm64` ile derleyin. Paketi bir cihazda test etmek için `bundletool build-apks --local-testing` ve `bundletool install-apks` kullanın. NSGo kurulu `install-time` paketlerini açar. `fast-follow` modülleri Play teslimatı için dahil edilir ve bu paketlerin Play Asset Delivery SDK'dan okunması henüz eklenmemiştir.

iOS'ta `go tool nsgo build -target ios`, hem ilk kurulumda hem de güncellemelerde `install-time`'ı Apple'ın temel (essential) ilkesine ve `fast-follow`'u ön getirmeye (prefetch) eşler. Xcode 26 veya sonrası Background Assets indiricisini derler. Paylaşılan bir `apple.app_group` veya varsayılan `group.<id>` kullanın. Uygulamanın `sign.profile` dosyası ve `<id>.assetdownloader` uzantısının `sign.asset_packs_profile` dosyası her ikisi de o gruba ihtiyaç duyar. `dist/releases` içindeki `.aar` dosyalarını App Store Connect'in varlık paketi yükleme iş akışını kullanarak IPA ile birlikte yükleyin. [Yönetilen varlık paketleri oluşturma](https://developer.apple.com/documentation/backgroundassets/creating-managed-asset-packs)

Bir goroutine'den hazır olma durumunu denetlemek için `mobile.AssetPackReady(ctx, "levels")` ve bildirilen dizine göre bir dosyayı açmak için `mobile.OpenAssetPackFile("levels", "intro.map")` çağırın. Kullandıktan sonra döndürülen okuyucuyu kapatın. [Apple varlık paketlerini yerel olarak test etme](https://developer.apple.com/documentation/backgroundassets/testing-asset-packs-locally)

## Steam depoları

```sh
go tool nsgo build -channel steam -target macos_universal,windows_x64,linux_x64
```

Kanalı varsayılan olarak kullanmak için `updates.channel: steam` ayarlayın. macOS, Windows ve Linux hedeflerini seçin. Başlatma seçeneği olarak macOS'ta uygulama paketini, Windows ve Linux arm64'te yürütülebilir dosyayı ve Linux x64'te `steam-launch.sh` dosyasını kullanarak her `dist/<name>-<version>-<target>` dizinini kendi Steam deposuna yükleyin. Güncellemeleri Steam yönetir. Dizinler yükleyici, kendi kendine güncelleyici veya `steam_appid.txt` içermez.

Linux x64 depoları Steam Linux Runtime 3.0 ve 4.0 için GTK 4 ve bağımlılıklarını içerir. Başlatıcı bunları yalnızca sistemde GTK 4.14 veya daha yenisi olmadığında kullanır. `nsgo-gtk/` dizinini başlatıcının yanında tutun: `licenses/` dizini kütüphanelerin lisanslarını, derlendikleri kaynakları ve LGPL'nin GLib, Pango ve GTK için gerektirdiği derleme betiğini içerir. Linux arm64 çalışma zamanında GTK 4'ün mevcut olmasını gerektirir.

Steam istemcisi dışında yerel test için `nsgo.yaml` içinde `steam: {app_id: 480}` ayarlayın (480 yerine kendi Steamworks App ID'nizi yazın). `go tool nsgo dev` kimliği yerel derleme dizinindeki `steam_appid.txt` dosyasına yazar ve uygulamayı çalışma dizini olarak o dizinle başlatır. [Steamworks API](https://partner.steamgames.com/doc/api/steam_api), [SteamPipe](https://partner.steamgames.com/doc/sdk/uploading).
