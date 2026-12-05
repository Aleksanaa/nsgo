---
title: 리스트
description: 보이는 부분만 만드는, 원하는 수의 행과 선택.
group: 컴포넌트
order: 48
---

`ui.List`는 네이티브 스크롤 뷰에 행을 보여 주며, 화면 근처의 행만 만듭니다.

```go preview=list/basic height=280
ui.List{
	Count:         func() int { return len(items) },
	Key:           func(i int) any { return items[i].ID },
	EstimatedSize: 44,
	Row: func(cx *core.Scope, row core.ListRow) core.Node {
		item := items[row.Index()]
		return ui.Text(item.Title, 13, ui.Regular, colors.Text)
	},
}
```

## 행

`Count`가 행 수, `Row`가 행 하나를 만들고, `Key`가 각 행에 정체성을 줍니다. 행이 움직일 수 있다면 인덱스가 아니라 ID를 쓰세요.

```go
ui.List{Count: count, Key: func(i int) any { return items[i].ID }, Row: func(cx *core.Scope, row core.ListRow) core.Node {
	return ui.Text(items[row.Index()].Title, 13, ui.Regular, colors.Text)
}}
```

행 높이는 달라도 됩니다. `EstimatedSize`는 아직 만들지 않은 행의 추정치입니다.

`Header`, `Footer`, `Empty`로 행 주변에 내용을 더하고, `Gap`과 `Columns`로 배치를 정합니다.

## 선택

`ui.NewSelection(cx, multiple)`로 선택을 만듭니다. 화살표 키로 이동하고, Shift로 넓히고, Return이나 더블 클릭이 `OnActivate`를 호출합니다.

```go preview=list/selection height=320
selected := ui.NewSelection(cx, true)
ui.List{
	Count: count, Key: func(i int) any { return items[i].ID },
	Selection: selected,
	OnActivate: func(i int) { open(items[i]) },
	RowLabel:   func(i int) string { return items[i].Title },
	Row: func(cx *core.Scope, row core.ListRow) core.Node { return rowContent(cx, items[row.Index()]) },
}
```

- `OnSelectionChange`는 사용자가 선택을 바꿀 때 실행되며, 앱이 바꿀 때는 실행되지 않습니다.
- `TapSelects`는 휴대폰에서 탭을 열기가 아니라 선택으로 만듭니다.
- `RowLabel`은 스크린 리더와 타이핑 검색을 위해 행에 이름을 붙입니다.

## 로딩과 스크롤

`OnLoadMore`는 끝에 가까워지면 실행됩니다. `Ref`의 `ScrollToIndex`와 `ScrollToEnd`로 스크롤합니다. 자세한 내용은 [리스트와 스크롤](../lists.md)을 보세요.
