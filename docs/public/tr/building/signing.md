---
title: İmzalama ve noter onayı
description: Her platformun paketlerini imzalayın, Windows indirmelerini Authenticode ile imzalayın ve Mac uygulamalarını noter onayından geçirin.
group: Derleme ve yayınlama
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

Anahtar deposunun parolaları `NSGO_KEYSTORE_PASSWORD` ve `NSGO_KEY_PASSWORD` değişkenlerinden gelir. `-team` iPhone paketini imzalar. `-profile`, `-widgets-profile`, `-share-profile`, `-clip-profile` ve `-macos-profile` komut satırından uygulamanın, araç takımı uzantısının, paylaşım uzantısının, App Clip'in ve Mac App Store'un sağlama profillerini değiştirir. `-installer` Mac Installer Distribution kimliğini değiştirir.

## Windows paketlerini imzalama

Authenticode bir Windows indirmesinin yayıncısını tanımlar; [SmartScreen itibarını ayrı olarak denetler](https://learn.microsoft.com/windows/apps/package-and-deploy/smartscreen-reputation). Bir `.pfx` olan `sign.certificate` yürütülebilir dosyayı, komut eşlikçisini, uygulamanın kaynaklarının getirdiği programları ve kütüphaneleri, kaldırıcısıyla birlikte yükleyiciyi ve Store kanalı için derlenen MSIX'i imzalar; parolası `NSGO_CERTIFICATE_PASSWORD`'dan gelir. İmzalar Go içinde, tıpkı `signtool`'un yaptığı gibi oluşturulur; böylece bir Mac bunları Windows SDK olmadan imzalar:

```yaml
sign:
  certificate: assets/codesign.pfx
  timestamp_url: http://timestamp.digicert.com  # the RFC 3161 server that timestamps them
```

`sign.timestamp_url` varsayılan olarak DigiCert'inkini kullanır ve `none` imzaları zaman damgasız bırakır, bu durumda sertifikanın süresi dolduğunda imzalar geçerliliğini yitirir. Bir donanım belirtecindeki veya bir bulut hizmetindeki sertifika bunun yerine `%1`'in imzalanacak dosya olduğu ve derlemenin yukarıdaki her dosya için çalıştırdığı kendi komutuyla imzalar:

```yaml
sign:
  sign_command: "signtool sign /fd sha256 /tr http://timestamp.digicert.com /td sha256 /a %1"
```

Komut başarılı olur ancak uygulama yürütülebilir dosyasını, komut eşlikçisini, bir PE kaynağını veya kurulum yürütülebilir dosyasını gömülü bir Authenticode imzası olmadan bırakırsa `build` durur.

Yükleyici içindeki kaldırıcı, gömülmeden önce uygulama ve kurulum programıyla aynı `sign.certificate` veya `sign.sign_command` ile imzalanır. `-certificate`, `-sign-command` ve `-timestamp-url` bunları komut satırından ayarlar.

## Noter onayı

Bir Mac'te indirilen uygulamalar, Apple onları noter onayından geçirdikten sonra Gatekeeper uyarısı olmadan açılır. Bir Developer ID ile imzalayın ve notarytool'un anahtar zincirinizde tuttuğu kimlik bilgilerini adlandırın:

```sh
xcrun notarytool store-credentials hello --apple-id you@example.com --team-id ABCDE12345
```

```yaml
sign:
  identity: "Developer ID Application: Example Inc (ABCDE12345)"
  notarize: hello   # the keychain profile above; or -notarize hello
```

`build` ardından güçlendirilmiş çalışma zamanıyla imzalar, disk görüntüsünü gönderir, birkaç dakika Apple'ın kararını bekler ve bileti görüntüye ve uygulamaya zımbalar (staple); bir ret Apple'ın günlüğünü yazdırır. CI'da bir App Store Connect API anahtarının `.p8` dosyası, kimliği ve vereni olan `NSGO_NOTARY_KEY`, `NSGO_NOTARY_KEY_ID` ve `NSGO_NOTARY_ISSUER` profilin yerini alır. Güçlendirilmiş çalışma zamanı uygulama hak talebinde bulunmadığı sürece mikrofonu, kamerayı, takvimleri ve konumu reddeder; `apple.info` içinde `NSMicrophoneUsageDescription`, `NSCameraUsageDescription`, bir takvim veya anımsatıcı kullanım açıklaması ya da bir konum kullanım açıklaması bulunduğunda `build` bunları talep eder.
