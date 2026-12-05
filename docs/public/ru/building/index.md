---
title: Сборка
description: Собирайте выпускные пакеты для каждой цели и находите, что раздавать.
group: Сборка и выпуск
order: 80
---

## Сборка

```sh
nsgo build
```

`build` пишет выпускной пакет для каждой цели из `build.targets` в `nsgo.yaml`.

- `-target` выбирает другие; `all` означает все цели, которым нужны только Go и Xcode.
- Экспериментальные цели: `miniprogram` и [мини-программы](mini-programs.md), `minigame` и [мини-игры](mini-games.md), а также `harmonyos` для [HarmonyOS](harmonyos.md). `android_x64` нужен Android NDK.
- `-run` запускает сборку на этой машине или устанавливает её на устройство, выбранное `-device`.

## Что раздавать

Всё попадает в `dist/releases`:

| В `dist/releases` | Что |
| --- | --- |
| `*.dmg`, `*-setup.exe`, `*.deb`, `*.pkg.tar.gz`, `*.AppImage` | [Установщики](installers.md) для macOS, Windows и Linux |
| `*.AppImage.zsync` | Файлы дельта-обновлений для AppImageUpdate и совместимых лаунчеров |
| `*-ios.ipa`, `*-tvos.ipa`, `*-watchos.ipa`, `*.apk` | Пакеты для iOS, tvOS, watchOS и Android, для магазинов или устройств |
| `*.pkg`, `*.msix`, `*.aab`, `*.flatpak`, `*.tar.gz` и `flatpak/` | [Пакеты для магазинов](stores.md) из сборки `store` |
| `install.sh`, `install.ps1` | Скрипты, устанавливающие приложение из [выпусков GitHub](publishing.md#публикация-на-github) |
| `appcast-<target>.xml` | Ленты, которые приложения читают для [обновлений](publishing.md#обновления) |
| `homebrew/<name>.rb`, `winget/` | [Манифесты Homebrew cask и winget](publishing.md#каналы) для прямых выпусков |
| `*-web.zip` | Сайт: распаковать и раздавать как есть |
| `miniprogram/<platform>/` | Проект каждой мини-программы для загрузки из её инструмента разработчика |
| `minigame/<platform>/` | Проект каждой мини-игры для загрузки из её инструмента разработчика |

Файлы называются `<name>-<version>-<system>-<arch>`, например `hello-1.2.0-windows-x64-setup.exe`, и у каждого рядом есть `.sha256`. Сборка другой версии сначала очищает папку.

Веб-сборка включает сжатые заранее `.wasm.br` и `.wasm.gz`; как их раздавать — в разделе [Публикация в вебе](../web.md).

## Закреплённые загрузки для упаковки

`nsgo fetch -target linux_x64,macos_arm64,windows_x64` перечисляет файлы, которые `build` скачивает для упаковки, с URL и контрольными суммами. Для офлайн-CI положите их в папку и укажите её в `NSGO_DOWNLOADS_DIR`. Это не касается модулей Go и [нативных файлов библиотек](../libraries.md#библиотеки-из-пакетов-go).

## Терминал

`nsgo dev -target tui` запускает приложение в терминале, а `nsgo build -target tui_macos_arm64` (или другая цель `tui_`) собирает консольный исполняемый файл. Ячейка — 8 на 16 точек. Текст, рамки, прокрутка, фокус и правка работают; холсты, изображения, медиа и анимация пока нет. Пока `dev` занимает терминал, логи идут в `.nsgo/tui.log`. См. `examples/tui`.

## Уведомления о лицензиях

`build` кладёт в пакет `THIRD_PARTY_NOTICES.txt` с лицензиями всего, что линкует приложение. `core.ThirdPartyNotices()` возвращает его для экрана благодарностей.

Неизвестная лицензия проваливает сборку, а копилефт выдаёт предупреждение. Измените правила или разрешите проверенный вами модуль:

```yaml
licenses:
  unknown: error
  copyleft: warn
  allow: [example.org/reviewed-module]
```

## Встраивание в другое приложение

`-embed` упаковывает приложение для вашего приложения iOS или Android как XCFramework или AAR. См. [Встраивание](../embedding.md).
