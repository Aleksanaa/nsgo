---
title: nsgo.yaml
description: "Her derlemenin okuduğu proje dosyası: hedefler, derleme bayrakları ve etiketleri, en düşük sistem sürümleri, simgeler ve açılış ekranı."
group: Derleme ve yayınlama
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

## Hedefler

`targets` içindeki — veya `nsgo build -target` ve `nsgo check -target` içindeki — yalın bir işletim sistemi adı, o sistemin mimarilerini ifade eder (`windows` `windows_arm64` ve `windows_x64` anlamına gelir; `android` yalnızca `android_arm64` anlamındadır, çünkü x86_64 derlemesi bir NDK gerektirir). `macos` ve `all`'ın dışarıda bıraktığı `macos_universal`, her iki macOS mimarisini de derler ve kütüphaneleri ile araç takımları dahil tek bir uygulamada birleştirir. Steam kanalı evrensel uygulama paketini kullanır. Yükleyici derlemeleri bunu doğrudan kanalda tek bir Sparkle akışıyla tek bir disk görüntüsünde sarmalar. `nsgo test -target` ayrıca testlerinin çalışacağı mimarinin adını da alır: bir masaüstü işletim sistemininki bu makinenin mimarisinde ve Android'inki `arm64` üzerinde; dolayısıyla `windows_x64` bir x64 Windows makinesinde `windows` hedefini çalıştırırken, hedefin üzerinde çalışmadığı bir mimari kullanılacak adla birlikte reddedilir.

## Bayraklar, etiketler ve bağlayıcı bayrakları

Bayraklar `-target`, `-version` veya `-output` gibi adlandırdıkları değerlerin yerini alır; `-h` tümünü listeler.

`build.ldflags`, her biri `go build`'in `-ldflags` bayrağının aldığı şekilde yazılmış uygulamanın kendi bağlayıcı bayraklarını tutar (örneğin `-X main.releaseDate=2026-11-17` veya `-X 'main.channel=beta builds'`). Uygulamayı bağlayan her derleme bunları alır: `dev` ve yeniden yüklemeleri, `-embed` ile `build` de dahil ve `-target` ile `test` de dahil, her hedefte. `build` ve `test` üzerindeki `-ldflags` bunların yerini almak yerine bunlara eklenir; daha fazlası için tekrarlanır. Aracın kendi `-X` bayraklarından önce gelirler ve bağlayıcı bir değişkenin son değerini tutar; böylece `core.App` içindeki ad, kimlik ve sürüm `nsgo.yaml` içindekiler olarak kalır. Araç go'ya kendi `-ldflags` bayrağını geçirir, bu da `GOFLAGS` içindekinin yerini alır, dolayısıyla bağlayıcı bayrakları buraya aittir; dizinden sonraki başsız `test`'in `-ldflags` bayrağı `go test`'inkidir ve tümünün yerini alır.

Aracın uygulama için çalıştırdığı her go komutu `build.tags`'i alır: `dev` ve yeniden yüklemelerinde, `-embed` ile `build`de, `-target` ile `test`te ve `check`te, her hedefte. `dev`'deki `nsgodev` veya hedef testlerdeki `nsgotest` gibi NSGo'nun kendi etiketleri bunlara eklenir; aynı şekilde aksi durumda yerini alacağı `GOFLAGS` içindeki `-tags` etiketleri de eklenir; `GOFLAGS`'in geri kalanı olduğu gibi uygulanır.

Her derleme ayrıca başlarken `--nsgo-fps` gibi NSGo'nun kendi bayraklarını alır ([Çalıştırma ve hata ayıklama](../debugging.md#her-derlemenin-bayrakları)). `nsgo dev` içinde Command/Control+R açık olan her pencereden yeniden yükleme yapar ve başka bir pencere bir uygulama işlevini çalışır durumda tuttuğunda ana görünüm kapandıktan sonra da kullanılabilir kalır.

## En düşük sistem sürümleri

`apple.info.LSMinimumSystemVersion` macOS paketinin en düşük sürümünü, `apple.info.MinimumOSVersion` ise seçilen iOS, tvOS veya watchOS paketinin en düşük sürümünü yükseltir. `"14.2"` veya `"18.0"` gibi bir ila üç sayısal parçalı tırnak içine alınmış sürüm dizeleri yazın. Çalışma zamanı tabanları macOS 13.0 (Go 1.27), iOS 15.0, tvOS 17.0 ve watchOS 26.0'dır; daha düşük veya hatalı biçimlendirilmiş değerler başarısız olur. Mobil anahtar seçilen her mobil hedefin tabanını karşılamalıdır. App Clips kendi `app_clip.minimum` değerlerini korur. Değerler paket meta verilerine, varlık derlemesine, imzalama projelerine ve uygulamanın bağlayıcısına ulaşır; gömülü iOS çerçeveleri de bunları kullanır (Go'nun macOS 13 çalışma zamanı için Mac Catalyst en az 16.0).

## Simgeler

`icon.windows` ve `icon.linux` uygulama paketleri, yükleyici görselleri ve mağaza logoları için kare PNG'ler seçer. Varsayılan olarak `assets/IconWindows.png` ve `assets/IconLinux.png` dosyalarını kullanır, ardından `icon.png`'ye geri dönerler; `dev.icon` aynı ayarları ve `-dev` varsayılan dosyalarını kabul eder. `icon.android.png`, uyarlanabilir katmanlar yapılandırılmadığında bile bağımsız olarak bir Android bit eşlemi seçer. Diğer hedefler paylaşılan `icon.png` geri dönüşünü korur.

