---
title: nsgo.yaml
description: "Berkas proyek yang dibaca setiap build: target, flag dan tag build, versi sistem minimum, ikon, dan layar peluncuran."
group: Build dan rilis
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

## Target

Nama OS tanpa arsitektur pada `targets` — atau di `nsgo build -target` dan `nsgo check -target` — berarti mencakup semua arsitekturnya (`windows` berarti `windows_arm64` dan `windows_x64`; `android` hanya `android_arm64`, karena build x86_64 membutuhkan NDK). `macos_universal`, yang tidak disertakan oleh `macos` dan `all`, membangun kedua arsitektur macOS lalu menggabungkannya menjadi satu aplikasi, termasuk pustaka dan widget-nya. Saluran Steam menggunakan bundel aplikasi universal tersebut. Build penginstal membungkusnya dalam satu disk image, dengan satu umpan Sparkle pada saluran langsung (*direct*). `nsgo test -target` juga menerima nama arsitektur tempat pengujiannya berjalan: untuk OS desktop pada arsitektur mesin ini dan Android pada `arm64`, sehingga `windows_x64` menjalankan target `windows` di mesin Windows x64, sedangkan arsitektur yang tidak didukung target tersebut akan ditolak dengan pesan berisi nama yang harus digunakan.

## Flag, tag, dan flag linker

Flag menggantikan nilai yang dinamainya, seperti `-target`, `-version`, atau `-output`; `-h` mencantumkan semuanya.

`build.ldflags` menampung flag linker milik aplikasi itu sendiri, masing-masing ditulis seperti yang diterima `-ldflags` milik `go build`, misalnya `-X main.releaseDate=2026-11-17` atau `-X 'main.channel=beta builds'`. Setiap build yang menautkan aplikasi akan menggunakannya: `dev` beserta muat ulangnya, `build` termasuk dengan `-embed`, dan `test` termasuk dengan `-target`, pada semua target. `-ldflags` pada `build` dan `test` menambahkannya alih-alih menggantikannya, dan dapat diulang untuk menambah lebih banyak. Flag ini ditempatkan sebelum flag `-X` milik alat, dan linker menyimpan nilai terakhir suatu variabel, sehingga nama, ID, dan versi di `core.App` tetap mengikuti `nsgo.yaml`. Alat ini meneruskan `-ldflags`-nya sendiri ke `go`, yang menggantikan apa yang ada di `GOFLAGS`, sehingga flag linker milik aplikasi sebaiknya ditaruh di sini; `-ldflags` milik `test` headless setelah direktori merupakan milik `go test` dan menggantikan semuanya.

Setiap perintah `go` yang dijalankan alat untuk aplikasi menggunakan `build.tags`, baik di `dev` dan muat ulangnya, `build` termasuk dengan `-embed`, `test` termasuk dengan `-target`, maupun `check`, pada semua target. Tag milik NSGo sendiri, seperti `nsgodev` di `dev` atau `nsgotest` di pengujian target, ditambahkan ke dalamnya, begitu pula tag dari `-tags` di `GOFLAGS` yang jika tidak demikian akan tergantikan; bagian lain dari `GOFLAGS` berlaku sebagaimana adanya.

