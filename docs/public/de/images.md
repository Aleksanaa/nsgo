---
title: Bilder und Icons
description: Bilder aus URLs, Ressourcen, Bytes oder Pixeln anzeigen und Icons zeichnen.
group: Kernkonzepte
order: 24
---

## Ein Bild

`core.Image` zeigt eine Bitmap oder ein SVG aus einer URL, einer Datei, den Ressourcen der App oder Bytes. Die Plattform lädt, dekodiert und cacht es im Hintergrund.

```go
core.Image{
	Source: core.Src("https://example.com/cover.jpg"),
	ResizeMode: core.Cover,
	Style: core.Style{Width: core.Pt(160), Height: core.Pt(100), CornerRadius: 12},
}
```

- `ResizeMode`: `core.Cover` füllt und beschneidet, `core.Contain` passt ein, `core.Center` behält die natürliche Größe.
- `TintColor` färbt um, `BlurRadius` macht unscharf, `ObjectPosition` richtet aus.
- `Sampling: core.ImageSamplingNearest` hält Pixel-Art scharf.
- Gib dem Bild eine Größe, oder seiner Quelle: Ohne ist es 0 mal 0.
- GIF- und WebP-Animationen laufen; SVGs bleiben in jeder Größe scharf.

## Ressourcen

Dateien unter `resources/` werden mit der App ausgeliefert. Lade eine mit `asset:`; `Scales` wählt `@2x`- und `@3x`-Dateien für den Bildschirm:

```go
core.Image{Source: core.ImageSource{
	URI:    "asset:images/cover.png",
	Scales: core.ScalesOf(1, 2, 3),
}}
```

- `Placeholder` erscheint beim Laden, und `FadeDuration` blendet das Bild ein.
- `OnLoad` und `OnError` verfolgen das Laden.
- `cx.PrefetchImage` lädt vorab; `cx.ImageSize` liest eine Größe, ohne anzuzeigen.
- `cx.SetImageCacheLimit` setzt den Speichercache, standardmäßig 32 MiB.

## Frames, die die App zeichnet

`Pixels` zeigt ein `*image.RGBA`, das die App schreibt, etwa Frames eines Videodecoders oder Emulators, ohne Kodierung. Schreibe in denselben Puffer und erhöhe `Version` für jeden Frame:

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

`core.Canvas` und `core.Shader` nehmen Pixel auf dieselbe Weise.

## Eine View erfassen

`cx.Capture(&ref, done)` liefert PNG-Bytes einer eingehängten View, oder mit `nil` des ganzen Fensters. Das schließt Leinwände, Shader und native Views ein, auf jeder Plattform außer Miniprogrammen, HarmonyOS und watchOS. Zum Teilen schreibe es in eine Datei im Cache-Ordner und übergib sie an `core.ShareOptions.Files`.

`Ref.Snapshot(core.WebSnapshot{FullPage: true}, done)` einer Webansicht rendert ihre ganze Seite, auch außerhalb des Bildschirms.

## Icons

`core.Icon` zeichnet ein SVG in der aktuellen Textfarbe, so hoch wie die Schriftgröße:

```go
core.Icon{SVG: lucide.Search, Style: core.Style{FontSize: 20}, Label: "Search"}
```

`icons/lucide` hat jedes Lucide-Icon, etwa `lucide.ArrowUpRight`. Ein Icon ist vor Screenreadern verborgen, außer `Label` benennt es.

## Das gestylte Bild

`ui.Image` setzt ein Bild in einen abgerundeten Rahmen, mit Platzhalter beim Laden und einem Icon bei Fehlern:

```go
ui.Image{
	Source:      core.Src("asset:images/cover.png"),
	Label:       "Cover",
	ResizeMode:  core.Cover,
	AspectRatio: 16.0 / 9.0,
	Placeholder: ui.Skeleton{Style: core.Style{Height: core.Pt(180)}},
}
```
