---
title: Магазины приложений
description: Собирайте пакеты для магазинов, публикуйте в Google Play и App Store Connect, пишите карточки и поставляйте пакеты ресурсов и депо Steam.
group: Сборка и выпуск
order: 85
---

## Пакеты для магазинов

`-channel store` (или `updates.channel: store`) вместо установщиков собирает пакеты для магазинов, которые сами обновляют приложение:

| Цель | Пакет |
| --- | --- |
| macOS | `.pkg` в песочнице для Mac App Store |
| Windows | `.msix` для Microsoft Store, который его подписывает |
| Linux | `.flatpak` и манифест для Flathub |
| Android | App Bundle `.aab` для Google Play, подписанный вашим ключом загрузки |

Каждому магазину нужно немного настроек:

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

- Google Play требует API 36, значение по умолчанию.
- Подпишите пакет Mac через `sign.macos_profile`. С виджетами добавьте `sign.widgets_profile` для macOS с общей `apple.app_group`.
- `-target macos` пишет один универсальный `.pkg`; `-target android_arm64,android_x64` — один универсальный `.aab`.
- Загрузите `.msix` в Partner Center, а `.aab` — в Play Console, или опубликуйте как ниже. Отправьте `flatpak/<id>.yml` во Flathub.

## Публикация в Google Play

Дайте сервисному аккаунту доступ к выпускам в Play Console ([настройка](https://developers.google.com/android-publisher/getting_started)), затем:

```sh
nsgo build -target android -channel store
nsgo publish -target android -track internal
```

- Учётные данные берутся из `NSGO_PLAY_SERVICE_ACCOUNT` — файла ключа или его JSON, иначе из Application Default Credentials Google, например Workload Identity Federation в CI.
- `-track` — это `internal`, `production` или закрытое тестирование.
- `-rollout 0.1` начинает поэтапный выпуск:

```sh
nsgo publish -target android -track production -rollout 0.1 \
  -release-name "1.4" -in-app-update-priority 3
```

Управляйте выпуском позже без повторной загрузки:

```sh
nsgo publish -target android -track production -rollout-action increase -rollout 0.25
nsgo publish -target android -track production -rollout-action halt
nsgo publish -target android -track production -rollout-action resume
nsgo publish -target android -track production -rollout-action complete
```

## Карточки в магазинах

Храните названия, описания, примечания к выпуску и снимки экрана в репозитории, в `store/`:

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

```sh
nsgo publish -store all -dry-run                  # validate lengths, locales and media without uploading
nsgo publish -store appstore,play                 # validate and upload to App Store Connect and Google Play
nsgo publish -store play -track production -version-code 10400
```

`-dry-run` проверяет длины, языки и медиа без загрузки. App Store Connect использует `NSGO_APP_STORE_KEY`, `NSGO_APP_STORE_KEY_ID` и `NSGO_APP_STORE_ISSUER` или ключ нотаризации.

### Соответствие требованиям магазинов

Отслеживайте анкеты каждого магазина; сборка для магазина напоминает о тех, что всё ещё `false`:

```yaml
compliance:
  app_store: { age_rating: false }
  google_play: { data_safety: false }
  steam: { content_survey: false }
```

Заполните ответы Apple о [возрастном рейтинге](https://developer.apple.com/help/app-store-connect/manage-app-information/set-an-app-age-rating), [конфиденциальности](https://developer.apple.com/help/app-store-connect/manage-app-information/manage-app-privacy) и [шифровании](https://developer.apple.com/help/app-store-connect/manage-app-information/determine-and-upload-app-encryption-documentation), раздел Google [«Безопасность данных»](https://support.google.com/googleplay/android-developer/answer/10787469) и [Content Survey](https://partner.steamgames.com/doc/gettingstarted/contentsurvey) Steam. `apple.info.ITSAppUsesNonExemptEncryption` отвечает на вопрос о шифровании в сборке.

## App Store Connect

Подпишите IPA для iOS профилем App Store или `.pkg` для macOS вашей идентичностью установщика, затем загрузите:

```sh
nsgo publish ios path/to/Hello.ipa
nsgo publish macos path/to/Hello.pkg
```

Инструмент проверяет номер сборки и сообщает об обработке для TestFlight. Увеличивайте `build_number` при каждой загрузке. Отправляйте на проверку в App Store Connect.

Полезно знать:

- Каждый бандл Apple несёт манифест конфиденциальности; `apple.privacy` добавляет объявления вашего приложения.
- Эффекты края прокрутки и некоторые размытия подложки используют приватные API Core Animation, как и собственные элементы управления Apple; проверка App Store может возразить.
- `apple.multiple_scenes: true` позволяет пользователям iPad открывать несколько окон приложения.

## Пакеты ресурсов в магазинах

Крупные ресурсы можно загружать отдельно от базового приложения, на Android и iOS:

```yaml
mobile:
  asset_packs:
    - {name: levels, dir: resources/levels, delivery: install-time}
    - {name: voices, dir: large-assets/voices, delivery: fast-follow}
```

- `install-time` приходит вместе с приложением; `fast-follow` — сразу после.
- Читайте их из горутины через `mobile.AssetPackReady` и `mobile.OpenAssetPackFile`.
- iOS нужны Xcode 26, App Group и `sign.asset_packs_profile`; загружайте файлы `.aar` вместе с IPA ([руководство Apple](https://developer.apple.com/documentation/backgroundassets/creating-managed-asset-packs)).

## Депо Steam

```sh
nsgo build -channel steam -target macos_universal,windows_x64,linux_x64
```

Загрузите каждую папку `dist/<name>-<version>-<target>` в её депо. Обновлениями занимается Steam. Депо Linux x64 содержат GTK 4 для Steam Linux Runtime; держите `nsgo-gtk/` рядом с лаунчером. Для локальных тестов задайте `steam: {app_id: 480}` со своим App ID.
