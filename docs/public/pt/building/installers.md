---
title: Instaladores
description: Imagens de disco, instaladores do Windows e pacotes Linux, e programas de linha de comando entregues junto com o app.
group: Compilação e publicação
order: 83
---

## O que o build escreve

Para alvos de desktop, `build` escreve instaladores em `dist/releases`:

| Sistema | Instalador |
| --- | --- |
| macOS | Um `.dmg` para arrastar o app para Aplicativos, assinado e [notarizado](signing.md#notarizar) |
| Windows | Um `-setup.exe` que instala para o usuário, com atalho no menu Iniciar e desinstalador, [assinado](signing.md#assinar-pacotes-do-windows) quando configurado |
| Linux | Um `.deb` e um `.pkg.tar.gz` do Arch que instalam em `/opt/<slug>`, e um `.AppImage` que roda em qualquer lugar |

- `build.installers: false` (ou `-installers=false`) pula os instaladores; `build.skip_installers: [macos]` pula um sistema, como em um Mac sem tela, onde montar uma imagem de disco falha.
- O instalador do Windows compila só com Go, fala os idiomas do app e aceita `/S` para instalações silenciosas e `/D=<folder>` para a pasta.
- O AppImage precisa de FUSE e embute um localizador de atualização para o AppImageUpdate; envie o `.zsync` junto. `linux.appimage_update` o aponta para outro lugar.

## Imagens e metadados

```yaml
macos:
  dmg_background: assets/DMGBackground.png  # the disk image's window, which takes its size in points
  dmg_icon: assets/DMGIcon.png              # the disk image's icon: an .icns or a square PNG
windows:
  installer_icon: assets/Setup.png          # the setup program's icon: an .ico or a square PNG
  uninstaller_icon: assets/Uninstall.png    # the uninstaller's
```

- Um gêmeo `@2x` mantém o fundo da imagem de disco nítido. Deixe espaço para o ícone do app a um quarto da esquerda e para Aplicativos a um quarto da direita.
- Pacotes Linux escrevem metadados AppStream a partir de `linux.summary` e `linux.license`, para as lojas de software listarem o app. Arquivos em `linux.share` são instalados em `/usr/share`, como completions do shell.

## Comandos

Entregue programas de linha de comando junto com o app, cada um a partir de um pacote main Go:

```yaml
commands:
  - name: hello-cli             # the file's name, hello-cli.exe on Windows
    package: ./cmd/hello-cli    # a main package, built for each desktop target with CGO_ENABLED=0 and build.tags
    ldflags: [-X main.channel=beta]  # its own linker flags, after build.ldflags
windows:
  path: true                    # the installer puts the app's folder on the user's Path
```

| Sistema | Para onde vão |
| --- | --- |
| macOS | Em `Contents/MacOS`, assinados; o cask do Homebrew os liga ao `PATH` |
| Windows | Ao lado do `.exe`; `windows.path` coloca a pasta no `Path` do usuário |
| Linux | Em `/opt/<slug>`, ligados a partir de `/usr/bin` pelo `.deb` e pelo pacote Arch |

`core.App()` dá aos comandos o nome e a versão do app. As atualizações os substituem com o app. Pacotes de loja os deixam de fora.
