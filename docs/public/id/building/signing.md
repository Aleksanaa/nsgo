---
title: Penandatanganan dan notarisasi
description: Tandatangani paket untuk setiap platform, tandatangani unduhan Windows dengan Authenticode, dan notarisasi aplikasi Mac.
group: Build dan rilis
order: 34
---

```yaml
sign:
  identity: "Apple Development: you@example.com (ABCDE12345)"  # signs the macOS app, else ad hoc
  profile: assets/AppStore.mobileprovision  # signs the IPA
  keystore: assets/release.p12              # signs APKs, with key_alias
  certificate: assets/codesign.pfx          # signs the Windows app and its installer
  # widgets_profile: assets/Widgets.mobileprovision  # the iOS extension's profile; use a macOS profile for a Mac App Store build
  # share_profile: assets/Share.mobileprovision      # signs the IPA's share extension
  # clip_profile: assets/Clip.mobileprovision        # signs the IPA's App Clip
```

Kata sandi keystore berasal dari `NSGO_KEYSTORE_PASSWORD` dan `NSGO_KEY_PASSWORD`. `-team` menandatangani paket iPhone. `-profile`, `-widgets-profile`, `-share-profile`, `-clip-profile`, dan `-macos-profile` mengganti profil provisi aplikasi, ekstensi widget, ekstensi berbagi, App Clip, dan Mac App Store dari baris perintah. `-installer` mengganti identitas Mac Installer Distribution.

## Menandatangani paket Windows

Authenticode mengidentifikasi penerbit unduhan Windows; [SmartScreen memeriksa reputasinya secara terpisah](https://learn.microsoft.com/windows/apps/package-and-deploy/smartscreen-reputation). `sign.certificate`, sebuah `.pfx`, menandatangani berkas eksekusi, pendamping perintah, program serta pustaka yang dibawa sumber daya aplikasi, penginstal beserta uninstaller-nya, dan MSIX yang dibangun untuk saluran Store; kata sandinya berasal dari `NSGO_CERTIFICATE_PASSWORD`. Tanda tangan dibuat dalam Go, sebagaimana `signtool` membuatnya, sehingga Mac menandatanganinya tanpa Windows SDK:

```yaml
sign:
  certificate: assets/codesign.pfx
  timestamp_url: http://timestamp.digicert.com  # the RFC 3161 server that timestamps them
```

`sign.timestamp_url` secara bawaan menunjuk ke server DigiCert, dan `none` membiarkan tanda tangan tanpa cap waktu, sehingga tanda tangan kedaluwarsa saat sertifikat berakhir. Sertifikat pada token perangkat keras atau di layanan cloud menandatangani melalui perintahnya sendiri sebagai gantinya, di mana `%1` adalah file yang akan ditandatangani dan yang dijalankan build untuk setiap file di atas:

```yaml
sign:
  sign_command: "signtool sign /fd sha256 /tr http://timestamp.digicert.com /td sha256 /a %1"
```

`build` berhenti jika perintah berhasil tetapi meninggalkan berkas eksekusi aplikasi, pendamping perintah, sumber daya PE, atau berkas eksekusi setup tanpa tanda tangan Authenticode yang tersemat.

Uninstaller di dalam penginstal ditandatangani sebelum disematkan, dengan `sign.certificate` atau `sign.sign_command` yang sama seperti aplikasi dan setup. `-certificate`, `-sign-command`, dan `-timestamp-url` mengaturnya dari baris perintah.

## Notarisasi

Aplikasi yang diunduh di Mac terbuka tanpa peringatan Gatekeeper setelah Apple melakukan notarisasi padanya. Tandatangani dengan Developer ID dan sebutkan kredensial yang disimpan `notarytool` di keychain Anda:

```sh
xcrun notarytool store-credentials hello --apple-id you@example.com --team-id ABCDE12345
```

```yaml
sign:
  identity: "Developer ID Application: Example Inc (ABCDE12345)"
  notarize: hello   # the keychain profile above; or -notarize hello
```

`build` kemudian menandatangani dengan hardened runtime, mengirimkan disk image, menunggu keputusan Apple selama beberapa menit, dan menempelkan (*staple*) tiket ke image serta aplikasi; penolakan akan mencetak log Apple. Di CI, `NSGO_NOTARY_KEY`, `NSGO_NOTARY_KEY_ID`, dan `NSGO_NOTARY_ISSUER`—file `.p8`, ID, dan penerbit kunci API App Store Connect—menggantikan profil tersebut. Hardened runtime menolak mikrofon, kamera, kalender, dan lokasi kecuali aplikasi mengklaimnya, yang dilakukan `build` ketika `apple.info` memiliki `NSMicrophoneUsageDescription`, `NSCameraUsageDescription`, deskripsi penggunaan kalender atau pengingat, atau deskripsi penggunaan lokasi.
