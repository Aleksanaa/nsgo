---
title: 스타일 없는 컴포넌트
description: NSGo의 외형 없는 컨트롤. 부분마다 스타일을 주거나 스타일 있는 라이브러리의 바탕으로 씁니다.
group: 컴포넌트 작성
order: 103
---

`base`에는 `ui`의 모든 컨트롤이 동작, 상태, 접근성은 있지만 외형 없이 들어 있습니다. 각 부분은 `Class`, `Style`, `StyleFunc`를 받으므로([부분과 상태](parts.md)) 자신의 디자인을 주거나 `ui`처럼 감쌀 수 있습니다([외형과 테마](looks.md)). 갤러리에서 각 컨트롤이 `ui` 형태와 나란히 보입니다.

컨트롤은 `Invalid`로 검증 시그널을 따르며, `aria-invalid:`로 스타일을 줍니다.

## Button

`base.Button`의 외형은 `Style`에서, 내용은 `Children`에서 옵니다.

```go
base.Button{
	Label:   "Save",
	OnPress: func(core.PressEvent) { save() },
	Style: core.Style{Background: core.RGB(0x007aff), Padding: core.Symmetric(8, 14), CornerRadius: 8, AlignSelf: core.AlignStart,
		Active: &core.Style{Opacity: core.Alpha(0.85)}},
	Children: []core.Node{core.Text{Content: "Save", Style: core.Style{Color: core.RGB(0xffffff)}}},
}
```

`Disabled`, `Busy`, `Selected`, `Expanded`는 상태를 스타일과 스크린 리더에 알리고, `OnPressDown`과 `OnPressUp`은 누름 피드백에 씁니다.

## Checkbox

상자 스타일, 표시기 스타일, 그리고 자신의 표시입니다.

```go
base.Checkbox{
	Checked:        done.Get,
	OnChange:       done.Set,
	Label:          "Remember me",
	Style:          core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 8},
	IndicatorStyle: core.Style{Width: core.Pt(18), Height: core.Pt(18), BorderWidth: 1, CornerRadius: 5},
	Indicator:      core.Icon{SVG: lucide.Check(), Style: core.Style{FontSize: 14}},
	Children:       []core.Node{core.Text{Content: "Remember me"}},
}
```

`checked:` 클래스는 표시기에도 적용됩니다. `OnChangeEvent`는 Shift 범위 선택을 위해 보조 키도 받습니다.

## Switch

트랙과 손잡이, 그리고 레이블입니다.

```go
base.Switch{
	Checked:    dark.Get,
	OnChange:   dark.Set,
	Label:      "Dark appearance",
	Style:      core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 8},
	TrackStyle: core.Style{Width: core.Pt(38), Height: core.Pt(22), CornerRadius: 11},
	ThumbStyle: core.Style{Width: core.Pt(18), Height: core.Pt(18), CornerRadius: 9},
}
```

## Slider

`base.Slider`는 `base.SingleValue(v)`나 `base.RangeValue(low, high)`를 받고, 트랙, 표시기, 손잡이에 따로 스타일을 줍니다.

```go
level := core.NewSignal(cx, 3.0)
base.Slider{
	Value:      func() base.SliderValue { return base.SingleValue(level.Get()) },
	OnChange:   func(v base.SliderValue) { level.Set(v.End) },
	Min:        func() float64 { return 0 },
	Max:        func() float64 { return 10 },
	Step:       func() float64 { return 1 },
	Label:      "Level",
	Style:      core.Style{Height: core.Pt(28)},
	TrackStyle: core.Style{Height: core.Pt(4), CornerRadius: 2},
	ThumbStyle: core.Style{Width: core.Pt(18), Height: core.Pt(18), CornerRadius: 9},
}
```

`Axis`로 세로로 하고, `Marks`로 눈금을 더하고, `OnChangeEnd`로 드래그 끝을 보고합니다.

## Rating

`base.Rating`은 각 별을 채워진 정도(0~1)로 그립니다.

