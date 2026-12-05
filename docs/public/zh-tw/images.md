---
title: 圖片與圖示
description: 顯示來自 URL、資源、位元組或畫素的圖片，並繪製圖示。
group: 核心概念
order: 24
---

## 圖片

`core.Image` 顯示來自 URL、檔案、應用程式資源或位元組的點陣圖或 SVG。平台在後臺載入、解碼和快取。

```go
core.Image{
	Source: core.Src("https://example.com/cover.jpg"),
	ResizeMode: core.Cover,
	Style: core.Style{Width: core.Pt(160), Height: core.Pt(100), CornerRadius: 12},
}
```

- `ResizeMode`：`core.Cover` 填滿並裁剪，`core.Contain` 完整顯示，`core.Center` 保持原始尺寸。
- `TintColor` 著色，`BlurRadius` 模糊，`ObjectPosition` 對齊。
- `Sampling: core.ImageSamplingNearest` 讓畫素畫保持清晰。
- 給圖片設定尺寸，或在來源中給出尺寸：都沒有時它是 0×0。
- GIF 和 WebP 動畫會播放；SVG 在任何尺寸下都清晰。

## 資源

`resources/` 下的檔案隨應用程式發佈。用 `asset:` 載入；`Scales` 按螢幕選擇 `@2x` 和 `@3x` 檔案：

```go
core.Image{Source: core.ImageSource{
	URI:    "asset:images/cover.png",
	Scales: core.ScalesOf(1, 2, 3),
}}
```

- `Placeholder` 在載入時顯示，`FadeDuration` 讓圖片淡入。
- `OnLoad` 和 `OnError` 跟蹤載入結果。
- `cx.PrefetchImage` 預先下載；`cx.ImageSize` 不顯示就讀取尺寸。
- `cx.SetImageCacheLimit` 設定記憶體快取，預設 32 MiB。

## 應用程式繪製的幀

`Pixels` 顯示應用程式寫入的 `*image.RGBA`，比如影片解碼器或模擬器的幀，不需要編碼。每幀寫入同一個緩衝區並遞增 `Version`：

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

`core.Canvas` 和 `core.Shader` 也以同樣方式接受畫素。

## 擷取檢視

`cx.Capture(&ref, done)` 給出已掛載檢視的 PNG 位元組，傳 `nil` 則擷取整個視窗。它包含畫布、著色器和原生檢視，除小程式、鴻蒙和 watchOS 外的平台都支援。要分享截圖，把它寫入快取目錄的檔案，再傳給 `core.ShareOptions.Files`。

網頁檢視的 `Ref.Snapshot(core.WebSnapshot{FullPage: true}, done)` 渲染整個頁面，即使它不在螢幕上。

## 圖示

`core.Icon` 用當前文字顏色繪製 SVG，高度等於字號：

```go
core.Icon{SVG: lucide.Search, Style: core.Style{FontSize: 20}, Label: "搜尋"}
```

`icons/lucide` 提供全部 Lucide 圖示，比如 `lucide.ArrowUpRight`。除非用 `Label` 命名，圖示對螢幕閱讀器是隱藏的。

## 帶樣式的圖片

`ui.Image` 把圖片放在圓角框裡，載入時顯示佔位，失敗時顯示圖示：

```go
ui.Image{
	Source:      core.Src("asset:images/cover.png"),
	Label:       "封面",
	ResizeMode:  core.Cover,
	AspectRatio: 16.0 / 9.0,
	Placeholder: ui.Skeleton{Style: core.Style{Height: core.Pt(180)}},
}
```
