---
title: Imágenes e iconos
description: Muestra imágenes desde URL, recursos, bytes o píxeles, y dibuja iconos.
group: Conceptos básicos
order: 24
---

## Una imagen

`core.Image` muestra un mapa de bits o SVG desde una URL, un archivo, los recursos de la app o bytes. La plataforma lo carga, decodifica y almacena en caché en segundo plano.

```go
core.Image{
	Source: core.Src("https://example.com/cover.jpg"),
	ResizeMode: core.Cover,
	Style: core.Style{Width: core.Pt(160), Height: core.Pt(100), CornerRadius: 12},
}
```

- `ResizeMode`: `core.Cover` llena y recorta, `core.Contain` encaja, `core.Center` mantiene el tamaño natural.
- `TintColor` recolorea, `BlurRadius` desenfoca, `ObjectPosition` alinea.
- `Sampling: core.ImageSamplingNearest` mantiene nítido el pixel art.
- Dale un tamaño a la imagen, o un tamaño en su origen: sin ninguno mide 0 por 0.
- Las animaciones GIF y WebP se reproducen; los SVG se ven nítidos a cualquier tamaño.

## Recursos

Los archivos de `resources/` se distribuyen con la app. Carga uno con `asset:`; `Scales` elige archivos `@2x` y `@3x` para la pantalla:

```go
core.Image{Source: core.ImageSource{
	URI:    "asset:images/cover.png",
	Scales: core.ScalesOf(1, 2, 3),
}}
```

- `Placeholder` se muestra mientras carga, y `FadeDuration` hace aparecer la imagen.
- `OnLoad` y `OnError` siguen la carga.
- `cx.PrefetchImage` descarga por adelantado; `cx.ImageSize` lee un tamaño sin mostrarla.
- `cx.SetImageCacheLimit` fija la caché en memoria, 32 MiB por defecto.

## Fotogramas que dibuja la app

`Pixels` muestra un `*image.RGBA` que escribe la app, como los fotogramas de un decodificador de vídeo o un emulador, sin codificar. Escribe en el mismo búfer e incrementa `Version` en cada fotograma:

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

`core.Canvas` y `core.Shader` aceptan píxeles de la misma forma.

## Capturar una vista

`cx.Capture(&ref, done)` da los bytes PNG de una vista montada, o de toda la ventana con `nil`. Incluye lienzos, shaders y vistas nativas, en todas las plataformas salvo miniprogramas, HarmonyOS y watchOS. Para compartirla, escríbela en un archivo de la carpeta de caché y pásala a `core.ShareOptions.Files`.

`Ref.Snapshot(core.WebSnapshot{FullPage: true}, done)` de una vista web renderiza la página entera, incluso fuera de pantalla.

## Iconos

`core.Icon` dibuja un SVG en el color del texto actual, tan alto como el tamaño de fuente:

```go
core.Icon{SVG: lucide.Search, Style: core.Style{FontSize: 20}, Label: "Search"}
```

`icons/lucide` tiene todos los iconos de Lucide, como `lucide.ArrowUpRight`. Un icono queda oculto para los lectores de pantalla salvo que `Label` lo nombre.

## La imagen con estilo

`ui.Image` pone una imagen en un marco redondeado, con un marcador mientras carga y un icono si falla:

```go
ui.Image{
	Source:      core.Src("asset:images/cover.png"),
	Label:       "Cover",
	ResizeMode:  core.Cover,
	AspectRatio: 16.0 / 9.0,
	Placeholder: ui.Skeleton{Style: core.Style{Height: core.Pt(180)}},
}
```
