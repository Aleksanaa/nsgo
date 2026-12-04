---
title: Магазины приложений
description: Сборка пакетов для магазинов, публикация в Google Play и App Store Connect, описания в магазинах, наборы ресурсов и депо Steam.
group: Сборка и выпуск
order: 35
---

Флаг `-channel store` или параметр `updates.channel: store` собирает настольные и Android-приложения для соответствующих магазинов, которые сами занимаются обновлениями, вместо создания установщиков и установочных скриптов:

| Платформа | Пакет для магазина |
| --- | --- |
| macOS | `<name>-<version>-macos-<arch>.pkg` для Mac App Store: приложение в App Sandbox, подписанное удостоверением профиля подготовки (`provisioning profile`) и упакованное с удостоверением установщика вашей команды |
| Windows | `<name>-<version>-windows-<arch>.msix` для Microsoft Store, который сам подписывает пакет при публикации |
| Linux | Устанавливаемый `<name>-<version>-linux-<arch>.flatpak`, а также `.tar.gz` с AppStream и `flatpak/<id>.yml` для Flathub или `flatpak-builder` на базе среды выполнения GNOME |
| Android | `<name>-<version>-android-<arch>.aab` — App Bundle для Google Play, подписанный ключом загрузки `sign.keystore` |

MSIX считывает отображаемое имя для каждого языка из `appName` в каталогах локализации, с откатом к исходному языку. Логотипы для меню «Пуск», панели задач и Store включают варианты 100%, 125%, 150%, 200% и 400%. Инструмент формирует их индекс ресурсов прямо на macOS — Windows SDK не требуется.

В канале `store` флаг `-target macos` выбирает обе архитектуры macOS и создаёт один `<name>-<version>-macos-universal.pkg`, как и `-target macos_universal`. Выберите `-target android_arm64,android_x64`, чтобы получить один `<name>-<version>-android-universal.aab`, содержащий `arm64-v8a` и `x86_64`. Для среза `x86_64` требуется Android NDK.

```yaml
macos:
  category: public.app-category.productivity  # LSApplicationCategoryType, which the Mac App Store requires
  # entitlements: { com.apple.security.files.downloads.read-write: true }  # beyond the network, the files the user picks and what apple.info explains
windows:
  store:                               # as Partner Center's Product identity lists them
    identity: 12345Example.Hello
    publisher: CN=00000000-0000-0000-0000-000000000000
    publisher_name: Example
  # device_capabilities: [microphone, webcam]  # the devices the app uses, which Windows asks the user for
linux:
  summary: Says hello                  # one line for software centers
  license: MIT                         # an SPDX expression; LicenseRef-proprietary by default
  # flatpak_runtime: "51"              # GNOME's runtime version
android:
  target_sdk: 36                       # the targetSdkVersion Google Play requires
sign:
  macos_profile: assets/MacAppStore.provisionprofile  # the Mac App Store's profile
  # installer: "3rd Party Mac Developer Installer: Example (ABCDE12345)"  # by default the keychain's of the profile's team
```

