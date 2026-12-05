---
title: Penandatanganan dan notarisasi
description: Tandatangani paket untuk setiap platform, tandatangani unduhan Windows, dan notarisasi aplikasi Mac.
group: Build dan rilis
order: 84
---

## Penandatanganan

Sebutkan file penandatanganan Anda di `nsgo.yaml`:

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

- Kata sandi berasal dari lingkungan: `NSGO_KEYSTORE_PASSWORD`, `NSGO_KEY_PASSWORD`, dan `NSGO_CERTIFICATE_PASSWORD`.
- `-team` menandatangani build iPhone; `-profile`, `-macos-profile`, dan flag `-…-profile` lainnya menimpa profil.
- Aplikasi Apple Watch di-build sebagai IPA khusus jam; beri aplikasi jam profilnya sendiri dengan `sign.watch_profile`, atau gunakan profil wildcard.

## Menandatangani paket Windows

`sign.certificate`, sebuah `.pfx`, menandatangani executable, pustakanya, installer, dan MSIX. Penandatanganan berjalan dalam Go, jadi Mac bisa menandatangani build Windows tanpa Windows SDK:

```yaml
sign:
  certificate: assets/codesign.pfx
  timestamp_url: http://timestamp.digicert.com  # the RFC 3161 server that timestamps them
```

Sertifikat di token perangkat keras atau layanan cloud menandatangani lewat perintah Anda sendiri, dengan `%1` sebagai file-nya:

```yaml
sign:
  sign_command: "signtool sign /fd sha256 /tr http://timestamp.digicert.com /td sha256 /a %1"
```

Penandatanganan membuktikan penerbit; [reputasi SmartScreen](https://learn.microsoft.com/windows/apps/package-and-deploy/smartscreen-reputation) terbentuk terpisah.

## Notarisasi

Aplikasi Mac ternotarisasi terbuka tanpa peringatan Gatekeeper. Simpan kredensial Anda sekali:

```sh
xcrun notarytool store-credentials hello --apple-id you@example.com --team-id ABCDE12345
```

Lalu tandatangani dengan Developer ID dan sebutkan kredensialnya:

```yaml
sign:
  identity: "Developer ID Application: Example Inc (ABCDE12345)"
  notarize: hello   # the keychain profile above; or -notarize hello
```

`build` menandatangani dengan hardened runtime, mengirim disk image, menunggu beberapa menit, dan menempelkan tiket. Di CI, atur `NSGO_NOTARY_KEY`, `NSGO_NOTARY_KEY_ID`, dan `NSGO_NOTARY_ISSUER` dari kunci API App Store Connect sebagai gantinya. Deskripsi penggunaan di `apple.info`, seperti milik mikrofon, menambahkan entitlement yang dibutuhkan hardened runtime.
