---
title: Immagini e icone
description: Mostra immagini da URL, risorse, byte o pixel, e disegna icone.
group: Concetti chiave
order: 24
---

## Un'immagine

`core.Image` mostra una bitmap o un SVG da un URL, un file, le risorse dell'app o dei byte. La piattaforma la carica, la decodifica e la mette in cache in background.

```go
core.Image{
	Source: core.Src("https://example.com/cover.jpg"),
	ResizeMode: core.Cover,
	Style: core.Style{Width: core.Pt(160), Height: core.Pt(100), CornerRadius: 12},
}
```

- `ResizeMode`: `core.Cover` riempie e ritaglia, `core.Contain` adatta, `core.Center` mantiene la dimensione naturale.
- `TintColor` ricolora, `BlurRadius` sfoca, `ObjectPosition` allinea.
- `Sampling: core.ImageSamplingNearest` mantiene nitida la pixel art.
- Dai una dimensione all'immagine, o alla sua sorgente: senza, è 0 per 0.
- Le animazioni GIF e WebP vengono riprodotte; gli SVG restano nitidi a ogni dimensione.

## Risorse

I file in `resources/` vengono distribuiti con l'app. Caricane uno con `asset:`; `Scales` sceglie i file `@2x` e `@3x` per lo schermo:

```go
core.Image{Source: core.ImageSource{
	URI:    "asset:images/cover.png",
	Scales: core.ScalesOf(1, 2, 3),
}}
```

- `Placeholder` compare durante il caricamento, e `FadeDuration` fa apparire l'immagine in dissolvenza.
- `OnLoad` e `OnError` seguono il caricamento.
- `cx.PrefetchImage` scarica in anticipo; `cx.ImageSize` legge una dimensione senza mostrare.
- `cx.SetImageCacheLimit` imposta la cache in memoria, 32 MiB per impostazione predefinita.

## Frame disegnati dall'app

`Pixels` mostra un `*image.RGBA` che l'app scrive, come i frame di un decoder video o di un emulatore, senza codifica. Scrivi nello stesso buffer e incrementa `Version` a ogni frame:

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

`core.Canvas` e `core.Shader` accettano pixel allo stesso modo.

## Catturare una vista

`cx.Capture(&ref, done)` dà i byte PNG di una vista montata, o dell'intera finestra con `nil`. Include canvas, shader e viste native, su ogni piattaforma tranne miniprogrammi, HarmonyOS e watchOS. Per condividerla, scrivila in un file nella cartella della cache e passalo a `core.ShareOptions.Files`.

`Ref.Snapshot(core.WebSnapshot{FullPage: true}, done)` di una vista web rende l'intera pagina, anche fuori schermo.

## Icone

`core.Icon` disegna un SVG nel colore del testo corrente, alto quanto la dimensione del font:

```go
core.Icon{SVG: lucide.Search, Style: core.Style{FontSize: 20}, Label: "Search"}
```

`icons/lucide` ha tutte le icone Lucide, come `lucide.ArrowUpRight`. Un'icona è nascosta agli screen reader a meno che `Label` non la nomini.

## L'immagine stilizzata

`ui.Image` mette un'immagine in una cornice arrotondata, con un segnaposto durante il caricamento e un'icona in caso di errore:

```go
ui.Image{
	Source:      core.Src("asset:images/cover.png"),
	Label:       "Cover",
	ResizeMode:  core.Cover,
	AspectRatio: 16.0 / 9.0,
	Placeholder: ui.Skeleton{Style: core.Style{Height: core.Pt(180)}},
}
```