Setiap build juga menerima flag milik NSGo sendiri saat dijalankan, seperti `--nsgo-fps` ([Menjalankan dan debugging](../debugging.md#flag-pada-setiap-build)). Di `nsgo dev`, Command/Control+R memuat ulang dari setiap jendela yang terbuka dan tetap tersedia setelah tampilan utama ditutup apabila ada jendela lain yang mempertahankan fungsi aplikasi tetap berjalan.

## Versi sistem minimum

`apple.info.LSMinimumSystemVersion` menaikkan versi minimum paket macOS, dan `apple.info.MinimumOSVersion` menaikkan versi minimum paket iOS, tvOS, atau watchOS yang dipilih. Tulis string versi dalam tanda kutip, seperti `"14.2"` atau `"18.0"`, dengan satu hingga tiga bagian angka. Batas bawah runtime adalah macOS 13.0 (Go 1.27), iOS 15.0, tvOS 17.0, dan watchOS 26.0; nilai yang lebih rendah atau salah format akan gagal. Kunci mobile harus memenuhi batas bawah setiap target mobile yang dipilih. App Clip tetap memakai `app_clip.minimum` masing-masing. Nilai-nilai ini diteruskan ke metadata paket, kompilasi aset, proyek penandatanganan, dan linker aplikasi; kerangka iOS tersemat (*embedded frameworks*) juga menggunakannya, dengan Mac Catalyst minimal 16.0 untuk runtime macOS 13 milik Go.

## Ikon

`icon.windows` dan `icon.linux` memilih PNG persegi untuk paket aplikasi, gambar penginstal, dan logo toko aplikasi masing-masing. Secara bawaan nilainya adalah `assets/IconWindows.png` dan `assets/IconLinux.png`, lalu mundur ke `icon.png`; `dev.icon` menerima pengaturan yang sama dan file bawaan `-dev`. `icon.android.png` memilih bitmap Android secara independen, termasuk saat tidak ada lapisan adaptif yang dikonfigurasi. Target lain tetap menggunakan fallback bersama `icon.png`.

Ikon Apple TV berbentuk kartu berlapis, bukan persegi: `tvos` menerima `.brandassets` milik Xcode—tumpukan `App Icon` dan gambar *top shelf*-nya—atau gambar lebar seperti 1280×768, yang akan digambar oleh alat agar pas pada kartu di atas warna tepinya dan dipusatkan pada gambar *top shelf*. Tanpa keduanya, PNG ditempatkan pada tiga perempat tinggi kartu. Apple Watch memotong ikonnya menjadi lingkaran, sehingga `watchos` menerima `.icon` yang digambar untuk lingkaran watchOS atau PNG persegi; tanpanya aplikasi menggunakan `apple`, lalu `png`. Keduanya mundur ke `assets/AppIconTV.*` dan `assets/AppIconWatch.*`, seperti halnya `apple` dan `png`.

Di Android, `icon.android.foreground` dan `background` membuat ikon peluncur menjadi adaptif, sehingga peluncur memotongnya sesuai bentuknya dan menggerakkannya sesuai keinginan alih-alih mengecilkan `png` ke atas pelat tersendiri. Setiap lapisan berukuran 108 dp persegi, berupa PNG berskala 432 px; peluncur menampilkan bagian tengah 72 dp (288 px), dan memotongnya ke bentuk yang dapat memotong apa pun di luar bagian tengah 66 dp (264 px), jadi jaga logo tetap berada di dalam lingkaran tersebut dan biarkan latar belakang mengisi seluruh persegi. `background` berupa PNG atau warna seperti `"#1F1F1F"`. `monochrome`, yaitu bentuk yang hanya mengandalkan saluran alfa, adalah yang diwarnai oleh Android 13 dan versi lebih baru ketika pengguna mengaktifkan ikon bertema; tanpanya, ikon mempertahankan warnanya di sana. Paket tetap menyimpan `icon.android.png`, atau `icon.png`, sebagai ikon bitmap biasa, yang tidak akan dipilih peluncur Android 9 atau lebih baru (versi tertua tempat NSGo berjalan) ketimbang ikon adaptif; tanpa `png`, alat menggambarnya dari foreground di atas background. Tanpa lapisan adaptif, peluncur menampilkan bitmap Android atau `png` bersama.

## Layar peluncuran

Atur `launch_screen` untuk menampilkan latar belakang buram (*opaque*), PNG di tengah, atau keduanya pada iOS dan Android 12 ke atas. Jalur gambar bersifat relatif terhadap `nsgo.yaml`. Gambar disesuaikan secara proporsional di dalam 128 × 128 poin atau dp. PNG transparan dengan sisi terpanjang minimal 512 piksel menjaganya tetap tajam pada layar berdensitas tinggi.

```yaml
launch_screen:
  background: "#F5F1EA"
  image: assets/Launch.png
  dark:
    background: "#201C26"
    image: assets/LaunchDark.png
```

Sistem memilih tampilan (terang/gelap) kecuali jika `appearance` menguncinya. Kosongkan salah satu field `dark` untuk memakai ulang nilai yang sesuai. Latar belakang atau gambar yang dihilangkan mempertahankan bawaan platform. Aplikasi tersemat memperoleh layar peluncurannya dari host.

## HTTP tanpa enkripsi di Android

`android.uses_cleartext_traffic: true` mengizinkan APK atau App Bundle menggunakan HTTP biasa ke host mana pun, dengan mengatur flag manifes sekaligus kebijakan keamanan jaringannya. Tanpa pengaturan tersebut, `android.loopback_cleartext: true` mengizinkan HTTP biasa hanya dari `localhost`, `127.0.0.1`, dan `::1`, misalnya untuk video yang disajikan oleh aplikasi itu sendiri. Kebijakan khusus loopback menolak cleartext ke host lain; izin untuk semua host didahulukan apabila kedua pengaturan bernilai true. Untuk AAR yang disematkan, konfigurasikan kebijakan keamanan jaringan Android milik aplikasi host.

## Kelas native Android

Cantumkan kelas Android yang telah dikompilasi sebelumnya di `nsgo.yaml` aplikasi untuk menggunakan View kustom dari `core.Native`.

```yaml
android:
  classes: [java/BadgeView.jar, java/Helpers.dex]
```

Jalur bersifat relatif terhadap `nsgo.yaml` kecuali jika absolut. Setiap jalur menunjuk file `.dex` atau JAR yang berisi `classes.dex`, `classes2.dex`, dan shard berikutnya di root hasil D8. Siapkan file tersebut dengan D8 menggunakan `--min-api 28`. Pada arm64, NSGo membangun APK atau App Bundle dari file yang telah dikompilasi ini dengan Go saja. Sesi pengembangan Android membangun ulang apabila file yang tercantum berubah. Untuk AAR yang disematkan, build Android milik host menyediakan dependensi Java-nya. [Dokumentasi D8](https://developer.android.com/tools/d8)

[Contoh native Android](https://github.com/nsgo-dev/nsgo/tree/main/examples/android-native) mendaftarkan sebuah kelas dengan konstruktor `Context` publik dan mengonfigurasinya dengan prop Go.
