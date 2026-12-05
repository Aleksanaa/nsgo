---
title: Địa chỉ ứng dụng
description: Đọc và cập nhật địa chỉ của ứng dụng web qua lịch sử trình duyệt.
group: Khái niệm cốt lõi
order: 34
---

## Đọc và đặt địa chỉ

`cx.AppURL()` đọc địa chỉ của ứng dụng, như `/films/42`. Trên web nó là URL của trang, nên tải lại hoặc liên kết được chia sẻ có thể mở cùng màn hình. Ứng dụng quyết định địa chỉ nào hiển thị màn hình nào.

```go
func Root(cx *core.Scope) core.Node {
    return core.View{Children: []core.Node{
        core.Text{ContentFunc: cx.AppURL},
        base.Button{Label: "Open film", OnPress: func(core.PressEvent) {
            if err := cx.SetAppURL("/films/42", core.AppURLOptions{
                History: core.HistoryPush,
            }); err != nil {
                // Show the error in the app's usual way.
            }
        }},
    }}
}
```

- `SetAppURL` thay mục hiện tại của trình duyệt; `HistoryPush` thêm mục mới.
- `cx.OnAppURLChange` nghe thao tác quay lại, tiến tới và sửa địa chỉ.
- Nút quay lại của trình duyệt vẫn đóng modal và lấy trang khỏi ngăn xếp.

Trên nền tảng khác, `AppURL` giữ liên kết cuối cùng đã mở ứng dụng.

## Phục vụ deep link

Với đường dẫn như `/films/42`, hãy đặt nơi triển khai ứng dụng, và cho server trả `index.html` cho các route của ứng dụng:

```yaml
web:
  base: /        # /my-app/ when deployed below that directory
```
