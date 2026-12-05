---
title: Bản địa hóa
description: Dịch thông điệp của ứng dụng và theo ngôn ngữ nó hiển thị.
group: Khái niệm cốt lõi
order: 33
---

## Thông điệp

Đặt mỗi ngôn ngữ một tệp YAML trong `locales/` cạnh `nsgo.yaml`, theo ICU MessageFormat:

```yaml
greeting: Hello, {name}!
appName:
  message: Hello
  description: The app's name, for translators.
```

`dev`, `build` và `test` biến mỗi thông điệp thành một hàm Go, như `locales.Greeting(cx, "Ada")`, theo ngôn ngữ của ứng dụng khi nó đổi. `nsgo i18n` chỉ làm bước đó.

- Thông điệp định dạng số nhiều, số và ngày: `{d, date, medium}`.
- `description` giúp người dịch.
- `appName` đặt tên ứng dụng theo từng ngôn ngữ; khóa như `NSCameraUsageDescription` dịch văn bản xin quyền đó ([quyền](permissions.md#mô-tả-mục-đích-sử-dụng)).

## Ngôn ngữ

`cx.SetLocale("de")` chọn ngôn ngữ, và các ngôn ngữ viết từ phải sang trái lật bố cục. `cx.SetLocale("")` lại theo hệ thống.

Để tìm văn bản chưa dịch hoặc bị cắt, hãy chạy một pseudo-locale:

```sh
nsgo dev -lang en-XA
```

Mọi bản build cũng nhận `--nsgo-lang=en-XA`.

## Tuần, giờ và đơn vị đo

`i18n.Regional(cx)` cho ngày đầu tuần của người dùng, đồng hồ 12 hay 24 giờ, và đơn vị đo. Bộ chọn ngày và ô giờ theo nó. `i18n.RegionalOf(lang)` cho giá trị mặc định của một ngôn ngữ, kèm tên tháng và tên thứ để dựng lịch.

## Từ ngữ của NSGo

Các thành phần của NSGo đã được dịch. Với ngôn ngữ khác, thêm một khóa mang tên package, như `github.com/nsgo-dev/nsgo/base/locales`, cùng thông điệp của nó trong tệp của bạn. `nsgo` cảnh báo khi một phụ thuộc thiếu một trong các ngôn ngữ của bạn; `i18n: { coverage: off }` trong `nsgo.yaml` tắt cảnh báo này.
