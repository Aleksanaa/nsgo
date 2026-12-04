---
title: nsgo.yaml
description: "O arquivo de projeto que toda compilação lê: destinos, flags e tags de compilação, versões mínimas do sistema, ícones e a tela de abertura."
group: Compilação e publicação
order: 31
---

```yaml
name: Hello
id: dev.example.hello   # the bundle ID; without it, dev.nsgo. and the name's letters and digits
version: 0.1.0
build_number: 1         # CFBundleVersion and Android's versionCode; else from version
# copyright: © 2026 Example  # the Windows executable's details and installer, and the macOS About panel
# appearance: dark      # light or dark whatever the system's
# i18n: { dir: locales, source: en }  # the app's catalogs and the language they are written in
icon:
  apple: assets/AppIcon.icon  # macOS, iOS and watchOS, or an .icns for macOS
  windows: assets/IconWindows.png  # optional Windows artwork
  linux: assets/IconLinux.png      # optional Linux artwork
  png: assets/Icon.png        # every other target
  tvos: assets/AppIconTV.brandassets  # the Apple TV's layered icon and top shelf art, or a wide PNG
  watchos: assets/AppIconWatch.icon   # the Apple Watch's own, drawn in circles, or a square PNG
  android:
    png: assets/IconAndroid.png  # optional bitmap; valid without adaptive layers
    foreground: assets/IconForeground.png  # Android's adaptive icon: 432 px, the logo within the center 264 px
    background: "#1F1F1F"                 # a color or a square PNG
    monochrome: assets/IconMonochrome.png  # optional: the shape Android 13's themed icons tint
dev:
  target: native        # native, web, ios, ios_simulator, tvos, tvos_simulator, watchos, watchos_simulator, android, harmonyos or miniprogram_<platform>
  hot_reload: true      # false builds once, watching no files
  # icon: { png: assets/Icon-dev.png }  # replaces icon's files in dev's builds; defaults to assets/*-dev.*
build:
  output: dist
  tags: []              # Go build tags every build, test and check of the app takes, such as timetzdata
  ldflags: []           # the app's own linker flags, such as -X main.releaseDate=2026-11-17
  open: false           # true opens the output directory after building
  installers: true      # false leaves out the disk image, the Windows installer and the Linux packages
  jobs: 0               # how many targets build at once; 0 is half the CPUs, 1 one after another
  targets: [macos_arm64, macos_x64, windows_arm64, windows_x64, linux_arm64, linux_x64, ios, ios_simulator, tvos, tvos_simulator, watchos, watchos_simulator, android_arm64, web]
# apple: { sign_in_with_apple: true }  # the Sign in with Apple entitlement, for iOS, tvOS and Mac App Store builds
# apple: { purchases: true }  # StoreKit's library, which in-app purchases go through, in macOS, iOS and tvOS packages
# apple: { privacy: { accessed_apis: { NSPrivacyAccessedAPICategoryDiskSpace: [E174.1] }, tracking: false } }  # add required-reason APIs and tracking declarations to PrivacyInfo.xcprivacy
# apple: { requires_full_screen: false }  # let an iPad run the app in Split View, Slide Over and Stage Manager, in all four orientations
# apple: { orientations: [portrait, landscape_left] }  # the orientations a full-screen app takes on an iPad
# apple: { multiple_scenes: true }  # let an iPad open more than one window of the app, each showing the main view with its own state
# apple: { info: { UIBackgroundModes: [audio] } }  # background playback for iOS Picture in Picture
# android: { permissions: [REQUEST_INSTALL_PACKAGES] }  # manifest permissions beyond the runtime's
# android: { recording: true }  # the microphone service microphone.RecordWAV records in, with RECORD_AUDIO, the foreground-service permissions and POST_NOTIFICATIONS, which RecordWAV asks for so its notification shows from Android 13; a refusal still records
# android: { uses_cleartext_traffic: true }  # allow plain HTTP to any host in the APK and App Bundle
# android: { background_downloads: true }  # dataSync foreground service for cx.Download
# android: { background_motion: true }  # explicit finite motion shortService; streams also need a notification title
# android: { loopback_cleartext: true }  # allow plain HTTP to loopback in the APK and App Bundle
# commands: [{ name: hello-cli, package: ./cmd/hello-cli }]  # command-line programs the desktop packages ship beside the app: see Commands
# windows: { command_line: true }  # add <name>.com, a console companion that forwards arguments and streams to <name>.exe; not in store builds
# windows: { path: true }  # the installer puts the app's folder on the user's Path, so consoles find its commands
# windows: { publisher: Example Ltd }  # the company the Windows executable's details, its installer and the uninstall entry name; else windows.store.publisher_name
# linux: { maintainer: "Jane Doe <jane@example.com>" }  # the Linux packages' maintainer, else the app's name
# linux: { categories: [Office, Dictionary] }  # the freedesktop menu categories of the app's desktop entry, at least one a main category such as Office, Utility or Game, else menus file it under Other; your own start with X-
# linux: { share: packaging/share }  # files the .deb and Arch package install under /usr/share and the AppImage in its usr/share, such as metainfo/<id>.metainfo.xml or bash-completion/completions/<command>
# linux: { depends: { deb: [gstreamer1.0-plugins-good], arch: [gst-plugins-good] }, recommends: { deb: [gstreamer1.0-libav], arch: ["gst-libav: H.264 and AAC video"] } }  # packages the .deb and Arch package also depend on and recommend, after GTK 4 and WebKitGTK 6, each as dpkg or pacman writes it
# release: { github: me/hello }  # the GitHub repository the install scripts and updates install from, else the Git remote origin's; tag_prefix: v by default
# updates: { key: <public key> }  # how the app updates, by platform and channel: see Updates
# store: { dir: store }           # store listings directory (YAML and Markdown per language)
# miniprogram: { appid: { wechat: wx0123456789abcdef, alipay: "2021000000000000" }, custom_navigation: false }  # the mini programs'
```

