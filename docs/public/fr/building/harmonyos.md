---
title: HarmonyOS
description: Compiler une application Go pour HarmonyOS et signer son HAP.
group: Compilation et publication
order: 91
---

Expérimental. L'application tourne en WebAssembly et ArkUI dessine ses vues, donc le texte, les champs et le défilement sont ceux du système.

## Lancer

```sh
nsgo build -target harmonyos -run
```

Cela écrit un `.hap` dans `dist/releases` et, avec `hdc` dans le `PATH`, l'installe et le lance sur l'appareil ou l'émulateur connecté. `nsgo test -target harmonyos` exécute les tests dans un émulateur.

- Pour utiliser l'`id` de l'application comme nom de bundle, placez `hvigorw` dans le `PATH` et pointez `OHOS_BASE_SDK_HOME` vers un SDK OpenHarmony API 26. Sans lui, `build.harmonyos_bundles` complète l'id, sans SDK.
- `harmonyos.permissions` liste ce que demande l'application, comme `MICROPHONE`.
- [Les notes d'architecture](https://github.com/nsgo-dev/nsgo/blob/main/docs/architecture/harmonyos.md) listent ce que dessine ArkUI.

## HAP signés

Les émulateurs installent des HAP non signés ; les téléphones demandent de les signer avec des éléments d'AppGallery Connect ([guide de Huawei](https://developer.huawei.com/consumer/en/doc/harmonyos-guides-V2/command-line-building-app-hap-hvigor-0000001553061909-V2/)) :

```yaml
harmonyos:
  signing:
    keystore: signing/app.p12
    key_alias: app
    certificate: signing/app.cer
    profile: signing/app.p7b
```

Définissez `NSGO_HARMONY_KEYSTORE_PASSWORD` et `NSGO_HARMONY_KEY_PASSWORD`. La signature demande le SDK, `hvigorw` et Java. `nsgo doctor` vérifie la configuration.
