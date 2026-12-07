---
title: 선택
description: 목록에서 값 하나를 드롭다운이나 시트로 고릅니다.
group: 컴포넌트
order: 46
---

`ui.Select`는 목록에서 값 하나를 고릅니다. [`ui.SetAdapt`](../ui.md)를 쓰면 작은 창에서는 목록을 시트로 엽니다.

```go preview=select/basic height=280
size := core.NewSignal(cx, "m")
ui.Select[string]{
	Options: []ui.Option[string]{{Value: "s", Label: "Small"}, {Value: "m", Label: "Medium"}, {Value: "l", Label: "Large"}},
	Value:   size.Get,
	OnChange: size.Set,
	Label:   "Size",
}
```

## 선택지와 검색

- 각 `ui.Option`은 `Value`와 `Label`을 가지며, `Group`, `Icon`, `Disabled`도 가질 수 있습니다.
- `OptionsFunc`는 시그널을 따릅니다.
- `Searchable`은 입력으로 거르고, `OnClear`는 지우기 버튼을 더합니다.

```go preview=select/searchable height=400
ui.Select[string]{
	Options:  languages,
	Value:    language.Get,
	OnChange: language.Set,
	Searchable: true,
	SearchPlaceholder: "Search languages",
	OnClear:  func() { language.Set("") },
	Placeholder: "Choose a language",
}
```

## 크기

선택은 `Style`로 정하지 않으면 너비가 200포인트입니다. 높이와 글꼴은 `Style`을 따르므로 작은 버튼과 맞출 수 있습니다.

```go
ui.Select[string]{Options: sizes, Value: size.Get, OnChange: size.Set, Label: "Size",
	Style: core.Style{Height: core.Pt(ui.SizeSmall.Height()), FontSize: 12}}
```

## 키보드

Return, Space, 화살표 키로 열고, 입력하면 해당 선택지로 이동합니다. Esc는 바꾸지 않고 닫습니다.

자신만의 트리거나 외형이 필요하면 [`base.Select`](../authoring/base.md#select)를 쓰세요.
