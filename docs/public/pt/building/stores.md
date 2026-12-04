---
title: Lojas de apps
description: Compile pacotes para as lojas, publique no Google Play e no App Store Connect, escreva as fichas da loja e distribua pacotes de recursos e depots do Steam.
group: Compilação e publicação
order: 35
---

`-channel store`, ou `updates.channel: store`, compila os alvos de desktop e Android para suas lojas, que os atualizam, no lugar dos instaladores e scripts de instalação:

| Alvo | Pacote de loja |
| --- | --- |
| macOS | `<name>-<version>-macos-<arch>.pkg` para a Mac App Store: o aplicativo no App Sandbox, assinado com a identidade do perfil de provisionamento e empacotado com a identidade de instalador da sua equipe |
| Windows | `<name>-<version>-windows-<arch>.msix` para a Microsoft Store, que o assina na publicação |
| Linux | `<name>-<version>-linux-<arch>.flatpak` instalável, além de um `.tar.gz` com AppStream e `flatpak/<id>.yml` para Flathub ou flatpak-builder no runtime do GNOME |
| Android | `<name>-<version>-android-<arch>.aab`, um App Bundle para o Google Play assinado com `sign.keystore`, a chave de upload |

O MSIX lê o nome de exibição de cada idioma a partir de `appName` nos catálogos, recorrendo ao idioma de origem. Seus logotipos de Iniciar, barra de tarefas e Loja incluem variantes de 100%, 125%, 150%, 200% e 400%. A ferramenta grava seu índice de recursos no macOS; nenhum SDK do Windows é necessário.

`-target macos` seleciona ambas as arquiteturas do macOS no canal `store` e grava um único `<name>-<version>-macos-universal.pkg`, assim como `-target macos_universal`. Selecione `-target android_arm64,android_x64` para um único `<name>-<version>-android-universal.aab` contendo `arm64-v8a` e `x86_64`. A fatia `x86_64` requer um Android NDK.

```yaml
macos:
  category: public.app-category.productivity  # LSApplicationCategoryType, which the Mac App Store requires
  # entitlements: { com.apple.security.files.downloads.read-write: true }  # beyond the network, the files the user picks and what apple.info explains
windows:
  store:                               # as Partner Center's Product identity lists them
    identity: 12345Example.Hello
    publisher: CN=00000000-0000-0000-0000-000000000000
    publisher_name: Example
  # device_capabilities: [microphone, webcam]  # the devices the app uses, which Windows asks the user for
linux:
  summary: Says hello                  # one line for software centers
  license: MIT                         # an SPDX expression; LicenseRef-proprietary by default
  # flatpak_runtime: "51"              # GNOME's runtime version
android:
  target_sdk: 36                       # the targetSdkVersion Google Play requires
sign:
  macos_profile: assets/MacAppStore.provisionprofile  # the Mac App Store's profile
  # installer: "3rd Party Mac Developer Installer: Example (ABCDE12345)"  # by default the keychain's of the profile's team
```

