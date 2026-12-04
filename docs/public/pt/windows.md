---
title: Janelas e painéis
description: Defina tamanho, posição e nível das janelas de desktop, abra painéis e ícones de bandeja, registre atalhos globais e leia o ponteiro, as telas e a tela cheia.
group: Recursos de plataforma
order: 65
---

## Tamanho e posição

`desktop.SetWindowConstraints` limita o tamanho do conteúdo e controla o redimensionamento, a minimização e a maximização; defina `WindowOptions.Constraints` ao abrir uma janela ou use `nsgo.WindowConstraints` para a janela principal. O Linux aplica máximos não fixos no X11 e remove os botões de minimizar/maximizar proibidos da barra de título nativa do GTK no X11 e no Wayland. O Wayland atualmente suporta tamanhos fixos apenas para um limite superior.

Redimensionamentos no desktop no macOS, Windows e Linux esperam até 16 ms pelo novo layout antes de desenhar. Mantenha rápidas as computações reativas e os handlers de eventos para que o layout cumpra esse prazo; faça E/S lenta em uma goroutine e publique os resultados por meio de `cx.Post`. Um aplicativo ocupado continua redimensionando e exibe seu layout quando alcança o atraso.

`desktop.SetWindowFrame` move uma janela quando `WindowFrame.Move` é verdadeiro, usando `X` e `Y` em pontos a partir do canto superior esquerdo da tela principal. Dimensões não definidas mantêm seus tamanhos atuais. Verifique `desktop.CanPlaceWindows`: macOS, Windows e Linux no X11 suportam o posicionamento; uma toplevel comum do Wayland mantém a posição do compositor. `desktop.Frame` acompanha a posição da janela nativa nesses desktops.

No macOS e no Windows, `WindowFrame{Animated: true}` leva suavemente um painel visível até seu novo frame, incluindo o tamanho de um painel ancorado. Painéis ocultos e o movimento reduzido aplicam o novo frame imediatamente. Janelas comuns do macOS usam a animação do AppKit.

