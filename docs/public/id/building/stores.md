---
title: Toko aplikasi
description: Build paket toko, terbitkan ke Google Play dan App Store Connect, tulis listing toko, serta kirim asset pack dan depot Steam.
group: Build dan rilis
order: 35
---

`-channel store`, atau `updates.channel: store`, membangun target desktop dan Android untuk toko aplikasi masing-masing—yang akan menanganai pembaruannya—alih-alih membuat penginstal dan skrip instalasi:

| Target | Paket toko aplikasi |
| --- | --- |
| macOS | `<name>-<version>-macos-<arch>.pkg` untuk Mac App Store: aplikasi di dalam App Sandbox, ditandatangani dengan identitas profil provisi dan dipaketkan dengan identitas penginstal tim Anda |
| Windows | `<name>-<version>-windows-<arch>.msix` untuk Microsoft Store, yang menandatanganinya saat publikasi |
| Linux | `<name>-<version>-linux-<arch>.flatpak` yang dapat dipasang, ditambah `.tar.gz` berisi AppStream dan `flatpak/<id>.yml` untuk Flathub atau `flatpak-builder` di atas runtime GNOME |
| Android | `<name>-<version>-android-<arch>.aab`, sebuah App Bundle untuk Google Play yang ditandatangani dengan `sign.keystore`, yaitu kunci unggah |

MSIX membaca nama tampilan setiap bahasa dari `appName` di katalog, dan mundur ke bahasa sumber jika tidak ada. Logo Start, bilah tugas, dan Store-nya mencakup varian 100%, 125%, 150%, 200%, dan 400%. Alat ini menulis indeks sumber dayanya di macOS; Windows SDK tidak diperlukan.

`-target macos` memilih kedua arsitektur macOS pada saluran `store` dan menulis satu `<name>-<version>-macos-universal.pkg`, sebagaimana `-target macos_universal`. Pilih `-target android_arm64,android_x64` untuk satu `<name>-<version>-android-universal.aab` yang berisi `arm64-v8a` dan `x86_64`. Potongan `x86_64` memerlukan Android NDK.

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

