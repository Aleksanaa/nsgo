---
title: 부분과 상태
description: 앱이 가진 상태를 갖지 않고, 모든 부분에 스타일을 주며, 보조 기술에 무엇인지 알립니다.
group: 컴포넌트 작성
order: 101
---

이 페이지는 `base`가 컨트롤을 만드는 방식으로, 켜거나 끄는 알약 모양 `Toggle`을 만듭니다.

## 제어되는 값

컨트롤은 앱의 값을 갖지 않습니다. 앱이 함수로 넘기고 콜백에서 설정합니다.

```go
// Toggle is a pill that is on or off. Its parts are the pill and a dot
// inside it, then its children, the label.
type Toggle struct {
	On       func() bool
	Disabled func() bool
	// OnChange receives the value a press asks for, the opposite of On's.
	OnChange func(on bool)

	Class        string
	Style        core.Style
	StyleFunc    func() core.Style
	DotClass     string
	DotStyle     core.Style
	DotStyleFunc func() core.Style
	Children     []core.Node
	Label        string
}
```

앱은 값을 시그널에 둡니다: `chips.Toggle{On: bold.Get, OnChange: bold.Set, Label: "Bold"}`.

## 부분

각 부분은 이름이 붙은 `Class`, `Style`, `StyleFunc`(`DotClass`, `DotStyle`, `DotStyleFunc`)를 받습니다. 부분은 `PartStates`로 컨트롤의 상태를 받으므로 `checked:` 클래스가 적용되고, 스크린 리더에는 컨트롤 하나로 보입니다.

```go
func (t Toggle) Render(*core.Scope) core.Node {
	on := func() bool { return t.On != nil && t.On() }
	off := func() bool { return t.Disabled != nil && t.Disabled() }
	shows := func() core.PartStates { return core.PartStates{Checked: on(), Disabled: off()} }
	dot := core.View{Class: t.DotClass, Style: t.DotStyle, StyleFunc: t.DotStyleFunc, PartStates: shows}
	return core.View{
		Class: t.Class, Style: t.Style, StyleFunc: t.StyleFunc,
		Role: core.RoleSwitch, Label: t.Label, Checked: on, Disabled: t.Disabled,
		OnPress: func(core.PressEvent) {
			if t.OnChange != nil {
				t.OnChange(!on())
			}
		},
		Children: append([]core.Node{dot}, t.Children...),
	}
}
```

앱은 클래스만으로 스타일을 줄 수 있습니다.

```go
chips.Toggle{
	On: bold.Get, OnChange: bold.Set, Label: "Bold",
	Class:    "flex-row items-center gap-2 rounded-full border border-zinc-300 px-3 py-1 checked:bg-blue-50",
	DotClass: "size-2 rounded-full bg-zinc-300 checked:bg-blue-500",
	Children: []core.Node{core.Text{Content: "Bold"}},
}
```

## 접근성

컨트롤의 루트가 무엇인지 알립니다: `Role`, `Label`, `Hint`, 그리고 `Checked`, `Selected`, `Disabled`, `Invalid`, `Expanded`. 부분은 조용합니다. 화살표 키로 움직이는 컨트롤은 Tab 정지 위치 하나입니다. [접근성](../accessibility.md)을 보세요.

## 넘겨줄 것

루트 뷰의 `OnLayout`, `Tooltip`, `TestID`를 넘겨, 앱이 재고, 설명하고, 테스트할 수 있게 하세요. 콜백은 선택으로 두며, `OnChange`가 nil이면 값만 보여 줍니다.
