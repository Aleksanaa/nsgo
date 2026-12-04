---
title: Integração com o sistema
description: Abrir ao iniciar a sessão, abrir documentos e links, receber compartilhamentos, prévias no QuickLook e App Clips.
group: Compilação e publicação
order: 32
---

## Iniciar no login

`desktop.SetLaunchAtLogin(cx, on)` registra o aplicativo no mecanismo de login da plataforma, e `desktop.LaunchAtLogin(cx, done)` o lê. Um MSIX compilado pela ferramenta atual inclui automaticamente uma tarefa de inicialização desabilitada; habilitá-la respeita a opção de aplicativos de inicialização do usuário e a política do administrador. Instalações comuns de Windows e Linux mantêm seu valor Run e entrada de inicialização automática XDG. O macOS usa o serviço de login nativo do pacote do aplicativo.

O Flatpak solicita o portal Background, que pode pedir consentimento, sem conceder acesso aos arquivos de configuração do host. Uma leitura subsequente aguarda a resposta nativa. O portal não possui consulta de inicialização somente leitura: leituras no Flatpak retornam apenas a última resposta confirmada nesta execução, falso antes de uma, e não conseguem detectar uma alteração fora do aplicativo nem recuperar a configuração na próxima execução.

Um Snap empacotado externamente declara o nome do arquivo de autostart em seu aplicativo:

```yaml
apps:
  app:
    command: bin/app
    autostart: app.desktop
```

O NSGo grava esse nome de arquivo em `$SNAP_USER_DATA/.config/autostart`, que o snapd inicia por meio do wrapper do aplicativo. `desktop.LaunchedAtLogin(cx)` distingue uma inicialização por login antes de o aplicativo ser construído, incluindo uma ativação de StartupTask de MSIX.

## Tipos de arquivo

`file_types` registra os documentos que um aplicativo abre: pelo Finder, pelo Dock e por Abrir Com no macOS, pelo Abrir Com do Explorer via instalador do Windows ou MSIX no Windows, pela entrada de desktop dos pacotes Debian, Arch, AppImage e Flatpak no Linux e por Abrir Em no iOS:

```yaml
file_types:
  - name: Flow File
    extensions: [flow]
    # id: dev.example.hello.flow   # <id>.<first extension> by default; another's ID imports its type
    # icon: assets/Flow.icns       # macOS document icon; or a square PNG
    # role: viewer                 # editor by default
    # conforms: [public.json]      # public.data by default
    # mime: [application/json]     # existing MIME types; otherwise inferred on Linux
```

O instalador Windows adiciona o aplicativo ao Abrir Com sem substituir o padrão do usuário, e remove seus registros na atualização e desinstalação. O Linux nomeia os tipos MIME de extensões comuns a partir de uma tabela fixa e atribui a uma extensão desconhecida do próprio tipo do aplicativo `application/x-<type id>` com uma definição shared-mime-info. `mime` nomeia tipos existentes em vez disso; um tipo importado cuja extensão falta na tabela precisa dele. Executar um AppImage não registra nada: uma ferramenta de integração ao desktop instala sua entrada e definições.

O aplicativo recebe os arquivos com `desktop.OnOpenFiles`, incluindo uma inicialização posterior no Windows ou Linux enquanto já está rodando e aberturas de documentos em cenas do iOS. Arquivos que iniciaram o aplicativo aguardam o primeiro manipulador:

```go
desktop.OnOpenFiles(cx, func(paths []string) { open(paths[0]) })
```

No iOS, documentos regulares são importados para arquivos temporários de propriedade do aplicativo com seus nomes originais. Leituras de provedores de arquivo são coordenadas fora da thread de UI, e seus escopos de segurança terminam antes de o manipulador ser executado. Mova uma importação para `cx.DataDir()` para mantê-la; edições afetam a cópia. O iOS usa o ícone de documento do aplicativo; `icon` se aplica no macOS. App Clips e pacotes tvOS não registram tipos de documentos. Aberturas de arquivos permanecem separadas de `OnOpenLinks`.

