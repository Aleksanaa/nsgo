---
title: Compilação
description: Compile pacotes de release para cada alvo e encontre o que distribuir.
group: Compilação e publicação
order: 80
---

## Compilar

```sh
nsgo build
```

`build` escreve um pacote de release para cada alvo em `build.targets` do `nsgo.yaml`.

- `-target` escolhe outros; `all` significa todo alvo que só precisa de Go e Xcode.
- Alvos experimentais: `miniprogram` e [miniprogramas](mini-programs.md), `minigame` e [minijogos](mini-games.md), e `harmonyos` para [HarmonyOS](harmonyos.md). `android_x64` precisa de um Android NDK.
- `-run` inicia o build nesta máquina, ou o instala no dispositivo que `-device` escolhe.

## O que distribuir

Tudo vai para `dist/releases`:

| Em `dist/releases` | O quê |
| --- | --- |
| `*.dmg`, `*-setup.exe`, `*.deb`, `*.pkg.tar.gz`, `*.AppImage` | [Instaladores](installers.md) para macOS, Windows e Linux |
| `*.AppImage.zsync` | Controles de atualização delta para o AppImageUpdate e launchers compatíveis |
| `*-ios.ipa`, `*-tvos.ipa`, `*-watchos.ipa`, `*.apk` | Os pacotes de iOS, tvOS, watchOS e Android, para as lojas ou dispositivos |
| `*.pkg`, `*.msix`, `*.aab`, `*.flatpak`, `*.tar.gz` e `flatpak/` | Os [pacotes de loja](stores.md) de um build `store` |
| `install.sh`, `install.ps1` | Scripts que instalam o app a partir dos [releases do GitHub](publishing.md#publicar-no-github) |
| `appcast-<target>.xml` | Os feeds que os apps leem para se [atualizar](publishing.md#atualizações) |
| `homebrew/<name>.rb`, `winget/` | [Manifestos de cask do Homebrew e winget](publishing.md#canais) para releases diretos |
| `*-web.zip` | O site, para descompactar e servir como está |
| `miniprogram/<platform>/` | O projeto de cada miniprograma, para enviar pela ferramenta de desenvolvimento |
| `minigame/<platform>/` | O projeto de cada minijogo, para enviar pela ferramenta de desenvolvimento |

Os arquivos se chamam `<name>-<version>-<system>-<arch>`, como `hello-1.2.0-windows-x64-setup.exe`, cada um com um `.sha256` ao lado. Um build de outra versão esvazia a pasta antes.

O build web inclui `.wasm.br` e `.wasm.gz` pré-comprimidos; veja [Publicar na web](../web.md) para servi-los.

## Downloads de empacotamento fixados

`nsgo fetch -target linux_x64,macos_arm64,windows_x64` lista os arquivos que o `build` baixa para empacotar, com URLs e checksums. Para CI offline, coloque-os em uma pasta e aponte `NSGO_DOWNLOADS_DIR` para ela. Isso não cobre módulos Go nem [arquivos nativos de bibliotecas](../libraries.md#bibliotecas-de-pacotes-go).

## Terminal

`nsgo dev -target tui` executa o app em um terminal, e `nsgo build -target tui_macos_arm64` (ou outro alvo `tui_`) compila um executável de console. Uma célula tem 8 por 16 pontos. Texto, bordas, rolagem, foco e edição funcionam; canvas, imagens, mídia e animação ainda não. Enquanto o `dev` ocupa o terminal, os logs vão para `.nsgo/tui.log`. Veja `examples/tui`.

## Avisos de licença

`build` coloca `THIRD_PARTY_NOTICES.txt` no pacote, com as licenças de tudo que o app vincula. `core.ThirdPartyNotices()` o retorna, para uma tela de créditos.

Uma licença desconhecida faz o build falhar e uma copyleft gera um aviso. Mude as regras, ou permita um módulo que você revisou:

```yaml
licenses:
  unknown: error
  copyleft: warn
  allow: [example.org/reviewed-module]
```

## Incorporar em outro app

`-embed` empacota o app para o seu próprio app iOS ou Android, como XCFramework ou AAR. Veja [Incorporação](../embedding.md).
