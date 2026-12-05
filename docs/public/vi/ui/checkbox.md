---
title: Checkbox
description: "Ô đánh dấu: đã chọn, chưa chọn hoặc không xác định."
group: Thành phần
order: 44
---

`ui.Checkbox` là một ô kèm nhãn. Ứng dụng giữ trạng thái đã chọn và cập nhật trong `OnChange`.

```go preview=checkbox/basic
done := core.NewSignal(cx, false)
ui.Checkbox{Checked: done.Get, OnChange: done.Set, Text: "Remember me"}
```

## Trạng thái

- `Indeterminate` hiện trạng thái hỗn hợp, như "chọn tất cả" khi mới chọn một phần.
- `Disabled` chặn nhấn và focus.

```go preview=checkbox/indeterminate height=220
ui.Checkbox{
	Checked:       func() bool { return chosen.Get() == len(files) },
	Indeterminate: func() bool { return chosen.Get() > 0 && chosen.Get() < len(files) },
	OnChange:      chooseAll,
	Text:          "Select all",
}
```

## Shift để chọn một khoảng

`OnChangeEvent` thay `OnChange` và nhận thêm lần nhấn, kèm các phím bổ trợ:

```go
ui.Checkbox{Checked: done.Get, Text: "Remember me", OnChangeEvent: func(next bool, press core.PressEvent) {
	if press.Modifiers.Shift {
		chooseRange(next)
		return
	}
	done.Set(next)
}}
```

## Trợ năng

Nó được đọc là ô đánh dấu kèm trạng thái, tên theo `Text` hoặc `Label`. Space bật tắt nó.

Cần giao diện riêng? Dùng [`base.Checkbox`](../authoring/base.md#checkbox).
