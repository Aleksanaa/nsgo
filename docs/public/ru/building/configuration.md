---
title: nsgo.yaml
description: "Файл проекта, который читает каждая сборка: цели, флаги и теги сборки, минимальные версии систем, значки и экран запуска."
group: Сборка и выпуск
order: 31
---

```yaml
name: Hello
id: dev.example.hello   # the bundle ID; without it, dev.nsgo. and the name's letters and digits
version: 0.1.0
build_number: 1         # CFBundleVersion and Android's versionCode; else from version
# copyright: © 2026 Example  # the Windows executable's details and installer, and the macOS About panel
# appearance: dark      # light or dark whatever the system's
# i18n: { dir: locales, source: en }  # the app's catalogs and the language they are written in
icon:
  apple: assets/AppIcon.icon  # macOS, iOS and watchOS, or an .icns for macOS
  windows: assets/IconWindows.png  # optional Windows artwork
  linux: assets/IconLinux.png      # optional Linux artwork
  png: assets/Icon.png        # every other target
  tvos: assets/AppIconTV.brandassets  # the Apple TV's layered icon and top shelf art, or a wide PNG
  watchos: assets/AppIconWatch.icon   # the Apple Watch's own, drawn in circles, or a square PNG
  android:
    png: assets/IconAndroid.png  # optional bitmap; valid without adaptive layers
    foreground: assets/IconForeground.png  # Android's adaptive icon: 432 px, the logo within the center 264 px
    background: "#1F1F1F"                 # a color or a square PNG
    monochrome: assets/IconMonochrome.png  # optional: the shape Android 13's themed icons tint
dev:
  target: native        # native, web, ios, ios_simulator, tvos, tvos_simulator, watchos, watchos_simulator, android, harmonyos or miniprogram_<platform>
  hot_reload: true      # false builds once, watching no files
  # icon: { png: assets/Icon-dev.png }  # replaces icon's files in dev's builds; defaults to assets/*-dev.*
build:
  output: dist
  tags: []              # Go build tags every build, test and check of the app takes, such as timetzdata
  ldflags: []           # the app's own linker flags, such as -X main.releaseDate=2026-11-17
  open: false           # true opens the output directory after building
  installers: true      # false leaves out the disk image, the Windows installer and the Linux packages
  jobs: 0               # how many targets build at once; 0 is half the CPUs, 1 one after another
  targets: [macos_arm64, macos_x64, windows_arm64, windows_x64, linux_arm64, linux_x64, ios, ios_simulator, tvos, tvos_simulator, watchos, watchos_simulator, android_arm64, web]
# apple: { sign_in_with_apple: true }  # the Sign in with Apple entitlement, for iOS, tvOS and Mac App Store builds
# apple: { purchases: true }  # StoreKit's library, which in-app purchases go through, in macOS, iOS and tvOS packages
# apple: { privacy: { accessed_apis: { NSPrivacyAccessedAPICategoryDiskSpace: [E174.1] }, tracking: false } }  # add required-reason APIs and tracking declarations to PrivacyInfo.xcprivacy
# apple: { requires_full_screen: false }  # let an iPad run the app in Split View, Slide Over and Stage Manager, in all four orientations
# apple: { orientations: [portrait, landscape_left] }  # the orientations a full-screen app takes on an iPad
# apple: { multiple_scenes: true }  # let an iPad open more than one window of the app, each showing the main view with its own state
# apple: { info: { UIBackgroundModes: [audio] } }  # background playback for iOS Picture in Picture
# android: { permissions: [REQUEST_INSTALL_PACKAGES] }  # manifest permissions beyond the runtime's
# android: { recording: true }  # the microphone service microphone.RecordWAV records in, with RECORD_AUDIO, the foreground-service permissions and POST_NOTIFICATIONS, which RecordWAV asks for so its notification shows from Android 13; a refusal still records
# android: { uses_cleartext_traffic: true }  # allow plain HTTP to any host in the APK and App Bundle
# android: { background_downloads: true }  # dataSync foreground service for cx.Download
# android: { background_motion: true }  # explicit finite motion shortService; streams also need a notification title
# android: { loopback_cleartext: true }  # allow plain HTTP to loopback in the APK and App Bundle
# commands: [{ name: hello-cli, package: ./cmd/hello-cli }]  # command-line programs the desktop packages ship beside the app: see Commands
# windows: { command_line: true }  # add <name>.com, a console companion that forwards arguments and streams to <name>.exe; not in store builds
# windows: { path: true }  # the installer puts the app's folder on the user's Path, so consoles find its commands
# windows: { publisher: Example Ltd }  # the company the Windows executable's details, its installer and the uninstall entry name; else windows.store.publisher_name
# linux: { maintainer: "Jane Doe <jane@example.com>" }  # the Linux packages' maintainer, else the app's name
# linux: { categories: [Office, Dictionary] }  # the freedesktop menu categories of the app's desktop entry, at least one a main category such as Office, Utility or Game, else menus file it under Other; your own start with X-
# linux: { share: packaging/share }  # files the .deb and Arch package install under /usr/share and the AppImage in its usr/share, such as metainfo/<id>.metainfo.xml or bash-completion/completions/<command>
# linux: { depends: { deb: [gstreamer1.0-plugins-good], arch: [gst-plugins-good] }, recommends: { deb: [gstreamer1.0-libav], arch: ["gst-libav: H.264 and AAC video"] } }  # packages the .deb and Arch package also depend on and recommend, after GTK 4 and WebKitGTK 6, each as dpkg or pacman writes it
# release: { github: me/hello }  # the GitHub repository the install scripts and updates install from, else the Git remote origin's; tag_prefix: v by default
# updates: { key: <public key> }  # how the app updates, by platform and channel: see Updates
# store: { dir: store }           # store listings directory (YAML and Markdown per language)
# miniprogram: { appid: { wechat: wx0123456789abcdef, alipay: "2021000000000000" }, custom_navigation: false }  # the mini programs'
```

