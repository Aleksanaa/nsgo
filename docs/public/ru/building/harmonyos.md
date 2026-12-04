---
title: HarmonyOS
description: Сборка предварительной версии приложения на Go для HarmonyOS и подпись её HAP.
group: Сборка и выпуск
order: 40
---

```sh
go tool nsgo build -target harmonyos -run
```

`harmonyos` записывает `<name>-<version>-harmonyos.hap` в `dist/releases`. Движок работает как WebAssembly внутри ArkWeb, а хост на ArkTS отрисовывает монтируемое дерево с помощью представлений ArkUI, поэтому текст, поля ввода, прокрутка и диалоги являются нативными системными компонентами. Когда `hdc` доступен в `PATH`, `-run` устанавливает HAP на подключённое устройство или эмулятор и запускает его, а `nsgo test -target harmonyos` запускает тесты приложения из неподписанного HAP на эмуляторе под отдельным идентификатором бандла `.nsgotest`, удаляя тестовый HAP после завершения прогона, чтобы установленное приложение оставалось на месте.

Чтобы компилировать хост ArkTS из шаблонов и использовать `id` приложения в качестве имени бандла, добавьте `hvigorw` в `PATH` и задайте в `OHOS_BASE_SDK_HOME` путь к OpenHarmony SDK с API 26 (`26.0.0`) — целевой и сборочной версии SDK для шаблонов. `build.harmonyos_bundles` выбирает режим: `auto` (по умолчанию), `exact` (требует SDK) или `padded` (дополняет идентификатор до фиксированной длины закоммиченного хоста и не требует SDK). Тесты на целевой платформе используют ту же настройку и выводят, какой хост они упаковали. `harmonyos.permissions` перечисляет запрашиваемые приложением имена `ohos.permission`, такие как `MICROPHONE` и `CAMERA`, а `widget.title` задаёт подпись на карточке домашнего экрана.

Поддержка HarmonyOS находится в статусе предварительной версии. Эмуляторы умеют устанавливать неподписанные HAP. В [архитектурных заметках](https://github.com/nsgo-dev/nsgo/blob/main/docs/architecture/harmonyos.md) перечислены возможности ArkUI, которые уже отрисовывает предварительная версия.

## Подписанные пакеты HAP

Настройте `harmonyos.signing`, чтобы подписывать HAP материалами из AppGallery Connect. Для прямой установки на телефон Huawei требуются отладочный сертификат и профиль для этого устройства. Для распространения используйте релизные материалы. [Руководство Huawei по подписи](https://developer.huawei.com/consumer/en/doc/harmonyos-guides-V2/command-line-building-app-hap-hvigor-0000001553061909-V2/)

```yaml
harmonyos:
  signing:
    keystore: signing/app.p12
    key_alias: app
    certificate: signing/app.cer
    profile: signing/app.p7b
```

Пути указываются относительно `nsgo.yaml`. Задайте в окружении переменные `NSGO_HARMONY_KEYSTORE_PASSWORD` и `NSGO_HARMONY_KEY_PASSWORD`. Для подписи используются `hap-sign-tool.jar` из SDK и Java из `JAVA_HOME` или `PATH`. Сборка сохраняет точный `id` приложения для соответствия профилю, поэтому для подписи требуются SDK и `hvigorw` даже в режиме `auto`. Команда `go tool nsgo doctor`, запущенная в каталоге приложения, проверяет конфигурацию подписи и имя бандла в профиле без ввода паролей. `build -run` передаёт утилите `hdc` подписанный HAP.
