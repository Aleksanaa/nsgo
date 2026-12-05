---
title: Tabs
description: Danh sách tab, điều khiển phân đoạn và thanh tab.
group: Thành phần
order: 50
---

`ui.Tabs` chọn một trong vài giá trị, dạng điều khiển phân đoạn hoặc danh sách tab. Ứng dụng hiển thị nội dung cho giá trị được chọn.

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

## Biến thể và kích thước

- `Variant`: `TabsSegmented` (mặc định) hoặc `TabsUnderline`.
- `Size`: `SizeDefault`, `SizeSmall` hoặc `SizeLarge`.
- `Equal` cho các tab cùng chiều rộng.
- Một tùy chọn có thể có `Icon`, `Disabled` hoặc `Content` riêng.

```go preview=tabs/underline
ui.Tabs[string]{Variant: ui.TabsUnderline, Equal: true, Size: ui.SizeSmall, Options: tabs, Value: section.Get, OnChange: section.Set}
```

## Thanh tab

`ui.TabShell` giữ các mục cấp cao nhất của ứng dụng cạnh thanh tab, ở dưới đáy hoặc dọc một bên. Với icon hệ thống, nó dùng thanh của hệ thống trên iOS và Android, và tự vẽ ở nơi khác. Chuyển mục vẫn giữ trạng thái của từng mục.

`mobile.TabBar` chỉ là thanh tab của hệ thống trên iOS và Android; ở nơi khác nó không chiếm chỗ.

Xem [Điều hướng](../navigation.md#tab).

## Bàn phím

Danh sách tab là một điểm dừng Tab; phím mũi tên chuyển giữa các tab.

Cần giao diện riêng? Dùng [`base.Tabs`](../authoring/base.md#tabs).
