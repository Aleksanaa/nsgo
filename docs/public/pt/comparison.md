---
title: Comparado com outros frameworks
description: Onde o NSGo se encaixa ao lado do NSH, MyGo e outros frameworks de interface, e do que ele abre mão.
order: 2
---

O NSGo faz três escolhas: apps são escritos em Go, cada plataforma os desenha com suas próprias views, e uma base de código cobre celulares, desktops e web.

## Visão geral

| Framework | Linguagem | Desenha com | Alvos |
| --- | --- | --- | --- |
| NSGo | Go; TSX com NSGo TSX | As views de cada plataforma | iOS, App Clips, tvOS, watchOS, Android, macOS, Windows, Linux, web; HarmonyOS, miniprogramas e minijogos, em caráter experimental |
| [NSH](https://nsh.dev) | Rust, TSX | As views de cada plataforma | iOS, Android, macOS, Windows, Linux, web, apps GPUI, terminais; HarmonyOS e miniprogramas do WeChat por plataformas da comunidade |
| [MyGo](https://github.com/egoist/mygo) | Go, páginas web | Seu próprio renderizador GPU, ou a webview do sistema | macOS, Windows, Linux, iOS, Android, web |
| [Fyne](https://fyne.io), [Gio](https://gioui.org) | Go | Seu próprio renderizador | Desktops, celulares, web |
| [Wails](https://wails.io) | Go, páginas web | A webview do sistema | Desktops; suporte experimental para iOS, Android e builds de servidor web na v3 |
| [Flutter](https://flutter.dev) | Dart | Seu próprio renderizador | Celulares, desktops, web |
| [Compose Multiplatform](https://www.jetbrains.com/compose-multiplatform/) | Kotlin | Seu próprio renderizador; o Compose do Android | Celulares, desktops, web |
| [React Native](https://reactnative.dev) | JavaScript, TSX | As views de cada plataforma | iOS, Android; outros por plataformas da comunidade |
| [.NET MAUI](https://dotnet.microsoft.com/apps/maui) | C# | Os controles de cada plataforma | iOS, Android, macOS, Windows |
| [Avalonia](https://avaloniaui.net) | C# | Seu próprio renderizador | Desktops, celulares, web |
| [Qt](https://www.qt.io) | C++, QML | Seu próprio renderizador | Desktops, celulares, web (WebAssembly), dispositivos embarcados |
| [Electron](https://www.electronjs.org), [Tauri](https://tauri.app) | Páginas web; Rust no Tauri | Um Chromium embutido; a webview do sistema no Tauri | Desktops; celulares no Tauri |

## Pontos fortes

- **Views nativas.** Texto, entrada, seleção, rolagem, acessibilidade e menus são os da plataforma.
- **Pequeno e rápido.** Nos [benchmarks](https://nsgo.dev/benchmarks/), um app contador fica com cerca de 8 MB em desktops e é o que inicia mais rápido.
- **Só Go.** Sem C, sem cgo e sem motor JavaScript.
- **Todas as plataformas a partir de um Mac.** Go e Xcode compilam todos os alvos, sem Android SDK nem toolchain do Windows.
- **Um comando para cada arquivo de release**: instaladores assinados, pacotes de loja e [atualizações](building/publishing.md#atualizações) ([compilação](building/index.md)).
- **Embutível** em apps iOS, Android, desktop e web existentes ([incorporação](embedding.md)).
- **Um ciclo rápido.** Salvar recompila e reinicia o app ([executar e depurar](debugging.md)).
- **Um conjunto de testes** que age como usuários, sem janela ou em cada plataforma ([testes](testing.md)).
- **Incluídos**: [localização](localization.md), [shaders em Go](canvas.md#shaders) e TSX pelo [NSGo TSX](https://github.com/nsgo-dev/nsgo-tsx).
- **Jogos 2D e 3D.** O [NSGo Game](https://nsgo.dev/game/) desenvolve jogos 2D e 3D multiplataforma em Go para macOS, iOS, Windows, Linux, Android, web e [minijogos](building/mini-games.md) do WeChat e Douyin.
- **Miniprogramas.** Compile para WeChat, QQ, Alipay e Douyin, com divisão automática de módulos WebAssembly grandes em subpacotes para respeitar o limite de 2 MB do pacote principal ([miniprogramas](building/mini-programs.md)).

## Pontos fracos

- **Um ecossistema pequeno** de componentes, exemplos e respostas.
- **As plataformas diferem um pouco**, como acontece com views nativas, então verifique o app em cada uma.
- **O TSX é interpretado**, mais lento que os motores do React Native ou do Electron.

## NSH

O NSGo traz o design do NSH ([status](index.md#status)).

- **Escolha o NSGo** para usar Go em vez de Rust ou TSX, para compilar tudo a partir de um Mac, ou pelo que o NSGo acrescenta: shaders em Go, ícones, um terminal, janelas, ícones de bandeja e o `ui` estilizado.
- **Escolha o NSH** por um projeto mais maduro, seu backend GPUI ou Android de 32 bits.

## MyGo

Os dois são Go sem cgo e cobrem desktops, celulares e web. O MyGo desenha sua própria interface na GPU a cada quadro ou exibe páginas web na webview do sistema; o NSGo atualiza views nativas da plataforma.

- **Escolha o MyGo** para apps idênticos em todo lugar na GPU, ou views de páginas web que chamam Go.
- **Escolha o NSGo** para views nativas de plataforma com texto, entrada e acessibilidade do sistema, [miniprogramas](building/mini-programs.md) e [minijogos](building/mini-games.md), ou jogos 2D e 3D multiplataforma com o [NSGo Game](https://nsgo.dev/game/).

## Outros

- **Fyne e Gio** (Go) desenham tudo sozinhos e não parecem nativos.
- **Wails** (Go) mostra uma página web na webview do sistema em desktops, com suporte experimental para iOS, Android e builds de servidor web na v3.
- **Flutter e Compose Multiplatform** desenham cada pixel: maduros e idênticos em todo lugar, mas não nativos.
- **React Native** também controla views nativas, com o maior ecossistema, focado em celulares e JavaScript.
- **.NET MAUI** envolve controles nativos em C#, sem Linux nem web. **Avalonia** desenha por conta própria.
- **Qt** é maduro e alcança desktops, celulares, web (WebAssembly) e dispositivos embarcados, em C++ ou QML.
- **Electron e Tauri** mostram páginas web, ao custo de memória e de uma sensação de web.

## Como escolher

Escolha o NSGo para um app nativo em celulares, desktops e web a partir de uma base de código Go, se um projeto jovem servir para você. Para lançar logo sobre uma API estável, escolha um framework maduro: Flutter ou React Native para celulares, Wails ou Tauri para desktops.
