---
title: HarmonyOS
description: Build pratinjau HarmonyOS dari aplikasi Go dan tandatangani HAP-nya.
group: Build dan rilis
order: 40
---

```sh
go tool nsgo build -target harmonyos -run
```

`harmonyos` menulis `<name>-<version>-harmonyos.hap` ke `dist/releases`. Mesin berjalan sebagai WebAssembly di dalam ArkWeb, dan host ArkTS menggambar apa yang dipasangnya menggunakan tampilan ArkUI, sehingga teks, kolom input, pengguliran, dan dialog adalah milik sistem itu sendiri. Dengan `hdc` di `PATH`, `-run` memasang HAP di perangkat atau emulator yang terhubung dan memulainya, serta `nsgo test -target harmonyos` menjalankan pengujian aplikasi dari HAP tanpa tanda tangan di emulator di bawah identitas bundel `.nsgotest` terpisah, lalu menghapus HAP pengujian tersebut setelah selesai agar aplikasi yang terpasang tetap tersedia.

Untuk mengompilasi host ArkTS dari templat dan menggunakan `id` aplikasi sebagai nama bundel, taruh `hvigorw` di `PATH` dan tetapkan `OHOS_BASE_SDK_HOME` ke OpenHarmony SDK dengan API 26 (`26.0.0`), yaitu versi SDK kompilasi dan target templat. `build.harmonyos_bundles` memilih `auto` (bawaan), `exact` (yang memerlukan SDK), atau `padded` (yang mengisi `id` hingga panjang tetap host yang dikomit dan tidak memerlukan SDK). Pengujian target menggunakan pengaturan yang sama dan mencetak host mana yang dipaketkan. `harmonyos.permissions` mencantumkan nama `ohos.permission` yang diminta aplikasi, seperti `MICROPHONE` dan `CAMERA`, dan `widget.title` adalah yang ditampilkan kartu layar berandanya.

HarmonyOS masih berupa pratinjau. Emulator dapat memasang HAP tanpa tanda tangan. [Catatan arsitektur](https://github.com/nsgo-dev/nsgo/blob/main/docs/architecture/harmonyos.md) mencantumkan fitur ArkUI yang digambar oleh pratinjau ini.

## HAP bertanda tangan

Tetapkan `harmonyos.signing` untuk menandatangani HAP dengan materi AppGallery Connect Anda. Pemasangan langsung di ponsel Huawei memerlukan sertifikat debug dan profil untuk perangkat tersebut. Gunakan materi rilis untuk distribusi. [Panduan penandatanganan Huawei](https://developer.huawei.com/consumer/en/doc/harmonyos-guides-V2/command-line-building-app-hap-hvigor-0000001553061909-V2/)

```yaml
harmonyos:
  signing:
    keystore: signing/app.p12
    key_alias: app
    certificate: signing/app.cer
    profile: signing/app.p7b
```

Jalur bersifat relatif terhadap `nsgo.yaml`. Tetapkan `NSGO_HARMONY_KEYSTORE_PASSWORD` dan `NSGO_HARMONY_KEY_PASSWORD` di variabel lingkungan. Penandatanganan menggunakan `hap-sign-tool.jar` milik SDK serta Java dari `JAVA_HOME` atau `PATH`. Build mempertahankan `id` persis aplikasi agar cocok dengan profil, sehingga penandatanganan memerlukan SDK dan `hvigorw` bahkan dalam mode `auto`. `go tool nsgo doctor`, yang dijalankan di direktori aplikasi, memeriksa konfigurasi penandatanganan dan nama bundel profil tanpa kata sandi. `build -run` memberikan HAP yang telah ditandatangani ke `hdc`.
