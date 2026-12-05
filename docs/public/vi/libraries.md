---
title: Thư viện
description: Thêm và gỡ thư viện Go bằng nsgo add và nsgo remove.
group: Bộ công cụ
order: 57
---

## Thêm thư viện

`nsgo add` là `go get` hiện kế hoạch trước:

```sh
nsgo add -list                           # list libraries and components in NSGo's built-in index
nsgo add -list icons flags               # filter case-insensitively by words across name, description and tags
nsgo add media                           # resolve a short name in NSGo's built-in index
nsgo add github.com/acme/chart           # its newest release, unless go.mod has it already
nsgo add github.com/acme/chart@v1.3.0    # this version, even one below go.mod's
nsgo add -dry-run github.com/acme/chart  # print the plan and write nothing
```

Kế hoạch hiện phiên bản, chủ sở hữu và giấy phép của từng module, thư viện native của nó, và các dòng `go.mod` và `go.sum` sẽ nhận:

```text
github.com/acme/chart
  module     github.com/acme/chart v1.3.0, published 2026-11-20
  owner      github.com/acme, the first module from it in go.mod
  licenses   github.com/acme/chart: MIT
             example.com/units: MIT
  next       import "github.com/acme/chart"

example.com/hello
  go.mod     + require github.com/acme/chart v1.3.0 // indirect
             + require example.com/units v1.0.0 // indirect
             ~ require github.com/nsgo-dev/nsgo v0.4.0 => v0.4.2, a release
  go.sum     + 6 lines
  tools      go tool nsgo then runs v0.4.2, and so does an installed nsgo here
Apply these changes? [y/N]
```

- Nó hỏi trước khi ghi; `-y` áp dụng mà không hỏi.
- Tên ngắn, như `media`, đến từ chỉ mục có sẵn của NSGo.
- Nó từ chối thư viện có giấy phép vi phạm chính sách `licenses` của ứng dụng, thư viện cần Go mới hơn, và việc đưa NSGo ra khỏi các bản phát hành.
- Bị ngắt giữa chừng thì nó không ghi gì.

### Registry riêng

Đặt tên thư viện của nhóm bạn trong `nsgo.yaml`:

```yaml
registries:
  "@acme": https://nsgo.acme.example/registry.yaml
  "@team": tools/registry.yaml
```

```sh
nsgo add @acme/chart                 # resolve chart in @acme; bare names never check custom registries
nsgo add @acme/chart@v1.3.0          # pin a specific version
nsgo add -list                       # list NSGo's index and every configured registry's items (with their @prefix)
nsgo add -list @acme charts          # filter one registry by words across name, description and tags
```

Registry là một tệp YAML gồm `items`, mỗi mục có `name`, `module`, `description` và `license`. Registry từ xa được lưu đệm để dùng offline.

## Gỡ thư viện

Khi không còn gì import một thư viện, hãy gỡ nó:

```sh
nsgo remove media                           # resolve a bare name in NSGo's built-in index
nsgo remove @acme/chart                     # resolve a name in a configured custom registry
nsgo remove github.com/acme/chart           # show what go mod tidy drops and ask before writing
nsgo remove -dry-run github.com/acme/chart  # print the plan and write nothing
nsgo remove -y github.com/acme/chart        # apply without asking
```

Nó xem trước `go mod tidy` và từ chối khi vẫn còn package import thư viện đó.

## Thư viện từ package Go

Ứng dụng build không cần cgo. Thư viện cần thư viện native sẽ cung cấp bản dựng sẵn qua `nsgo-natives.yaml`, và NSGo sao chép, ký và đóng gói nó mà tác giả ứng dụng không phải làm gì ([Thư viện native](native-libraries.md)).
