---
title: 체크박스
description: 켜짐, 꺼짐, 혼합 상태의 체크박스.
group: 컴포넌트
order: 44
---

`ui.Checkbox`는 레이블이 있는 상자입니다. 체크 여부는 앱이 갖고 `OnChange`에서 업데이트합니다.

```go preview=checkbox/basic
done := core.NewSignal(cx, false)
ui.Checkbox{Checked: done.Get, OnChange: done.Set, Text: "Remember me"}
```

## 상태

- `Indeterminate`는 일부만 선택된 "모두 선택"처럼 혼합 상태를 보여 줍니다.
- `Disabled`는 누름과 포커스를 막습니다.

```go preview=checkbox/indeterminate height=220
ui.Checkbox{
	Checked:       func() bool { return chosen.Get() == len(files) },
	Indeterminate: func() bool { return chosen.Get() > 0 && chosen.Get() < len(files) },
	OnChange:      chooseAll,
	Text:          "Select all",
}
```

## Shift로 범위 선택

`OnChangeEvent`는 `OnChange` 대신 쓰며, 보조 키가 담긴 누름도 받습니다.

```go
ui.Checkbox{Checked: done.Get, Text: "Remember me", OnChangeEvent: func(next bool, press core.PressEvent) {
	if press.Modifiers.Shift {
		chooseRange(next)
		return
	}
	done.Set(next)
}}
```

## 접근성

상태가 있는 체크박스로 읽히며, 이름은 `Text`나 `Label`입니다. Space로 전환합니다.

자신만의 외형이 필요하면 [`base.Checkbox`](../authoring/base.md#checkbox)를 쓰세요.
