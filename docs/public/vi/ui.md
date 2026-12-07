---
title: Tham chiếu thành phần
description: Các thành phần dùng nhiều nhất, biến thể, trạng thái và trợ năng của chúng.
group: Thành phần
order: 40
---

Đây là các thành phần của `ui`: có kiểu dáng, theo chủ đề và có trợ năng. Mỗi trang bắt đầu bằng ví dụ ngắn nhất. [Gallery](https://nsgo.dev/gallery/) trình diễn mọi thành phần trong trình duyệt.

## Kích thước và dạng cảm ứng

Thành phần có cùng kích thước và dạng trên mọi thiết bị. `ui.SetAdapt` ở gốc cho thiết bị cảm ứng các điều khiển lớn hơn và sheet:

```go
func Root(cx *core.Scope) core.Node {
	ui.SetAdapt(cx, ui.AdaptAuto)
	// ...
}
```

- `ui.AdaptNone`, mặc định, giữ dạng máy tính ở mọi nơi; `ui.AdaptAuto` dùng dạng cảm ứng trên điện thoại và máy tính bảng, cả trong trình duyệt; `ui.AdaptTouch` dùng nó trên mọi thiết bị.
- Dạng cảm ứng làm nút cao 40, 44 và 48 điểm, trường nhập cao bằng nút mặc định và hàng biểu mẫu cao ít nhất 48 điểm, và mở hộp thoại, menu và bộ chọn dạng sheet từ dưới lên.
- `SetAdapt` sâu hơn áp dụng cho cây con của nó.

## Hành động

- [Button](ui/button.md): nút bấm, nút icon và liên kết.

## Văn bản và nhập liệu

- [Text](ui/text.md): đoạn văn, đoạn con và liên kết.
- [Input](ui/input.md): ô văn bản.
- [Checkbox](ui/checkbox.md), [Switch](ui/switch.md), [Select](ui/select.md) và [Slider](ui/slider.md).

## Tập hợp

- [List](ui/list.md): bao nhiêu dòng cũng được, có chọn.
- [Scroll](ui/scroll.md): scroll view có phân trang, bắt điểm, thu phóng và làm mới.

## Điều hướng

- [Tabs](ui/tabs.md): danh sách tab, điều khiển phân đoạn và thanh tab của hệ thống.

## Lớp phủ

- [Dialog](ui/dialog.md): modal, sheet và cảnh báo.
- [Menu](ui/menu.md): menu và menu ngữ cảnh.

## Toast

`ui.Toaster` hiển thị thông báo ngắn tự biến mất. `Limit` xếp hàng chúng, `ToastContent.Action` thêm nút, và `Toasts.Style` đổi kiểu dáng cho tất cả.

## Thêm trong gallery

Bảng, biểu đồ, trình soạn mã, văn bản định dạng, terminal, dock, bảng lệnh, và bộ chọn màu, ngày, emoji.

Một số thành phần lớn có thể sao chép vào ứng dụng để sửa: chat, trình soạn mã, đồ thị commit, xem diff, chọn tệp, sơ đồ luồng, trình soạn định dạng và terminal. Xem [Sao chép thành phần](copying-components.md).