```go
base.Rating{
	Value:    score.Get,
	OnChange: score.Set,
	Half:     true,
	Label:    "Rating",
	Star: func(i int, fill func() float64) core.Node {
		return core.Icon{SVGFunc: func() *core.SVG { return starOf(fill()) }}
	},
}
```

`Half`는 반 별을 허용합니다. 조절 가능한 Tab 정지 위치 하나입니다.

## Select

`base.Select`는 항목과 `*string` 값을 받으며, `nil`은 선택 없음입니다. 트리거, 팝업, 행에 스타일을 줍니다.

```go
choice := core.NewSignal[*string](cx, nil)
base.Select{
	Items: func() []base.SelectItem {
		return []base.SelectItem{{Value: "s", Title: "Small"}, {Value: "m", Title: "Medium"}}
	},
	Value:      choice.Get,
	OnChange:   choice.Set,
	Label:      "Size",
	Style:      core.Style{Height: core.Pt(28), Padding: core.Symmetric(4, 10), BorderWidth: 1, CornerRadius: 6},
	PopupStyle: core.Style{Padding: core.All(4), CornerRadius: 8},
	ItemStyle:  core.Style{Padding: core.Symmetric(4, 8), CornerRadius: 4},
}
```

같은 `Group`의 항목은 제목을 공유하고, `SearchField`는 검색을, `Cleanable`은 지우기 버튼을 더합니다.

## Tabs

`base.Tabs`는 `base.Tab`을 담고 `IndicatorStyle`로 표시기를 그립니다.

```go
base.Tabs{Label: "Sections", IndicatorStyle: core.Style{Height: core.Pt(2), Background: core.RGB(0x007aff)}, Children: []core.Node{
	base.Tab{Label: "Overview", Selected: func() bool { return section.Get() == "overview" },
		OnPress: func(core.PressEvent) { section.Set("overview") }, Children: []core.Node{core.Text{Content: "Overview"}}},
	base.Tab{Label: "Activity", Selected: func() bool { return section.Get() == "activity" },
		OnPress: func(core.PressEvent) { section.Set("activity") }, Children: []core.Node{core.Text{Content: "Activity"}}},
}}
```

## Dialog

`base.Dialog`는 배경, 레이어, 팝업 스타일, `Animation`이나 `TransitionShader`, 그리고 자식을 받습니다. `OnConfirm`은 Return에서 실행됩니다. `Presentation`은 iOS 표시 방식을 고릅니다. `base.Sheet`는 아무 가장자리에서 나오고, `base.Popover`는 트리거에 붙습니다. `base.ShowAlertDialog`는 시스템 알림창을 보여 줍니다.

```go
base.ShowAlertDialog(cx, base.AlertDialog{
	Title: "Delete the note?",
	Actions: []core.AlertAction{
		{Label: "Cancel", Role: core.AlertCancel},
		{Label: "Delete", Role: core.AlertDestructive},
	},
}, func(label string) {
	if label == "Delete" {
		remove()
	}
})
```

## Menu

`base.Menu`는 자신의 트리거에서, `base.ContextMenu`는 포인터 위치에서 항목을 엽니다. `Checked`는 항목을 체크 가능하게 하고, `Indicator`는 표시를 그립니다.

```go
base.Menu{Trigger: core.Text{Content: "Actions"}, Children: []core.Node{
	base.MenuItem{Label: "Show sidebar", Checked: sidebar.Get, OnSelect: func() { sidebar.Set(!sidebar.Get()) }},
	base.Submenu{Label: "Share", Children: []core.Node{
		base.MenuItem{Label: "Copy link", OnSelect: copyLink},
		base.MenuItem{Label: "Email", OnSelect: emailLink},
	}},
}}
```

## EmojiPicker

`base.EmojiPicker`는 분류, 최근 사용, 피부색과 함께 앱 언어의 이름으로 모든 이모지를 검색합니다.

```go
base.EmojiPicker{
	Recent:   recent.Get,
	OnSelect: func(e base.Emoji) { insert(e.Emoji) },
	Style:    core.Style{Width: core.Pt(320), Height: core.Pt(360)},
}
```

`ui.EmojiPicker`는 테마가 있는 형태입니다.