`desktop.AddRecentFile(cx, path)` registra um documento que o usuário abriu: no menu do Dock e em Arquivo › Abrir Recente no macOS, na categoria Recentes da Jump List no Windows e nos arquivos usados recentemente do desktop no Linux. Uma escolha chega ao mesmo manipulador. `desktop.ClearRecentFiles` esquece os registros do aplicativo, mantendo o histórico de outros aplicativos para arquivos compartilhados no Linux; o Linux também respeita a configuração de histórico do GTK.

`desktop.SetDockMenu(cx, items)` define ações no ícone do aplicativo: o menu do Dock do macOS, tarefas da Jump List do Windows e a quicklist no dock do Ubuntu, Plasma e Dash to Dock no Linux onde quicklists são suportadas. O Linux precisa de uma entrada de desktop instalada correspondente ao `id` do aplicativo, e preserva submenus, separadores, itens marcados e desabilitados. O menu pertence ao escopo que o definiu, e o último definidor entre as janelas do aplicativo o substitui.

## Links

`url_schemes` fornece ao aplicativo links próprios, como `myapp://settings`, que o abrem a partir de um navegador, outro aplicativo, `open`, `start` ou `xdg-open`. Os aplicativos macOS, iOS e Android os registram, assim como o instalador Windows e o pacote MSIX e a entrada de desktop Linux, que os pacotes Debian, Arch, AppImage e Flatpak carregam. A desinstalação os remove.

```yaml
url_schemes: [myapp]
# app_links: [links.example.com]  # HTTPS hosts for the full app
```

O aplicativo os recebe com `desktop.OnOpenLinks`, também enquanto está em execução: no Windows e no Linux, uma segunda execução entrega seu link ao aplicativo em execução e encerra. Um link que iniciou o aplicativo aguarda o primeiro manipulador. Qualquer pessoa pode escrever um link assim, e no Windows e Linux o manipulador recebe qualquer URL com a qual o aplicativo é iniciado, portanto verifique o esquema e pergunte ao usuário antes que um link altere algo:

```go
desktop.OnOpenLinks(cx, func(links []string) { show(links[0]) })
```

No iOS e Android, `mobile.OnOpenLinks` escuta links na inicialização e enquanto o aplicativo está rodando. Abra um com `xcrun simctl openurl booted myapp://settings` no simulador iOS ou `adb shell am start -a android.intent.action.VIEW -d myapp://settings` no Android. `app.OpenLinks("myapp://settings")` entrega um em um teste.

Para links universais do iOS, declare hosts HTTPS explícitos com `app_links: [links.example.com]`. Cada host é um nome DNS sem esquema, caminho, porta, endereço IP ou curinga; os nomes são convertidos para minúsculas e duplicatas são rejeitadas. A ferramenta escreve `applinks:<host>` no entitlement Associated Domains do aplicativo completo, inclusive em assinaturas gerenciadas pelo Xcode; um perfil de IPA deve autorizá-lo. App Clips mantêm as declarações separadas `appclips:` de `app_clip.domains`.