Runtime menargetkan API 36 ketika `android.target_sdk` tidak diatur. Build Android App Bundle gagal di bawah API 36, yang diwajibkan oleh [Google Play](https://support.google.com/googleplay/android-developer/answer/11926878) untuk aplikasi seluler baru dan pembaruan mulai 31 Agustus 2026. Build APK mandiri memberi peringatan lalu tetap berjalan.

Atur `sign.macos_profile` untuk menandatangani paket Mac untuk pengunggahan. Tanpa widget, paket yang tidak ditandatangani tetap dapat berjalan di dalam sandbox, sehingga Anda dapat menguji akses ke kontainer aplikasi, jaringan, dan file yang dipilih pengguna. Build `store` dengan widget memerlukan baik `sign.macos_profile` untuk `<id>` maupun `sign.widgets_profile` macOS untuk `<id>.widgets`, dari tim yang sama dan memberikan `apple.app_group` (bawaan `group.<id>`). Kedua bundel menggunakan kontainer bersama tersebut; tidak ada pengecualian direktori home yang ditambahkan. `-installers=false` mempertahankan sandbox dan tanda tangan profil sambil melewatkan `.pkg` dan identitas penginstalnya. Unggah `.msix` di Partner Center dan `.aab` di Play Console. Kirimkan `flatpak/<id>.yml` ke Flathub setelah rilis memuat arsip yang disebutkannya. `flatpak-builder` juga dapat membangunnya secara lokal. Pasang bundel dengan `flatpak install --user ./<name>-<version>-linux-<arch>.flatpak`; runtime GNOME yang sesuai harus terpasang atau tersedia dari remote yang terkonfigurasi. Build menulis bundel dalam Go tanpa toolchain Linux. Paket toko aplikasi menggunakan ikon transparan jika artwork tidak ada dan kategori `Utility` jika `linux.categories` tidak diatur. Untuk pemasangan di luar Store, atur [`sign.certificate`](signing.md#menandatangani-paket-windows) untuk menandatangani MSIX; subjek sertifikatnya harus cocok dengan `windows.store.publisher`, dan mesin penerima harus memercayai sertifikat tersebut. Tanpa pengaturan penandatanganan, Store akan menandatangani paket yang diunggah.

## Publikasikan ke Google Play

Aktifkan Google Play Developer API dan beri akun layanan (*service account*) izin untuk merilis aplikasi ke jalur (*track*) yang dipilih. Tetapkan `NSGO_PLAY_SERVICE_ACCOUNT` ke kunci JSON akun tersebut atau ke jalur file kuncinya. [Penyiapan Google Play API](https://developers.google.com/android-publisher/getting_started)

```sh
go tool nsgo build -target android -channel store
go tool nsgo publish -target android -track internal
```

Perintah ini menemukan App Bundle untuk versi proyek di `build.output/releases`. Berikan jalur `.aab` setelah flag untuk memilih file ketika ada beberapa build. Gunakan `internal`, `production`, atau ID jalur dari pengujian tertutup. Perintah ini membaca ID paket dan kode versi dari bundel, mensyaratkan kode yang lebih tinggi daripada semua rilis di jalur tersebut, lalu mengunggah bundel dan mengesahkan (*commit*) rilisnya.

## Daftar toko aplikasi

Metadata toko aplikasi (judul, subjudul, deskripsi, kata kunci, catatan rilis, URL, tangkapan layar, dan pratinjau) berada di repositori sebagai YAML dan Markdown teks biasa di bawah `store/` (atau `store.dir` di `nsgo.yaml`):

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

Kedua file `listing.yaml` mewajibkan `version: 1` dan menolak kunci yang tidak dikenal. Direktori lokal kanonik seperti `zh-Hans` dipetakan secara otomatis ke kode masing-masing toko (`zh-Hans` di App Store Connect, `zh-CN` di Google Play) kecuali ditimpa per toko dengan `app_store.locale` atau `google_play.locale`.

```sh
go tool nsgo publish -store all -dry-run                  # validate lengths, locales and media without uploading
go tool nsgo publish -store appstore,play                 # validate and upload to App Store Connect and Google Play
go tool nsgo publish -store play -track production        # also update release notes on the named Play track
```

Validasi berjalan sebelum membaca kredensial atau membuat permintaan HTTP apa pun, memeriksa field wajib, kode lokal, skema URL, file dan jumlah media (hingga 10 tangkapan layar dan 3 pratinjau per jenis tampilan App Store; hingga 8 tangkapan layar per jenis gambar Google Play), serta batas karakter (App Store: judul 30, subjudul 30, kata kunci 100, teks promosi 170, deskripsi 4000, catatan rilis 4000; Google Play: judul 30, deskripsi singkat 80, deskripsi 4000, catatan rilis 500).

Kredensial unggah hanya berasal dari variabel lingkungan: `NSGO_APP_STORE_KEY`, `NSGO_APP_STORE_KEY_ID`, dan `NSGO_APP_STORE_ISSUER` (mundur ke kunci notarisasi `NSGO_NOTARY_KEY`, `NSGO_NOTARY_KEY_ID`, dan `NSGO_NOTARY_ISSUER`) untuk App Store Connect, serta `NSGO_PLAY_SERVICE_ACCOUNT` (jalur file JSON akun layanan atau teks JSON) untuk Google Play.

### Kepatuhan toko aplikasi

Gunakan `nsgo.yaml` untuk melacak status setiap kuesioner rilis.

```yaml
compliance:
  app_store: { age_rating: false }
  google_play: { data_safety: false }
  steam: { content_survey: false }
```

Ubah entri menjadi `true` setelah menyelesaikan kuesionernya. Build `-channel store` atau `-channel steam` yang cocok akan mengingatkan Anda tentang entri yang bernilai `false`. Hilangkan entri apa pun yang tidak Anda lacak di YAML.

- Lengkapi [kuesioner peringkat usia](https://developer.apple.com/help/app-store-connect/manage-app-information/set-an-app-age-rating) dan [detail App Privacy](https://developer.apple.com/help/app-store-connect/manage-app-information/manage-app-privacy) di App Store Connect.
- Untuk [kuesioner enkripsi](https://developer.apple.com/help/app-store-connect/manage-app-information/determine-and-upload-app-encryption-documentation) milik Apple, tetapkan `apple.info.ITSAppUsesNonExemptEncryption` ke jawaban aplikasi Anda sebagai boolean YAML. Jika Apple mengirim kode persetujuan, masukkan ke `apple.info.ITSEncryptionExportComplianceCode` sebagai string. Anda dapat mengabaikan kunci-kunci tersebut dan menjawab saat mengunggah. Build toko aplikasi Apple memeriksa tipe kunci-kunci ini dan struktur manifes privasi bundel.
- Lengkapi [Keamanan data](https://support.google.com/googleplay/android-developer/answer/10787469) di Play Console. Aplikasi yang didistribusikan secara eksklusif di jalur pengujian internal dikecualikan.
- Lengkapi [Survei Konten](https://partner.steamgames.com/doc/gettingstarted/contentsurvey) di Steamworks sebelum mengirimkan gim untuk ditinjau.

## App Store Connect

Buat aplikasi di App Store Connect dan tandatangani IPA perangkat iOS dengan profil distribusi App Store atau PKG toko macOS dengan identitas penginstal tim Anda. Di Mac dengan Xcode, tetapkan `NSGO_APP_STORE_KEY` ke file `.p8` kunci tim App Store Connect Anda atau teksnya, `NSGO_APP_STORE_KEY_ID` ke ID kuncinya, dan `NSGO_APP_STORE_ISSUER` ke ID penerbitnya; tanpanya, kunci notarisasi (`NSGO_NOTARY_KEY`, `NSGO_NOTARY_KEY_ID`, `NSGO_NOTARY_ISSUER`) akan digunakan, seperti untuk daftar toko aplikasi. Beri kunci tersebut akses ke aplikasi dan izin untuk mengunggah build.

```sh
go tool nsgo publish ios path/to/Hello.ipa
go tool nsgo publish macos path/to/Hello.pkg
```

Alat ini memeriksa nomor build bundel sebelum mengunggah, lalu melaporkan hasil pemrosesan Apple untuk TestFlight. Naikkan `build_number` untuk pengunggahan berikutnya. Nomor build macOS terus meningkat di semua versi aplikasi, sedangkan iOS dapat memulai ulang urutannya untuk versi baru. Kirimkan build yang telah diproses untuk App Review secara terpisah di App Store Connect. [Panduan distribusi Apple](https://developer.apple.com/documentation/xcode/preparing-your-app-for-distribution)

Di macOS dan iOS, efek tepi tampilan gulir (`Scroll.EdgeEffects`), keburaman latar (*backdrop blurs*) macOS tanpa `IOS.BackdropMaterial`, dan filter warna latar (sendiri, atau di atas keburaman tanpa `IOS.BackdropMaterial`) digambar melalui `CABackdropLayer` dan `CAFilter` privat milik Core Animation—seperti halnya material dan efek tepi milik AppKit dan UIKit sendiri—karena tidak ada API publik yang memburamkan berdasarkan radius, memvariasikan keburaman di seluruh tampilan, atau menerapkan matriks warna latar. Peninjauan App Store dapat menolak aplikasi yang memakai API privat: NSGo hanya memanggilnya untuk tampilan gulir dengan bilah tepi dan filter latar tersebut, tetapi setiap build macOS dan iOS memuat namanya.

Setiap bundel Apple yang ditulis `build`—aplikasi, ekstensi widget, App Clip, aplikasi Apple Watch, dan framework `-dynamic` `-embed`—membawa manifes privasi, `PrivacyInfo.xcprivacy`, yang mendeklarasikan API dengan alasan wajib (*required-reason APIs*) yang digunakan NSGo dan runtime Go: user defaults (`CA92.1`), cap waktu file (`C617.1`), dan waktu boot sistem (`35F9.1`). `apple.privacy` menambahkan milik aplikasi sendiri: `accessed_apis`, alasan setiap kategori, `tracking`, `tracking_domains`, dan `collected_data`, yaitu entri `NSPrivacyCollectedDataTypes` sesuai penamaan Apple; `PrivacyInfo.xcprivacy` di dalam `resources/` akan digabungkan dengan entri tersebut alih-alih diganti.

`Info.plist` pada setiap bundel iOS, tvOS, dan watchOS yang ditulis `build` untuk perangkat—milik aplikasi, ekstensi widget, dan App Clip—membawa kunci SDK dan Xcode `DT` yang diperiksa App Store Connect, dibaca dari Xcode yang membangunnya, serta `UIRequiredDeviceCapabilities: [arm64]`; bundel simulator tidak menyertakannya, dan kunci yang diatur `apple.info` tetap mempertahankan nilainya. `apple.multiple_scenes: true` mengatur `UIApplicationSupportsMultipleScenes` dalam manifes scene aplikasi iOS, yang secara bawaan bernilai false: di iPad, pengguna kemudian dapat membuka lebih dari satu jendela aplikasi, dan masing-masing menampilkan ulang tampilan utama aplikasi, dengan statusnya sendiri serta sinyal dan penyimpanan bersama aplikasi, hingga pengguna menutupnya.

## Paket aset toko aplikasi

Deklarasikan direktori aset berukuran besar di `mobile.asset_packs`. File di dalam direktori tersebut dikirimkan secara terpisah dari Android App Bundle dan aplikasi iOS dasar. Nama paket diawali huruf kecil dan dapat berisi huruf kecil, angka, serta garis bawah.

```yaml
mobile:
  asset_packs:
    - {name: levels, dir: resources/levels, delivery: install-time}
    - {name: voices, dir: large-assets/voices, delivery: fast-follow}
```

Bangun paket Android dengan `go tool nsgo build -channel store -target android_arm64`. Gunakan `bundletool build-apks --local-testing` dan `bundletool install-apks` untuk menguji bundel di perangkat. NSGo membuka paket `install-time` yang terpasang. Modul `fast-follow` disertakan untuk pengiriman Play, dan pembacaan paket tersebut dari Play Asset Delivery SDK masih menunggu dukungan.

Di iOS, `go tool nsgo build -target ios` memetakan `install-time` ke kebijakan esensial Apple dan `fast-follow` ke prefetch, baik saat pemasangan pertama maupun pembaruan. Xcode 26 atau lebih baru membangun pengunduh Background Assets. Gunakan `apple.app_group` bersama atau bawaan `group.<id>`. `sign.profile` milik aplikasi dan `sign.asset_packs_profile` milik ekstensi `<id>.assetdownloader` sama-sama memerlukan grup tersebut. Unggah file `.aar` dari `dist/releases` bersama IPA menggunakan alur unggah paket aset App Store Connect. [Membuat paket aset terkelola](https://developer.apple.com/documentation/backgroundassets/creating-managed-asset-packs)

Dari sebuah goroutine, panggil `mobile.AssetPackReady(ctx, "levels")` untuk memeriksa kesiapan dan `mobile.OpenAssetPackFile("levels", "intro.map")` untuk membuka file secara relatif terhadap direktori yang dideklarasikan. Tutup reader yang dikembalikan setelah digunakan. [Menguji paket aset Apple secara lokal](https://developer.apple.com/documentation/backgroundassets/testing-asset-packs-locally)

## Depot Steam

```sh
go tool nsgo build -channel steam -target macos_universal,windows_x64,linux_x64
```

Tetapkan `updates.channel: steam` untuk menggunakan saluran tersebut secara bawaan. Pilih target macOS, Windows, dan Linux. Unggah setiap direktori `dist/<name>-<version>-<target>` ke depot Steam masing-masing, dengan menggunakan bundel aplikasi di macOS, berkas eksekusi di Windows dan Linux arm64, serta `steam-launch.sh` di Linux x64 sebagai opsi peluncuran. Steam menangani pembaruannya. Direktori tersebut tidak berisi penginstal, pembaru mandiri (*self-updater*), maupun `steam_appid.txt`.

Depot Linux x64 menyertakan GTK 4 beserta dependensinya untuk Steam Linux Runtime 3.0 dan 4.0. Peluncur hanya menggunakannya ketika sistem tidak memiliki GTK 4.14 atau lebih baru. Simpan `nsgo-gtk/` di sebelah peluncur: `licenses/` di dalamnya menyimpan lisensi pustaka, kode sumber tempatnya dibangun, dan skrip build, yang diwajibkan oleh LGPL untuk GLib, Pango, dan GTK. Linux arm64 memerlukan GTK 4 yang tersedia di runtime-nya.

Untuk pengujian lokal di luar klien Steam, tetapkan `steam: {app_id: 480}` di `nsgo.yaml`, dengan mengganti 480 menjadi App ID Steamworks Anda. `go tool nsgo dev` menulis ID tersebut ke `steam_appid.txt` di direktori build native-nya dan meluncurkan aplikasi dengan direktori tersebut sebagai direktori kerjanya. [Steamworks API](https://partner.steamgames.com/doc/api/steam_api), [SteamPipe](https://partner.steamgames.com/doc/sdk/uploading).
