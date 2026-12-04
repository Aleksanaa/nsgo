---
title: Serviços da plataforma
description: Alertas, a área de transferência, abrir links e arquivos, ícones de menu, o ciclo de vida do app, a bateria, a orientação e os gestos do sistema.
group: Recursos de plataforma
order: 64
---

## Alertas e a área de transferência

`cx.ShowAlert` exibe o alerta ou a folha de ações da plataforma. Suas `Actions` retornam por índice, e um papel desenha os botões de cancelar e destrutivos do jeito da plataforma. No macOS, alertas e seletores de arquivos usam uma folha enquanto a janela está visível. Uma janela oculta, minimizada ou fora da tela, ou um aplicativo de bandeja sem janela, abre o diálogo separadamente. Fechar a janela solicitante cancela seus diálogos.

```go
cx.ShowAlert(core.AlertConfig{
	Title:   "Delete the file?",
	Message: "This cannot be undone.",
	Actions: []core.AlertAction{
		{Label: "Cancel", Role: core.AlertCancel},
		{Label: "Delete", Role: core.AlertDestructive},
	},
}, func(index int) {
	if index == 1 {
		remove()
	}
})
```

`SetClipboard` escreve texto e `SetClipboardImage` uma imagem. `ReadClipboard`, `ReadClipboardImage` e `ReadClipboardFiles` respondem de forma assíncrona, e `HasClipboardText` e `HasClipboardImage` leem o que a área de transferência contém sem um aviso de colagem. `core.FileFromURL` abre as URLs que `ReadClipboardFiles` e `View.OnFileDrop` fornecem como um `core.File`: URLs `file:` e, na web, URLs `blob:`.

O tvOS não tem área de transferência pública. Escritas na área de transferência são ignoradas, leituras não retornam conteúdo e verificações de presença retornam falso.

```go
cx.ReadClipboard(func(text string) { pasted.Set(text) })
cx.SetClipboard("Hello")
```

No macOS e no Windows, `ReadClipboardItems` fornece um instantâneo de todas as representações em bytes disponíveis, até 48 MiB. Cada item carrega valores `ClipboardRepresentation` ordenados com um `Type` nativo e seus `Data` brutos, incluindo formatos que indicam só presença, com dados vazios. `ClipboardFormats` lista os nomes de formatos nativos sem copiar seus conteúdos. Para restaurar um instantâneo, passe-o para `WriteClipboardItems` junto com um callback opcional que recebe o erro de escrita. Um slice vazio limpa a área de transferência. Compare a igualdade de valores de `ClipboardChangeCount` para detectar uma nova cópia, inclusive quando o texto copiado é idêntico.

O macOS mantém os limites dos itens e os nomes de tipos da pasteboard. O Windows usa um único item e preserva nomes Win32 baseados em bytes, como `CF_HDROP`, e formatos registrados, como `Rich Text Format`. Ele combina itens com formatos distintos na escrita e usa um byte zero para um conteúdo vazio. Handles GDI, formatos owner-display e IDs numéricos de formatos privados são omitidos. Em outras plataformas, os callbacks de leitura e escrita recebem `CodeUnavailable` e o callback de contagem recebe `-1`.

## Abrindo links e arquivos

`cx.OpenURL` abre uma URL no navegador ou aplicativo do sistema, e `core.CheckURL` diz o que ele recusa: sem esquema, mais de 16 KiB, espaços, um endereço web sem host, e `javascript:`, `data:`, `blob:`, `file:`, `about:` e `asset:`.

```go
if err := core.CheckURL(url); err == nil {
	cx.OpenURL(url, func(opened bool) {
		if !opened {
			status.Set("No app opens that link.")
		}
	})
}
```

`cx.OpenFile` abre um arquivo que o aplicativo possui no aplicativo associado ao seu tipo, e `cx.Share` exibe a folha de compartilhamento do sistema para arquivos, texto ou ambos no macOS, iOS, Android, Windows, Linux (por meio do portal da área de trabalho ou do gerenciador de arquivos) e na web (`navigator.share`). Um `core.SharedFile` é um caminho no disco — ou, para `Share` na web e em qualquer lugar onde um arquivo esteja em memória, seus bytes `Data` — com o nome e o tipo que o outro aplicativo vê. Em desktops, `desktop.RevealFile` mostra um arquivo ou pasta selecionado no Finder, no Explorer ou no gerenciador de arquivos, e `desktop.TrashFile` o move para a Lixeira; ele nunca exclui permanentemente, respondendo `core.ErrNoTrash` e deixando o item no lugar quando o volume não tem lixeira ou a lixeira não o manteria, como um arquivo maior que a Lixeira do Windows.

```go
cx.Share(core.ShareOptions{
	Files: []core.SharedFile{{Path: path, Name: "Notes.txt"}},
	Text:  "A note from NSGo",
}, func(shown bool, err error) {})
```

