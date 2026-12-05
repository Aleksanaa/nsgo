---
title: 탭
description: 탭 목록, 세그먼트 컨트롤, 탭 바.
group: 컴포넌트
order: 50
---

`ui.Tabs`는 몇 개의 값 중 하나를 세그먼트 컨트롤이나 탭 목록으로 고릅니다. 고른 값의 내용은 앱이 보여 줍니다.

```go preview=tabs/basic
section := core.NewSignal(cx, "overview")
ui.Tabs[string]{
	Options: []ui.Option[string]{
		{Value: "overview", Label: "Overview"},
		{Value: "activity", Label: "Activity"},
		{Value: "settings", Label: "Settings"},
	},
	Value:    section.Get,
	OnChange: section.Set,
	Label:    "Sections",
}
```

## 변형과 크기

- `Variant`: `TabsSegmented`(기본) 또는 `TabsUnderline`.
- `Size`: `SizeDefault`, `SizeSmall`, `SizeLarge`.
- `Equal`은 탭 너비를 같게 합니다.
- 선택지는 `Icon`, `Disabled`, 자체 `Content`를 가질 수 있습니다.

```go preview=tabs/underline
ui.Tabs[string]{Variant: ui.TabsUnderline, Equal: true, Size: ui.SizeSmall, Options: tabs, Value: section.Get, OnChange: section.Set}
```

## 탭 바

`ui.TabShell`은 앱의 최상위 섹션을 아래나 옆의 탭 바 옆에 둡니다. 시스템 아이콘을 쓰면 iOS와 Android에서는 시스템 바를 쓰고, 다른 곳에서는 직접 그립니다. 섹션을 바꿔도 각 섹션의 상태는 유지됩니다.

`mobile.TabBar`는 iOS와 Android의 시스템 탭 바 그 자체이며, 다른 곳에서는 공간을 차지하지 않습니다.

[내비게이션](../navigation.md#탭)을 보세요.

## 키보드

탭 목록은 하나의 Tab 정지 위치이며, 화살표 키로 탭 사이를 이동합니다.

자신만의 외형이 필요하면 [`base.Tabs`](../authoring/base.md#tabs)를 쓰세요.
