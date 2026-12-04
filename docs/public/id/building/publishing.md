---
title: Penerbitan dan pembaruan
description: Terbitkan di GitHub dan itch.io, dan biarkan aplikasi memperbarui dirinya lewat kanal rilis dan peluncuran bertahap.
group: Build dan rilis
order: 36
---

## Publikasikan di GitHub

Ketika build memiliki target macOS, Windows, atau Linux, `dist/releases` juga menyimpan `install.sh` dan `install.ps1`, yang memasang aplikasi dari rilis repositori GitHub yang disebutkan `release.github`, atau repositori tempat remote Git `origin` aplikasi berada; tanpa keduanya, `build` tidak menulis skrip apa pun dan memberi tahu hal itu. Unggah file-filenya—yang berada di tingkat teratas tanpa `miniprogram/`—ke rilis bertag `v<version>` (`release.tag_prefix` menggantikan `v`; skrip menyandikan karakter URL tercadang di dalam awalan tersebut):

```sh
gh release create v1.2.0 dist/releases/*.*
```

Pengguna kemudian memasang atau memperbarui aplikasi dengan satu baris perintah, yang dicetak oleh build:

```sh
curl -fsSL https://github.com/me/hello/releases/latest/download/install.sh | sh    # macOS and Linux
```

```powershell
irm https://github.com/me/hello/releases/latest/download/install.ps1 | iex         # Windows
```

Di macOS, skrip menyalin aplikasi dari disk image ke `/Applications`, atau `~/Applications` jika tidak dapat menulis di sana; di Linux, skrip memasang paket Arch dengan `pacman`, atau paket Debian dengan `apt-get` atau `dpkg`, melalui `sudo`; di Windows, skrip menjalankan penginstal secara senyap (*silent*), yang memasang di lokasi tempat aplikasi sudah berada. Masing-masing memeriksa file terhadap checksum-nya terlebih dahulu. `<NAME>_VERSION`, nama aplikasi dalam huruf kapital seperti `HELLO_VERSION=1.1.0`, memasang rilis lain, dan `<NAME>_DOWNLOAD_URL` mengunduh dari mirror.

## Publikasikan di itch.io

Tetapkan `itch.project` ke slug `owner/game` gim itch.io Anda di `nsgo.yaml`. Untuk menimpa nama saluran, tetapkan `itch.channels` berdasarkan target build. Nilai bawaannya adalah `html5` untuk web, `osx-<arch>` untuk macOS, `windows-<arch>` untuk Windows, dan `linux-<arch>` untuk Linux.

```yaml
itch:
  project: example/my-game
  channels:
    macos_arm64: osx-arm64-beta
```

Dengan `BUTLER_API_KEY` yang diatur sebagai secret di CI, bangun dan unggah target-targetnya.

```sh
go tool nsgo build -channel none -installers=false -target web,macos_arm64
go tool nsgo publish itch -target web,macos_arm64
```