`mobile.OnShared(cx, func(items []mobile.SharedItem) { ... })` recebe texto e arquivos para [`android.share_types`](building/integration.md#compartilhamentos-recebidos-no-android) ou [`apple.share_types`](building/integration.md#compartilhamentos-recebidos-no-ios). Compartilhamentos no Android podem iniciar o aplicativo; o iOS os enfileira em um App Group até que o aplicativo esteja ativo ou o usuário o abra novamente. Compartilhamentos pendentes aguardam o primeiro handler. O iOS retém o lote da caixa de entrada até o callback retornar; a entrega acontece pelo menos uma vez, mesmo com o encerramento do processo. O texto chega em `Text`, e os arquivos chegam como cópias legíveis em cache com `Path`, `Name` e `MIME`. Mova ou copie um arquivo para um armazenamento persistente se ele precisar durar mais que o cache.

`desktop.LookUp` exibe o painel de dicionário do sistema para um texto, como faz um toque com três dedos no macOS, desenhado sobre uma caixa em uma view: o texto e a caixa de uma seleção com o `Ref` de sua view `Selectable`. `desktop.CanLookUp` diz se é possível, em uma janela no macOS; Windows, Linux e a web não têm esse painel. Em testes, `nsgotest.App.LookUps` lista os painéis exibidos quando `nsgotest.Environment` define `CanLookUp`.

```go
var area core.Ref
var selected core.TextSelection
core.View{Ref: &area, Selectable: true, OnTextSelection: func(s core.TextSelection) { selected = s }, Children: subtitles}
// From a menu item or a shortcut:
if desktop.CanLookUp(cx) {
	desktop.LookUp(cx, selected.Text, &area, selected.Bounds)
}
```

`desktop.QuickLook` solicita pré-visualizações de arquivos, começando em um índice, e atualiza os arquivos quando chamado novamente enquanto o painel está aberto. `desktop.CanQuickLook` informa a disponibilidade na própria janela de um aplicativo no macOS e no Windows, e no Linux quando a sessão expõe o serviço D-Bus em execução ou ativável do GNOME Sushi. O Windows usa o handler de pré-visualização registrado para o tipo de arquivo; os formatos suportados dependem dos handlers ou visualizadores instalados. Um resultado verdadeiro significa que a plataforma recebeu a solicitação, não que ela renderizou o arquivo.

Espaço ou Esc fecha o painel. As teclas de seta selecionam arquivos da solicitação no Windows e nas versões do Sushi que relatam seleção e propriedade no X11. No Wayland, o Linux atualmente abre uma pré-visualização sem janela-pai; o fechamento automático pelo dono e a seleção por setas não estão disponíveis. Visualizadores específicos do KDE e a web não são suportados.

```go
if desktop.CanQuickLook(cx) {
	desktop.QuickLook(cx, []string{reportPath, sourcePath}, 0)
}
```

## Ícones de menu nativos

`desktop.MenuItem.Icon` exibe um ícone ao lado de um item nos menus de aplicativo, Dock, bandeja e popup no macOS, Windows e Linux. Um `desktop.MenuIcon` recebe um ícone vetorial já analisado (`SVG`, como `lucide.Folder()`), bytes de imagem codificados (`Data`, PNG, JPEG, GIF, WebP ou SVG) ou uma `core.ImageSource` local, de asset ou de pixels (`Source`). Definir `Template` tinge uma imagem monocromática com a cor do texto do menu, seguindo a aparência clara e escura (e o estado de destaque no macOS); ícones `SVG` monocromáticos são tratados como templates por padrão.

```go
desktop.SetApplicationMenu(cx, []desktop.MenuItem{{
	Label: "File",
	Items: []desktop.MenuItem{
		{Label: "Open Folder…", Icon: desktop.MenuIcon{SVG: lucide.Folder()}, OnSelect: openFolder},
		{Label: "Export", Icon: desktop.MenuIcon{Data: exportPNG, Template: true}, OnSelect: exportFile},
	},
}})
```

Os ícones são carregados de forma síncrona a partir de fontes locais; URLs remotas e imagens inválidas deixam o item sem ícone. Rótulos de menu, atalhos e indicadores de marcação e de opção mantêm seu comportamento nativo.

Em testes, `nsgotest.MenuItem.Icon` registra o ícone de cada item em `app.Menu`, `app.DockMenu` e `app.PopupMenu`.

## Ciclo de vida e dispositivo

`cx.Env().Lifecycle()` diz se o aplicativo está ativo, inativo ou em segundo plano: em desktops, a janela em que `cx` está, de modo que o conteúdo de uma janela minimizada pode pausar enquanto outra janela é exibida, e no escopo do próprio aplicativo, todas as suas janelas juntas. `desktop.Minimized(cx)` diz se essa janela está minimizada, e `desktop.FrontmostApp(cx)` qual aplicativo está à frente no desktop, incluindo o próprio aplicativo, e se sua janela está em tela cheia, como um pet de desktop ou um rastreador de tempo o acompanha; `desktop.CanReadFrontmostApp(cx)` diz se ele é acompanhado, no macOS, Windows, X11 e compositores Wayland suportados. `cx.OnQuit` faz a limpeza ao encerrar, seja qual for o modo, com 200 ms para seu trabalho. `desktop.OnQuitRequest` pode cancelar ou adiar um item de menu Sair do desktop ou `desktop.RequestQuit(cx)`. No macOS, no Windows e no Linux, ele também roda após `OnClosing` quando fechar uma janela encerraria o aplicativo. `desktop.RequestRestart(cx)` consulta os mesmos handlers antes de reiniciar; `desktop.Restart(cx)` continua imediato. Relançamentos do atualizador no Linux e no Windows também consultam, então um salvamento pode cancelá-los ou adiá-los. Quando o sistema relata logout, reinicialização ou desligamento, `q.Forced()` é verdadeiro e o aplicativo prossegue por `OnQuit`. Verifique `Forced()` antes de pedir uma decisão ao usuário. `cx.SetAppearance` força o modo claro ou escuro, `cx.SetLocale` escolhe o idioma, `cx.OnKey` associa um atalho de teclado, que fica em repouso enquanto o que seu dono exibe está oculto ou sob um diálogo, a menos que `core.KeyOptions{OverModals: true}` o mantenha, que recebe sua tecla antes do menu do aplicativo, a menos que `YieldsToMenu` a deixe para um item de menu habilitado que use o mesmo atalho onde está o foco (enquanto um campo de texto ou web view tem o foco, um item `MenuNotEditing` deixa a tecla para o binding e impede que itens posteriores com o mesmo atalho a recebam, e o menu do Linux não recebe nenhuma tecla pressionada sem Control, Alt ou uma tecla de logotipo, então o binding mantém essa tecla ali), que funciona na janela em que `cx` está, a menos que `AllSurfaces` o associe em todas as janelas e painéis do aplicativo, incluindo os abertos depois, para um atalho de todo o aplicativo, que fica em repouso em todos eles enquanto o que seu dono exibe está oculto na janela em que está associado, e que deixa para um controle focado as teclas que ele usa, Return e Espaço para um botão e as setas para um slider, barra de abas ou grupo de opções, a menos que seja associado com `core.KeyAlways` ou `core.KeyNotEditing`; `cx.OnOpenFiles` recebe documentos abertos no macOS, Windows, Linux e iOS. O iOS importa arquivos comuns para um armazenamento temporário do aplicativo; mova-os para `cx.DataDir()` para mantê-los. No macOS, fechar a janela que forneceu o menu do aplicativo restaura o menu da janela restante mais recente, ou o padrão quando não resta nenhuma.

```go
cx.OnQuit(func(ctx context.Context) { saveDraft(ctx) })
```

No Wayland, o acompanhamento do aplicativo em primeiro plano exige a versão 2 ou posterior do protocolo wlr foreign-toplevel do compositor; outros compositores relatam `CanReadFrontmostApp` como falso. Seu ID é o ID de aplicativo Wayland, seu nome vem da entrada desktop quando disponível, e seu PID é 0. Aplicativos Windows empacotados usam seu AUMID em vez de um caminho de frame-host. O macOS segue o estado de apresentação em tela cheia do AppKit em vez de inferi-lo a partir do tamanho da janela.

`cx.Env().DeviceName()` é o nome que o usuário deu ao dispositivo, e `cx.Env().DeviceModel()` seu modelo de hardware, como `Mac15,7`, `iPhone15,2` ou `Google Pixel 8`, para que um aplicativo possa distinguir dois dispositivos pareados. macOS, Android, Windows e Linux fornecem os dois; o iOS fornece o modelo, e o nome apenas para um aplicativo com o entitlement da Apple para o nome de dispositivo atribuído pelo usuário. O watchOS fornece seu identificador de hardware, o HarmonyOS seu nome comercial ou modelo de produto, e os mini programas a marca e o modelo da plataforma; esses alvos deixam vazio o nome atribuído pelo usuário. A web não fornece nenhum dos dois. Os testes os definem com `nsgotest.Environment`.

`cx.Env().ThermalState()` relata `core.ThermalNominal`, `ThermalFair`, `ThermalSerious` ou `ThermalCritical` nas plataformas Apple e no Android API 29 ou posterior. `cx.Env().LowPowerMode()` relata `core.LowPowerOn` ou `LowPowerOff` nas plataformas Apple, no Android, no Windows e em sessões Linux com power-profiles-daemon. Onde o sistema não fornece valor, as leituras retornam `ThermalUnknown` e `LowPowerUnknown`. Cada leitura acompanha as mudanças de forma independente, para que um aplicativo possa ajustar sua carga de trabalho enquanto roda. Em testes, defina `ThermalState` e `LowPowerMode` em `core.Environment` por meio de `nsgotest.Environment` ou `app.SetEnvironment`.

## Mantendo a tela ligada

`cx.KeepAwake("Playing video", core.KeepAwakeOptions{Display: true})` mantém a tela ligada até que a função de liberação retornada seja executada ou o escopo atual seja descartado. No Android, a retenção se aplica enquanto o aplicativo está visível. Na web, funciona em um contexto seguro com suporte a Screen Wake Lock, e a página solicita o bloqueio novamente quando fica visível. O Safari pode exigir um toque ou uma tecla antes de conceder a primeira solicitação. Retenções apenas do computador não têm efeito nessas duas plataformas.

## Orientação da interface

Chame `cx.RequestOrientation(core.OrientationLandscape)` no escopo de um player em tela cheia para pedir ao iOS, Android, HarmonyOS ou ao navegador a orientação paisagem. A solicitação mais recente cujo escopo está vivo entra em vigor. Quando esse escopo termina, a solicitação anterior é retomada ou o aplicativo volta à sua política de orientação habitual.

No iOS 16 e posteriores, a solicitação pode girar a interface imediatamente. Em versões mais antigas do iOS, ela restringe a próxima rotação do sistema. O `IOS.SupportedOrientations` de um modal apresentado tem precedência. No Android e no HarmonyOS, uma combinação de direções retrato e paisagem que o sistema não consegue representar é reduzida a uma única direção permitida, preferindo a que já está sendo exibida. O Android pode desconsiderar solicitações de orientação em modos de tela grande ou de várias janelas.

Em um aplicativo web, chame `desktop.ToggleFullScreen(cx)` a partir de um handler de toque que abre o escopo do player. O navegador entra em tela cheia a partir do toque, e então o NSGo aplica a solicitação de orientação do player. Sair da tela cheia libera o bloqueio. O console do navegador relata operações não suportadas e recusas.

`nsgotest.App.Orientation` registra a máscara solicitada mais recente, com zero para a política de orientação habitual.

## Gestos de borda do sistema

Um jogo com controles de toque na borda da tela pode chamar `mobile.DeferSystemGestures` enquanto os controles estão ativos. Use a função retornada para liberar a solicitação antes. Ela também termina quando seu escopo é limpo. Solicitações de vários escopos na mesma janela se combinam.

```go
release := mobile.DeferSystemGestures(cx, mobile.SystemGestureOptions{
	IOSEdges: mobile.GestureEdgeBottom,
	AndroidRects: []core.Bounds{{
		Origin: core.Point{Y: 120},
		Size:   core.Size{Width: 24, Height: 96},
	}},
})
```

O iOS usa as bordas físicas da tela. O Android 10 e posteriores usam retângulos em pontos da superfície medidos a partir do canto superior esquerdo. Mantenha os retângulos ao redor dos controles que precisam deles. O Android reserva seu gesto de início e limita a área que um aplicativo pode excluir do gesto Voltar. `nsgotest.App.SystemGestures` fornece aos testes a solicitação combinada atual em sua superfície principal. Use `Surface.SystemGestures()` para outra janela.

## Sobreposições no Android

`mobile.OpenOverlay` exibe uma view do aplicativo sobre outros aplicativos no Android, uma árvore própria que compartilha os signals do aplicativo, e um serviço em primeiro plano mantém o aplicativo em execução enquanto ela é exibida. O aplicativo lista `SYSTEM_ALERT_WINDOW` em `android.permissions`, e o usuário a concede nas configurações do sistema, que `mobile.RequestOverlayPermission` abre; sem ela, a sobreposição termina imediatamente e `OnEnd` recebe o motivo. Ela recebe toques, mas deixa as teclas e os toques ao seu redor para o aplicativo em primeiro plano, a menos que seja `Focusable` ou `Passive`, e se move com `desktop.SetWindowFrame` a partir de seu conteúdo. Outras plataformas não abrem nenhuma.

```go
mobile.RequestOverlayPermission(cx, func(p core.OverlayPermission) {
	if p == mobile.OverlayGranted {
		mobile.OpenOverlay(cx, mobile.OverlayOptions{Width: 200, Height: 80}, Score)
	}
})
```

## Próximos passos

- [Notificações](notifications.md): permissão, emblemas e toques.
- [Formulários](forms.md): campos de texto e o teclado.
- [Incorporação](embedding.md): serviços que um aplicativo host fornece ao aplicativo incorporado.
- [Compilação e distribuição](building/index.md): as permissões e os arquivos de que um pacote precisa.
