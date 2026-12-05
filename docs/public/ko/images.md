---
title: 이미지와 아이콘
description: URL, 리소스, 바이트, 픽셀에서 이미지를 표시하고 아이콘을 그립니다.
group: 핵심 개념
order: 24
---

## 이미지

`core.Image`는 URL, 파일, 앱 리소스, 바이트에서 비트맵이나 SVG를 표시합니다. 플랫폼이 백그라운드에서 불러오고, 디코딩하고, 캐시합니다.

```go
core.Image{
	Source: core.Src("https://example.com/cover.jpg"),
	ResizeMode: core.Cover,
	Style: core.Style{Width: core.Pt(160), Height: core.Pt(100), CornerRadius: 12},
}
```

- `ResizeMode`: `core.Cover`는 채우고 자르고, `core.Contain`은 전체를 맞추고, `core.Center`는 원래 크기를 유지합니다.
- `TintColor`는 색을 입히고, `BlurRadius`는 흐리게 하고, `ObjectPosition`은 정렬합니다.
- `Sampling: core.ImageSamplingNearest`는 픽셀 아트를 선명하게 유지합니다.
- 이미지나 소스에 크기를 주세요. 둘 다 없으면 0×0입니다.
- GIF와 WebP 애니메이션이 재생되고, SVG는 어떤 크기에서도 선명합니다.

## 리소스

`resources/` 아래의 파일은 앱과 함께 배포됩니다. `asset:`으로 불러오고, `Scales`가 화면에 맞는 `@2x`, `@3x` 파일을 고릅니다.

```go
core.Image{Source: core.ImageSource{
	URI:    "asset:images/cover.png",
	Scales: core.ScalesOf(1, 2, 3),
}}
```

- `Placeholder`는 로딩 중에 보이고, `FadeDuration`은 이미지를 서서히 나타냅니다.
- `OnLoad`와 `OnError`로 로딩을 추적합니다.
- `cx.PrefetchImage`는 미리 내려받고, `cx.ImageSize`는 표시하지 않고 크기를 읽습니다.
- `cx.SetImageCacheLimit`는 메모리 캐시를 설정합니다(기본 32 MiB).

## 앱이 그리는 프레임

`Pixels`는 비디오 디코더나 에뮬레이터의 프레임처럼 앱이 쓰는 `*image.RGBA`를 인코딩 없이 보여 줍니다. 같은 버퍼에 쓰고 프레임마다 `Version`을 올립니다.

```go
frame := image.NewRGBA(image.Rect(0, 0, 960, 540))
version := core.NewSignal(cx, uint64(0))
var tick func(time.Time)
tick = func(at time.Time) {
	if decoder.WriteDue(at, frame) { // 다음 프레임을 frame.Pix에 씁니다
		version.Set(version.Get() + 1)
	}
	cx.RequestAnimationFrame(tick)
}
cx.RequestAnimationFrame(tick)

core.Image{ResizeMode: core.Contain, SourceFunc: func() core.ImageSource {
	return core.ImageSource{Pixels: frame, Version: version.Get()}
}}
```

`core.Canvas`와 `core.Shader`도 같은 방식으로 픽셀을 받습니다.

## 뷰 캡처

`cx.Capture(&ref, done)`는 마운트된 뷰의 PNG 바이트를, `nil`이면 창 전체를 줍니다. 캔버스, 셰이더, 네이티브 뷰를 포함하며 미니 프로그램, HarmonyOS, watchOS를 제외하고 동작합니다. 공유하려면 캐시 폴더의 파일에 써서 `core.ShareOptions.Files`에 넘깁니다.

웹 뷰의 `Ref.Snapshot(core.WebSnapshot{FullPage: true}, done)`은 화면 밖에 있어도 페이지 전체를 렌더링합니다.

## 아이콘

`core.Icon`은 현재 글자색으로 SVG를 그리며, 높이는 글꼴 크기입니다.

```go
core.Icon{SVG: lucide.Search, Style: core.Style{FontSize: 20}, Label: "Search"}
```

`icons/lucide`에는 모든 Lucide 아이콘이 있습니다(`lucide.ArrowUpRight` 등). `Label`로 이름을 주지 않으면 아이콘은 스크린 리더에서 숨겨집니다.

## 스타일 있는 이미지

`ui.Image`는 이미지를 둥근 틀에 넣고, 로딩 중에는 자리표시자를, 실패하면 아이콘을 보여 줍니다.

```go
ui.Image{
	Source:      core.Src("asset:images/cover.png"),
	Label:       "Cover",
	ResizeMode:  core.Cover,
	AspectRatio: 16.0 / 9.0,
	Placeholder: ui.Skeleton{Style: core.Style{Height: core.Pt(180)}},
}
```
