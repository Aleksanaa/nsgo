---
title: Switch
description: Một cài đặt bật hoặc tắt.
group: Thành phần
order: 45
---

`ui.Switch` là cài đặt có hiệu lực ngay. Ứng dụng giữ giá trị và cập nhật trong `OnChange`.

```go preview=switch/basic
notifications := core.NewSignal(cx, true)
ui.Switch{Checked: notifications.Get, OnChange: notifications.Set, Label: "Notifications"}
```

## Kích thước

`Size` là `SizeDefault`, `SizeSmall` hoặc `SizeLarge`:

```go preview=switch/small
ui.Switch{Checked: sync.Get, OnChange: sync.Set, Label: "Sync automatically", Size: ui.SizeSmall}
```

Với lựa chọn trong biểu mẫu, dùng [ô đánh dấu](checkbox.md); với một trong nhiều lựa chọn, dùng `ui.RadioGroup` hoặc [select](select.md).

## Công tắc của hệ thống

[`ui.SetAdapt`](../ui.md) với `System: ui.SystemAuto` dùng công tắc của chính nền tảng trên macOS và iOS, và với `ui.SystemOn` thì cả trên Android; nơi khác giữ giao diện mặc định.

## Trợ năng

Nó được đọc là công tắc kèm trạng thái, tên theo `Label`. Space bật tắt nó.

Cần giao diện riêng? Dùng [`base.Switch`](../authoring/base.md#switch).