Среда выполнения ориентируется на API 36, если `android.target_sdk` не задан. Сборка Android App Bundle завершается ошибкой при значении ниже API 36, который [требует Google Play](https://support.google.com/googleplay/android-developer/answer/11926878) для новых мобильных приложений и обновлений начиная с 31 августа 2026 года. Сборка отдельного APK выводит предупреждение и продолжается.

Задайте `sign.macos_profile`, чтобы подписать пакет Mac для загрузки. Без виджетов неподписанный пакет всё равно запускается в песочнице, что позволяет проверить доступ к контейнеру приложения, сети и файлам, выбираемым пользователем. Сборка для магазина с виджетами требует как `sign.macos_profile` для `<id>`, так и профиль macOS `sign.widgets_profile` для `<id>.widgets`, выданные одной командой и предоставляющие `apple.app_group` (по умолчанию `group.<id>`). Оба бандла используют этот общий контейнер; исключение для домашнего каталога не добавляется. `-installers=false` сохраняет песочницу и подписи профиля, пропуская `.pkg` и удостоверение установщика. Загрузите `.msix` в Partner Center, а `.aab` — в Play Console. Отправьте `flatpak/<id>.yml` в Flathub после того, как в релизе будут размещены перечисленные там архивы. `flatpak-builder` также собирает его локально. Установите пакет командой `flatpak install --user ./<name>-<version>-linux-<arch>.flatpak`; соответствующая среда выполнения GNOME должна быть установлена или доступна в настроенном удалённом репозитории. Сборки формируют пакет на Go без набора инструментов Linux. При отсутствии графики пакеты для магазинов используют прозрачный значок и категорию `Utility`, если не задан `linux.categories`. Для установки вне Microsoft Store укажите [`sign.certificate`](signing.md#подпись-пакетов-windows), чтобы подписать MSIX; субъект сертификата должен совпадать с `windows.store.publisher`, а принимающая машина должна доверять этому сертификату. Без настроек подписи загруженный пакет подписывает сам Store.

## Публикация в Google Play

Включите Google Play Developer API и выдайте сервисному аккаунту права на выпуск приложения в нужный канал (трек). Задайте переменной `NSGO_PLAY_SERVICE_ACCOUNT` JSON-ключ аккаунта или путь к файлу ключа. [Настройка Google Play API](https://developers.google.com/android-publisher/getting_started)

```sh
go tool nsgo build -target android -channel store
go tool nsgo publish -target android -track internal
```

Команда находит App Bundle для версии проекта в `build.output/releases`. При наличии нескольких сборок передайте путь к нужному `.aab` после флагов. Используйте `internal`, `production` или идентификатор трека закрытого тестирования. Команда считывает идентификатор пакета и код версии из бандла, требует, чтобы код был выше всех сборок на данном треке, затем загружает бандл и публикует релиз.

## Страницы в магазинах приложений

Метаданные для магазинов (заголовки, подзаголовки, описания, ключевые слова, заметки к выпуску, URL, скриншоты и превью) хранятся в репозитории в виде обычных текстовых файлов YAML и Markdown в каталоге `store/` (или `store.dir` в `nsgo.yaml`):

```text
store/
  listing.yaml              # version: 1, default_locale, app_store and google_play settings
  en-US/
    listing.yaml            # version: 1, title, subtitle, short_description, keywords, URLs, media
    description.md          # full description (optional file in place of YAML description)
    release_notes.md        # what's new (optional file in place of YAML release_notes)
    promotional_text.md     # App Store promotional text (optional file)
    screenshots/
  zh-Hans/
    listing.yaml
    description.md
    release_notes.md
    screenshots/
```

Оба файла `listing.yaml` требуют `version: 1` и отклоняют неизвестные ключи. Канонические каталоги локалей, такие как `zh-Hans`, автоматически сопоставляются с кодами каждого магазина (`zh-Hans` в App Store Connect, `zh-CN` в Google Play), если не переопределены для конкретного магазина через `app_store.locale` или `google_play.locale`.

```sh
go tool nsgo publish -store all -dry-run                  # validate lengths, locales and media without uploading
go tool nsgo publish -store appstore,play                 # validate and upload to App Store Connect and Google Play
go tool nsgo publish -store play -track production        # also update release notes on the named Play track
```

Проверка выполняется до чтения учётных данных и любых HTTP-запросов: проверяются обязательные поля, коды локалей, схемы URL, медиафайлы и их количество (до 10 скриншотов и 3 превью на каждый тип экрана App Store; до 8 скриншотов на каждый тип изображений Google Play), а также ограничения на длину строк (App Store: заголовок 30, подзаголовок 30, ключевые слова 100, рекламный текст 170, описание 4000, заметки к выпуску 4000; Google Play: заголовок 30, краткое описание 80, описание 4000, заметки к выпуску 500).

Учётные данные для загрузки берутся только из переменных окружения: `NSGO_APP_STORE_KEY`, `NSGO_APP_STORE_KEY_ID` и `NSGO_APP_STORE_ISSUER` (с откатом к ключу нотаризации `NSGO_NOTARY_KEY`, `NSGO_NOTARY_KEY_ID` и `NSGO_NOTARY_ISSUER`) для App Store Connect и `NSGO_PLAY_SERVICE_ACCOUNT` (путь к JSON-файлу сервисного аккаунта или сам текст JSON) для Google Play.

### Соответствие требованиям магазинов

Используйте `nsgo.yaml` для отслеживания статуса каждой анкеты выпуска.

```yaml
compliance:
  app_store: { age_rating: false }
  google_play: { data_safety: false }
  steam: { content_survey: false }
```

После заполнения анкеты установите соответствующую запись в `true`. Соответствующая сборка `-channel store` или `-channel steam` напомнит о пунктах со значением `false`. Записи, которые вы не отслеживаете в YAML, можно опустить.

- Заполните [анкету возрастного рейтинга](https://developer.apple.com/help/app-store-connect/manage-app-information/set-an-app-age-rating) и [сведения о конфиденциальности приложения](https://developer.apple.com/help/app-store-connect/manage-app-information/manage-app-privacy) в App Store Connect.
- Для [анкеты по шифрованию](https://developer.apple.com/help/app-store-connect/manage-app-information/determine-and-upload-app-encryption-documentation) от Apple задайте в `apple.info.ITSAppUsesNonExemptEncryption` ответ вашего приложения в виде булева значения YAML. Если Apple выдала код одобрения, запишите его в `apple.info.ITSEncryptionExportComplianceCode` в виде строки. Можно пропустить эти ключи и ответить на вопросы при загрузке. Сборки для магазина Apple проверяют типы этих ключей и структуру манифеста конфиденциальности бандла.
- Заполните раздел [Безопасность данных](https://support.google.com/googleplay/android-developer/answer/10787469) в Play Console. Приложения, распространяемые исключительно на треке внутреннего тестирования, освобождаются от этого требования.
- Заполните [анкету о содержимом](https://partner.steamgames.com/doc/gettingstarted/contentsurvey) в Steamworks перед отправкой игры на проверку.

## App Store Connect

Создайте приложение в App Store Connect и подпишите IPA для устройства iOS профилем распространения App Store либо PKG для магазина macOS удостоверением установщика вашей команды. На Mac с Xcode задайте `NSGO_APP_STORE_KEY` (путь к файлу `.p8` ключа команды App Store Connect или его текст), `NSGO_APP_STORE_KEY_ID` (ID ключа) и `NSGO_APP_STORE_ISSUER` (ID издателя); без них используется ключ нотаризации (`NSGO_NOTARY_KEY`, `NSGO_NOTARY_KEY_ID`, `NSGO_NOTARY_ISSUER`), как и для страниц в магазинах. Выдайте этому ключу доступ к приложению и право на загрузку сборок.

```sh
go tool nsgo publish ios path/to/Hello.ipa
go tool nsgo publish macos path/to/Hello.pkg
```

Перед загрузкой инструмент проверяет номер сборки бандла, а затем сообщает результат обработки Apple для TestFlight. Для следующей загрузки увеличивайте `build_number`. На macOS номера сборок монотонно растут между всеми версиями приложения, тогда как на iOS нумерацию можно начинать заново для новой версии. Отправку обработанной сборки на проверку App Review выполняйте отдельно в App Store Connect. [Руководство Apple по распространению](https://developer.apple.com/documentation/xcode/preparing-your-app-for-distribution)

На macOS и iOS краевые эффекты области прокрутки (`Scroll.EdgeEffects`), размытие фона на macOS без `IOS.BackdropMaterial` и цветовые фильтры фона (самостоятельно или поверх размытия без `IOS.BackdropMaterial`) отрисовываются с использованием приватных классов Core Animation `CABackdropLayer` и `CAFilter` — так же, как собственные материалы и краевые эффекты AppKit и UIKit, поскольку публичного API для размытия по радиусу, переменного размытия по площади или цветовой матрицы фона не существует. Проверка App Store может отклонять приложения, использующие приватные API: NSGo вызывает их только для областей прокрутки с краевыми полосами и указанных фоновых фильтров, однако их имена присутствуют в каждой сборке macOS и iOS.

Каждый бандл Apple, создаваемый командой `build` — приложение, расширение виджетов, App Clip, приложение Apple Watch, а также динамический фреймворк `-dynamic` `-embed` — содержит манифест конфиденциальности `PrivacyInfo.xcprivacy` с объявлением API, требующих указания причины использования в NSGo и среде выполнения Go: user defaults (`CA92.1`), временные метки файлов (`C617.1`) и время загрузки системы (`35F9.1`). Поле `apple.privacy` добавляет собственные записи приложения: `accessed_apis`, причины для каждой категории, `tracking`, `tracking_domains` и `collected_data` — записи `NSPrivacyCollectedDataTypes` в терминологии Apple; файл `PrivacyInfo.xcprivacy` в `resources/` объединяется с ними, а не заменяется.

Файл `Info.plist` каждого бандла iOS, tvOS и watchOS, собираемого командой `build` для реальных устройств — приложения, его расширения виджетов и App Clip — содержит ключи SDK и Xcode `DT`, проверяемые App Store Connect (считываются из используемого для сборки Xcode), а также `UIRequiredDeviceCapabilities: [arm64]`; бандлы симуляторов опускают их, а ключи, заданные в `apple.info`, сохраняют свои значения. Параметр `apple.multiple_scenes: true` устанавливает `UIApplicationSupportsMultipleScenes` в манифесте сцен приложения iOS (по умолчанию `false`): на iPad пользователь сможет открывать несколько окон приложения, каждое из которых заново отображает главное представление с собственным состоянием и общими для всего приложения сигналами и хранилищем, пока пользователь его не закроет.

## Пакеты ресурсов для магазинов

Объявляйте каталоги крупных ресурсов в `mobile.asset_packs`. Файлы внутри этих каталогов доставляются отдельно от базового Android App Bundle и приложения iOS. Имена пакетов начинаются со строчной буквы и могут содержать строчные буквы, цифры и символы подчёркивания.

```yaml
mobile:
  asset_packs:
    - {name: levels, dir: resources/levels, delivery: install-time}
    - {name: voices, dir: large-assets/voices, delivery: fast-follow}
```

Собирайте пакеты для Android командой `go tool nsgo build -channel store -target android_arm64`. Для тестирования бандла на устройстве используйте `bundletool build-apks --local-testing` и `bundletool install-apks`. NSGo открывает установленные пакеты `install-time`. Модули `fast-follow` включаются для доставки через Play, а чтение этих пакетов через Play Asset Delivery SDK пока находится в разработке.

На iOS команда `go tool nsgo build -target ios` отображает `install-time` на политику `essential` от Apple, а `fast-follow` — на `prefetch`, как при первой установке, так и при обновлениях. Xcode 26 или новее собирает загрузчик Background Assets. Используйте общую группу `apple.app_group` или значение по умолчанию `group.<id>`. Профиль приложения `sign.profile` и профиль расширения `<id>.assetdownloader` `sign.asset_packs_profile` оба должны включать эту группу. Загрузите файлы `.aar` из `dist/releases` вместе с IPA через процесс загрузки пакетов ресурсов в App Store Connect. [Создание управляемых пакетов ресурсов](https://developer.apple.com/documentation/backgroundassets/creating-managed-asset-packs)

Из горутины вызывайте `mobile.AssetPackReady(ctx, "levels")` для проверки готовности и `mobile.OpenAssetPackFile("levels", "intro.map")` для открытия файла относительно объявленного каталога. После использования закройте возвращённый ридер. [Локальное тестирование пакетов ресурсов Apple](https://developer.apple.com/documentation/backgroundassets/testing-asset-packs-locally)

## Депо Steam

```sh
go tool nsgo build -channel steam -target macos_universal,windows_x64,linux_x64
```

Задайте `updates.channel: steam`, чтобы использовать этот канал по умолчанию. Выберите целевые платформы macOS, Windows и Linux. Загрузите каждый каталог `dist/<name>-<version>-<target>` в соответствующее депо Steam, указав в качестве параметра запуска бандл приложения на macOS, исполняемый файл на Windows и Linux arm64 и `steam-launch.sh` на Linux x64. Обновлениями управляет сам Steam. Эти каталоги не содержат установщиков, системы самообновления или `steam_appid.txt`.

Депо для Linux x64 включают GTK 4 и его зависимости для Steam Linux Runtime 3.0 и 4.0. Скрипт запуска использует их только в том случае, если в системе нет GTK 4.14 или новее. Храните `nsgo-gtk/` рядом со скриптом запуска: в его подкаталоге `licenses/` находятся лицензии этих библиотек, исходные коды, из которых они были собраны, и скрипт сборки, что требуется по условиям LGPL для GLib, Pango и GTK. На Linux arm64 требуется наличие GTK 4 в среде выполнения.

Для локального тестирования вне клиента Steam задайте `steam: {app_id: 480}` в `nsgo.yaml`, заменив `480` на ваш Steamworks App ID. Команда `go tool nsgo dev` записывает этот ID в `steam_appid.txt` в своём каталоге нативной сборки и запускает приложение с этим каталогом в качестве рабочего. [Steamworks API](https://partner.steamgames.com/doc/api/steam_api), [SteamPipe](https://partner.steamgames.com/doc/sdk/uploading).
