---
title: HarmonyOS
description: Compile uma prévia HarmonyOS de um app Go e assine o HAP.
group: Compilação e publicação
order: 40
---

```sh
go tool nsgo build -target harmonyos -run
```

`harmonyos` grava `<name>-<version>-harmonyos.hap` em `dist/releases`. A engine roda como WebAssembly no ArkWeb, e um host ArkTS desenha o que monta com visualizações ArkUI, de modo que texto, campos, rolagem e diálogos são os do próprio sistema. Com `hdc` no `PATH`, `-run` instala o HAP no dispositivo ou emulador conectado e o inicia, e `nsgo test -target harmonyos` executa os testes de um aplicativo a partir de um HAP não assinado em um emulador sob uma identidade de pacote `.nsgotest` separada, removendo esse HAP de teste após a execução para que o aplicativo instalado permaneça disponível.

Para compilar o host ArkTS a partir dos templates e usar o `id` do aplicativo como nome do pacote, coloque `hvigorw` no `PATH` e defina `OHOS_BASE_SDK_HOME` para um SDK do OpenHarmony com API 26 (`26.0.0`), a versão de SDK de compilação e alvo dos templates. `build.harmonyos_bundles` escolhe `auto` (o padrão), `exact`, que exige o SDK, ou `padded`, que preenche o id até o comprimento fixo do host comitado e não precisa de SDK. Testes de alvo usam a mesma configuração e imprimem qual host empacotaram. `harmonyos.permissions` lista os nomes `ohos.permission` que o aplicativo solicita, como `MICROPHONE` e `CAMERA`, e `widget.title` é o que seu cartão da tela inicial exibe.

HarmonyOS é uma prévia. Emuladores podem instalar HAPs não assinados. As [notas de arquitetura](https://github.com/nsgo-dev/nsgo/blob/main/docs/architecture/harmonyos.md) listam os recursos do ArkUI que a prévia desenha.

## HAPs assinados

Defina `harmonyos.signing` para assinar um HAP com seus materiais do AppGallery Connect. Uma instalação direta em um telefone Huawei precisa de um certificado de depuração e perfil para aquele dispositivo. Use os materiais de lançamento para distribuição. [Guia de assinatura da Huawei](https://developer.huawei.com/consumer/en/doc/harmonyos-guides-V2/command-line-building-app-hap-hvigor-0000001553061909-V2/)

```yaml
harmonyos:
  signing:
    keystore: signing/app.p12
    key_alias: app
    certificate: signing/app.cer
    profile: signing/app.p7b
```

Os caminhos são relativos a `nsgo.yaml`. Defina `NSGO_HARMONY_KEYSTORE_PASSWORD` e `NSGO_HARMONY_KEY_PASSWORD` no ambiente. A assinatura usa o `hap-sign-tool.jar` do SDK e o Java de `JAVA_HOME` ou `PATH`. A compilação mantém o `id` exato do aplicativo para corresponder ao perfil, portanto a assinatura precisa do SDK e do `hvigorw` mesmo no modo `auto`. `go tool nsgo doctor`, executado no diretório do aplicativo, verifica a configuração de assinatura e o nome do pacote do perfil sem senhas. `build -run` passa o HAP assinado ao `hdc`.
