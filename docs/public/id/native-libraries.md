---
title: Pustaka native
description: Kirim shared library siap pakai dan framework Apple bersama paket Go.
group: Perangkat bantu
order: 59
---

Paket Go yang memuat pustaka native lewat purego mengirimkannya bersama `nsgo-natives.yaml` di direktorinya. Saat aplikasi mengimpor paket itu, NSGo memverifikasi file, menandatangani, dan mengemasnya. Penulis aplikasi tidak perlu melakukan apa-apa.

Build untuk macOS, Windows, Linux, dan Android arm64 menonaktifkan cgo. `nsgo build` dan `nsgo check` menolak cgo dalam paket aplikasi, termasuk paket yang diimpor dari modul aplikasi. Keduanya memberi peringatan jika dependensi di-build tanpa file cgo-nya dan menolak stub yang diketahui tidak berfungsi. `nsgo add` menerapkan pemeriksaan yang sama pada paket yang akan ditambahkan beserta dependensinya untuk target ini. Untuk SQLite, gunakan `github.com/ncruces/go-sqlite3` atau dialek `gormlite`-nya untuk GORM, bukan `github.com/mattn/go-sqlite3`.

## Mendeklarasikan pustaka

```yaml
version: 2
libraries:
  macos_arm64:
    - name: libexample.dylib
      path: lib/macos-arm64/libexample.dylib
      sha256: "<64 hexadecimal digits for this file>"
      licenses: [licenses/LICENSE, licenses/NOTICE]
  macos_x64:
    - name: libexample.dylib
      url: https://downloads.example.org/v1.0/macos-x64/libexample.dylib
      sha256: "<64 hexadecimal digits for this file>"
      licenses: [licenses/LICENSE, licenses/NOTICE]
  windows_arm64: []
  windows_x64: []
  linux_arm64: []
  linux_x64: []
  ios:
    - name: Example.framework
      url: https://downloads.example.org/v1.0/ios/Example
      sha256: "<64 hexadecimal digits for this file>"
      licenses: [licenses/LICENSE, licenses/NOTICE]
  ios_simulator:
    - name: Example.framework
      path: lib/ios-simulator/Example
      sha256: "<64 hexadecimal digits for this file>"
      licenses: [licenses/LICENSE, licenses/NOTICE]
  tvos: []
  tvos_simulator: []
```

- Daftarkan setiap target tempat paket di-build; `[]` berarti tidak butuh apa-apa di sana.
- Setiap pustaka punya `name`, entah `path` di paket atau `url` https, `sha256`-nya, dan `licenses`-nya, yang ikut di pemberitahuan aplikasi.
- `macos_universal` menggabungkan dua entri macOS dengan `lipo`.
- Android, HarmonyOS, watchOS, web, dan mini program tidak mengemas apa pun dari file ini.

## Mengemas dan memuat

| Target | Lokasi pustaka |
| --- | --- |
| macOS | `<app>.app/Contents/Frameworks` |
| Windows, Linux, terminal | Di samping executable |
| iOS dan tvOS | `<app>.app/Frameworks/<Name>.framework/<Name>` |

Muat pustaka dari folder itu, relatif terhadap executable. Deklarasikan juga setiap pustaka yang dibutuhkannya.

## Framework iOS dan tvOS

Framework harus berupa pustaka dinamis arm64 untuk platform yang tepat, tidak lebih baru dari OS minimum aplikasi, dengan install name `@rpath/<Name>.framework/<Name>`. NSGo menulis `Info.plist`-nya dan menandatanganinya bersama aplikasi. `nsgo build -embed` belum bisa membawa framework.

## Paket Linux

`linux` menyebut paket sistem yang harus menjadi dependensi atau rekomendasi `.deb` dan paket Arch aplikasi:

```yaml
version: 2
libraries:
  # ...
linux:
  linux_x64:
    depends:
      deb: [libva2, libva-drm2, libpulse0]
      arch: [libva, libpulse]
    recommends:
      deb: [va-driver-all]
      arch: ["intel-media-driver: hardware decoding on Intel GPUs"]
  linux_arm64:
    depends:
      deb: [libavcodec61, libavformat61, libpulse0]
      arch: [ffmpeg, libpulse]
```

## Menjaga file saat vendoring

Sematkan manifest dan lisensi agar `go mod vendor` menyimpannya:

```go
import "embed"

//go:embed nsgo-natives.yaml licenses/*
var _ embed.FS
```
