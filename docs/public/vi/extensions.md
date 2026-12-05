---
title: Phần mở rộng và plugin
description: Thêm lệnh cho nsgo, tham gia các bản build của nó bằng plugin, và chạy nsgo mà module ghim.
group: Bộ công cụ
order: 60
---

## Phần mở rộng

`nsgo X` chạy một phần mở rộng khi `X` không phải lệnh có sẵn, như git và cargo:

1. Một tool tên `X` hoặc `nsgo-X` trong `go.mod` của module, ở phiên bản nó yêu cầu.
2. Nếu không có, một chương trình `nsgo-X` trong `PATH`.

Thư viện cung cấp phần mở rộng dưới dạng package main của Go mang tên lệnh. Ứng dụng thêm nó bằng `go get -tool example.com/maps/cmd/maps@latest`, rồi chạy `nsgo maps`. `nsgo help` liệt kê các phần mở rộng tìm thấy.

## Plugin

Plugin tham gia `nsgo build`, `dev`, `check` và `test`: nó có thể thêm tệp vào bản build, nạp lại tệp của mình và thêm kiểm tra và kiểm thử. [NSGo TSX](https://github.com/nsgo-dev/nsgo-tsx) là một plugin. Thêm nó vào module và bật trong `nsgo.yaml`:

```sh
go get -tool github.com/nsgo-dev/nsgo-tsx/cmd/nsgo-tsx
```

```yaml
plugins:
  github.com/nsgo-dev/nsgo-tsx/cmd/nsgo-tsx:
    limits: default
```

`-plugin tsx.limits=default` đặt một cài đặt cho một lần chạy. Viết plugin bằng package `toolplugin`, trong đó `Handle` trả lời các yêu cầu JSON của `nsgo`.

## nsgo của module

`go.mod` ghim NSGo của dự án. Trong dự án, một `nsgo` đã cài với phiên bản khác sẽ chạy phiên bản được ghim, để mọi người build giống nhau. `nsgo version` cho biết phiên bản nào đã chạy. `NSGO_NO_DELEGATE=1` chạy bản đã cài.