O runtime tem como alvo a API 36 quando `android.target_sdk` não está definido. Uma compilação de Android App Bundle falha abaixo da API 36, o que o [Google Play exige](https://support.google.com/googleplay/android-developer/answer/11926878) para novos aplicativos móveis e atualizações a partir de 31 de agosto de 2026. Uma compilação de APK independente emite um aviso e continua.

Defina `sign.macos_profile` para assinar o pacote Mac para upload. Sem widgets, o pacote não assinado ainda roda no sandbox, o que permite testar o acesso ao contêiner do aplicativo, à rede e aos arquivos que o usuário escolhe. Uma compilação de loja com widgets requer tanto `sign.macos_profile` para `<id>` quanto um `sign.widgets_profile` do macOS para `<id>.widgets`, da mesma equipe e concedendo `apple.app_group` (padrão `group.<id>`). Ambos os pacotes usam esse contêiner compartilhado; nenhuma exceção de diretório inicial é adicionada. `-installers=false` mantém as assinaturas de sandbox e perfil enquanto omite o `.pkg` e sua identidade de instalador. Envie o `.msix` no Partner Center e o `.aab` no Play Console. Submeta `flatpak/<id>.yml` ao Flathub assim que o lançamento contiver os arquivos compactados que ele nomeia. `flatpak-builder` também o compila localmente. Instale um pacote com `flatpak install --user ./<name>-<version>-linux-<arch>.flatpak`; o runtime correspondente do GNOME precisa estar instalado ou disponível em um remoto configurado. As compilações gravam o pacote em Go sem uma toolchain Linux. Pacotes de loja usam um ícone transparente quando a arte está ausente e `Utility` quando `linux.categories` não está definido. Para instalação fora da Store, defina [`sign.certificate`](signing.md#assinar-pacotes-windows) para assinar o MSIX; o assunto do certificado deve corresponder a `windows.store.publisher`, e a máquina receptora deve confiar no certificado. Sem configurações de assinatura, a Store assina o pacote enviado.

## Publicar no Google Play

Habilite a Google Play Developer API e dê a uma conta de serviço permissão para lançar o aplicativo na faixa escolhida. Defina `NSGO_PLAY_SERVICE_ACCOUNT` com a chave JSON da conta ou o caminho para seu arquivo de chave. [Configuração da API do Google Play](https://developers.google.com/android-publisher/getting_started)

```sh
go tool nsgo build -target android -channel store
go tool nsgo publish -target android -track internal
```

O comando encontra o App Bundle para a versão do projeto em `build.output/releases`. Passe um caminho `.aab` após as flags para selecionar um arquivo quando houver várias compilações. Use `internal`, `production` ou o ID de faixa de um teste fechado. O comando lê o pacote e o código de versão do bundle, exige um código maior do que qualquer lançamento naquela faixa, depois faz o upload do bundle e confirma o lançamento.

## Listagens nas lojas

Metadados das lojas (títulos, subtítulos, descrições, palavras-chave, notas de lançamento, URLs, capturas de tela e prévias) ficam no repositório como YAML e Markdown em texto puro sob `store/` (ou `store.dir` em `nsgo.yaml`):

```text
store/
  listing.yaml              # version: 1, default_locale, app_store and google_play settings
  en-US/
    listing.yaml            # version: 1, title, subtitle, short_description, keywords, URLs, media
    description.md          # full description (optional file in place of YAML description)
    release_notes.md        # what's new (optional file in place of YAML release_notes)
    promotional_text.md     # App Store promotional text (optional file)
    screenshots/
  zh-Hans/
    listing.yaml
    description.md
    release_notes.md
    screenshots/
```

Ambos os arquivos `listing.yaml` exigem `version: 1` e recusam chaves desconhecidas. Diretórios de localidade canônicos como `zh-Hans` são mapeados automaticamente para o código de cada loja (`zh-Hans` no App Store Connect, `zh-CN` no Google Play), a menos que sejam sobrescritos por loja com `app_store.locale` ou `google_play.locale`.

```sh
go tool nsgo publish -store all -dry-run                  # validate lengths, locales and media without uploading
go tool nsgo publish -store appstore,play                 # validate and upload to App Store Connect and Google Play
go tool nsgo publish -store play -track production        # also update release notes on the named Play track
```

A validação é executada antes de ler credenciais ou fazer qualquer requisição HTTP, verificando campos obrigatórios, códigos de localidade, esquemas de URL, arquivos de mídia e quantidades (até 10 capturas de tela e 3 prévias por tipo de tela da App Store; até 8 capturas de tela por tipo de imagem do Google Play), e limites de caracteres (App Store: título 30, subtítulo 30, palavras-chave 100, texto promocional 170, descrição 4000, notas de lançamento 4000; Google Play: título 30, descrição curta 80, descrição 4000, notas de lançamento 500).

As credenciais de upload vêm apenas do ambiente: `NSGO_APP_STORE_KEY`, `NSGO_APP_STORE_KEY_ID` e `NSGO_APP_STORE_ISSUER` (recorrendo à chave de autenticação `NSGO_NOTARY_KEY`, `NSGO_NOTARY_KEY_ID` e `NSGO_NOTARY_ISSUER`) para o App Store Connect, e `NSGO_PLAY_SERVICE_ACCOUNT` (caminho do arquivo JSON da conta de serviço ou texto JSON) para o Google Play.

### Conformidade nas lojas

Use `nsgo.yaml` para acompanhar o status de cada questionário de lançamento.

```yaml
compliance:
  app_store: { age_rating: false }
  google_play: { data_safety: false }
  steam: { content_survey: false }
```

Defina uma entrada como `true` após concluir seu questionário. Uma compilação `-channel store` ou `-channel steam` correspondente lembra sobre entradas definidas como `false`. Omita qualquer entrada que você não acompanhe no YAML.

- Preencha o [questionário de classificação etária](https://developer.apple.com/help/app-store-connect/manage-app-information/set-an-app-age-rating) e os [detalhes de Privacidade do App](https://developer.apple.com/help/app-store-connect/manage-app-information/manage-app-privacy) no App Store Connect.
- Para o [questionário de criptografia](https://developer.apple.com/help/app-store-connect/manage-app-information/determine-and-upload-app-encryption-documentation) da Apple, defina `apple.info.ITSAppUsesNonExemptEncryption` com a resposta do seu aplicativo como um booleano YAML. Se a Apple enviar um código de aprovação, coloque-o em `apple.info.ITSEncryptionExportComplianceCode` como uma string. Você pode omitir as chaves e responder no momento do upload. Compilações de loja da Apple verificam os tipos dessas chaves e a estrutura do manifesto de privacidade do pacote.
- Preencha a seção [Segurança dos dados](https://support.google.com/googleplay/android-developer/answer/10787469) no Play Console. Aplicativos distribuídos exclusivamente na faixa de teste interno são isentos.
- Preencha a [Pesquisa de Conteúdo](https://partner.steamgames.com/doc/gettingstarted/contentsurvey) no Steamworks antes de enviar o jogo para revisão.

## App Store Connect

Crie um aplicativo no App Store Connect e assine um IPA de dispositivo iOS com um perfil de distribuição da App Store ou um PKG de loja macOS com a identidade de instalador da sua equipe. Em um Mac com Xcode, defina `NSGO_APP_STORE_KEY` com o arquivo `.p8` da chave da sua equipe no App Store Connect ou com seu texto, `NSGO_APP_STORE_KEY_ID` com o ID da chave e `NSGO_APP_STORE_ISSUER` com o ID do emissor; sem eles, é usada a chave de autenticação (`NSGO_NOTARY_KEY`, `NSGO_NOTARY_KEY_ID`, `NSGO_NOTARY_ISSUER`), como ocorre para listagens nas lojas. Dê a essa chave acesso ao aplicativo e permissão para enviar compilações.

```sh
go tool nsgo publish ios path/to/Hello.ipa
go tool nsgo publish macos path/to/Hello.pkg
```

A ferramenta verifica o número de compilação do pacote antes de enviar e, em seguida, informa o resultado do processamento da Apple para o TestFlight. Aumente `build_number` para o próximo envio. Números de compilação do macOS crescem em todas as versões do aplicativo, enquanto o iOS pode reiniciar a sequência para uma nova versão. Envie uma compilação processada para a Revisão de Aplicativos separadamente no App Store Connect. [Guia de distribuição da Apple](https://developer.apple.com/documentation/xcode/preparing-your-app-for-distribution)

No macOS e iOS, os efeitos de borda de uma visualização de rolagem (`Scroll.EdgeEffects`), desfoques de fundo no macOS sem `IOS.BackdropMaterial` e filtros de cor de fundo (sozinhos ou sobre um desfoque sem `IOS.BackdropMaterial`) desenham por meio das APIs privadas `CABackdropLayer` e `CAFilter` do Core Animation, assim como fazem os próprios materiais e efeitos de borda do AppKit e UIKit, já que nenhuma API pública desfoca por um raio, varia um desfoque ao longo de uma visualização ou aplica uma matriz de cores de fundo. A revisão da App Store pode rejeitar aplicativos que usam APIs privadas: o NSGo só as chama para visualizações de rolagem com barras de borda e esses filtros de fundo, mas toda compilação de macOS e iOS contém seus nomes.

Todo pacote Apple que `build` grava — o aplicativo, sua extensão de widget, App Clip e aplicativo Apple Watch, e um framework `-dynamic` `-embed` — carrega um manifesto de privacidade, `PrivacyInfo.xcprivacy`, declarando as APIs de motivo obrigatório que o NSGo e o runtime do Go usam: padrões do usuário (`CA92.1`), carimbos de data/hora de arquivo (`C617.1`) e tempo de inicialização do sistema (`35F9.1`). `apple.privacy` adiciona os do próprio aplicativo: `accessed_apis`, os motivos de cada categoria, `tracking`, `tracking_domains` e `collected_data`, entradas de `NSPrivacyCollectedDataTypes` como a Apple as nomeia; um `PrivacyInfo.xcprivacy` em `resources/` é mesclado a eles em vez de substituído.

O Info.plist de cada pacote de iOS, tvOS e watchOS que `build` grava para dispositivos — o do aplicativo, de sua extensão de widget e do App Clip — carrega as chaves de SDK e `DT` do Xcode que o App Store Connect verifica, lidas do Xcode que o compila, e `UIRequiredDeviceCapabilities: [arm64]`; pacotes de simulador as omitem, e uma chave definida por `apple.info` mantém seu valor. `apple.multiple_scenes: true` define `UIApplicationSupportsMultipleScenes` no manifesto de cenas de um aplicativo iOS, que é falso por padrão: em um iPad, o usuário pode então abrir mais de uma janela do aplicativo, e cada uma exibe a visualização principal do aplicativo novamente, com estado próprio e os sinais e armazenamento compartilhados do aplicativo, até que o usuário a feche.

## Pacotes de ativos de loja

Declare diretórios de ativos grandes em `mobile.asset_packs`. Os arquivos dentro desses diretórios são entregues separadamente do Android App Bundle base e do aplicativo iOS. Os nomes dos pacotes começam com uma letra minúscula e podem conter letras minúsculas, dígitos e sublinhados.

```yaml
mobile:
  asset_packs:
    - {name: levels, dir: resources/levels, delivery: install-time}
    - {name: voices, dir: large-assets/voices, delivery: fast-follow}
```

Compile pacotes Android com `go tool nsgo build -channel store -target android_arm64`. Use `bundletool build-apks --local-testing` e `bundletool install-apks` para testar o bundle em um dispositivo. O NSGo abre pacotes `install-time` instalados. Os módulos `fast-follow` são incluídos para entrega pelo Play, e a leitura desses pacotes a partir do Play Asset Delivery SDK ainda está pendente.

No iOS, `go tool nsgo build -target ios` mapeia `install-time` para a política essencial da Apple e `fast-follow` para pré-busca (prefetch), tanto na primeira instalação quanto em atualizações. O Xcode 26 ou posterior compila o downloader de Background Assets. Use um `apple.app_group` compartilhado ou o padrão `group.<id>`. Tanto o `sign.profile` do aplicativo quanto o `sign.asset_packs_profile` da extensão `<id>.assetdownloader` precisam desse grupo. Envie os arquivos `.aar` de `dist/releases` junto com o IPA usando o fluxo de upload de pacotes de ativos do App Store Connect. [Criando pacotes de ativos gerenciados](https://developer.apple.com/documentation/backgroundassets/creating-managed-asset-packs)

A partir de uma goroutine, chame `mobile.AssetPackReady(ctx, "levels")` para verificar a prontidão e `mobile.OpenAssetPackFile("levels", "intro.map")` para abrir um arquivo relativo ao diretório declarado. Feche o leitor retornado após o uso. [Testando pacotes de ativos da Apple localmente](https://developer.apple.com/documentation/backgroundassets/testing-asset-packs-locally)

## Depósitos do Steam

```sh
go tool nsgo build -channel steam -target macos_universal,windows_x64,linux_x64
```

Defina `updates.channel: steam` para usar o canal por padrão. Selecione os alvos macOS, Windows e Linux. Envie cada diretório `dist/<name>-<version>-<target>` para o respectivo depósito do Steam, usando o pacote do aplicativo no macOS, o executável no Windows e Linux arm64 e `steam-launch.sh` no Linux x64 como opção de inicialização. O Steam cuida das atualizações. Os diretórios não contêm instaladores, atualizador próprio nem `steam_appid.txt`.

Depósitos Linux x64 incluem o GTK 4 e suas dependências para o Steam Linux Runtime 3.0 e 4.0. O inicializador os utiliza apenas quando o sistema não possui GTK 4.14 ou mais recente. Mantenha `nsgo-gtk/` ao lado do inicializador: seu diretório `licenses/` contém as licenças das bibliotecas, os códigos-fonte a partir dos quais foram compiladas e o script de compilação, o que a LGPL exige para GLib, Pango e GTK. O Linux arm64 precisa do GTK 4 disponível em seu runtime.

Para testes locais fora do cliente Steam, defina `steam: {app_id: 480}` em `nsgo.yaml`, substituindo 480 pelo seu Steamworks App ID. `go tool nsgo dev` grava o ID em `steam_appid.txt` em seu diretório de compilação nativo e inicia o aplicativo com esse diretório como diretório de trabalho. [API do Steamworks](https://partner.steamgames.com/doc/api/steam_api), [SteamPipe](https://partner.steamgames.com/doc/sdk/uploading).
