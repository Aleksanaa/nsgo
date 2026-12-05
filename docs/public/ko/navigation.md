---
title: 내비게이션
description: 내비게이션 스택, 헤더, 모달, 메뉴, 탭 바.
group: 핵심 개념
order: 27
---

## 스택

`base.NewNav`는 페이지 스택을 갖습니다. `Push`로 열고, `Pop`으로 돌아가고, `PopToRoot`로 처음으로 가고, `Replace`로 맨 위를 바꿉니다. 아래 페이지는 상태를 유지한 채 마운트되어 있습니다. `ui.NavPage`는 페이지에 배경과 `ui.NavHeader`를 줍니다.

```go
nav := base.NewNav(cx, "inbox")

return nav.Stack(core.Style{FlexGrow: 1}, func(cx *core.Scope, route string, depth func() int) base.NavPage {
	if route == "inbox" {
		return ui.NavPage(cx, base.NavPage{Title: "Inbox", Children: []core.Node{
			ui.Button{Text: "Open a message", OnPress: func() { nav.Push("message") }},
		}}, ui.NavHeader{})
	}
	return ui.NavPage(cx, base.NavPage{Title: "Message"}, ui.NavHeader{
		OnBack: func() { nav.Pop(1) }, BackLabel: "Inbox",
		Trailing: []core.Node{ui.IconButton{Icon: lucide.Archive, Label: "Archive", Variant: ui.IconButtonGhost, OnPress: archive}},
	})
})
```

iOS와 Android에서는 헤더, 뒤로 버튼, 전환을 시스템이 그리고, 다른 곳에서는 `ui`가 그립니다.

- 페이지 자체의 `Header`는 검색 필드처럼 제목을 대체합니다.
- `HeaderLargeTitle`은 큰 제목을 보여 주고 스크롤하면 접힙니다.
- `HeaderTitleStyle`은 제목 글꼴을 정합니다.
- `cx.OnBackPress`는 돌아가기 전에 실행되어 저장하지 않은 변경에 쓰입니다. `NoPopOnSwipe`는 iOS의 스와이프로 뒤로 가기를 끕니다.

## 전체 화면

`mobile.Immersive(cx, true)`는 휴대폰에서 시스템 바를 숨기고, `false`로 되돌립니다. 페이지나 대화상자는 보이는 동안 `StatusBar: core.StatusBarSetting{Immersive: core.ToggleOn}`으로 요청할 수 있습니다.

## 모달

`ui.Dialog`는 앱 위에 면을 띄우고, `ui.Sheet`는 아래에서 패널을 올립니다. 둘 다 Esc나 바깥 탭으로 닫힙니다.

```go
ui.Dialog{
	Open:         dialog.Get,
	OnOpenChange: func(open bool, _ base.Reason) { dialog.Set(open) },
	Title:        "Rename",
	Description:  "The new name shows everywhere.",
	Children:     []core.Node{ui.Input{Value: name.Get, OnChange: name.Set}},
	Footer: []core.Node{
		ui.Button{Text: "Cancel", Variant: ui.ButtonSecondary, OnPress: func() { dialog.Set(false) }},
		ui.Button{Text: "Save", OnPress: save},
	},
}
```

`ui.AlertDialog`는 확인을 받고, `cx.ShowAlert`는 시스템 알림을 보여 줍니다([대화상자](ui/dialog.md)).

## 메뉴

`ui.Menu`는 버튼에서 항목을 열고, `ui.ContextMenu`는 오른쪽 클릭이나 길게 누르기로 엽니다. `ui.Popover`, `ui.HoverCard`, `ui.Tooltip`은 컨트롤 옆에 다른 내용을 보여 줍니다.

```go
ui.Menu{Trigger: ui.Button{Text: "Actions", Variant: ui.ButtonSecondary}, Children: []core.Node{
	ui.MenuItem{Text: "Rename", OnSelect: rename},
	ui.MenuItem{Text: "Duplicate", OnSelect: duplicate},
	ui.MenuItem{Text: "Delete", Variant: ui.MenuItemDanger, OnSelect: remove},
}}
```

팝오버의 `OnPress`가 false를 반환하면 닫힌 채로 있어, 경우에 따라서만 먼저 묻는 동작에 쓸 수 있습니다.

```go
ui.Popover{Trigger: ui.Button{Text: "Ship", Disabled: nothingToShip}, OnPress: func() bool {
	if !protected() {
		ship()
	}
	return protected()
}, Children: []core.Node{confirmShip}}
```

## 탭

- `ui.Tabs`는 세그먼트 컨트롤이나 탭 목록입니다.
- `ui.Sidebar`는 데스크톱 사이드바의 섹션을 담습니다.
- `ui.TabShell`은 앱의 최상위 섹션을 탭 바 옆에 둡니다. 시스템 아이콘을 쓰면 iOS와 Android에서는 시스템 바를 쓰고, 다른 곳에서는 직접 그립니다. `BarHidden`은 상세 페이지에서 숨깁니다.
- `mobile.TabBar`는 iOS와 Android의 시스템 탭 바로, Liquid Glass나 Material 외형입니다. `Badge`는 숫자나 점을 보여 줍니다.

```go
mobile.TabBar{
	Items: []mobile.TabBarItem{{Title: "Home", Icon: "house"}, {Title: "Search", Icon: "magnifyingglass"}},
	Selected: func() int { return tab.Get() },
	OnChange: func(i int) { tab.Set(i) },
}
```

`mobile.IsAvailable(cx)`는 시스템 바가 보이는지 알려 줍니다. 다른 곳에서는 `ui.Tabs`를 쓰세요.
