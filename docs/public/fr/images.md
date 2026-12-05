---
title: Images et icônes
description: Afficher des images depuis des URL, des ressources, des octets ou des pixels, et dessiner des icônes.
group: Concepts clés
order: 24
---

## Une image

`core.Image` affiche un bitmap ou un SVG depuis une URL, un fichier, les ressources de l'application ou des octets. La plateforme le charge, le décode et le met en cache en arrière-plan.

```go
core.Image{
	Source: core.Src("https://example.com/cover.jpg"),
	ResizeMode: core.Cover,
	Style: core.Style{Width: core.Pt(160), Height: core.Pt(100), CornerRadius: 12},
}
```

- `ResizeMode` : `core.Cover` remplit et rogne, `core.Contain` ajuste, `core.Center` garde la taille naturelle.
- `TintColor` recolore, `BlurRadius` floute, `ObjectPosition` aligne.
- `Sampling: core.ImageSamplingNearest` garde le pixel art net.
- Donnez une taille à l'image, ou à sa source : sans elle, elle fait 0 sur 0.
- Les animations GIF et WebP sont jouées ; les SVG restent nets à toute taille.

## Ressources

Les fichiers sous `resources/` sont livrés avec l'application. Chargez-en un avec `asset:` ; `Scales` choisit les fichiers `@2x` et `@3x` pour l'écran :

```go
core.Image{Source: core.ImageSource{
	URI:    "asset:images/cover.png",
	Scales: core.ScalesOf(1, 2, 3),
}}
```

- `Placeholder` s'affiche pendant le chargement, et `FadeDuration` fait apparaître l'image en fondu.
- `OnLoad` et `OnError` suivent le chargement.
- `cx.PrefetchImage` télécharge à l'avance ; `cx.ImageSize` lit une taille sans afficher.
- `cx.SetImageCacheLimit` règle le cache mémoire, 32 Mio par défaut.

## Images que dessine l'application

`Pixels` affiche une `*image.RGBA` que l'application écrit, comme les images d'un décodeur vidéo ou d'un émulateur, sans encodage. Écrivez dans le même tampon et incrémentez `Version` à chaque image :

```go
frame := image.NewRGBA(image.Rect(0, 0, 960, 540))
version := core.NewSignal(cx, uint64(0))
var tick func(time.Time)
tick = func(at time.Time) {
	if decoder.WriteDue(at, frame) { // écrit l’image suivante dans frame.Pix
		version.Set(version.Get() + 1)
	}
	cx.RequestAnimationFrame(tick)
}
cx.RequestAnimationFrame(tick)

core.Image{ResizeMode: core.Contain, SourceFunc: func() core.ImageSource {
	return core.ImageSource{Pixels: frame, Version: version.Get()}
}}
```

`core.Canvas` et `core.Shader` prennent des pixels de la même façon.

## Capturer une vue

`cx.Capture(&ref, done)` donne les octets PNG d'une vue montée, ou de toute la fenêtre avec `nil`. Cela inclut canevas, shaders et vues natives, sur toutes les plateformes sauf mini-programmes, HarmonyOS et watchOS. Pour la partager, écrivez-la dans un fichier du dossier de cache et passez-le à `core.ShareOptions.Files`.

`Ref.Snapshot(core.WebSnapshot{FullPage: true}, done)` d'une vue web rend toute sa page, même hors écran.

## Icônes

`core.Icon` dessine un SVG dans la couleur de texte courante, aussi haut que la taille de police :

```go
core.Icon{SVG: lucide.Search, Style: core.Style{FontSize: 20}, Label: "Search"}
```

`icons/lucide` contient toutes les icônes Lucide, comme `lucide.ArrowUpRight`. Une icône est cachée aux lecteurs d'écran sauf si `Label` la nomme.

## L'image stylée

`ui.Image` place une image dans un cadre arrondi, avec un espace réservé pendant le chargement et une icône en cas d'échec :

```go
ui.Image{
	Source:      core.Src("asset:images/cover.png"),
	Label:       "Cover",
	ResizeMode:  core.Cover,
	AspectRatio: 16.0 / 9.0,
	Placeholder: ui.Skeleton{Style: core.Style{Height: core.Pt(180)}},
}
```
