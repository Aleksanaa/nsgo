---
title: Gambar dan ikon
description: Tampilkan gambar dari URL, resource, byte, atau piksel, dan gambar ikon.
group: Konsep inti
order: 24
---

## Sebuah gambar

`core.Image` menampilkan bitmap atau SVG dari URL, file, resource aplikasi, atau byte. Platform memuat, mendekode, dan menyimpannya di cache di latar belakang.

```go
core.Image{
	Source: core.Src("https://example.com/cover.jpg"),
	ResizeMode: core.Cover,
	Style: core.Style{Width: core.Pt(160), Height: core.Pt(100), CornerRadius: 12},
}
```

- `ResizeMode`: `core.Cover` mengisi dan memotong, `core.Contain` menyesuaikan, `core.Center` mempertahankan ukuran asli.
- `TintColor` mewarnai ulang, `BlurRadius` memburamkan, `ObjectPosition` meratakan.
- `Sampling: core.ImageSamplingNearest` menjaga pixel art tetap tajam.
- Beri gambar ukuran, atau ukuran di sumbernya: tanpa itu ukurannya 0 kali 0.
- Animasi GIF dan WebP diputar; SVG tetap tajam di ukuran apa pun.

## Resource

File di `resources/` ikut dikirim bersama aplikasi. Muat dengan `asset:`; `Scales` memilih file `@2x` dan `@3x` untuk layar:

```go
core.Image{Source: core.ImageSource{
	URI:    "asset:images/cover.png",
	Scales: core.ScalesOf(1, 2, 3),
}}
```

- `Placeholder` tampil saat memuat, dan `FadeDuration` memudarkan gambar masuk.
- `OnLoad` dan `OnError` mengikuti pemuatan.
- `cx.PrefetchImage` mengunduh lebih dulu; `cx.ImageSize` membaca ukuran tanpa menampilkan.
- `cx.SetImageCacheLimit` mengatur cache memori, bawaan 32 MiB.

## Frame yang digambar aplikasi

`Pixels` menampilkan `*image.RGBA` yang ditulis aplikasi, seperti frame dekoder video atau emulator, tanpa encoding. Tulis ke buffer yang sama dan naikkan `Version` setiap frame:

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

`core.Canvas` dan `core.Shader` menerima piksel dengan cara yang sama.

## Menangkap view

`cx.Capture(&ref, done)` memberi byte PNG dari view yang terpasang, atau seluruh jendela dengan `nil`. Ini mencakup kanvas, shader, dan view native, di setiap platform kecuali mini program, HarmonyOS, dan watchOS. Untuk membagikannya, tulis ke file di folder cache lalu berikan ke `core.ShareOptions.Files`.

`Ref.Snapshot(core.WebSnapshot{FullPage: true}, done)` milik tampilan web merender seluruh halaman, bahkan saat di luar layar.

## Ikon

`core.Icon` menggambar SVG dengan warna teks saat ini, setinggi ukuran font:

```go
core.Icon{SVG: lucide.Search, Style: core.Style{FontSize: 20}, Label: "Search"}
```

`icons/lucide` memiliki setiap ikon Lucide, seperti `lucide.ArrowUpRight`. Ikon disembunyikan dari pembaca layar kecuali `Label` menamainya.

## Gambar bergaya

`ui.Image` menaruh gambar dalam bingkai membulat, dengan placeholder saat memuat dan ikon jika gagal:

```go
ui.Image{
	Source:      core.Src("asset:images/cover.png"),
	Label:       "Cover",
	ResizeMode:  core.Cover,
	AspectRatio: 16.0 / 9.0,
	Placeholder: ui.Skeleton{Style: core.Style{Height: core.Pt(180)}},
}
```
