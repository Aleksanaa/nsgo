---
title: 画像とアイコン
description: URL、リソース、バイト列、ピクセルから画像を表示し、アイコンを描く。
group: コアコンセプト
order: 24
---

## 画像

`core.Image` は URL、ファイル、アプリのリソース、バイト列からビットマップや SVG を表示します。プラットフォームがバックグラウンドで読み込み、デコードし、キャッシュします。

```go
core.Image{
	Source: core.Src("https://example.com/cover.jpg"),
	ResizeMode: core.Cover,
	Style: core.Style{Width: core.Pt(160), Height: core.Pt(100), CornerRadius: 12},
}
```

- `ResizeMode`：`core.Cover` は埋めて切り抜き、`core.Contain` は全体を収め、`core.Center` は元のサイズのまま。
- `TintColor` は着色、`BlurRadius` はぼかし、`ObjectPosition` は位置合わせ。
- `Sampling: core.ImageSamplingNearest` はピクセルアートをくっきり保ちます。
- 画像にサイズを付けるか、ソースにサイズを入れてください。どちらもないと 0×0 です。
- GIF と WebP のアニメーションは再生され、SVG はどのサイズでも鮮明です。

## リソース

`resources/` のファイルはアプリと一緒に出荷されます。`asset:` で読み込み、`Scales` で画面に合う `@2x`、`@3x` のファイルを選びます。

```go
core.Image{Source: core.ImageSource{
	URI:    "asset:images/cover.png",
	Scales: core.ScalesOf(1, 2, 3),
}}
```

- `Placeholder` は読み込み中に表示され、`FadeDuration` で画像をフェードインします。
- `OnLoad` と `OnError` で読み込みを追跡します。
- `cx.PrefetchImage` は事前にダウンロードし、`cx.ImageSize` は表示せずにサイズを読みます。
- `cx.SetImageCacheLimit` はメモリキャッシュを設定します（既定 32 MiB）。

## アプリが描くフレーム

`Pixels` は、動画デコーダやエミュレータのフレームのように、アプリが書き込む `*image.RGBA` をエンコードなしで表示します。同じバッファに書き、フレームごとに `Version` を増やします。

```go
frame := image.NewRGBA(image.Rect(0, 0, 960, 540))
version := core.NewSignal(cx, uint64(0))
var tick func(time.Time)
tick = func(at time.Time) {
	if decoder.WriteDue(at, frame) { // 次のフレームを frame.Pix に書き込む
		version.Set(version.Get() + 1)
	}
	cx.RequestAnimationFrame(tick)
}
cx.RequestAnimationFrame(tick)

core.Image{ResizeMode: core.Contain, SourceFunc: func() core.ImageSource {
	return core.ImageSource{Pixels: frame, Version: version.Get()}
}}
```

`core.Canvas` と `core.Shader` も同じ方法でピクセルを受け取ります。

## ビューのキャプチャ

`cx.Capture(&ref, done)` はマウントされたビューの PNG バイト列を返し、`nil` ならウィンドウ全体を返します。キャンバス、シェーダー、ネイティブビューも含み、ミニプログラム、HarmonyOS、watchOS 以外で使えます。共有するには、キャッシュフォルダのファイルに書いて `core.ShareOptions.Files` に渡します。

Web ビューの `Ref.Snapshot(core.WebSnapshot{FullPage: true}, done)` は、画面外にあってもページ全体を描画します。

## アイコン

`core.Icon` は現在の文字色で SVG を描き、高さはフォントサイズです。

```go
core.Icon{SVG: lucide.Search, Style: core.Style{FontSize: 20}, Label: "Search"}
```

`icons/lucide` にはすべての Lucide アイコンがあります（`lucide.ArrowUpRight` など）。`Label` で名前を付けない限り、アイコンはスクリーンリーダーから隠されます。

## スタイル付きの画像

`ui.Image` は画像を角丸の枠に入れ、読み込み中はプレースホルダー、失敗時はアイコンを表示します。

```go
ui.Image{
	Source:      core.Src("asset:images/cover.png"),
	Label:       "Cover",
	ResizeMode:  core.Cover,
	AspectRatio: 16.0 / 9.0,
	Placeholder: ui.Skeleton{Style: core.Style{Height: core.Pt(180)}},
}
```