Bir Apple TV simgesi kare değil, katmanlı bir karttır: `tvos`, Xcode'un `.brandassets`'ini, `App Icon` yığınlarını ve üst raf görüntülerini ya da aracın kenar rengi üzerinde karta sığacak şekilde çizip üst raf görüntülerinde ortaladığı 1280×768 gibi geniş bir görüntüyü alır. İkisi de yoksa PNG kart yüksekliğinin dörtte üçüne oturur. Bir Apple Watch simgesini bir daireye maskeler; bu nedenle `watchos` watchOS'un daireleri için çizilmiş bir `.icon` veya kare bir PNG alır; o olmadan uygulama `apple`'ı, ardından `png`'yi kullanır. Her ikisi de tıpkı `apple` ve `png`'nin yaptığı gibi `assets/AppIconTV.*` ve `assets/AppIconWatch.*` dosyalarına geri döner.

Android'de `icon.android.foreground` ve `background` başlatıcı simgesini uyarlanabilir (adaptive) yapar; böylece başlatıcılar `png`'yi kendi plakalarının üzerine küçültmek yerine kendi şekillerine göre maskeler ve istedikleri gibi hareket ettirir. Her katman 108 dp karedir (432 px'e ölçeklenmiş bir PNG); başlatıcı ortadaki 72 dp'yi (288 px) gösterir ve ortadaki 66 dp'nin (264 px) dışındaki her şeyi kesebilecek bir şekle maskeler, bu yüzden logoyu o daire içinde tutun ve arka planın tüm kareyi doldurmasını sağlayın. `background` bir PNG veya `"#1F1F1F"` gibi bir renktir. `monochrome`, yalnızca alfası önemli olan bir şekildir ve kullanıcı temalı simgeleri açtığında Android 13 ve sonraki sürümler bunu renklendirir; onsuz simge orada kendi renklerini korur. Paket, NSGo'nun üzerinde çalıştığı en eski sürüm olan Android 9 veya sonraki hiçbir başlatıcının uyarlanabilir simgeye tercih etmediği düz bit eşlem simgesi olarak `icon.android.png`'yi (yoksa `icon.png`'yi) saklar; `png` olmadan araç bunu arka plan üzerine ön plandan çizer. Uyarlanabilir katmanlar olmadan başlatıcı Android bit eşlemini veya paylaşılan `png`'yi gösterir.

## Başlatma ekranı

iOS ve Android 12 veya sonraki sürümlerde opak bir arka plan, ortalanmış bir PNG veya her ikisini birden göstermek için `launch_screen` ayarlayın. Görüntü yolları `nsgo.yaml`'a göredir. Görüntü 128 × 128 punto veya dp içine orantılı olarak sığar. En uzun kenarı en az 512 piksel olan saydam bir PNG, yüksek yoğunluklu ekranlarda görüntüyü keskin tutar.

```yaml
launch_screen:
  background: "#F5F1EA"
  image: assets/Launch.png
  dark:
    background: "#201C26"
    image: assets/LaunchDark.png
```

`appearance` sabitlemediği sürece görünümü sistem seçer. Karşılık gelen değeri yeniden kullanmak için `dark` alanlarından birini atlayın. Atlanan bir arka plan veya görüntü platformun varsayılanını korur. Gömülü uygulamalar başlatma ekranlarını konaktan alır.

## Android’de şifresiz HTTP

`android.uses_cleartext_traffic: true`, bir APK veya App Bundle'ı herhangi bir ana bilgisayara düz HTTP için etkinleştirir ve hem bildirim bayrağını hem de ağ güvenliği ilkesini ayarlar. Bu katılım olmadan `android.loopback_cleartext: true`, yalnızca uygulamanın kendisi tarafından sunulan video gibi `localhost`, `127.0.0.1` ve `::1` üzerinden düz HTTP'ye izin verir. Yalnızca geri döngü (loopback) ilkesi diğer ana bilgisayarlara şifresiz trafiği reddeder; her iki ayar da true olduğunda tüm ana bilgisayar katılımı öncelik kazanır. Gömülü bir AAR için konak uygulamanın Android ağ güvenliği ilkesini yapılandırın.

## Android yerel sınıfları

`core.Native`'den özel bir View kullanmak için önceden derlenmiş Android sınıflarını uygulamanın `nsgo.yaml` dosyasında listeleyin.

```yaml
android:
  classes: [java/BadgeView.jar, java/Helpers.dex]
```

Mutlak olmadıkça yollar `nsgo.yaml`'a göredir. Her yol bir `.dex` dosyasını ya da D8'in kök `classes.dex`, `classes2.dex` ve sonraki parçalarını içeren bir JAR'ı adlandırır. Bu dosyaları D8 ile `--min-api 28` kullanarak hazırlayın. arm64 üzerinde NSGo, APK veya App Bundle'ı bu önceden derlenmiş dosyalardan yalnızca Go ile oluşturur. Android geliştirme oturumları listelenen bir dosya değiştiğinde yeniden derler. Gömülü bir AAR için konağın Android derlemesi kendi Java bağımlılıklarını sağlar. [D8 belgeleri](https://developer.android.com/tools/d8)

[Android yerel örneği](https://github.com/nsgo-dev/nsgo/tree/main/examples/android-native), genel bir `Context` oluşturucusuna sahip bir sınıfı kaydeder ve onu bir Go prop'u ile yapılandırır.
