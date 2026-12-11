---
title: Dialog
description: Modal, sheet và cảnh báo.
group: Thành phần
order: 51
---

`ui.Dialog` hiển thị một bề mặt phía trên ứng dụng, hoặc sheet từ dưới lên trong cửa sổ nhỏ với [`ui.SetAdapt`](../ui.md).

```go preview=dialog/basic height=360
open := core.NewSignal(cx, false)
ui.Dialog{
	Open:         open.Get,
	OnOpenChange: func(v bool, _ base.Reason) { open.Set(v) },
	Title:        "Rename the file",
	Description:  "The new name shows everywhere.",
	Children:     []core.Node{ui.Input{Value: name.Get, OnChange: name.Set}},
	Footer: []core.Node{
		ui.Button{Text: "Cancel", Variant: ui.ButtonSecondary, OnPress: func() { open.Set(false) }},
		ui.Button{Text: "Save", OnPress: save},
	},
}
```

## Mở và đóng

Ứng dụng giữ trạng thái mở. `OnOpenChange` nghe mọi yêu cầu đóng, kèm lý do, như Escape hoặc nhấn ra ngoài.

- `NoCloseOnEscape` và `NoCloseOnBackdropPress` giữ nó mở.
- `Title`, `Description` và `Footer` lấp đầy nó; `Bare` để toàn bộ bề mặt cho `Children`.
- `Leading` và `Trailing` đặt nút, như Hủy và Xong, cạnh tiêu đề.
- `Style` và `StyleFunc` đổi kiểu dáng của bề mặt.

## Sheet

`ui.Sheet` là panel từ dưới lên. Nhấn ra ngoài, Escape hoặc quay lại sẽ gọi `OnClose`; `CloseOnSwipe` thêm thao tác vuốt xuống.

```go preview=dialog/sheet height=320
ui.Sheet{Open: filters.Get, OnClose: func() { filters.Set(false) }, Children: filterControls}
```

## Cảnh báo

`ui.AlertDialog` yêu cầu người dùng xác nhận. Mỗi hành động đóng nó; nhấn ra ngoài thì không.

```go preview=dialog/alert height=320
ui.AlertDialog{
	Open:         confirm.Get,
	OnOpenChange: func(v bool, _ base.Reason) { confirm.Set(v) },
	Title:        "Delete the note?",
	Description:  "This cannot be undone.",
	Actions: []ui.AlertAction{
		{Text: "Cancel", Variant: ui.ButtonSecondary, Role: core.AlertCancel},
		{Text: "Delete", Variant: ui.ButtonDanger, Role: core.AlertDestructive, Default: true, OnPress: remove},
	},
}
```

- `Role: core.AlertCancel` chạy khi nhấn Escape hoặc quay lại.
- `Default: true` chạy khi nhấn Return và nhận focus.

Với cảnh báo của chính hệ thống, dùng `cx.ShowAlert` ([dịch vụ nền tảng](../services.md#cảnh-báo-và-bộ-nhớ-tạm)).

## Trợ năng

Hộp thoại đọc tiêu đề và mô tả khi mở. Focus di chuyển vào trong và trở lại khi đóng.

Cần giao diện riêng, hoặc kiểu trình bày của iOS? Dùng [`base.Dialog` và `base.Sheet`](../authoring/base.md#dialog).
