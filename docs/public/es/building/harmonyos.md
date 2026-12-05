---
title: HarmonyOS
description: Compila una app Go para HarmonyOS y firma su HAP.
group: Compilación y publicación
order: 91
---

Experimental. La app se ejecuta como WebAssembly y ArkUI dibuja sus vistas, así que el texto, los campos y el desplazamiento son los del sistema.

## Ejecutar

```sh
nsgo build -target harmonyos -run
```

Esto escribe un `.hap` en `dist/releases` y, con `hdc` en el `PATH`, lo instala y arranca en el dispositivo o emulador conectado. `nsgo test -target harmonyos` ejecuta las pruebas en un emulador.

- Para usar el `id` de la app como nombre de paquete, pon `hvigorw` en el `PATH` y apunta `OHOS_BASE_SDK_HOME` a un SDK de OpenHarmony con API 26. Sin él, `build.harmonyos_bundles` rellena el id, sin necesitar SDK.
- `harmonyos.permissions` lista lo que pide la app, como `MICROPHONE`.
- [Las notas de arquitectura](https://github.com/nsgo-dev/nsgo/blob/main/docs/architecture/harmonyos.md) listan lo que dibuja ArkUI.

## HAP firmados

Los emuladores instalan HAP sin firmar; los teléfonos necesitan firmarlos con materiales de AppGallery Connect ([guía de Huawei](https://developer.huawei.com/consumer/en/doc/harmonyos-guides-V2/command-line-building-app-hap-hvigor-0000001553061909-V2/)):

```yaml
harmonyos:
  signing:
    keystore: signing/app.p12
    key_alias: app
    certificate: signing/app.cer
    profile: signing/app.p7b
```

Define `NSGO_HARMONY_KEYSTORE_PASSWORD` y `NSGO_HARMONY_KEY_PASSWORD`. La firma necesita el SDK, `hvigorw` y Java. `nsgo doctor` comprueba la configuración.
