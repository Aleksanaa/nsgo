---
title: Widgets
description: Mostre as views do app na tela de início, na tela bloqueada, na mesa do Mac e no launcher do Android.
group: Recursos de plataforma
order: 74
---

Widgets mostram uma visão rápida do app, esteja ele rodando ou não, no iPhone, iPad, Mac e Android.

## Um tipo de widget

Declare cada tipo no `nsgo.yaml`:

```yaml
widgets:
  - kind: counter
    name: Counter                 # shown in the system's gallery of widgets
    description: Shows the count.
    families: [small, medium, circular]  # also large, extra_large, rectangular and inline
# apple: { app_group: group.dev.example.hello }  # the shared App Group, group.<id> by default
```

`build` compila a extensão de widget da Apple com o compilador Swift do Xcode; o Android desenha o mesmo conteúdo como App Widgets. `name` e `description` podem ser chaves de catálogo, para traduzi-los.

Um build para a Mac App Store precisa de `apple.app_group` e dos perfis `sign.macos_profile` e `sign.widgets_profile` ([lojas](building/stores.md)).

## Uma linha do tempo

`widget.Update` define o que um tipo mostra, como entradas entre as quais o sistema alterna nas suas datas, sem o app:

```go
err := widget.Update("counter", widget.Entry{
	View: widget.Column{Style: widget.Style{Gap: 4}, Children: []widget.View{
		widget.Text{Content: "Count", Style: widget.Style{TextStyle: widget.Caption, Color: widget.Secondary}},
		widget.Text{Content: strconv.Itoa(n), Style: widget.Style{FontSize: 44, FontWeight: core.FontWeightBold}},
	}},
})
```

- Uma `Date` zerada significa agora.
- `Entry.Families` dá a uma família sua própria view; `Entry.URL` abre o app ao tocar.
- Em segundo plano, o iOS permite algumas dezenas de atualizações por dia.
- `widget.Available` diz se os widgets funcionam; pode rodar antes do `nsgo.Run`.

## Views

As views de widget se organizam como no SwiftUI: `Text`, `Symbol`, `Image`, `Column`, `Row`, `Stack`, `Spacer`, `Divider`, `Rectangle`, `Progress`, `Gauge` e `Date`, cujos formatos `Timer` e `Relative` contam sozinhos:

```go
widget.Entry{
	View: widget.Column{Style: widget.Style{Gap: 4}, Children: []widget.View{
		widget.Text{Content: "Next hour in", Style: widget.Style{TextStyle: widget.Caption, Color: widget.Secondary}},
		widget.Date{Time: hour, Format: widget.Timer, Style: widget.Style{TextStyle: widget.Title2, FontVariant: core.FontTabularNums}},
		widget.Progress{Value: 0.4, Style: widget.Style{Color: widget.Accent}},
	}},
}
```

`widget.Primary`, `Secondary` e `Accent` seguem a aparência.

## Botões

`widget.Button` executa `widget.OnAction` sem abrir o app, no iOS 17 e macOS 14 e posteriores. Registre o handler em `main`, antes do `nsgo.Run`, e chame `widget.Update` antes de ele retornar:

```go
widget.Button{Action: "refresh", Children: []widget.View{
    widget.Text{Content: "Refresh"},
}}
```

## Android

O launcher escolhe uma família pelo tamanho do widget. Os links abrem o app por um esquema em `url_schemes`. Entradas futuras podem chegar atrasadas em segundo plano. Use `Image` para ilustrações, pois só símbolos comuns são desenhados. Hosts incorporados não têm widgets.
