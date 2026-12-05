---
title: HarmonyOS
description: Compile um app Go para HarmonyOS e assine seu HAP.
group: Compilação e publicação
order: 91
---

Experimental. O app roda como WebAssembly e o ArkUI desenha suas views, então texto, campos e rolagem são os do sistema.

## Executar

```sh
nsgo build -target harmonyos -run
```

Isso escreve um `.hap` em `dist/releases` e, com `hdc` no `PATH`, o instala e inicia no dispositivo ou emulador conectado. `nsgo test -target harmonyos` executa os testes em um emulador.

- Para usar o `id` do app como nome de bundle, coloque `hvigorw` no `PATH` e aponte `OHOS_BASE_SDK_HOME` para um SDK OpenHarmony com API 26. Sem ele, `build.harmonyos_bundles` completa o id, sem SDK.
- `harmonyos.permissions` lista o que o app pede, como `MICROPHONE`.
- [As notas de arquitetura](https://github.com/nsgo-dev/nsgo/blob/main/docs/architecture/harmonyos.md) listam o que o ArkUI desenha.

## HAPs assinados

Emuladores instalam HAPs não assinados; celulares precisam deles assinados com materiais do AppGallery Connect ([guia da Huawei](https://developer.huawei.com/consumer/en/doc/harmonyos-guides-V2/command-line-building-app-hap-hvigor-0000001553061909-V2/)):

```yaml
harmonyos:
  signing:
    keystore: signing/app.p12
    key_alias: app
    certificate: signing/app.cer
    profile: signing/app.p7b
```

Defina `NSGO_HARMONY_KEYSTORE_PASSWORD` e `NSGO_HARMONY_KEY_PASSWORD`. A assinatura precisa do SDK, do `hvigorw` e de Java. `nsgo doctor` verifica a configuração.
