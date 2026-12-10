---
title: Serviços da plataforma
description: Alertas, área de transferência, links e arquivos, menus, ciclo de vida do app, bateria, orientação e gestos.
group: Recursos de plataforma
order: 62
---

## Alertas e área de transferência

`cx.ShowAlert` mostra o alerta ou a folha de ações do sistema e responde com o índice da ação escolhida:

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

Leia e escreva a área de transferência; as leituras respondem de forma assíncrona:

```go
cx.ReadClipboard(func(text string) { pasted.Set(text) })
cx.SetClipboard("Hello")
```

- `SetClipboardImage` e `ReadClipboardImage` tratam imagens.
- Em desktops, `WriteClipboardFiles` copia arquivos como um gerenciador de arquivos:

```go
cx.WriteClipboardFiles([]string{exported}, func(err error) {
	if err != nil {
		status.Set(err.Error())
	}
})
```

- No macOS e Windows, `ReadClipboardItems` e `WriteClipboardItems` salvam e restauram todos os formatos da área de transferência; `ClipboardChangeCount` detecta uma nova cópia.

## Abrir links e arquivos

`cx.OpenURL` abre um link no navegador ou no app correspondente. `core.CheckURL` diz se uma URL é aceitável:

```go
if err := core.CheckURL(url); err == nil {
	cx.OpenURL(url, func(opened bool) {
		if !opened {
			status.Set("No app opens that link.")
		}
	})
}
```

- `cx.OpenFile` abre um arquivo no app padrão dele.
- `cx.Share` mostra a folha de compartilhamento para arquivos ou texto:

```go
cx.Share(core.ShareOptions{
	Files: []core.SharedFile{{Path: path, Name: "Notes.txt"}},
	Text:  "A note from NSGo",
}, func(shown bool, err error) {})
```

- `mobile.OnShared` recebe o que outros apps compartilham com o seu ([compartilhamentos recebidos](building/integration.md#compartilhamentos-recebidos-no-ios)).
- Em desktops, `desktop.RevealFile` mostra um arquivo no Finder ou no Explorer, e `desktop.TrashFile` o move para a Lixeira.
- `desktop.QuickLook` pré-visualiza arquivos no macOS, Windows e GNOME:

```go
if desktop.CanQuickLook(cx) {
	desktop.QuickLook(cx, []string{reportPath, sourcePath}, 0)
}
```

- `desktop.LookUp` mostra o dicionário do macOS para o texto selecionado:

```go
var area core.Ref
var selected core.TextSelection
core.View{Ref: &area, Selectable: true, OnTextSelection: func(s core.TextSelection) { selected = s }, Children: subtitles}
// From a menu item or a shortcut:
if desktop.CanLookUp(cx) {
	desktop.LookUp(cx, selected.Text, &area, selected.Bounds)
}
```

## Ícones em menus nativos

`desktop.MenuItem.Icon` mostra um ícone em menus do app, do Dock, da bandeja e popup. Um SVG de uma cor segue a cor do texto do menu.

```go
desktop.SetApplicationMenu(cx, []desktop.MenuItem{{
	Label: "File",
	Items: []desktop.MenuItem{
		{Label: "Open Folder…", Icon: desktop.MenuIcon{SVG: lucide.Folder()}, OnSelect: openFolder},
		{Label: "Export", Icon: desktop.MenuIcon{Data: exportPNG, Template: true}, OnSelect: exportFile},
	},
}})
```

## Ciclo de vida e dispositivo

- `cx.Env().Lifecycle()` diz se o app está ativo, inativo ou em segundo plano.
- `cx.OnQuit` salva o trabalho quando o app fecha, com 200 ms para terminar:

```go
cx.OnQuit(func(ctx context.Context) { saveDraft(ctx) })
```

- `desktop.OnQuitRequest` pode cancelar ou adiar o fechamento, por exemplo para perguntar sobre mudanças não salvas. `Forced()` é true no logout e quando um instalador ou desinstalador do Windows fecha o app, quando não dá para esperar.
- `cx.OnKey` associa um atalho de teclado; `core.KeyOptions` define onde ele funciona.
- `cx.OnOpenFiles` recebe documentos abertos com o app.
- `desktop.FrontmostApp` diz qual app está na frente, para mascotes de desktop e rastreadores de tempo.
- `cx.Env().DeviceName()` e `DeviceModel()` identificam o dispositivo.
- `cx.Env().ThermalState()` e `LowPowerMode()` ajudam um app a aliviar seu trabalho.

## Bateria

`cx.Env().Battery()` dá a carga de 0 a 1 e se está carregando; `cx.OnBatteryChange` ouve as mudanças.

```go
battery := cx.Env().Battery()
if battery.State == core.BatteryUnplugged && battery.Level >= 0 && battery.Level <= 0.2 {
	// Offer to wait for a charger.
}
cx.OnBatteryChange(func(b core.Battery) { log.Printf("battery %v %v", b.Level, b.State) })
```

## Manter a tela ligada

`cx.KeepAwake("Playing video", core.KeepAwakeOptions{Display: true})` mantém a tela ligada até você chamar a função de liberação que ele retorna, ou até o escopo terminar.

## Orientação da interface

`cx.RequestOrientation(core.OrientationLandscape)` pede paisagem, por exemplo para um player em tela cheia, até seu escopo terminar. Em um navegador, entre em tela cheia antes com `desktop.ToggleFullScreen(cx)` a partir de um toque.

## Gestos de borda do sistema

Um jogo com controles na borda da tela pode pedir ao sistema para adiar seus gestos de borda enquanto eles estão ativos:

```go
release := mobile.DeferSystemGestures(cx, mobile.SystemGestureOptions{
	IOSEdges: mobile.GestureEdgeBottom,
	AndroidRects: []core.Bounds{{
		Origin: core.Point{Y: 120},
		Size:   core.Size{Width: 24, Height: 96},
	}},
})
```

## Sobreposições no Android

`mobile.OpenOverlay` mostra uma view sobre outros apps no Android, como um placar flutuante. Precisa de `SYSTEM_ALERT_WINDOW` em `android.permissions`, concedida nas configurações do sistema:

```go
mobile.RequestOverlayPermission(cx, func(p core.OverlayPermission) {
	if p == mobile.OverlayGranted {
		mobile.OpenOverlay(cx, mobile.OverlayOptions{Width: 200, Height: 80}, Score)
	}
})
```
