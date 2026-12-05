---
title: Публикация и обновления
description: Публикуйте на GitHub и itch.io и позвольте приложениям обновляться через каналы и поэтапные выпуски.
group: Сборка и выпуск
order: 86
---

## Публикация на GitHub

Компьютерная сборка пишет в `dist/releases` файлы `install.sh` и `install.ps1`, которые устанавливают из репозитория GitHub, указанного в `release.github`, или из Git-удалённого `origin`. Загрузите файлы выпуска:

```sh
gh release create v1.2.0 dist/releases/*.*
```

Пользователи устанавливают или обновляют одной строкой, которую выводит сборка:

```sh
curl -fsSL https://github.com/me/hello/releases/latest/download/install.sh | sh    # macOS and Linux
```

```powershell
irm https://github.com/me/hello/releases/latest/download/install.ps1 | iex         # Windows
```

Скрипты проверяют контрольные суммы и затем используют образ диска, пакетный менеджер Linux или тихий установщик Windows. `HELLO_VERSION=1.1.0` (имя вашего приложения заглавными буквами) выбирает выпуск.

## Публикация на itch.io

```yaml
itch:
  project: example/my-game
  channels:
    macos_arm64: osx-arm64-beta
```

С заданным `BUTLER_API_KEY` соберите и загрузите:

```sh
nsgo build -channel none -installers=false -target web,macos_arm64
nsgo publish itch -target web,macos_arm64
```

После первой веб-загрузки установите на itch.io тип игры HTML ([Butler](https://itch.io/docs/butler/pushing.html)).

## Обновления

`updates` заставляет приложение обновляться самостоятельно, как принято на каждой платформе:

```yaml
updates:
  key: zE0hx2FZwwHy6X7LbEP3GjTTE3KWfCAp5gsaBysC+vg=  # the public key nsgo keygen prints
  # channel: store                    # direct, store, steam or none; direct by default with a key, none without
  # feed: https://example.com/hello/  # where the appcasts and installers are; by default the latest GitHub release
  # automatic: false                  # check only when asked; true by default
  # automatic_downloads: true          # Sparkle downloads automatically; false by default, macOS only
```

1. Запустите `nsgo keygen`. Закоммитьте открытый ключ как `updates.key`; секретный храните в `NSGO_UPDATES_KEY` там, где собираются выпуски, например в секрете CI.
2. Каждая прямая сборка подписывает свои установщики и пишет `appcast-<target>.xml` — ленту [Sparkle](https://sparkle-project.org). Загружайте их вместе с установщиками.
3. `-release-notes notes.md` добавляет примечания к выпуску в запрос обновления.

| Платформа | Как обновляется |
| --- | --- |
| macOS | Sparkle скачивает, проверяет и устанавливает новый образ диска; в меню приложения появляется «Проверить обновления…» |
| Windows | WinSparkle тихо запускает новый установщик |
| Linux, Android | Приложение скачивает и проверяет пакет, затем устанавливает его с согласия пользователя |
| iOS | Обновляет App Store |
| Web | `updater.Check` предлагает перезагрузить новую версию |

### Каналы выпуска и поэтапные выпуски

- `-release-channel beta` предлагает выпуск только пользователям, которые подписались через `updater.SetChannel(cx, "beta")`. Ведите `feed`, объединяющий элементы каналов.
- `-phased-rollout 24h` каждый день охватывает ещё седьмую часть пользователей; ручная проверка получает выпуск сразу. В Windows поэтапных выпусков нет.

### Каналы

Канал определяет, кто обновляет приложение. `-channel` переопределяет `updates.channel`:

| Канал | Для | Обновления |
| --- | --- | --- |
| `direct` | GitHub, ваш сайт, Homebrew и winget | Приложение обновляется само |
| `store` | Магазины приложений и Flathub | Магазин ([пакеты для магазинов](stores.md)) |
| `steam` | Steam | Steam ([депо](stores.md#депо-steam)) |
| `none` | Дистрибутивы Linux и перепаковщики | Ничего |

Никогда не загружайте прямую сборку в магазин. Прямые выпуски также пишут Homebrew cask и манифест winget в `dist/releases`. Приложение, установленное магазином, Flatpak или TestFlight, оставляет обновления им.

### Проверка из приложения

- `updater.Check(cx)` проверяет сейчас, как пункт меню; `updater.CheckInBackground(cx)` сообщает только о новом; `updater.CheckDaily(cx)` — не чаще раза в день.
- `updater.Status(cx)` следит за состоянием, включая прогресс загрузки на Linux и Android.
- `updater.SetAutomaticChecks` и `updater.SetChannel` сохраняют выбор пользователя.
- `updater.CapabilityOf(cx)` сообщает, как обновляется эта копия, без сетевого запроса.

Сборки разработки никогда не обновляются.
