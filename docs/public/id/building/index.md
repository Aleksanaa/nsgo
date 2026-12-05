---
title: Build
description: Build paket rilis untuk setiap target dan temukan apa yang dibagikan.
group: Build dan rilis
order: 80
---

## Build

```sh
nsgo build
```

`build` menulis paket rilis untuk setiap target di `build.targets` milik `nsgo.yaml`.

- `-target` memilih target lain; `all` berarti setiap target yang hanya butuh Go dan Xcode.
- Target eksperimental: `miniprogram` untuk [mini program](mini-programs.md), `minigame` untuk [mini game](mini-games.md), dan `harmonyos` untuk [HarmonyOS](harmonyos.md). `android_x64` butuh Android NDK.
- `-run` memulai build di mesin ini, atau memasangnya di perangkat yang dipilih `-device`.

## Yang dibagikan

Semuanya masuk ke `dist/releases`:

| Di `dist/releases` | Isinya |
| --- | --- |
| `*.dmg`, `*-setup.exe`, `*.deb`, `*.pkg.tar.gz`, `*.AppImage` | [Installer](installers.md) untuk macOS, Windows, dan Linux |
| `*.AppImage.zsync` | Kontrol pembaruan delta untuk AppImageUpdate dan launcher yang kompatibel |
| `*-ios.ipa`, `*-tvos.ipa`, `*-watchos.ipa`, `*.apk` | Paket iOS, tvOS, watchOS, dan Android, untuk toko atau perangkat |
| `*.pkg`, `*.msix`, `*.aab`, `*.flatpak`, `*.tar.gz`, dan `flatpak/` | [Paket toko](stores.md) dari build `store` |
| `install.sh`, `install.ps1` | Skrip yang memasang aplikasi dari [rilis GitHub](publishing.md#menerbitkan-di-github) |
| `appcast-<target>.xml` | Feed yang dibaca aplikasi untuk [pembaruan](publishing.md#pembaruan) |
| `homebrew/<name>.rb`, `winget/` | [Manifest cask Homebrew dan winget](publishing.md#kanal) untuk rilis langsung |
| `*-web.zip` | Situs web, untuk diekstrak dan disajikan apa adanya |
| `miniprogram/<platform>/` | Proyek setiap mini program, untuk diunggah dari alat developernya |
| `minigame/<platform>/` | Proyek setiap mini game, untuk diunggah dari alat developernya |

File dinamai `<name>-<version>-<system>-<arch>`, seperti `hello-1.2.0-windows-x64-setup.exe`, masing-masing dengan `.sha256` di sampingnya. Build versi lain mengosongkan folder lebih dulu.

Build web menyertakan `.wasm.br` dan `.wasm.gz` yang sudah dikompresi; lihat [Menerbitkan di web](../web.md) untuk cara menyajikannya.

## Unduhan pengemasan yang dipatok

`nsgo fetch -target linux_x64,macos_arm64,windows_x64` mendaftar file yang diunduh `build` untuk pengemasan, beserta URL dan checksum-nya. Untuk CI offline, taruh di sebuah folder dan arahkan `NSGO_DOWNLOADS_DIR` ke sana. Ini tidak mencakup modul Go atau [file native pustaka](../libraries.md#pustaka-dari-paket-go).

## Terminal

`nsgo dev -target tui` menjalankan aplikasi di terminal, dan `nsgo build -target tui_macos_arm64` (atau target `tui_` lain) mem-build executable konsol. Satu sel berukuran 8 kali 16 poin. Teks, garis tepi, gulir, fokus, dan pengeditan berfungsi; kanvas, gambar, media, dan animasi belum. Selama `dev` memakai terminal, log masuk ke `.nsgo/tui.log`. Lihat `examples/tui`.

## Pemberitahuan lisensi

`build` menaruh `THIRD_PARTY_NOTICES.txt` di paket, berisi lisensi semua yang ditautkan aplikasi. `core.ThirdPartyNotices()` mengembalikannya, untuk layar kredit.

Lisensi yang tidak dikenal membuat build gagal dan lisensi copyleft memberi peringatan. Ubah aturannya, atau izinkan modul yang sudah Anda tinjau:

```yaml
licenses:
  unknown: error
  copyleft: warn
  allow: [example.org/reviewed-module]
```

## Menyematkan di aplikasi lain

`-embed` mengemas aplikasi untuk aplikasi iOS atau Android Anda sendiri, sebagai XCFramework atau AAR. Lihat [Penyematan](../embedding.md).