Cada host deve servir um arquivo `apple-app-site-association` que nomeie o aplicativo completo em `https://<host>/.well-known/apple-app-site-association`; os metadados do pacote por si sós não podem autorizar um link universal. Os [requisitos de associação da Apple](https://developer.apple.com/documentation/xcode/supporting-associated-domains) descrevem a configuração do servidor. Assinaturas ad hoc de simulador omitem entitlements restritos de desenvolvedor, portanto um teste de delegate não comprova a associação com o servidor.

No iOS, `mobile.OpenedURL(cx)` rastreia a invocação de App Clip, link universal ou URL de esquema personalizado mais recente, incluindo o valor inicial antes de a raiz ser montada. A entrega de esquema personalizado ainda chega a `mobile.OnOpenLinks`; o valor da invocação está atualizado quando esse manipulador é executado. Aberturas de arquivos permanecem em `OnOpenFiles` e não substituem a URL de invocação. O suporte a invocações no Android/Web é acompanhado separadamente na issue #1475.

## Android App Links

`app_links` nomeia hosts HTTPS explícitos cujos links abrem o aplicativo Android completo:

```yaml
app_links: [example.com, shop.example.com]
```

O APK e o App Bundle declaram um filtro `ACTION_VIEW` navegável com `autoVerify` para cada host. Use hosts DNS sem esquema, caminho, porta, curinga ou endereço IP. Sirva `https://<host>/.well-known/assetlinks.json` com o ID de pacote do aplicativo e a impressão digital do certificado de assinatura; o Android verifica essa associação antes de rotear links para o aplicativo. A ferramenta não publica arquivos de associação; o [guia de verificação do Android](https://developer.android.com/training/app-links/verify-applinks) descreve sua configuração. Um host Android incorporado declara seus próprios filtros de intent e encaminha links aceitos para sua `NsgoView`.

`mobile.OpenedURL(cx)` lê a invocação aceita antes da primeira renderização da raiz e muda quando outro link abre o aplicativo em execução. `mobile.OnOpenLinks` ainda escuta cada link aceito. Um aplicativo web de página inteira lê o endereço da página atual por meio de `mobile.OpenedURL`, incluindo o histórico do navegador e alterações de hash; um aplicativo montado dentro de outra página não lê nenhum endereço da página contêiner. Use [`cx.AppURL`](../addresses.md) quando o aplicativo também escreve seu endereço.

## Compartilhamentos recebidos no Android

Escolha os tipos MIME que o aplicativo trata a partir da folha de compartilhamento do Android:

```yaml
android:
  share_types: [text/plain, 'image/*', application/pdf]
```

Compilações de APK e App Bundle registram esses tipos tanto para itens únicos quanto múltiplos. Registre [`mobile.OnShared`](../services.md#abrindo-links-e-arquivos) para receber cada compartilhamento.

Para um aplicativo web com endereços baseados em caminho, defina `web.base` para seu diretório de implantação (`/` ou `/my-app/`) e configure seu servidor de produção para servir `index.html` para as rotas da aplicação. O servidor de desenvolvimento já fornece esse fallback para requisições de navegação HTML. Os ativos permanecem relativos a essa base HTML fixa quando um link profundo é recarregado. Veja [Endereços da aplicação](../addresses.md).

## Compartilhamentos recebidos no iOS

Declare os Uniform Type Identifiers que a extensão de compartilhamento aceita, com tipos de URL e texto antes de tipos de arquivo mais amplos:

```yaml
apple:
  share_types: [public.url, public.plain-text, public.image, com.adobe.pdf]
  # app_group: group.com.example.app  # defaults to group.<id>
sign:
  # share_profile: assets/Share.mobileprovision
```

`build` e `dev` empacotam uma extensão de compartilhamento Go, `<id>.share`, com o aplicativo. O Xcode a assina e registra seu App Group para execuções em dispositivo. Para um IPA, habilite o mesmo App Group para `<id>` e `<id>.share`; `sign.profile` e `sign.share_profile` devem concedê-lo. App Clips, tvOS e watchOS não possuem extensão de compartilhamento.

A extensão copia até 128 itens e 512 MiB de arquivos para o App Group e, em seguida, conclui a folha de compartilhamento. `mobile.OnShared` recebe esses lotes enquanto o aplicativo está ativo ou quando o usuário o abre em seguida; eles sobrevivem ao encerramento da extensão e do aplicativo antes da entrega. O iOS não fornece nenhuma API suportada para que uma extensão de compartilhamento traga para o primeiro plano ou inicie seu aplicativo contêiner. Esse repasse, portanto, não abre o aplicativo automaticamente.

## App Clips

Um App Clip é uma pequena parte de um aplicativo iOS que roda a partir de um link, um código ou uma tag NFC sem instalar o aplicativo. `app_clip` compila um dentro do pacote iOS, a partir de um pacote `main` próprio para que vincule apenas o que exibe:

```yaml
app_clip:
  main: ./clip              # the clip's main package, the app's own by default
  domains: [example.com]    # whose links open it
  # name: Hello Clip        # "<name> Clip" by default
  # id: dev.example.hello.Clip  # <id>.Clip by default
  # minimum: "17.0"         # 16.0 by default; 17.0 allows 100 MB when only links open it
  # notifications: true     # ask for notifications for a day
  # location: true          # let the clip confirm where it was opened
```

O clip lê o link que o abriu com `mobile.OpenedURL`, que muda quando outro link o abre novamente, e `mobile.IsAppClip` informa se o código está rodando como um clip. O sistema baixa um clip de até 15 MB, ou 100 MB a partir do iOS 17 quando apenas links o abrem, e `build` recusa um maior; um clip que vincula `ui` ocupa cerca de 11 MB. `dev -target ios_simulator -clip https://example.com/order?table=12` executa apenas o clip no simulador, aberto a partir daquele link; `-target ios` o executa em um iPhone e imprime o código QR do link: adicione o link em Ajustes > Desenvolvedor > Experiências Locais e depois escaneie-o com a câmera. Use `-release` se os símbolos de desenvolvimento fizerem o clip ultrapassar o limite de tamanho do QR. A Apple assina App Clips apenas para equipes do Apple Developer Program, não para equipes pessoais.

`dev -target ios` e `build -run -target ios` também mantêm o clip dentro do aplicativo completo: o Xcode o assina como um alvo separado e o incorpora antes de assinar o aplicativo. A assinatura automática precisa de uma conta de equipe paga autenticada no Xcode, com provisionamento tanto para o aplicativo quanto para o clip. Para a App Store, habilite App Clips para `<id>`, assine o clip com `sign.clip_profile` e sirva o arquivo `apple-app-site-association` dos domínios. O `examples/appclip` do repositório é uma cafeteria cujo clip faz pedidos em uma mesa.

Para repassar um pedido ou outros dados locais ao aplicativo completo, defina um grupo explícito ao lado de `app_clip`:

```yaml
apple:
  app_group: group.dev.example.hello
```

O clip e o aplicativo completo passam então a compartilhar `cx.DataDir()` e `cx.Storage()` no contêiner do grupo. Arquivos sob o diretório de dados e entradas de chave-valor que o clip grava ficam disponíveis quando o aplicativo completo inicia; `cx.LogsDir()` acompanha esse diretório, enquanto cada pacote mantém seu próprio cache. A assinatura do Xcode reivindica o grupo para ambos os alvos; ao usar perfis, habilite o mesmo grupo para ambos os App IDs e conceda-o em `sign.profile` e `sign.clip_profile`. Uma concessão ausente recusa a assinatura, e um grupo inacessível interrompe a inicialização. Um diretório de dados explícito de um host ainda tem precedência.

Sem `apple.app_group`, cada pacote mantém seu próprio armazenamento em sandbox. Habilitar a configuração não migra dados armazenados anteriormente nesses sandboxes, e aplicativos somente com widgets mantêm sua localização de armazenamento existente. Mantenha segredos compartilhados no keychain em vez de armazenamento simples. O exemplo da cafeteria persiste o pedido de seu clip e o exibe no aplicativo completo.

A partir de uma ação explícita do usuário dentro do clip, chame `mobile.ShowAppClipOverlay(cx, mobile.AppClipOverlayBottom)` para solicitar ao StoreKit que recomende seu aplicativo completo correspondente. `AppClipOverlayBottomRaised` deixa espaço para uma barra inferior. A função retornada dispensa essa solicitação; a limpeza do escopo também a dispensa, e uma solicitação mais antiga não pode dispensar uma mais nova. Chamadas fora de um App Clip nativo do iOS não fazem nada. A App Store decide se pode carregar e exibir a recomendação, portanto a chamada não informa nem uma oferta exibida nem uma instalação. Mantenha a tarefa do clip utilizável sem instalar o aplicativo completo. [Orientação da Apple sobre o overlay](https://developer.apple.com/documentation/appclip/recommending-your-app-to-app-clip-users)

## Widgets e Live Activities

`build` e `dev` compilam a extensão que desenha os widgets e Live Activities do aplicativo nos pacotes macOS e iOS com o compilador Swift do Xcode, sem nenhuma etapa separada. No iOS, o aplicativo e seus widgets compartilham um app group: `-run` em um iPhone faz o Xcode assinar ambos e registrar o grupo; para um IPA, habilite-o para ambos `<id>` e `<id>.widgets`, e assine a extensão com `sign.widgets_profile`. APKs e AABs independentes do Android incluem provedores de App Widget e recursos de `widgets`; o runtime Java pré-compilado desenha suas linhas do tempo sem necessidade de SDK nem compilador Java nas compilações do aplicativo. O Android 16 exibe Live Activities como Live Updates, que não precisam de extensão. [Widgets](../widgets.md) e [Live Activities](../live-activities.md) cobrem sua configuração e API.
