---
title: Подпись и нотаризация
description: Подписывайте пакеты для каждой платформы, подписывайте загрузки для Windows и нотаризуйте приложения Mac.
group: Сборка и выпуск
order: 84
---

## Подпись

Укажите файлы подписи в `nsgo.yaml`:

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

- Пароли берутся из окружения: `NSGO_KEYSTORE_PASSWORD`, `NSGO_KEY_PASSWORD` и `NSGO_CERTIFICATE_PASSWORD`.
- `-team` подписывает сборку для iPhone; `-profile`, `-macos-profile` и другие флаги `-…-profile` переопределяют профили.
- Приложение Apple Watch собирается как IPA только для часов; дайте приложению часов свой профиль через `sign.watch_profile` или используйте wildcard-профиль.

## Подпись пакетов Windows

`sign.certificate`, файл `.pfx`, подписывает исполняемый файл, его библиотеки, установщик и MSIX. Подпись выполняется на Go, поэтому Mac подписывает сборки Windows без Windows SDK:

```yaml
sign:
  certificate: assets/codesign.pfx
  timestamp_url: http://timestamp.digicert.com  # the RFC 3161 server that timestamps them
```

Сертификат на аппаратном токене или в облачном сервисе подписывает через вашу собственную команду, где `%1` — файл:

```yaml
sign:
  sign_command: "signtool sign /fd sha256 /tr http://timestamp.digicert.com /td sha256 /a %1"
```

Подпись подтверждает издателя; [репутация SmartScreen](https://learn.microsoft.com/windows/apps/package-and-deploy/smartscreen-reputation) нарабатывается отдельно.

## Нотаризация

Нотаризованные приложения Mac открываются без предупреждения Gatekeeper. Сохраните учётные данные один раз:

```sh
xcrun notarytool store-credentials hello --apple-id you@example.com --team-id ABCDE12345
```

Затем подписывайте с Developer ID и укажите их:

```yaml
sign:
  identity: "Developer ID Application: Example Inc (ABCDE12345)"
  notarize: hello   # the keychain profile above; or -notarize hello
```

`build` подписывает с усиленной средой выполнения, отправляет образ диска, ждёт несколько минут и прикрепляет тикет. В CI вместо этого задайте `NSGO_NOTARY_KEY`, `NSGO_NOTARY_KEY_ID` и `NSGO_NOTARY_ISSUER` из ключа API App Store Connect. Описания использования в `apple.info`, например для микрофона, добавляют entitlements, нужные усиленной среде.
