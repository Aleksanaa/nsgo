---
title: HarmonyOS
description: Собирайте приложение Go для HarmonyOS и подписывайте его HAP.
group: Сборка и выпуск
order: 91
---

Экспериментально. Приложение работает как WebAssembly, а его представления рисует ArkUI, поэтому текст, поля и прокрутка — системные.

## Запуск

```sh
nsgo build -target harmonyos -run
```

Это пишет `.hap` в `dist/releases` и, если `hdc` в `PATH`, устанавливает и запускает его на подключённом устройстве или эмуляторе. `nsgo test -target harmonyos` запускает тесты в эмуляторе.

- Чтобы использовать `id` приложения как имя бандла, положите `hvigorw` в `PATH` и укажите в `OHOS_BASE_SDK_HOME` SDK OpenHarmony с API 26. Без него `build.harmonyos_bundles` дополняет id без SDK.
- `harmonyos.permissions` перечисляет то, что запрашивает приложение, например `MICROPHONE`.
- [Заметки об архитектуре](https://github.com/nsgo-dev/nsgo/blob/main/docs/architecture/harmonyos.md) перечисляют, что рисует ArkUI.

## Подписанные HAP

Эмуляторы устанавливают неподписанные HAP; телефонам нужны HAP, подписанные материалами из AppGallery Connect ([руководство Huawei](https://developer.huawei.com/consumer/en/doc/harmonyos-guides-V2/command-line-building-app-hap-hvigor-0000001553061909-V2/)):

```yaml
harmonyos:
  signing:
    keystore: signing/app.p12
    key_alias: app
    certificate: signing/app.cer
    profile: signing/app.p7b
```

Задайте `NSGO_HARMONY_KEYSTORE_PASSWORD` и `NSGO_HARMONY_KEY_PASSWORD`. Для подписи нужны SDK, `hvigorw` и Java. `nsgo doctor` проверяет настройку.
