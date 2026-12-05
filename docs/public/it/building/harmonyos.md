---
title: HarmonyOS
description: Compila un'app Go per HarmonyOS e firma il suo HAP.
group: Compilazione e rilascio
order: 91
---

Sperimentale. L'app gira come WebAssembly e ArkUI disegna le sue viste, quindi testo, campi e scorrimento sono quelli del sistema.

## Eseguire

```sh
nsgo build -target harmonyos -run
```

Scrive un `.hap` in `dist/releases` e, con `hdc` nel `PATH`, lo installa e lo avvia sul dispositivo o emulatore collegato. `nsgo test -target harmonyos` esegue i test in un emulatore.

- Per usare l'`id` dell'app come nome del bundle, metti `hvigorw` nel `PATH` e punta `OHOS_BASE_SDK_HOME` a un SDK OpenHarmony con API 26. Senza, `build.harmonyos_bundles` completa l'id, senza SDK.
- `harmonyos.permissions` elenca ciò che l'app chiede, come `MICROPHONE`.
- [Le note di architettura](https://github.com/nsgo-dev/nsgo/blob/main/docs/architecture/harmonyos.md) elencano ciò che disegna ArkUI.

## HAP firmati

Gli emulatori installano HAP non firmati; i telefoni li richiedono firmati con i materiali di AppGallery Connect ([guida di Huawei](https://developer.huawei.com/consumer/en/doc/harmonyos-guides-V2/command-line-building-app-hap-hvigor-0000001553061909-V2/)):

```yaml
harmonyos:
  signing:
    keystore: signing/app.p12
    key_alias: app
    certificate: signing/app.cer
    profile: signing/app.p7b
```

Imposta `NSGO_HARMONY_KEYSTORE_PASSWORD` e `NSGO_HARMONY_KEY_PASSWORD`. La firma richiede l'SDK, `hvigorw` e Java. `nsgo doctor` verifica la configurazione.