## Цели

Голое имя ОС в `targets` — или в `nsgo build -target` и `nsgo check -target` — означает её архитектуры (`windows` соответствует `windows_arm64` и `windows_x64`; `android` — только `android_arm64`, так как для x86_64 требуется NDK). Цель `macos_universal`, которую не включают `macos` и `all`, собирает обе архитектуры macOS и объединяет их в один пакет приложения, включая его библиотеки и виджеты. Канал Steam использует универсальный пакет приложения. Сборки с установщиками упаковывают его в один образ диска с одной лентой Sparkle в прямом канале. `nsgo test -target` также принимает имя архитектуры, для которой выполняются тесты: для настольной ОС — архитектуру текущей машины, а для Android — `arm64`, так что `windows_x64` запускает цель `windows` на 64-разрядной машине Windows, тогда как неподдерживаемая архитектура отклоняется с указанием правильного имени.

## Флаги, теги и флаги компоновщика

Флаги командной строки заменяют одноимённые значения из конфигурации, например `-target`, `-version` или `-output`; флаг `-h` выводит полный список.

`build.ldflags` содержит собственные флаги компоновщика для приложения, записанные так же, как их принимает `go build -ldflags`, например `-X main.releaseDate=2026-11-17` или `-X 'main.channel=beta builds'`. Их получает каждая сборка, компонующая приложение: `dev` с его перезагрузками, `build` (включая `-embed`) и `test` с `-target` на любой платформе. Флаг `-ldflags` в командах `build` и `test` дополняет этот список, а не заменяет его, и его можно указывать несколько раз. Пользовательские флаги идут перед собственными флагами `-X` инструмента, а компоновщик сохраняет последнее значение переменной, поэтому имя, идентификатор и версия в `core.App` остаются такими, как в `nsgo.yaml`. Инструмент передаёт `go` собственный `-ldflags`, который заменяет значение из `GOFLAGS`, поэтому флаги компоновщика следует указывать здесь; в headless-тесте `test` флаг `-ldflags` после имени каталога относится к `go test` и заменяет все остальные.

Каждая команда `go`, которую инструмент запускает для приложения, получает `build.tags`: в `dev` и его перезагрузках, `build` (включая `-embed`), `test` с `-target` и `check` на всех целевых платформах. К ним добавляются собственные теги NSGo, такие как `nsgodev` в `dev` или `nsgotest` в тестах на целевых платформах, а также теги из `-tags` в `GOFLAGS`, которые иначе были бы заменены; остальная часть `GOFLAGS` применяется без изменений.