Gunakan `-output` dan `-version` yang sama pada kedua perintah jika Anda menimpanya. Pengunggahan mengambil direktori paket masing-masing target dan mengatur versi itch.io-nya ke versi build. NSGo menggunakan `butler` di `PATH` atau mengunduh salinan yang dipatok dari itch.io. Setelah unggahan web pertama, atur jenis gim itch.io ke HTML dan tandai unggahan tersebut agar dapat dimainkan di peramban. [Dokumentasi Butler](https://itch.io/docs/butler/pushing.html)

## Pembaruan

`updates` membuat aplikasi memperbarui dirinya sendiri sesuai cara platformnya dan saluran tempat pengguna mendapatkannya:

```yaml
updates:
  key: zE0hx2FZwwHy6X7LbEP3GjTTE3KWfCAp5gsaBysC+vg=  # the public key nsgo keygen prints
  # channel: store                    # direct, store, steam or none; direct by default with a key, none without
  # feed: https://example.com/hello/  # where the appcasts and installers are; by default the latest GitHub release
  # automatic: false                  # check only when asked; true by default
  # automatic_downloads: true          # Sparkle downloads automatically; false by default, macOS only
```

`nsgo keygen` mencetak pasangan kunci tanpa menulis file apa pun: masukkan kunci publik ke `updates.key` dan komit, lalu simpan kunci rahasianya di luar repositori, di pengelola kata sandi dan di `NSGO_UPDATES_KEY` tempat rilis dibangun, seperti GitHub Actions secret. Setiap build langsung (*direct*) menandatangani penginstal dengan kunci rahasia dan menulis `appcast-<target>.xml` di sebelahnya, berupa umpan berformat [Sparkle](https://sparkle-project.org) yang dibaca aplikasi di bawah `feed`: unggah appcast bersama penginstal. Tanpa kunci rahasia, `build` tidak menulis appcast macOS maupun Windows, karena keduanya hanya memasang penginstal bertanda tangan, dan aplikasi Linux serta Android yang membaca appcast tanpa tanda tangan akan membuka halaman rilis alih-alih memasang paketnya.

`-release-notes notes.md` memasukkan file Markdown catatan rilis, seperti bagian changelog-nya, ke setiap appcast, dirender sebagai HTML tanpa HTML mentah milik file itu sendiri. Sparkle dan WinSparkle menampilkannya di dialog pembaruan mereka, dan perintah konfirmasi di Linux serta Android menampilkannya sebagai teks di bawah versi, hingga 1.500 karakter; aplikasi membacanya sebagai `core.UpdateCheck.Notes`.

| Target | Cara build langsung melakukan pembaruan |
| --- | --- |
| macOS | Sparkle, yang dimasukkan `build` ke dalam aplikasi, memeriksa setiap hari, menawarkan versi baru, mengunduh disk image, memeriksa tanda tangannya, memasangnya, dan memulai ulang aplikasi; menu aplikasi bawaan memiliki Check for Updates…, yang ditambahkan aplikasi dengan menu sendiri melalui `updater.Check` |
| Windows | WinSparkle, di sebelah berkas eksekusi, melakukan hal yang sama dalam bahasa yang ditampilkan aplikasi saat dimulai apabila WinSparkle memilikinya, dan menjalankan penginstal secara senyap, yang lalu memulai versi baru |
| Linux, Android | Aplikasi membaca appcast-nya, dan setelah pengguna memilih Perbarui, aplikasi mengalirkan (*stream*) dan memverifikasi paket bertanda tangan langsung ke disk dengan progres yang dilaporkan (`updater.Status` dan indikator progres tugas platform), lalu memasangnya melalui `pkexec dpkg`, `pkexec pacman` (`.pkg.tar.gz`/`.pkg.tar.zst`), penggantian AppImage atomik (memulai ulang di Linux), atau penginstal paket Android; pemasangan di luar format tersebut atau appcast tanpa tanda tangan menawarkan halaman rilis sebagai gantinya |
| iOS | Aplikasi menanyakan App Store yang akan memperbaruinya, dan menawarkan halamannya di sana |

Untuk aplikasi web mandiri yang dipublikasikan, `updater.Check(cx)` membandingkan rilis yang sedang berjalan dengan `nsgo.json` baru dan menawarkan untuk memuat ulang setelah konfirmasi. Fungsi ini juga mendeteksi file build yang berubah di bawah label versi yang sama. Tidak diperlukan kunci appcast; saluran `none`/`steam` eksplisit tetap menonaktifkan pemeriksaan, dan host tersemat mengelola muat ulangnya sendiri. Program mini menggunakan manajer pembaruan platformnya dan memulai ulang hanya setelah pembaruan yang diunduh siap. Target-target ini memeriksa saat aplikasi memanggil pembaru; waktu unduh/periksa program mini dikendalikan oleh host. Target-target ini tidak mengekspos penyetel preferensi pemeriksaan otomatis. Penangan `cx.CheckForUpdates` kustom menggunakan `UpdateCheck.Restart` untuk pembaruan yang sudah siap yang label versinya mungkin tidak ada.

### Saluran

Saluran (*channel*) menentukan siapa yang memperbarui aplikasi. `-channel` menggantikan `updates.channel` untuk satu kali build, sehingga satu proyek dapat membangun untuk setiap saluran:

| Saluran | Untuk | Paket |
| --- | --- | --- |
| `direct` | GitHub, situs web, Homebrew cask, dan winget, yang memasang file rilis itu sendiri | Memperbarui dirinya sendiri seperti di atas |
| `store` | App Store, Mac App Store, Microsoft Store, Google Play, Flathub, dan toko lainnya | Merupakan [paket toko aplikasi](stores.md) dan tidak membawa pembaru mandiri; iOS dan macOS menanyakan App Store masing-masing tanpa kunci, dan instalasi Google Play dapat menggunakan alur pembaruan native milik Play |
| `steam` | Steam | Menghasilkan [direktori depot](stores.md#depot-steam) yang diperbarui oleh Steam |
| `none` | Distribusi Linux dan siapa pun yang memaketkan ulang aplikasi | Tidak memeriksa apa pun |

Toko aplikasi menolak aplikasi yang memperbarui dirinya sendiri, jadi unggah build `store`, jangan pernah mengunggah build `direct`. Setiap rilis langsung dengan penginstal macOS atau Windows juga menulis Homebrew cask (`dist/releases/homebrew/<name>.rb`, yang mendeklarasikan `auto_updates true`, checksum, dan URL unduhan untuk disk image yang dibangun, serta tautan `binary` ke setiap [perintah](installers.md#perintah) aplikasi) dan manifes multi-file winget (`dist/releases/winget/<id>.yaml`, `<id>.installer.yaml`, dan `<id>.locale.en-US.yaml` untuk penginstal NSIS yang dibangun). Di mana pun sistem memberi tahu siapa yang memasang aplikasi, aplikasi juga memeriksanya: aplikasi Android dari toko lain, Flatpak atau Snap, serta build TestFlight menyerahkan pembaruan ke toko tersebut. `updater.Check` manual dalam instalasi Google Play meminta Play In-App Updates menawarkan alur langsungnya (*immediate flow*) jika diizinkan; Play menangani persetujuan, pengunduhan, pemasangan, dan mulai ulang. Build pengembangan tidak pernah memasuki alur tersebut. Paket Android mandiri membundel SDK-nya; [host penyematan](../embedding.md#android) menyediakannya melalui Gradle.

### Memeriksa dari dalam aplikasi

`updater.Check(cx)` memeriksa sebagaimana item menu *Check for Updates…* dan menampilkan apa yang ditemukannya; `updater.CheckInBackground(cx)` hanya menampilkan jika ada versi yang lebih baru, dan `updater.CheckDaily(cx)` melakukannya maksimal sekali sehari. `updater.Status(cx)` membaca progres pengunduhan dan pemasangan langsung di Linux dan Android. Selama `automatic` aktif, aplikasi memeriksa dengan cara itu di Linux, build Android langsung, dan build Apple App Store saat dimulai serta setiap kali pengguna kembali ke aplikasi; pemeriksaan yang gagal, seperti saat luring, dicoba lagi satu jam kemudian. Build pengembangan tidak pernah memperbarui. Pada build Steam, ketiga fungsi ini tidak melakukan apa pun.

`updater.CapabilityOf(cx)` melaporkan cara salinan ini diperbarui tanpa permintaan jaringan: `ManagedSelf`, `ManagedPage`, `ManagedDevelopment`, `ManagedChannel`, `ManagedStore` (dengan nama `Store`-nya), atau `ManagedUnavailable`. Build pengembangan, saluran yang dinonaktifkan, atau instalasi toko menghasilkan penjelasan khusus alasan saat diperiksa; `core.UpdateCheck.Err` dicadangkan untuk kegagalan seperti umpan yang rusak atau pembaru terbundel yang tidak dapat dimuat.

Baca `updater.Status(cx)` di dalam ikatan untuk mengikuti `Capability`, `AutomaticChecks`, `AutomaticDownloads`, `Available`, `Notes`, dan `LastCheck`, serta di Linux dan Android untuk `Phase`, `Loaded`, dan `Total` milik pembaruan (`Fraction()` untuk bilah progres). `updater.SetAutomaticChecks(cx, on)` menyimpan pilihan pengguna dan mengubah penjadwal harian saat runtime. Sparkle dan WinSparkle memiliki preferensinya masing-masing; Linux, Android, dan iOS menyimpan pilihan tersebut di partisi penyimpanan privat. `updater.SetAutomaticDownloads(cx, on)` hanya didukung di macOS, dengan bawaan `updates.automatic_downloads`; platform lain melaporkan false dan mengabaikan penyetelnya. Build yang tidak didukung dan yang dikelola secara eksternal melaporkan kedua pengaturan sebagai false. WinSparkle melaporkan metadata pembaruan yang ditemukan dengan membaca appcast setelah callback temuannya; WinSparkle tetap mengendalikan pemasangannya. Linux menyelesaikan kepemilikan paket Debian atau Arch serta identitas AppImage saat peluncuran; salinan tersebut melaporkan `ManagedSelf`, sementara salinan tak terpaket lainnya melaporkan `ManagedPage` sebelum pemeriksaan apa pun.
