---
title: 레이아웃
description: flexbox, grid, 크기와 위치, 안전 영역과 키보드.
group: 핵심 개념
order: 21
---

## 박스

모든 요소는 flexbox 안의 박스이며, React Native처럼 기본은 세로 배치입니다.

```go
core.View{
	Style: core.Style{Direction: core.Row, Gap: 12, Padding: core.All(16), AlignItems: core.AlignCenter},
	Children: []core.Node{
		core.Text{Content: "One"},
		core.Text{Content: "Two"},
	},
}
```

- `Direction`: `Column`, `Row` 또는 `Reverse` 형태. `Wrap`은 자식을 줄바꿈합니다.
- `JustifyContent`는 주축, `AlignItems`는 교차축으로 자식을 배치하고, `AlignSelf`는 자식 하나에 적용됩니다.
- `Gap`으로 간격을 둡니다. `Padding`과 `Margin`은 `core.All`, `core.Symmetric`, `core.Edges`를 받습니다.

## 크기

`Width`, `Height`와 그 `Min`, `Max`는 포인트인 `core.Pt`나 부모에 대한 비율인 `core.Pct`를 받습니다. `FlexGrow`는 남는 공간을 차지합니다.

```go
core.View{Style: core.Style{Direction: core.Row, Gap: 16}, Children: []core.Node{
	core.View{Style: core.Style{Width: core.Pt(220)}},
	core.View{Style: core.Style{FlexGrow: 1}},
}}
```

- 크기가 없으면 박스는 내용의 크기를 따릅니다.
- 늘어나는 박스는 줄어들기도 하며, 스크롤 뷰와 그것을 감싼 박스도 마찬가지라서 리스트는 아무리 깊이 있어도 스크롤됩니다.
- 행 안의 텍스트를 줄바꿈하려면 `FlexGrow: 1`이나 `FlexShrink: core.Shrink(1)`을 줍니다.
- `AspectRatio`는 너비 나누기 높이입니다. `AutoMargin`은 박스를 한쪽으로 밉니다.
- 창을 채우는 화면에는 `FlexGrow: 1`을 줍니다.

## Grid

`DisplayGrid`는 CSS grid를 쓰며, 트랙 문법도 CSS와 같습니다.

```go
core.View{Style: core.Style{
	Display: core.DisplayGrid,
	GridTemplateColumns: "repeat(3, 1fr)",
	GridAutoRows: "44px",
	Gap: 12,
}, Children: []core.Node{
	core.View{Style: core.Style{GridColumn: core.GridLines{Start: core.GridSpan(2)}}},
}}
```

`repeat(auto-fill, minmax(160px, 1fr))`는 들어가는 만큼 열을 만듭니다.

## 위치

`Absolute`는 박스를 흐름에서 빼고, 가장 가까운 위치 지정 조상 안에 `Top`, `Right`, `Bottom`, `Left`로 놓습니다. `Fixed`는 스크롤과 관계없이 창 안에, `Sticky`는 가장 가까운 스크롤 뷰 안에 고정합니다.

```go
core.View{Style: core.Style{Position: core.Absolute, Top: core.Pt(8), Right: core.Pt(8)}}
```

`ZIndex`는 형제의 쌓임 순서, `Overflow`는 자식 자르기, `DisplayNone`은 레이아웃에서 숨기기입니다.

## 안전 영역과 키보드

`PaddingEnv`는 한쪽에 안전 영역이나 키보드를 더해, 내용이 노치를 피하고 키보드가 움직이는 대로 그 위에 머물게 합니다.

```go
core.View{Style: core.Style{
	Padding: core.All(16),
	PaddingEnv: core.EnvEdges{Top: core.EnvSafeArea, Bottom: core.EnvSafeArea},
}}
```

`core.EnvAll(core.EnvSafeArea)`는 모든 변에 적용됩니다. 코드에서는 `cx.Env().SafeArea()`와 `cx.Env().KeyboardHeight()`로 값을 읽습니다.

폴더블에서는 `cx.Env().Geometry()`가 접힌 부분으로 나뉜 창의 영역과 기기가 펼쳐진 정도를 알려 줍니다. 아무것도 저절로 바뀌지 않으며, 창 분할은 앱이 정합니다.

## 오른쪽에서 왼쪽

`LayoutDirection`은 하위 트리를 오른쪽에서 왼쪽으로 배치합니다. 패딩, 마진, 위치의 왼쪽과 오른쪽은 시작과 끝을 뜻하므로 서로 바뀌며, `PhysicalEdges`로 고정할 수 있습니다.

## Tailwind 클래스

`Class`는 Tailwind 클래스를 받으며, 브레이크포인트는 창 너비를 따릅니다.

```go
core.View{Class: "flex flex-col gap-3 p-4 md:flex-row md:gap-6 dark:bg-zinc-900 rtl:flex-row-reverse"}
```

`sm:`부터 `2xl:`까지는 너비 40~96 rem부터 적용됩니다. `dark:`, `rtl:`, `portrait:`, `ios:`, `android:`, `web:` 등은 환경을 따릅니다. 클래스는 `Style` 아래에 합쳐집니다.
