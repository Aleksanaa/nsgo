---
title: Ảnh và icon
description: Hiển thị ảnh từ URL, tài nguyên, byte hoặc pixel, và vẽ icon.
group: Khái niệm cốt lõi
order: 24
---

## Một ảnh

`core.Image` hiển thị bitmap hoặc SVG từ URL, tệp, tài nguyên của ứng dụng hoặc byte. Nền tảng tải, giải mã và lưu đệm nó ở nền.

```go
core.Image{
	Source: core.Src("https://example.com/cover.jpg"),
	ResizeMode: core.Cover,
	Style: core.Style{Width: core.Pt(160), Height: core.Pt(100), CornerRadius: 12},
}
```

- `ResizeMode`: `core.Cover` lấp đầy và cắt, `core.Contain` vừa khít, `core.Center` giữ kích thước gốc.
- `TintColor` đổi màu, `BlurRadius` làm mờ, `ObjectPosition` căn chỉnh.
- `Sampling: core.ImageSamplingNearest` giữ pixel art sắc nét.
- Hãy đặt kích thước cho ảnh, hoặc cho nguồn ảnh: thiếu nó ảnh là 0 x 0.
- Ảnh động GIF và WebP được phát; SVG sắc nét ở mọi kích thước.

## Tài nguyên

Tệp trong `resources/` đi kèm ứng dụng. Tải một tệp bằng `asset:`; `Scales` chọn tệp `@2x` và `@3x` cho màn hình:

```go
core.Image{Source: core.ImageSource{
	URI:    "asset:images/cover.png",
	Scales: core.ScalesOf(1, 2, 3),
}}
```

- `Placeholder` hiện trong lúc tải, và `FadeDuration` làm ảnh hiện dần.
- `OnLoad` và `OnError` theo dõi việc tải.
- `cx.PrefetchImage` tải trước; `cx.ImageSize` đọc kích thước mà không hiển thị.
- `cx.SetImageCacheLimit` đặt bộ đệm trong bộ nhớ, mặc định 32 MiB.

## Khung hình do ứng dụng vẽ

`Pixels` hiển thị `*image.RGBA` do ứng dụng ghi, như khung hình của bộ giải mã video hay trình giả lập, không cần mã hóa. Ghi vào cùng buffer và tăng `Version` mỗi khung hình:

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

`core.Canvas` và `core.Shader` nhận pixel theo cùng cách.

## Chụp một view

`cx.Capture(&ref, done)` cho byte PNG của một view đã gắn, hoặc của cả cửa sổ với `nil`. Nó gồm canvas, shader và view native, trên mọi nền tảng trừ mini program, HarmonyOS và watchOS. Để chia sẻ, ghi nó vào một tệp trong thư mục cache và truyền vào `core.ShareOptions.Files`.

`Ref.Snapshot(core.WebSnapshot{FullPage: true}, done)` của web view kết xuất toàn bộ trang, kể cả khi nằm ngoài màn hình.

## Icon

`core.Icon` vẽ SVG bằng màu chữ hiện tại, cao bằng cỡ chữ:

```go
core.Icon{SVG: lucide.Search, Style: core.Style{FontSize: 20}, Label: "Search"}
```

`icons/lucide` có mọi icon Lucide, như `lucide.ArrowUpRight`. Icon bị ẩn với trình đọc màn hình trừ khi `Label` đặt tên cho nó.

## Ảnh có kiểu dáng

`ui.Image` đặt ảnh trong khung bo tròn, có placeholder khi tải và icon khi lỗi:

```go
ui.Image{
	Source:      core.Src("asset:images/cover.png"),
	Label:       "Cover",
	ResizeMode:  core.Cover,
	AspectRatio: 16.0 / 9.0,
	Placeholder: ui.Skeleton{Style: core.Style{Height: core.Pt(180)}},
}
```