## Destinos

Um nome simples de sistema operacional em `targets` — ou em `nsgo build -target` e `nsgo check -target` — representa suas arquiteturas (`windows` é `windows_arm64` e `windows_x64`; `android` é apenas `android_arm64`, pois a compilação x86_64 requer um NDK). `macos_universal`, que `macos` e `all` omitem, compila ambas as arquiteturas do macOS e as une em um único aplicativo, incluindo suas bibliotecas e widgets. O canal Steam usa o pacote de aplicativo universal. Compilações de instalador o envolvem em uma única imagem de disco, com um único feed Sparkle no canal direto. `nsgo test -target` também aceita o nome da arquitetura para a qual seus testes rodam: a de um sistema operacional desktop na arquitetura desta máquina e a do Android em `arm64`, portanto `windows_x64` executa o alvo `windows` em uma máquina Windows x64, enquanto uma arquitetura para a qual o alvo não roda é recusada informando o nome a usar.

## Flags, tags e flags do linker

Flags substituem os valores que nomeiam, como `-target`, `-version` ou `-output`; `-h` lista todas elas.

`build.ldflags` contém as próprias flags de vinculador do aplicativo, cada uma escrita como `-ldflags` de `go build` a aceita, como `-X main.releaseDate=2026-11-17` ou `-X 'main.channel=beta builds'`. Toda compilação que vincula o aplicativo as utiliza: `dev` e suas recargas, `build` inclusive com `-embed` e `test` inclusive com `-target`, em todos os alvos. `-ldflags` em `build` e `test` adiciona a elas em vez de substituí-las, podendo ser repetida para mais flags. Elas vêm antes das próprias flags `-X` da ferramenta, e o vinculador mantém a última definição de uma variável, de modo que o nome, o ID e a versão em `core.App` continuam sendo os de `nsgo.yaml`. A ferramenta passa ao Go seu próprio `-ldflags`, o que substitui o que houver em `GOFLAGS`, portanto flags de vinculador pertencem a este campo; o `-ldflags` após o diretório em um `test` headless é o de `go test` e substitui todos eles.

Todo comando `go` que a ferramenta executa para o aplicativo utiliza `build.tags`, em `dev` e suas recargas, `build` inclusive com `-embed`, `test` inclusive com `-target` e `check`, em todos os alvos. As próprias tags do NSGo, como `nsgodev` em `dev` ou `nsgotest` em testes de alvo, são adicionadas a elas, assim como as tags de `-tags` em `GOFLAGS`, que de outra forma seriam substituídas; o restante de `GOFLAGS` se aplica como está.

