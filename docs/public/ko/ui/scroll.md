---
title: 스크롤
description: 페이징, 스냅, 확대, 새로고침이 있는 플랫폼 스크롤 뷰.
group: 컴포넌트
order: 49
---

`core.Scroll`은 플랫폼의 스크롤 뷰입니다. 컨테이너를 채우고 그 안에서 내용이 스크롤됩니다.

```go preview=scroll/basic height=240
core.Scroll{Style: core.Style{FlexGrow: 1}, Children: []core.Node{
	core.View{Style: core.Style{Padding: core.All(16), Gap: 12}, Children: rows},
}}
```

패딩은 내용에 두어 스크롤바를 가장자리에 붙이세요.

## 동작

`Behavior`는 페이징, 스냅, 바운스, 키보드를 닫는 시점을 설정합니다.

```go preview=scroll/paging height=240
core.Scroll{
	Behavior: core.ScrollBehavior{
		Paging:                    true,
		KeyboardDismissMode:       core.KeyboardDismissOnDrag,
		KeyboardShouldPersistTaps: core.KeyboardTapsHandled,
	},
	Children: pages,
}
```

- `Horizontal`은 가로로 스크롤합니다.
- `MinZoomScale`과 `MaxZoomScale`은 핀치 줌을 허용합니다.
- `HideIndicator`는 스크롤바를 숨기고, `Bar`는 직접 그립니다.

## 당겨서 새로고침

`OnRefresh`를 설정하고, 작업 중에는 `Refreshing`을 설정합니다.

```go
refreshing := core.NewSignal(cx, false)
core.Scroll{
	Refreshing: refreshing.Get,
	OnRefresh:  func() { refreshing.Set(true); reload(cx) },
	Children:   content,
}
```

## 코드로 스크롤

`Ref`의 `ScrollTo`와 `ScrollToEnd`로 스크롤합니다. `ScrollBy`는 드래그나 관성을 멈추지 않고 오프셋을 차이만큼 옮겨, 예상보다 높게 측정된 위쪽 행을 보정할 때 씁니다. 안쪽 뷰는 `Reveal`로 자신을 보이게 스크롤합니다.

```go
row.Reveal(core.RevealOptions{Vertical: core.ScrollAlignCenter, Animated: true})
```

`OnScroll`은 오프셋을 보고하고, `OffsetValues`는 매 프레임 그것을 따라가 스크롤하면 접히는 헤더에 쓰입니다.

`AnchorContent`는 예전 채팅 메시지를 불러올 때처럼 위에 내용이 추가되어도 읽던 위치를 유지합니다.

## 가장자리

각 플랫폼은 자기 가장자리 효과를 유지합니다. macOS와 iOS는 고무줄, Android는 늘어남, Windows와 Linux는 멈춤입니다.
