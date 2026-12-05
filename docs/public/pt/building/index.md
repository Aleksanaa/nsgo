---
title: Compilar
description: Compile os pacotes de lançamento de um app para cada destino e encontre o que distribuir.
group: Compilação e publicação
order: 30
---

```sh
go tool nsgo build
```

`build` grava um pacote de lançamento (release) com símbolos removidos para cada alvo listado em `nsgo.yaml`, em `dist/<name>-<version>-<target>`: um `.app`, um `.ipa`, um `.apk`, os diretórios de Windows e Linux ou um site web. `-target` substitui a lista, e `all` significa todos os alvos que precisam apenas de Go e Xcode; adicione `android_x64` quando um Android NDK estiver instalado, `miniprogram` — ou apenas `miniprogram_wechat`, `miniprogram_qq`, `miniprogram_alipay` ou `miniprogram_douyin` — para [miniprogramas](../extensions.md), `minigame` — ou apenas `minigame_wechat` ou `minigame_douyin` — para [minijogos](../extensions.md), e `harmonyos` para [HarmonyOS](../extensions.md), todos experimentais. `-run` inicia o pacote compilado para esta máquina ou o instala no iPhone, simulador ou dispositivo Android escolhido por `-device`.

Tudo o que deve ser distribuído vai parar em `dist/releases`, o único diretório que você precisa consultar:

