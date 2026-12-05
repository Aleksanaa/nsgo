---
title: Mã nguồn
description: Mỗi phần của NSGo nằm ở đâu, và tài liệu nào giải thích lý do.
group: Đóng góp
order: 111
---

NSGo là một module Go duy nhất. Ứng dụng import các package của nó từ trên; backend của mỗi nền tảng nằm dưới cùng và biến thay đổi thành view native.

## Package

| Package | Chứa gì |
| --- | --- |
| `nsgo` (gốc) | `nsgo.Run` và `nsgo.NewView` |
| `core` | API của ứng dụng: phần tử, kiểu dáng, signal và dịch vụ; bố cục và văn bản |
| `base` | Thành phần không kiểu dáng |
| `ui` | Thành phần của `base` có giao diện |
| `mobile`, `desktop` | Những gì chỉ điện thoại hoặc chỉ máy tính có |
| `nsgotest` | Kiểm thử thao tác như người dùng |
| `internal/engine`, `internal/driver`, `internal/layout` | Engine, giao thức gắn và bố cục |
| `internal/platform/<target>` | Backend của một target |
| `cmd/nsgo` | Công cụ `nsgo` |
| `examples/` | Gallery và các ứng dụng khác |

Package chỉ import xuống dưới; `internal/moduletest/layering_test.go` kiểm tra điều này.

## Tài liệu thiết kế

[ARCHITECTURE.md](https://github.com/nsgo-dev/nsgo/blob/main/ARCHITECTURE.md) mô tả package, luồng và dòng dữ liệu, và liệt kê các chủ đề trong `docs/architecture/`. Hãy đọc chủ đề của phần bạn sửa trước.

[AGENTS.md](https://github.com/nsgo-dev/nsgo/blob/main/AGENTS.md) chứa các quy tắc mà mọi thay đổi tuân theo. Những quy tắc chính:

- Mỗi API có một chỗ duy nhất: `core`, `base`, `ui`, `mobile` hoặc `desktop`.
- `base` không có giao diện; thành phần `ui` là dạng `base` của nó có thêm giao diện.
- Trong `core` và `base`, không gì tự thay đổi theo thiết bị.
- View native, giống nhau trên mọi nền tảng: nền tảng này có gì, nền tảng khác mô phỏng.
- Không viết C bằng tay, và chỉ cần macOS, Xcode và Go để build.

Những gì còn thiếu nằm trong [lộ trình](https://github.com/nsgo-dev/nsgo/blob/main/docs/roadmap.md).