Toda compilação também aceita as próprias flags do NSGo ao iniciar, como `--nsgo-fps` ([Execução e depuração](../debugging.md#flags-de-toda-compilação)). Em `nsgo dev`, Command/Control+R recarrega a partir de qualquer janela aberta e permanece disponível após o fechamento da visualização principal quando outra janela mantém uma função do aplicativo em execução.

## Versões mínimas do sistema

`apple.info.LSMinimumSystemVersion` eleva o mínimo do pacote macOS, e `apple.info.MinimumOSVersion` eleva o do pacote iOS, tvOS ou watchOS selecionado. Escreva strings de versão entre aspas, como `"14.2"` ou `"18.0"`, com uma a três partes numéricas. Os pisos do runtime são macOS 13.0 (Go 1.27), iOS 15.0, tvOS 17.0 e watchOS 26.0; valores menores ou malformados falham. A chave móvel deve atender ao piso de cada alvo móvel selecionado. App Clips mantêm seu próprio `app_clip.minimum`. Os valores chegam aos metadados do pacote, compilação de ativos, projetos de assinatura e vinculador do aplicativo; frameworks iOS incorporados também os usam, com Mac Catalyst em pelo menos 16.0 para o runtime macOS 13 do Go.

## Ícones

`icon.windows` e `icon.linux` selecionam PNGs quadrados para seus pacotes de aplicativo, artes de instalador e logotipos de loja. Eles usam por padrão `assets/IconWindows.png` e `assets/IconLinux.png` e, na ausência deles, recorrem a `icon.png`; `dev.icon` aceita as mesmas configurações e arquivos padrão `-dev`. `icon.android.png` seleciona um bitmap Android de forma independente, inclusive quando nenhuma camada adaptativa está configurada. Outros alvos mantêm o fallback compartilhado `icon.png`.

O ícone de uma Apple TV é um cartão em camadas, não um quadrado: `tvos` aceita o `.brandassets` do Xcode, suas pilhas de `App Icon` e imagens de top shelf, ou uma imagem larga como 1280×768, que a ferramenta desenha ajustada ao cartão sobre sua cor de borda e centraliza nas imagens de top shelf. Sem nenhum dos dois, o PNG ocupa três quartos da altura do cartão. Um Apple Watch mascara seu ícone em um círculo, portanto `watchos` aceita um `.icon` desenhado para os círculos do watchOS ou um PNG quadrado; sem ele, o aplicativo usa `apple` e depois `png`. Ambos recorrem a `assets/AppIconTV.*` e `assets/AppIconWatch.*`, assim como `apple` e `png`.

No Android, `icon.android.foreground` e `background` tornam o ícone do inicializador adaptativo, para que os inicializadores o mascarem no formato deles e o movam como quiserem em vez de encolher `png` em uma placa própria. Cada camada tem 108 dp quadrados, um PNG escalado para 432 px; o inicializador exibe os 72 dp centrais, 288 px, e os mascara em uma forma que pode cortar tudo fora dos 66 dp centrais, 264 px, portanto mantenha o logotipo dentro desse círculo e deixe o fundo preencher todo o quadrado. `background` é um PNG ou uma cor como `"#1F1F1F"`. `monochrome`, uma forma cujo alfa é tudo o que importa, é o que o Android 13 e posteriores tingem quando o usuário ativa ícones temáticos; sem ela, o ícone mantém suas cores ali. O pacote mantém `icon.android.png`, ou então `icon.png`, como o ícone bitmap simples, que nenhum inicializador do Android 9 ou posterior — o mais antigo em que o NSGo roda — escolhe acima do adaptativo; sem `png`, a ferramenta o desenha a partir do primeiro plano sobre o fundo. Sem camadas adaptativas, o inicializador exibe o bitmap do Android ou o `png` compartilhado.

## Tela de inicialização

Defina `launch_screen` para exibir um fundo opaco, um PNG centralizado ou ambos no iOS e no Android 12 ou posterior. Os caminhos de imagem são relativos a `nsgo.yaml`. A imagem se ajusta proporcionalmente dentro de 128 × 128 pontos ou dp. Um PNG transparente com o maior lado tendo pelo menos 512 pixels a mantém nítida em telas de alta densidade.

```yaml
launch_screen:
  background: "#F5F1EA"
  image: assets/Launch.png
  dark:
    background: "#201C26"
    image: assets/LaunchDark.png
```

O sistema seleciona a aparência, a menos que `appearance` a fixe. Omita qualquer um dos campos de `dark` para reutilizar o valor correspondente. Um fundo ou imagem omitido mantém o padrão da plataforma. Aplicativos incorporados obtêm sua tela de inicialização do host.

## HTTP sem criptografia no Android

`android.uses_cleartext_traffic: true` habilita um APK ou App Bundle para HTTP simples para qualquer host, definindo tanto a flag do manifesto quanto sua política de segurança de rede. Sem essa habilitação, `android.loopback_cleartext: true` permite HTTP simples apenas de `localhost`, `127.0.0.1` e `::1`, como vídeos servidos pelo próprio aplicativo. A política somente de loopback nega tráfego em texto claro para outros hosts; a habilitação para todos os hosts tem precedência quando ambas as configurações são verdadeiras. Para um AAR incorporado, configure a política de segurança de rede do Android do aplicativo host.

## Classes nativas do Android

Liste classes Android pré-compiladas no `nsgo.yaml` do aplicativo para usar uma View personalizada a partir de `core.Native`.

```yaml
android:
  classes: [java/BadgeView.jar, java/Helpers.dex]
```

Os caminhos são relativos a `nsgo.yaml`, a menos que sejam absolutos. Cada caminho nomeia um arquivo `.dex` ou um JAR contendo os `classes.dex`, `classes2.dex` e shards posteriores na raiz do D8. Prepare esses arquivos com D8 usando `--min-api 28`. Em arm64, o NSGo compila o APK ou App Bundle a partir desses arquivos pré-compilados apenas com Go. Sessões de desenvolvimento Android recompilam quando um arquivo listado muda. Para um AAR incorporado, o build Android do host fornece suas dependências Java. [Documentação do D8](https://developer.android.com/tools/d8)

O [exemplo nativo do Android](https://github.com/nsgo-dev/nsgo/tree/main/examples/android-native) registra uma classe com um construtor público de `Context` e a configura com uma prop Go.
