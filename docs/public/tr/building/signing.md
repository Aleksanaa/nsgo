---
title: İmzalama ve noter onayı
description: Her platform için paketleri imzalayın, Windows indirmelerini imzalayın ve Mac uygulamalarını noter onayından geçirin.
group: Derleme ve yayınlama
order: 84
---

## İmzalama

İmzalama dosyalarınızı `nsgo.yaml`'da adlandırın:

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

- Parolalar ortamdan gelir: `NSGO_KEYSTORE_PASSWORD`, `NSGO_KEY_PASSWORD` ve `NSGO_CERTIFICATE_PASSWORD`.
- `-team` bir iPhone derlemesini imzalar; `-profile`, `-macos-profile` ve diğer `-…-profile` bayrakları profillerin yerine geçer.
- Bir Apple Watch uygulaması yalnızca saat için bir IPA olarak derlenir; saat uygulamasına `sign.watch_profile` ile kendi profilini verin veya joker karakterli bir profil kullanın.

## Windows paketlerini imzalamak

Bir `.pfx` olan `sign.certificate`, yürütülebilir dosyayı, kitaplıklarını, yükleyiciyi ve MSIX'i imzalar. İmzalama Go ile çalışır, bu yüzden bir Mac Windows derlemelerini Windows SDK olmadan imzalar:

```yaml
sign:
  certificate: assets/codesign.pfx
  timestamp_url: http://timestamp.digicert.com  # the RFC 3161 server that timestamps them
```

Donanım belirtecindeki veya bulut hizmetindeki bir sertifika, `%1`'in dosya olduğu kendi komutunuzla imzalar:

```yaml
sign:
  sign_command: "signtool sign /fd sha256 /tr http://timestamp.digicert.com /td sha256 /a %1"
```

İmzalama yayıncıyı kanıtlar; [SmartScreen itibarı](https://learn.microsoft.com/windows/apps/package-and-deploy/smartscreen-reputation) ayrıca oluşur.

## Noter onayı

Noter onaylı Mac uygulamaları Gatekeeper uyarısı olmadan açılır. Kimlik bilgilerinizi bir kez kaydedin:

```sh
xcrun notarytool store-credentials hello --apple-id you@example.com --team-id ABCDE12345
```

Ardından bir Developer ID ile imzalayın ve onları adlandırın:

```yaml
sign:
  identity: "Developer ID Application: Example Inc (ABCDE12345)"
  notarize: hello   # the keychain profile above; or -notarize hello
```

`build`, güçlendirilmiş çalışma zamanıyla imzalar, disk görüntüsünü gönderir, birkaç dakika bekler ve bileti iliştirir. CI'da bunun yerine bir App Store Connect API anahtarından `NSGO_NOTARY_KEY`, `NSGO_NOTARY_KEY_ID` ve `NSGO_NOTARY_ISSUER` ayarlayın. Mikrofonunki gibi `apple.info` içindeki kullanım açıklamaları, güçlendirilmiş çalışma zamanının gerektirdiği yetkileri ekler.
