---
title: Penerbitan dan pembaruan
description: Terbitkan di GitHub dan itch.io, dan biarkan aplikasi memperbarui diri lewat kanal dan rilis bertahap.
group: Build dan rilis
order: 86
---

## Menerbitkan di GitHub

Build desktop menulis `install.sh` dan `install.ps1` ke `dist/releases`, yang memasang dari repositori GitHub di `release.github`, atau remote Git `origin`. Unggah file rilisnya:

```sh
gh release create v1.2.0 dist/releases/*.*
```

Pengguna lalu memasang atau memperbarui dengan satu baris, yang dicetak build:

```sh
curl -fsSL https://github.com/me/hello/releases/latest/download/install.sh | sh    # macOS and Linux
```

```powershell
irm https://github.com/me/hello/releases/latest/download/install.ps1 | iex         # Windows
```

Skrip memeriksa checksum, lalu memakai disk image, pengelola paket Linux, atau installer Windows senyap. `HELLO_VERSION=1.1.0` (nama aplikasi Anda dalam huruf kapital) memilih rilis.

## Menerbitkan di itch.io

```yaml
itch:
  project: example/my-game
  channels:
    macos_arm64: osx-arm64-beta
```

Dengan `BUTLER_API_KEY` terpasang, build dan unggah:

```sh
nsgo build -channel none -installers=false -target web,macos_arm64
nsgo publish itch -target web,macos_arm64
```

Setelah unggahan web pertama, atur jenis game ke HTML di itch.io ([Butler](https://itch.io/docs/butler/pushing.html)).

## Pembaruan

`updates` membuat aplikasi memperbarui dirinya sendiri, dengan cara setiap platform:

```yaml
updates:
  key: zE0hx2FZwwHy6X7LbEP3GjTTE3KWfCAp5gsaBysC+vg=  # the public key nsgo keygen prints
  # channel: store                    # direct, store, steam or none; direct by default with a key, none without
  # feed: https://example.com/hello/  # where the appcasts and installers are; by default the latest GitHub release
  # automatic: false                  # check only when asked; true by default
  # automatic_downloads: true          # Sparkle downloads automatically; false by default, macOS only
```

1. Jalankan `nsgo keygen`. Commit kunci publik sebagai `updates.key`; simpan kunci rahasia di `NSGO_UPDATES_KEY` di tempat rilis di-build, seperti secret CI.
2. Setiap build langsung menandatangani installer-nya dan menulis `appcast-<target>.xml`, feed [Sparkle](https://sparkle-project.org). Unggah bersama installer.
3. `-release-notes notes.md` menambahkan catatan rilis ke permintaan pembaruan.

| Platform | Cara memperbarui |
| --- | --- |
| macOS | Sparkle mengunduh, memverifikasi, dan memasang disk image baru; menu aplikasi mendapat Periksa Pembaruan… |
| Windows | WinSparkle menjalankan installer baru secara senyap |
| Linux, Android | Aplikasi mengunduh dan memverifikasi paket, lalu memasangnya dengan persetujuan pengguna |
| iOS | App Store yang memperbarui |
| Web | `updater.Check` menawarkan memuat ulang versi baru |

### Kanal rilis dan rilis bertahap

- `-release-channel beta` menawarkan rilis hanya kepada pengguna yang ikut dengan `updater.SetChannel(cx, "beta")`. Pelihara `feed` yang menggabungkan item dari semua kanal.
- `-phased-rollout 24h` menjangkau sepertujuh pengguna lagi setiap hari; pemeriksaan manual langsung mendapatkannya. Windows tidak punya rilis bertahap.

### Kanal

Kanal menentukan siapa yang memperbarui aplikasi. `-channel` menimpa `updates.channel`:

| Kanal | Untuk | Pembaruan |
| --- | --- | --- |
| `direct` | GitHub, situs web Anda, Homebrew, dan winget | Aplikasi memperbarui sendiri |
| `store` | Toko aplikasi dan Flathub | Toko yang mengurus ([paket toko](stores.md)) |
| `steam` | Steam | Steam yang mengurus ([depot](stores.md#depot-steam)) |
| `none` | Distribusi Linux dan pengemas ulang | Tidak ada |

Jangan pernah mengunggah build langsung ke toko. Rilis langsung juga menulis cask Homebrew dan manifest winget ke `dist/releases`. Aplikasi yang dipasang toko, Flatpak, atau TestFlight menyerahkan pembaruan kepada mereka.

### Memeriksa dari aplikasi

- `updater.Check(cx)` memeriksa sekarang, seperti item menu; `updater.CheckInBackground(cx)` hanya bersuara bila ada yang baru; `updater.CheckDaily(cx)` paling banyak sekali sehari.
- `updater.Status(cx)` mengikuti state, termasuk kemajuan unduhan di Linux dan Android.
- `updater.SetAutomaticChecks` dan `updater.SetChannel` menyimpan pilihan pengguna.
- `updater.CapabilityOf(cx)` memberi tahu cara salinan ini diperbarui, tanpa permintaan jaringan.

Build pengembangan tidak pernah diperbarui.