`desktop.SetWindowLevel` faz uma janela flutuar acima das outras, e `desktop.SetWindowWorkspaces(cx, desktop.WindowWorkspacesAll)` ou `WindowOptions.Workspaces` a mantém em todos os espaços de trabalho, como fica um pet de desktop, um HUD ou um timer: no macOS em todos os Spaces e sobre os espaços em tela cheia de outros aplicativos, fora do Cmd-`, e no Linux em todas as áreas de trabalho virtuais de um gerenciador de janelas X11. O Windows e o Wayland a deixam naquele em que ela abriu, e `desktop.CanSetWindowWorkspaces` diz se isso tem efeito: verdadeiro no macOS e sob um gerenciador de janelas X11 que suporte `_NET_WM_DESKTOP`. Uma janela principal vai para todos os espaços de trabalho chamando `desktop.SetWindowWorkspaces` a partir de seu conteúdo. Em testes, `nsgotest.App.Window` lista as solicitações, e `nsgotest.Environment` define `CanSetWindowWorkspaces`.

Defina `desktop.WindowOptions.Parent` como uma janela aberta do aplicativo para fechar as duas quando a janela-pai fechar. Em desktops, a janela-filha fica acima da janela-pai e a acompanha quando ela é ocultada ou minimizada; uma filha ocultada explicitamente continua oculta quando a pai retorna. No macOS, ela também se centraliza sobre a pai quando `Frame` não está definido e a acompanha para a tela cheia.

`WindowOptions.NoShadow` e `desktop.SetWindowShadow(cx, false)` também removem a sombra de uma janela do Windows cuja barra de título está oculta, que desenha sua própria moldura; uma janela com a barra de título do sistema mantém sua moldura e sombra, assim como uma janela Linux decorada pelo gerenciador de janelas, onde `NoShadow` apenas remove a sombra das decorações do próprio GTK.

## Barras de título

Com `desktop.TitleBarHidden`, o Windows e o Linux oferecem o menu do aplicativo como um popup ao pressionar e soltar Alt sozinho ou F10. Alt com a primeira letra ou dígito de um rótulo de nível superior abre aquele submenu ou escolhe aquele comando, no sistema de escrita do rótulo. Os bindings do aplicativo mantêm suas teclas; Shift+F10 continua sendo a tecla do menu de contexto, e outros acordes com Alt ficam com o sistema. Esc fecha o popup e restaura o foco do teclado.

## Janelas que deixam o ponteiro passar

`desktop.SetWindowPointerEvents` deixa o ponteiro atravessar uma janela até as janelas abaixo dela, de qualquer aplicativo: `WindowPointerNone` em toda parte, como faz um heads-up display, e `WindowPointerPainted` onde nenhuma view desenha algo ou recebe o ponteiro, como ao redor de um pet de desktop que ainda recebe toques, arrastos e cliques com o botão direito sobre si mesmo; a barra de título que o sistema desenha conta como nada desenhado. `WindowOptions.PointerEvents` e `PanelOptions.PointerEvents` abrem uma janela assim. Uma região `Desktop.WindowDrag` ainda arrasta dentro de um ancestral pressionável; um controle pressionável ou de edição mais próximo mantém sua própria entrada em vez de arrastar a janela. Uma janela que não recebe o ponteiro não recebe toques, então o aplicativo o devolve a partir de um atalho, um ícone de bandeja ou outra janela. O código que um `Access` contém precisa de `core.AccessOverlay`.

```go
desktop.OpenPanel(cx, desktop.PanelOptions{Width: 600, Height: 400, PointerEvents: desktop.WindowPointerPainted}, Pet)
```

No macOS e no Windows, uma imagem em uma janela pintada pode definir `Image.HitTestAlpha` com um valor acima de 0 e no máximo 1. Por exemplo, 0.5 recebe o ponteiro nos pixels da imagem que são pelo menos metade opacos. O limite também se aplica ao `OnPress` da imagem. O fundo ou a borda de uma view ainda contam como pintados. Zero usa a view de imagem inteira, assim como as imagens no Linux.

Em uma janela pintada do macOS, `Video.HitTestAlpha` aplica o mesmo limite aos quadros de vídeo decodificados. Ele funciona com `Controls` desativado e uma faixa de vídeo sem transformação, como HEVC com alfa para um pet de desktop. Zero, um quadro indisponível e os outros hosts de desktop usam os limites da view de vídeo.

## Painéis

`desktop.OpenPanel` abre um painel que um atalho desses ou um ícone de bandeja exibe: uma janela sem bordas acima das outras. Como `desktop.OpenWindow`, `desktop.NewTray`, `mobile.OpenOverlay`, `audio.NewPlayer`, `audio.LoadSound` e `core.NewHolder`, ele pertence diretamente ao `cx` que você passa, e não ao dono do handler em execução, então passar o escopo do aplicativo a partir do `OnPress` de um botão mantém a janela, o painel ou o player vivos depois que o escopo desse botão termina; as primitivas reativas (`Effect`, `Cleanup`, `AfterFunc`, `OnKey`), por outro lado, pertencem ao dono em execução, que `cx.Run` troca. Um cartão popup se desenha em um painel com `Transparent`, que não tem fundo, moldura ou sombra próprios, então os cantos arredondados e o `BoxShadow` do cartão são tudo o que aparece, com espaço para a sombra dentro do painel; `FitContent` dimensiona o painel ao seu conteúdo, até `Width` e `Height`, antes de ele aparecer pela primeira vez e conforme o conteúdo muda. `desktop.Transparent` diz se o painel não desenha nada próprio no momento, como acontece com uma janela transparente, enquanto `desktop.CanMakeWindowsTransparent` diz apenas se uma janela poderia ser: onde é falso, como no Linux sem um compositor, dê um fundo ao conteúdo.

No macOS, um painel sem `Transparent` usa cantos retos quando qualquer dimensão está abaixo de 24 pontos e restaura seus cantos arredondados em tamanhos normais.

```go
lookup := desktop.OpenPanel(cx, desktop.PanelOptions{Width: 380, Height: 520, Transparent: true, FitContent: true, HideOnBlur: true}, Card)
desktop.RegisterHotKey(cx, "alt+space", lookup.Toggle)
```

`PanelOptions.Dock` mantém um painel centralizado ao longo da borda utilizável de uma tela durante `Show`, `Focus`, `Toggle` e o redimensionamento do conteúdo. Defina `Edge` como `core.PlaceTop`, `PlaceBottom`, `PlaceLeft` ou `PlaceRight`, `Display` como um ID de `Env.Displays` (vazio para a tela principal), e `Margin` como a distância dessa borda em pontos. Um painel ancorado não pode usar `ShowAt` nem `MoveTo`; `SetWindowFrame` altera apenas seu tamanho. Um ícone de bandeja o exibe em sua âncora em vez de sob o ícone.

```go
panel := desktop.OpenPanel(cx, desktop.PanelOptions{
	Width: 320, Height: 80, NoActivate: true,
	Dock: desktop.PanelDock{Edge: core.PlaceBottom, Margin: 12},
}, Candidates)
panel.OnPlacementError(cx, func(err error) { /* offer another presentation */ })
panel.Show()
```

`desktop.CanDockPanels(cx)` relata o suporte a ancoragem separadamente do posicionamento arbitrário de janelas. macOS, Windows e X11 o suportam; o Wayland precisa da biblioteca de runtime opcional `libgtk4-layer-shell.so.0` e de um compositor que implemente `zwlr_layer_shell_v1`. O NSGo carrega essa biblioteca antes do GTK; um host de incorporação que já carregou o Wayland deve pré-carregar o gtk4-layer-shell antes de iniciar o host. Uma biblioteca, um protocolo ou uma tela selecionada ausente deixa o painel oculto e chama `OnPlacementError`. Uma ancoragem no Wayland usa a camada superior sem reservar área de trabalho: `NoActivate` deixa o teclado com a janela atual, enquanto um painel sem ela recebe o foco exclusivo do teclado até ser ocultado. Janelas comuns do Wayland mantêm o posicionamento habitual do compositor.

## Ícones de bandeja

`desktop.NewTray` pode desenhar um ícone dinâmico com `TrayOptions.View` no macOS, no Windows e no Linux. O Windows ajusta a renderização transparente da view ao tamanho de ícone da área de notificação, e o Linux a desenha nos tamanhos de ícone dos hosts StatusNotifierItem, como o KDE Plasma e a extensão AppIndicator do GNOME; ambos a atualizam quando a view muda ou uma imagem termina de carregar. Use `TrayOptions.OnClick`, `Panel` e `Menu` para suas ações.

`desktop.NewTray` exibe `TrayOptions.Title` ao lado de sua imagem ou view desenhada no macOS. Para um popup personalizado, leia `tray.ClickBounds()` dentro de `OnClick` ou `Menu` e passe o retângulo disponível para `panel.ShowAt(bounds, core.PlaceBottom)`. Ele usa os mesmos pontos de tela que `Env.Displays` e inclui o título. Os limites não estão disponíveis antes do primeiro clique, após a remoção, no Linux e quando o shell do Windows não consegue fornecê-los. Cada clique substitui os limites anteriores, então um resultado indisponível nunca reutiliza um retângulo antigo. Definir `TrayOptions.Panel` mantém, em vez disso, o comportamento embutido de alternar com um clique.

## Atalhos globais

`desktop.RegisterHotKey` associa um atalho global, que funciona enquanto qualquer aplicativo está em primeiro plano, no macOS, no Linux e em um aplicativo Windows executado com `nsgo.Run(App)`. O `State` de seu handle diz se o sistema o aceitou: `HotKeyPending` até responder, depois `HotKeyRegistered`, `HotKeyTaken` quando outro registro detém a combinação, ou `HotKeyUnsupported` para uma tecla ou plataforma sem atalhos globais, para que um gravador de atalhos possa pedir outra combinação. No macOS, uma combinação só conta como ocupada quando o aplicativo já a detém ou outro aplicativo a registrou com exclusividade. No Wayland, o compositor pede ao usuário que associe o atalho: ele fica registrado quando o usuário o faz, e ocupado quando o usuário ou o compositor o deixam de fora. Em testes, `nsgotest.HotKeyTaken` e `nsgotest.HotKeyUnsupported` fazem as combinações responderem assim.

```go
shortcut := desktop.RegisterHotKey(cx, "alt+space", launcher.Toggle)
warning := core.Text{ContentFunc: func() string {
	if shortcut.State() == desktop.HotKeyTaken {
		return "Another app uses Alt+Space"
	}
	return ""
}}
```

## O ponteiro e o tempo ocioso

`desktop.CursorPoint(cx, func(p core.Point, available bool) { ... })` lê o ponteiro mesmo fora das janelas do aplicativo no macOS, Windows e X11. Ele toma uma amostra por chamada. O ponto está nas mesmas coordenadas de tela que `desktop.Monitors(cx)` e `Window.ShowAt`. No Wayland e em outros alvos não suportados, ou se o escopo não tiver `core.AccessCursorPoint`, `available` é falso.

## Tela cheia

`desktop.SetFullScreen(cx, true, displayID)` preenche a tela nomeada por `cx.Env().Displays()` no macOS, Windows e Linux. Omita o ID para usar a tela atual da janela. Um ID desconhecido deixa a janela onde está. Repetir a mesma solicitação não tem efeito. `desktop.SetFullScreen(cx, false)` sai da tela cheia e restaura o frame anterior da janela. Na web, entre a partir de um handler de toque. O navegador escolhe a tela, e `cx.Env().FullScreen()` acompanha a entrada e a saída, incluindo Esc.

## Telas

`cx.Env().Display()` retorna o `core.DisplayInfo` atual da janela e atualiza os bindings quando a janela se move para outra tela. `cx.Env().Displays()` lista as telas que a plataforma relata. `RefreshRate` e `MaxRefreshRate` estão em Hz, com zero para uma taxa indisponível. O iOS relata o máximo do painel. O HarmonyOS relata a tela da janela, sua taxa atual e sua taxa mais alta suportada. A web relata a tela atual e marca sua medição por callback de quadro com `RefreshRateEstimated`. Em testes, defina `Displays` e `DisplayID` por meio de `nsgotest.Environment`.
