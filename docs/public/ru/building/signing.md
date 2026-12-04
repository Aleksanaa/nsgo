---
title: Подпись и нотаризация
description: Подпись пакетов для каждой платформы, подпись загрузок Windows с Authenticode и нотаризация приложений для Mac.
group: Сборка и выпуск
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

Пароли хранилища ключей передаются через `NSGO_KEYSTORE_PASSWORD` и `NSGO_KEY_PASSWORD`. Флаг `-team` подписывает пакет для iPhone. Флаги `-profile`, `-widgets-profile`, `-share-profile`, `-clip-profile` и `-macos-profile` переопределяют из командной строки профили подготовки для приложения, расширения виджетов, расширения Share, App Clip и Mac App Store. Флаг `-installer` переопределяет удостоверение Mac Installer Distribution.

## Подпись пакетов Windows

Authenticode подтверждает издателя загружаемого файла Windows; [SmartScreen проверяет его репутацию отдельно](https://learn.microsoft.com/windows/apps/package-and-deploy/smartscreen-reputation). Файл `.pfx`, указанный в `sign.certificate`, подписывает исполняемый файл, консольный компаньон, программы и библиотеки из ресурсов приложения, установщик вместе с деинсталлятором, а также MSIX, собранный для канала Store; пароль к нему берётся из `NSGO_CERTIFICATE_PASSWORD`. Подписи формируются средствами самого Go так же, как это делает `signtool`, поэтому Mac подписывает их без Windows SDK:

```yaml
sign:
  certificate: assets/codesign.pfx
  timestamp_url: http://timestamp.digicert.com  # the RFC 3161 server that timestamps them
```

`sign.timestamp_url` по умолчанию использует сервер DigiCert, а значение `none` оставляет подписи без метки времени, из-за чего они теряют силу по истечении срока действия сертификата. Если сертификат находится на аппаратном токене или в облачном сервисе, подписание выполняется вашей собственной командой, где `%1` обозначает подписываемый файл, и запускаемой для каждого из перечисленных выше файлов:

```yaml
sign:
  sign_command: "signtool sign /fd sha256 /tr http://timestamp.digicert.com /td sha256 /a %1"
```

Команда `build` останавливается с ошибкой, если команда подписи завершилась успешно, но оставила исполняемый файл приложения, консольный компаньон, ресурс PE или установщик без встроенной подписи Authenticode.

Деинсталлятор внутри установщика подписывается перед встраиванием тем же `sign.certificate` или `sign.sign_command`, что и приложение и установщик. Флаги `-certificate`, `-sign-command` и `-timestamp-url` задают эти параметры из командной строки.

## Нотаризация

Приложения, скачанные на Mac, открываются без предупреждения Gatekeeper после прохождения нотаризации в Apple. Подписывайте их сертификатом Developer ID и укажите профиль учётных данных, сохранённый `notarytool` в связке ключей:

```sh
xcrun notarytool store-credentials hello --apple-id you@example.com --team-id ABCDE12345
```

```yaml
sign:
  identity: "Developer ID Application: Example Inc (ABCDE12345)"
  notarize: hello   # the keychain profile above; or -notarize hello
```

После этого `build` подписывает приложение с `hardened runtime`, отправляет образ диска, ожидает вердикт Apple (несколько минут) и прикрепляет квитанцию (staple) к образу и приложению; при отказе выводится журнал Apple. В CI вместо профиля связки ключей используются переменные `NSGO_NOTARY_KEY`, `NSGO_NOTARY_KEY_ID` и `NSGO_NOTARY_ISSUER` — файл `.p8`, ID ключа и ID издателя API App Store Connect. Усиленная защита среды выполнения запрещает доступ к микрофону, камере, календарям и геолокации, если приложение явно не запрашивает эти права — `build` добавляет их автоматически, когда в `apple.info` присутствуют `NSMicrophoneUsageDescription`, `NSCameraUsageDescription`, описание использования календарей или напоминаний либо описание использования геолокации.
