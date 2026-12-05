---
title: Görseller ve simgeler
description: URL'lerden, kaynaklardan, baytlardan veya piksellerden görsel gösterin ve simge çizin.
group: Temel kavramlar
order: 24
---

## Bir görsel

`core.Image`, bir URL'den, dosyadan, uygulamanın kaynaklarından veya baytlardan bir bitmap ya da SVG gösterir. Platform onu arka planda yükler, çözer ve önbelleğe alır.

```go
core.Image{
	Source: core.Src("https://example.com/cover.jpg"),
	ResizeMode: core.Cover,
	Style: core.Style{Width: core.Pt(160), Height: core.Pt(100), CornerRadius: 12},
}
```

- `ResizeMode`: `core.Cover` doldurur ve kırpar, `core.Contain` sığdırır, `core.Center` doğal boyutu korur.
- `TintColor` yeniden renklendirir, `BlurRadius` bulanıklaştırır, `ObjectPosition` hizalar.
- `Sampling: core.ImageSamplingNearest` piksel sanatını keskin tutar.
- Görsele veya kaynağına bir boyut verin: boyut yoksa 0'a 0'dır.
- GIF ve WebP animasyonları oynatılır; SVG'ler her boyutta keskin kalır.

## Kaynaklar

`resources/` altındaki dosyalar uygulamayla birlikte dağıtılır. Birini `asset:` ile yükleyin; `Scales`, ekran için `@2x` ve `@3x` dosyalarını seçer:

```go
core.Image{Source: core.ImageSource{
	URI:    "asset:images/cover.png",
	Scales: core.ScalesOf(1, 2, 3),
}}
```

- `Placeholder` yüklenirken görünür ve `FadeDuration` görseli yavaşça belirtir.
- `OnLoad` ve `OnError` yüklemeyi izler.
- `cx.PrefetchImage` önceden indirir; `cx.ImageSize` göstermeden boyut okur.
- `cx.SetImageCacheLimit` bellek önbelleğini ayarlar, varsayılan 32 MiB.

## Uygulamanın çizdiği kareler

`Pixels`, uygulamanın yazdığı bir `*image.RGBA`'yı, örneğin bir video çözücünün veya öykünücünün karelerini, kodlama olmadan gösterir. Aynı arabelleğe yazın ve her karede `Version`'ı artırın:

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

`core.Canvas` ve `core.Shader` pikselleri aynı şekilde alır.

## Bir görünümü yakalamak

`cx.Capture(&ref, done)`, bağlanmış bir görünümün veya `nil` ile tüm pencerenin PNG baytlarını verir. Mini programlar, HarmonyOS ve watchOS dışındaki her platformda tuvalleri, shader'ları ve yerel görünümleri içerir. Paylaşmak için önbellek klasöründeki bir dosyaya yazın ve `core.ShareOptions.Files`'a geçirin.

Bir web görünümünün `Ref.Snapshot(core.WebSnapshot{FullPage: true}, done)` çağrısı, ekran dışındayken bile tüm sayfayı işler.

## Simgeler

`core.Icon`, geçerli metin renginde, yazı tipi boyutu yüksekliğinde bir SVG çizer:

```go
core.Icon{SVG: lucide.Search, Style: core.Style{FontSize: 20}, Label: "Search"}
```

`icons/lucide`, `lucide.ArrowUpRight` gibi tüm Lucide simgelerini içerir. Bir simge, `Label` onu adlandırmadıkça ekran okuyuculardan gizlenir.

## Stilli görsel

`ui.Image`, bir görseli yuvarlatılmış bir çerçeveye koyar; yüklenirken yer tutucu, başarısız olursa bir simge gösterir:

```go
ui.Image{
	Source:      core.Src("asset:images/cover.png"),
	Label:       "Cover",
	ResizeMode:  core.Cover,
	AspectRatio: 16.0 / 9.0,
	Placeholder: ui.Skeleton{Style: core.Style{Height: core.Pt(180)}},
}
```