Каждая сборка также принимает собственные флаги NSGo при запуске, например `--nsgo-fps` ([Запуск и отладка](../debugging.md#флаги-любой-сборки)). В `nsgo dev` сочетание Command/Control+R перезагружает приложение из любого открытого окна и остаётся доступным после закрытия главного представления, если другое окно поддерживает работу функции приложения.

## Минимальные версии систем

`apple.info.LSMinimumSystemVersion` повышает минимальную версию ОС для пакета macOS, а `apple.info.MinimumOSVersion` — для выбранного пакета iOS, tvOS или watchOS. Указывайте версии в виде строк в кавычках, например `"14.2"` или `"18.0"`, из 1–3 числовых частей. Минимальные требования среды выполнения: macOS 13.0 (Go 1.27), iOS 15.0, tvOS 17.0 и watchOS 26.0; более низкие или некорректные значения вызывают ошибку. Мобильный ключ должен удовлетворять минимальной версии каждой выбранной мобильной платформы. Для App Clips сохраняется собственный параметр `app_clip.minimum`. Эти значения попадают в метаданные пакета, компиляцию ресурсов, проекты подписи и флаги компоновщика; встраиваемые фреймворки iOS также используют их (с Mac Catalyst не ниже 16.0 для среды выполнения macOS 13 в Go).

## Значки

`icon.windows` и `icon.linux` выбирают квадратные PNG-файлы для пакетов приложений, оформления установщиков и логотипов в магазинах. По умолчанию используются `assets/IconWindows.png` и `assets/IconLinux.png`, а при их отсутствии — `icon.png`; `dev.icon` принимает те же настройки и файлы по умолчанию с суффиксом `-dev`. `icon.android.png` задаёт растровый значок Android независимо, в том числе когда адаптивные слои не настроены. Остальные платформы сохраняют общий запасной вариант `icon.png`.

Значок Apple TV представляет собой многослойную карточку, а не квадрат: `tvos` принимает `.brandassets` из Xcode со стеками `App Icon` и изображениями верхней полки, либо широкое изображение, например 1280×768, которое инструмент масштабирует в карточку поверх цвета её краёв и центрирует на изображениях верхней полки. Без обоих вариантов PNG размещается на три четверти высоты карточки. Apple Watch обрезает значок по кругу, поэтому `watchos` принимает `.icon`, нарисованный для кругов watchOS, либо квадратный PNG; без него приложение использует `apple`, а затем `png`. Оба варианта при отсутствии используют `assets/AppIconTV.*` и `assets/AppIconWatch.*`, как и `apple` с `png`.

На Android поля `icon.android.foreground` и `background` формируют адаптивный значок запуска, чтобы лаунчеры обрезали его под свою форму и анимировали вместо уменьшения `png` на подложке. Каждый слой представляет собой квадрат 108 dp (PNG размером 432 px); лаунчер отображает центральные 72 dp (288 px) и может обрезать всё за пределами центральных 66 dp (264 px), поэтому размещайте логотип внутри этого круга, а фон растягивайте на весь квадрат. `background` может быть PNG-файлом или цветом вроде `"#1F1F1F"`. `monochrome` — фигура, в которой учитывается только альфа-канал — окрашивается системой Android 13 и новее при включении тематических значков; без неё значок сохраняет свои исходные цвета. Пакет сохраняет `icon.android.png` (или `icon.png`) в качестве обычного растрового значка, который ни один лаунчер Android 9 или новее (минимальная версия для NSGo) не предпочтёт адаптивному; без `png` инструмент рисует его из переднего плана поверх фона. Без адаптивных слоёв лаунчер показывает растровый значок Android или общий `png`.

## Экран запуска

Задайте `launch_screen`, чтобы показывать непрозрачный фон, центрированный PNG или и то, и другое на iOS и Android 12 и новее. Пути к изображениям указываются относительно `nsgo.yaml`. Изображение пропорционально вписывается в область 128 × 128 пунктов или dp. Прозрачный PNG со стороной не менее 512 пикселей обеспечит чёткость на экранах высокой плотности.

```yaml
launch_screen:
  background: "#F5F1EA"
  image: assets/Launch.png
  dark:
    background: "#201C26"
    image: assets/LaunchDark.png
```

Система выбирает оформление сама, если оно не зафиксировано параметром `appearance`. Пропустите любое из полей `dark`, чтобы повторно использовать соответствующее значение светлой темы. Если фон или изображение не заданы, сохраняются стандартные значения платформы. Встроенные приложения получают экран запуска от хоста.

## Незашифрованный HTTP на Android

`android.uses_cleartext_traffic: true` разрешает незашифрованный HTTP к любому хосту в APK и App Bundle, устанавливая как флаг манифеста, так и политику сетевой безопасности. Без этого флага `android.loopback_cleartext: true` разрешает обычный HTTP только для `localhost`, `127.0.0.1` и `::1` — например, для видео, раздаваемого самим приложением. Политика только для loopback запрещает незашифрованный трафик к другим хостам; разрешение для всех хостов имеет приоритет, если оба параметра равны `true`. Для встраиваемого AAR политику сетевой безопасности Android настраивает хост-приложение.

## Нативные классы Android

Перечислите предварительно скомпилированные классы Android в `nsgo.yaml` приложения, чтобы использовать собственный `View` через `core.Native`.

```yaml
android:
  classes: [java/BadgeView.jar, java/Helpers.dex]
```

Пути указываются относительно `nsgo.yaml`, если они не абсолютные. Каждый путь указывает на файл `.dex` или JAR-архив, содержащий корневой `classes.dex`, `classes2.dex` и последующие шарды от D8. Подготавливайте эти файлы с помощью D8 с флагом `--min-api 28`. На архитектуре arm64 NSGo собирает APK или App Bundle из этих предварительно скомпилированных файлов силами одного лишь Go. Сеансы разработки Android пересобираются при изменении любого из перечисленных файлов. Для встраиваемого AAR Java-зависимости предоставляет сборка Android хост-приложения. [Документация D8](https://developer.android.com/tools/d8)

В [примере нативного Android](https://github.com/nsgo-dev/nsgo/tree/main/examples/android-native) класс регистрируется с публичным конструктором `Context` и настраивается через Go-свойство.
