---
title: Imagens e ícones
description: Mostre imagens de URLs, recursos, bytes ou pixels, e desenhe ícones.
group: Conceitos principais
order: 24
---

## Uma imagem

`core.Image` mostra um bitmap ou SVG de uma URL, um arquivo, os recursos do app ou bytes. A plataforma carrega, decodifica e faz cache em segundo plano.

```go
core.Image{
	Source: core.Src("https://example.com/cover.jpg"),
	ResizeMode: core.Cover,
	Style: core.Style{Width: core.Pt(160), Height: core.Pt(100), CornerRadius: 12},
}
```

- `ResizeMode`: `core.Cover` preenche e recorta, `core.Contain` ajusta, `core.Center` mantém o tamanho natural.
- `TintColor` recolore, `BlurRadius` desfoca, `ObjectPosition` alinha.
- `Sampling: core.ImageSamplingNearest` mantém pixel art nítida.
- Dê um tamanho à imagem, ou à sua fonte: sem ele, ela fica 0 por 0.
- Animações GIF e WebP são reproduzidas; SVGs ficam nítidos em qualquer tamanho.

## Recursos

Arquivos em `resources/` vão junto com o app. Carregue um com `asset:`; `Scales` escolhe arquivos `@2x` e `@3x` para a tela:

```go
core.Image{Source: core.ImageSource{
	URI:    "asset:images/cover.png",
	Scales: core.ScalesOf(1, 2, 3),
}}
```

- `Placeholder` aparece durante o carregamento, e `FadeDuration` faz a imagem surgir aos poucos.
- `OnLoad` e `OnError` acompanham o carregamento.
- `cx.PrefetchImage` baixa antes; `cx.ImageSize` lê um tamanho sem mostrar.
- `cx.SetImageCacheLimit` define o cache em memória, 32 MiB por padrão.

## Quadros que o app desenha

`Pixels` mostra uma `*image.RGBA` que o app escreve, como os quadros de um decodificador de vídeo ou emulador, sem codificação. Escreva no mesmo buffer e incremente `Version` a cada quadro:

```go
frame := image.NewRGBA(image.Rect(0, 0, 960, 540))
version := core.NewSignal(cx, uint64(0))
var tick func(time.Time)
tick = func(at time.Time) {
	if decoder.WriteDue(at, frame) { // writes the next frame into frame.Pix
		version.Set(version.Get() + 1)
	}
	cx.RequestAnimationFrame(tick)
}
cx.RequestAnimationFrame(tick)

core.Image{ResizeMode: core.Contain, SourceFunc: func() core.ImageSource {
	return core.ImageSource{Pixels: frame, Version: version.Get()}
}}
```

`core.Canvas` e `core.Shader` aceitam pixels do mesmo jeito.

## Capturar uma view

`cx.Capture(&ref, done)` dá os bytes PNG de uma view montada, ou da janela inteira com `nil`. Inclui canvas, shaders e views nativas, em todas as plataformas exceto miniprogramas, HarmonyOS e watchOS. Para compartilhar, escreva em um arquivo na pasta de cache e passe-o a `core.ShareOptions.Files`.

`Ref.Snapshot(core.WebSnapshot{FullPage: true}, done)` de uma visualização web renderiza a página inteira, mesmo fora da tela.

## Ícones

`core.Icon` desenha um SVG na cor de texto atual, da altura do tamanho da fonte:

```go
core.Icon{SVG: lucide.Search, Style: core.Style{FontSize: 20}, Label: "Search"}
```

`icons/lucide` tem todos os ícones Lucide, como `lucide.ArrowUpRight`. Um ícone fica oculto para leitores de tela, a menos que `Label` o nomeie.

## A imagem estilizada

`ui.Image` coloca uma imagem em uma moldura arredondada, com um espaço reservado durante o carregamento e um ícone se falhar:

```go
ui.Image{
	Source:      core.Src("asset:images/cover.png"),
	Label:       "Cover",
	ResizeMode:  core.Cover,
	AspectRatio: 16.0 / 9.0,
	Placeholder: ui.Skeleton{Style: core.Style{Height: core.Pt(180)}},
}
```
