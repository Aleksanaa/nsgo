---
title: Điều hướng
description: Ngăn xếp điều hướng, thanh tiêu đề, modal, menu và thanh tab.
group: Khái niệm cốt lõi
order: 27
---

## Ngăn xếp

`base.NewNav` giữ một ngăn xếp trang: `Push` mở trang, `Pop` quay lại, `PopToRoot` về trang đầu, `Replace` thay trang trên cùng. Các trang bên dưới vẫn được gắn cùng trạng thái của chúng. `ui.NavPage` cho trang một nền và một `ui.NavHeader`.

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

Trên iOS và Android, hệ thống vẽ thanh tiêu đề, nút quay lại và hiệu ứng chuyển. Ở nơi khác, `ui` vẽ nó.

- `Header` riêng của trang thay tiêu đề, ví dụ bằng ô tìm kiếm.
- `HeaderLargeTitle` hiện tiêu đề lớn thu gọn lại khi trang cuộn.
- `HeaderTitleStyle` đặt phông chữ tiêu đề.
- `cx.OnBackPress` chạy trước khi quay lại, cho các thay đổi chưa lưu. `NoPopOnSwipe` tắt thao tác vuốt quay lại của iOS.

## Toàn màn hình

`mobile.Immersive(cx, true)` ẩn thanh hệ thống trên điện thoại, và `false` hiện lại. Một trang hoặc hộp thoại có thể yêu cầu điều này khi đang hiển thị bằng `StatusBar: core.StatusBarSetting{Immersive: core.ToggleOn}`.

## Modal

`ui.Dialog` hiển thị một bề mặt phía trên ứng dụng; `ui.Sheet` trượt một panel lên. Cả hai đóng khi nhấn Escape hoặc nhấn ra ngoài.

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

`ui.AlertDialog` hỏi xác nhận, và `cx.ShowAlert` hiển thị cảnh báo của hệ thống ([Dialog](ui/dialog.md)).

## Menu

`ui.Menu` mở các mục từ một nút. `ui.ContextMenu` mở chúng khi nhấp chuột phải hoặc nhấn giữ. `ui.Popover`, `ui.HoverCard` và `ui.Tooltip` hiển thị nội dung khác cạnh một điều khiển.

```go
ui.Menu{Trigger: ui.Button{Text: "Actions", Variant: ui.ButtonSecondary}, Children: []core.Node{
	ui.MenuItem{Text: "Rename", OnSelect: rename},
	ui.MenuItem{Text: "Duplicate", OnSelect: duplicate},
	ui.MenuItem{Text: "Delete", Variant: ui.MenuItemDanger, OnSelect: remove},
}}
```

`OnPress` của popover có thể trả về false để giữ đóng, cho hành động chỉ đôi khi mới hỏi trước:

```go
ui.Popover{Trigger: ui.Button{Text: "Ship", Disabled: nothingToShip}, OnPress: func() bool {
	if !protected() {
		ship()
	}
	return protected()
}, Children: []core.Node{confirmShip}}
```

## Tab

- `ui.Tabs` là điều khiển phân đoạn hoặc danh sách tab.
- `ui.Sidebar` giữ các mục của thanh bên trên máy tính.
- `ui.TabShell` giữ các mục cấp cao nhất cạnh thanh tab. Với icon hệ thống, nó dùng thanh của hệ thống trên iOS và Android, và tự vẽ ở nơi khác. `BarHidden` ẩn nó ở trang chi tiết.
- `mobile.TabBar` là thanh tab của hệ thống trên iOS và Android, với giao diện Liquid Glass hoặc Material. `Badge` hiển thị số hoặc chấm.

```go
mobile.TabBar{
	Items: []mobile.TabBarItem{{Title: "Home", Icon: "house"}, {Title: "Search", Icon: "magnifyingglass"}},
	Selected: func() int { return tab.Get() },
	OnChange: func(i int) { tab.Set(i) },
}
```

`mobile.IsAvailable(cx)` cho biết thanh hệ thống có hiển thị không; ở nơi khác hãy dùng `ui.Tabs`.
