---
title: HarmonyOS
description: Eine Go-App für HarmonyOS bauen und ihr HAP signieren.
group: Erstellen und veröffentlichen
order: 91
---

Experimentell. Die App läuft als WebAssembly, und ArkUI zeichnet ihre Views, also sind Text, Felder und Scrollen die des Systems.

## Ausführen

```sh
nsgo build -target harmonyos -run
```

Das schreibt ein `.hap` nach `dist/releases` und installiert und startet es, mit `hdc` im `PATH`, auf dem verbundenen Gerät oder Emulator. `nsgo test -target harmonyos` führt Tests in einem Emulator aus.

- Um die `id` der App als Bundle-Namen zu nutzen, lege `hvigorw` in den `PATH` und richte `OHOS_BASE_SDK_HOME` auf ein OpenHarmony-SDK mit API 26. Ohne füllt `build.harmonyos_bundles` die ID auf, ohne SDK.
- `harmonyos.permissions` listet, was die App anfragt, etwa `MICROPHONE`.
- [Die Architekturnotizen](https://github.com/nsgo-dev/nsgo/blob/main/docs/architecture/harmonyos.md) listen, was ArkUI zeichnet.

## Signierte HAPs

Emulatoren installieren unsignierte HAPs; Telefone brauchen sie signiert mit Material aus AppGallery Connect ([Anleitung von Huawei](https://developer.huawei.com/consumer/en/doc/harmonyos-guides-V2/command-line-building-app-hap-hvigor-0000001553061909-V2/)):

```yaml
harmonyos:
  signing:
    keystore: signing/app.p12
    key_alias: app
    certificate: signing/app.cer
    profile: signing/app.p7b
```

Setze `NSGO_HARMONY_KEYSTORE_PASSWORD` und `NSGO_HARMONY_KEY_PASSWORD`. Signieren braucht das SDK, `hvigorw` und Java. `nsgo doctor` prüft die Einrichtung.
