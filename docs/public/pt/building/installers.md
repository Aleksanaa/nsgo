---
title: Instaladores
description: Imagens de disco, instaladores do Windows e pacotes Linux para desktop, e os programas de linha de comando distribuídos ao lado do app.
group: Compilação e publicação
order: 33
---

Para os alvos de desktop, `build` grava em `dist/releases` aquilo a partir do qual os usuários instalam o aplicativo, cada um com um checksum `.sha256`:

| Alvo | Instalador |
| --- | --- |
| macOS | `<name>-<version>-macos-<arch>.dmg`, uma imagem de disco exibindo o aplicativo, uma seta e um link para Applications para arrastá-lo, assinada com `sign.identity` e [autenticada (notarize)](signing.md#autenticar-notarize) |
| Windows | `<name>-<version>-windows-<arch>-setup.exe`, um instalador nativo do Windows que instala para o usuário — novamente na pasta que o usuário escolheu antes, fechando o aplicativo se estiver em execução — com um atalho no menu Iniciar, um atalho opcional na área de trabalho e um desinstalador que remove apenas o que instalou, [assinado com `sign.certificate`](signing.md#assinar-pacotes-windows) onde o aplicativo assina pacotes Windows; `windows.command_line` também instala o companheiro `.com` e coloca a pasta do aplicativo no `Path` do usuário, para que consoles abertos após a instalação executem o comando do aplicativo, enquanto Win+R, que também encontra o companheiro, inicia o aplicativo e fecha o console que abriu; o desinstalador retira a pasta do `Path` somente se um instalador a adicionou, nunca uma entrada que você já tinha |
| Linux | `<name>-<version>-linux-<arch>.deb` para Debian e Ubuntu, e `<name>-<version>-linux-<arch>.pkg.tar.gz` para Arch Linux, que instalam o aplicativo em `/opt/<slug>` com um comando, links para seus [comandos](#comandos), sua entrada de desktop e ícone (o pacote Arch inclui `.MTREE` para `pacman -Qkk`), e `<name>-<version>-linux-<arch>.AppImage`, que roda em qualquer distribuição sem instalação |

O instalador e o desinstalador do Windows são compilados apenas com Go, em qualquer sistema, e usam diálogos nativos do Windows. Eles falam os idiomas dos catálogos do aplicativo para os quais têm traduções, incluindo chinês simplificado e tradicional, escolhendo o idioma da interface do sistema; `/LANG=<LCID>` escolhe um para uma única execução, como `/LANG=2052` para chinês simplificado. `/S` instala ou desinstala silenciosamente, um `/D=<folder>` final escolhe a pasta, com espaços inclusive, e `/RELAUNCH` abre o aplicativo após uma atualização. Sem `/D`, uma atualização instala na pasta da instalação que ela substitui. `-installers=false` ou `build.installers: false` compila apenas os pacotes.

Os instaladores aceitam imagens e ícones próprios do aplicativo; caso contrário, cada um usa o ícone do aplicativo ou a imagem embutida:

```yaml
macos:
  dmg_background: assets/DMGBackground.png  # the disk image's window, which takes its size in points
  dmg_icon: assets/DMGIcon.png              # the disk image's icon: an .icns or a square PNG
windows:
  installer_icon: assets/Setup.png          # the setup program's icon: an .ico or a square PNG
  uninstaller_icon: assets/Uninstall.png    # the uninstaller's
```

Um PNG de fundo com um gêmeo com o dobro do tamanho, como `DMGBackground@2x.png`, permanece nítido em telas Retina. O ícone do aplicativo fica a um quarto da esquerda, Applications a um quarto da direita, cada um com seu nome centralizado de cima a baixo, onde a imagem embutida desenha sua seta; deixe espaço para eles em um fundo próprio. Os pacotes Linux não têm imagens próprias; eles instalam o ícone do aplicativo.

Os pacotes Linux também instalam os metadados AppStream do aplicativo, `/usr/share/metainfo/<id>.metainfo.xml`, pelos quais as centrais de software o listam, escritos a partir de `linux.summary`, `linux.license`, se definido, e os nomes do aplicativo, com `Utility` como categoria quando `linux.categories` não nomeia nenhuma; o AppImage os mantém em `usr/share` do seu AppDir, ao lado de um link para sua entrada de desktop em `usr/share/applications`, que os metadados nomeiam. Arquivos que o sistema lê de `/usr/share`, como metadados mais ricos, mais entradas de desktop, autocompletar de shell ou páginas de manual, vão no diretório que `linux.share` nomeia, relativo a `nsgo.yaml`: o `.deb` e o pacote Arch instalam sua árvore sob `/usr/share`, e o AppImage sob `usr/share` do seu AppDir. Seu `metainfo/<id>.metainfo.xml` substitui o que o NSGo escreve, e um arquivo em um caminho que o próprio pacote escreve, como a entrada de desktop ou o ícone do aplicativo, falha a compilação. Arquivos em `resources/`, qualquer que seja o nome, permanecem ao lado do executável em `/opt/<slug>`, e os Flatpaks de compilações de loja usam apenas os metadados do NSGo.

O AppImage precisa de FUSE, que a maioria das distribuições possui, e obtém o GTK 4 do sistema, como fazem os pacotes; seu runtime é baixado uma única vez para o cache do usuário.

AppImages incorporam um localizador `gh-releases-zsync` usando `release.github` ou o remoto `origin` do GitHub, selecionando o lançamento estável mais recente e a arquitetura deste aplicativo. Envie cada `.AppImage` com seu arquivo `.AppImage.zsync` gerado. Para outro host, defina `linux.appimage_update` como `zsync|https://example.com/latest.AppImage.zsync`, uma URL estável servida com suporte a intervalos HTTP (HTTP range); ele também aceita `gh-releases-zsync|owner|repo|latest-pre|name-*-linux-x64.AppImage.zsync` para um canal de pré-lançamento. Uma string vazia explícita desabilita a descoberta incorporada; sem um repositório GitHub ou um localizador configurado, ela também fica vazia. O arquivo `.zsync` ainda é gerado, separadamente do appcast assinado.

## Comandos

Um aplicativo pode distribuir programas de linha de comando ao lado de seu executável de desktop, como uma CLI que opera sobre os dados do aplicativo. Liste-os em `commands`, cada um compilado a partir de um pacote `main` Go:

```yaml
commands:
  - name: hello-cli             # the file's name, hello-cli.exe on Windows
    package: ./cmd/hello-cli    # a main package, built for each desktop target with CGO_ENABLED=0 and build.tags
    ldflags: [-X main.channel=beta]  # its own linker flags, after build.ldflags
windows:
  path: true                    # the installer puts the app's folder on the user's Path
```

Um nome contém letras, dígitos, `-` e `_`, e não pode ser igual ao executável do aplicativo, ao seu comando Linux, `Uninstall`, `AppRun` ou ao de outro comando em qualquer caixa (maiúsculas/minúsculas). `macos_universal` une as duas compilações macOS de cada comando, assim como une as do aplicativo.

Um pacote vincula com `build.ldflags` e `-ldflags`, depois seus próprios `ldflags`, cujos valores `-X` vencem, e por fim a identidade do aplicativo, de modo que `core.App()` fornece ao comando o nome, ID, versão e número de compilação de `nsgo.yaml`, assim como fornece ao aplicativo. Um comando que não importa `core` recebe a versão com `-X`, como `-ldflags "-X main.version=1.2.0"` em `build`, que tanto o aplicativo quanto seus comandos recebem.

| Pacote | Comandos |
| --- | --- |
| macOS | Em `Contents/MacOS`, assinados antes do aplicativo como estão, como `<id>.<command>`: ad hoc ou com `sign.identity`, hardened runtime e carimbo de data/hora, para que o aplicativo seja [autenticado (notarize)](signing.md#autenticar-notarize), mas sem os entitlements do aplicativo. A imagem de disco não coloca nada no `PATH`; o [cask do Homebrew](publishing.md#canais) vincula cada comando, e o usuário pode vincular `/Applications/<name>.app/Contents/MacOS/<command>` por conta própria |
| Windows | `<command>.exe` ao lado de `<name>.exe`, [assinado](signing.md#assinar-pacotes-windows) como está, que o instalador instala e seu desinstalador remove; com `windows.path` o instalador também coloca a pasta no `Path` do usuário, como faz `windows.command_line`, para que consoles abertos após a instalação encontrem os comandos. Um comando que uma atualização renomeia ou remove permanece na pasta, assim como um arquivo que o aplicativo não distribui mais, pois o desinstalador remove apenas o que sua versão instalou |
| Linux | Em `/opt/<slug>` com um link `/usr/bin/<command>` de propriedade do `.deb` e do pacote Arch, de modo que remover o pacote o remove, e dpkg e pacman se recusam a instalar sobre o de outro pacote; o AppImage os mantém ao lado do aplicativo e não coloca nada no `PATH` |

Os instaladores, seus checksums e os appcasts de [atualização](publishing.md#atualizações) carregam os comandos assim como carregam os outros arquivos do aplicativo, de modo que uma atualização os substitui junto com o aplicativo. [Pacotes de loja](stores.md) os omitem, pois o sandbox da Mac App Store, o MSIX e o Flatpak executam apenas o próprio executável do aplicativo.