| Em `dist/releases` | O quê |
| --- | --- |
| `*.dmg`, `*-setup.exe`, `*.deb`, `*.pkg.tar.gz`, `*.AppImage` | [Instaladores](installers.md) para macOS, Windows e Linux |
| `*.AppImage.zsync` | Controles de atualização delta para AppImageUpdate e inicializadores compatíveis |
| `*-ios.ipa`, `*-tvos.ipa`, `*.apk` | Os pacotes de iOS, tvOS e Android, para as lojas ou dispositivos |
| `*.pkg`, `*.msix`, `*.aab`, `*.flatpak`, `*.tar.gz` e `flatpak/` | Os [pacotes de loja](stores.md) de uma compilação `store` |
| `install.sh`, `install.ps1` | Scripts que instalam o aplicativo a partir dos [lançamentos do GitHub](publishing.md#publicar-no-github) |
| `appcast-<target>.xml` | Os feeds de [atualização](publishing.md#atualizações) que os aplicativos leem |
| `homebrew/<name>.rb`, `winget/` | [Manifestos de cask do Homebrew e winget](publishing.md#canais) para distribuição direta |
| `*-web.zip` | O site, para descompactar e servir como está |
| `miniprogram/<platform>/` | O projeto de cada miniprograma, para enviar pela respectiva ferramenta de desenvolvedor |

Cada arquivo é nomeado `<name>-<version>-<system>-<arch>`, como `hello-1.2.0-windows-x64-setup.exe`, para que os usuários encontrem o do seu sistema em uma página de lançamento, e vem acompanhado de seu `.sha256`. Uma compilação de outra versão esvazia o diretório primeiro; compilações da mesma versão, inclusive em outras máquinas, são adicionadas a ele. Os pacotes de simuladores e do watchOS permanecem em seus diretórios `dist/<name>-<version>-<target>`.

O site web inclui `.wasm.br` e `.wasm.gz` quando são menores que o módulo original. Habilite arquivos pré-comprimidos em hospedagens que os suportem. Sirva-os na URL original `.wasm` com `Content-Type: application/wasm`, o `Content-Encoding` correspondente e `Vary: Accept-Encoding`. O módulo original funciona em qualquer hospedagem estática. [Publicando na web](../web.md) aborda títulos semânticos, links do navegador, metadados por página e carregamento por CDN.

## Terminal

Execute o aplicativo em um terminal interativo com `go tool nsgo dev -target tui`. `go tool nsgo test -target tui` executa seus testes ali por meio de `nsgotest.Main`, um aplicativo por processo de teste. O terminal controla o tamanho: uma célula representa 8 por 16 pontos de layout. Escolha os estilos do seu aplicativo explicitamente; os componentes mantêm suas formas e tamanhos comuns. `examples/tui` demonstra campos, botões, atalhos e redimensionamento.

Compile um executável de console com `go tool nsgo build -target tui_macos_arm64`, ou o correspondente `tui_macos_x64`, `tui_windows_arm64`, `tui_windows_x64`, `tui_linux_arm64` ou `tui_linux_x64`. O grupo de compilação/verificação `tui` inclui todos os seis, e `all` também os inclui. Cada diretório de pacote contém o executável e os recursos; ele não possui instalador de interface gráfica. Todos os seis compilam apenas com Go, exceto que uma compilação de terminal para macOS que vincula um pacote com bibliotecas de macOS declaradas as assina de forma ad hoc num Mac; em outros sistemas, inclui-as como foram publicadas e exige que uma de arm64 já esteja assinada.

O backend suporta texto em células, planos de fundo, bordas sólidas, recorte, rolagem, foco e edição de texto. Ele usa a fonte e as cores do terminal; Control é `mod`, inclusive em um Mac. Ctrl+C copia dentro de um editor e encerra quando nenhum vínculo ou editor o consome. A colagem delimitada (bracketed paste) insere texto sem executar atalhos, e a área de transferência é local ao processo. Canvas, imagens, mídia, componentes nativos hospedados, menus/alertas do sistema, animações, zoom, modelagem bidirecional, reticências no início/meio e ponte com a área de transferência do sistema ainda não estão implementados. `base/terminal` continua sendo o controle de terminal incorporado em um aplicativo GUI.

Enquanto `nsgo dev` controla o terminal, os diagnósticos da ferramenta e do aplicativo vão para `.nsgo/tui.log`. Ao sair, a tela, o cursor e os modos do terminal são restaurados antes de retornar ao shell. Capturas de tela de testes de terminal rasterizam as células com uma fonte portátil fixa em vez de capturar o emulador; use asserções de texto para glifos Unicode ausentes nessa fonte.

## Avisos de licença

`nsgo build` coloca `THIRD_PARTY_NOTICES.txt` nos recursos do pacote independente. Ele inclui os textos de licença dos módulos Go usados por aquele alvo, do runtime Go e do runtime Java ou JavaScript empacotado pelo NSGo. Compilações web nomeiam o arquivo pelo seu conteúdo, como ocorre com outros recursos. Use `core.ThirdPartyNotices()` para exibir o mesmo texto em uma tela de créditos dentro do aplicativo. A função retorna uma string vazia em desenvolvimento, testes e compilações de bibliotecas incorporadas. [Declarações de bibliotecas nativas](../native-libraries.md) adicionam seus textos de licença originais aos mesmos avisos.

Por padrão, uma licença de terceiros desconhecida ou ausente falha a compilação e uma licença copyleft detectada emite um aviso. Módulos listados no workspace Go do aplicativo (`go.work`) são tratados como código próprio junto ao módulo do aplicativo: quaisquer arquivos de licença que contenham são incluídos e não disparam verificações de terceiros. Defina qualquer uma das regras como `error` ou `warn`. A lista `allow` isenta caminhos de módulo exatos de ambas as regras e mantém qualquer texto de licença que a compilação encontrou.

```yaml
licenses:
  unknown: error
  copyleft: warn
  allow: [example.org/reviewed-module]
```

## Incorporar em outro aplicativo

`-embed` empacota o aplicativo para um aplicativo iOS ou Android próprio: um XCFramework, de frameworks dinâmicos com `-dynamic`, ou um AAR cuja `NSGoView` ou `NsgoView` o exibe. Programas desktop em Go exibem aplicativos com `nsgo.NewView`, e páginas web com o `nsgo.js` do site, cujo host é o da página ou o nomeado por `web.host` em `nsgo.yaml`. Os `examples/embed-*` do repositório mostram cada caso; [Incorporação](../embedding.md) aborda o lado do host.
