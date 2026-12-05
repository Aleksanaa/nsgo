---
title: HarmonyOS
description: Build aplikasi Go untuk HarmonyOS dan tandatangani HAP-nya.
group: Build dan rilis
order: 91
---

Eksperimental. Aplikasi berjalan sebagai WebAssembly dan ArkUI menggambar view-nya, sehingga teks, kolom, dan gulir adalah milik sistem.

## Menjalankan

```sh
nsgo build -target harmonyos -run
```

Perintah ini menulis `.hap` ke `dist/releases` dan, dengan `hdc` di `PATH`, memasang dan menjalankannya di perangkat atau emulator yang terhubung. `nsgo test -target harmonyos` menjalankan tes di emulator.

- Untuk memakai `id` aplikasi sebagai nama bundle, taruh `hvigorw` di `PATH` dan arahkan `OHOS_BASE_SDK_HOME` ke SDK OpenHarmony API 26. Tanpanya, `build.harmonyos_bundles` melengkapi id, tanpa SDK.
- `harmonyos.permissions` mendaftar apa yang diminta aplikasi, seperti `MICROPHONE`.
- [Catatan arsitektur](https://github.com/nsgo-dev/nsgo/blob/main/docs/architecture/harmonyos.md) mendaftar apa yang digambar ArkUI.

## HAP bertanda tangan

Emulator memasang HAP tanpa tanda tangan; ponsel membutuhkannya ditandatangani dengan materi dari AppGallery Connect ([panduan Huawei](https://developer.huawei.com/consumer/en/doc/harmonyos-guides-V2/command-line-building-app-hap-hvigor-0000001553061909-V2/)):

```yaml
harmonyos:
  signing:
    keystore: signing/app.p12
    key_alias: app
    certificate: signing/app.cer
    profile: signing/app.p7b
```

Atur `NSGO_HARMONY_KEYSTORE_PASSWORD` dan `NSGO_HARMONY_KEY_PASSWORD`. Penandatanganan butuh SDK, `hvigorw`, dan Java. `nsgo doctor` memeriksa penyiapannya.
