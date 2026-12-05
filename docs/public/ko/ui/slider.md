---
title: 슬라이더
description: 트랙에서 값 하나나 범위를 고릅니다.
group: 컴포넌트
order: 47
---

`ui.Slider`는 드래그나 화살표 키로 값을 고릅니다.

```go preview=slider/basic
volume := core.NewSignal(cx, 40.0)
ui.Slider{Value: volume.Get, OnChange: volume.Set, Min: 0, Max: 100, Step: 5, Label: "Volume"}
```

## 범위

`High`와 `OnHighChange`로 두 번째 손잡이를 더합니다.

```go preview=slider/range
price := core.NewSignal(cx, 20.0)
ceiling := core.NewSignal(cx, 80.0)
ui.Slider{
	Value: price.Get, OnChange: price.Set,
	High: ceiling.Get, OnHighChange: ceiling.Set,
	Min: 0, Max: 100, Step: 1,
	Label: "Price", LowLabel: "Minimum", HighLabel: "Maximum",
}
```

## 단계와 레이블

`Step`은 값을 단계에 맞추며 0이면 아무 값이나 됩니다. `ValueText`는 스크린 리더가 읽는 내용입니다.

```go preview=slider/format
ui.Slider{Value: speed.Get, OnChange: speed.Set, Min: 0.5, Max: 2, Step: 0.25, Label: "Speed",
	ValueText: func(v float64) string { return fmt.Sprintf("%g×", v) }}
```

`MaxFunc`와 `MinFunc`는 불러온 뒤의 비디오 길이 같은 시그널을 따릅니다.

```go
ui.Slider{Value: position.Get, OnChange: position.Set, MaxFunc: duration.Get, Label: "Position"}
```

## 세로

`Axis: base.Vertical`로 세우고 높이를 줍니다. `Inverted`는 양 끝을 뒤집습니다.

```go
ui.Slider{Value: level.Get, OnChange: level.Set, Axis: base.Vertical, Label: "Level", Style: core.Style{Height: core.Pt(160)}}
```

자신만의 외형이 필요하면 [`base.Slider`](../authoring/base.md#slider)를 쓰세요.
