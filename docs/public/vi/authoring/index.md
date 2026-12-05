---
title: Viết thành phần
description: Tạo thành phần mà người khác đặt vào ứng dụng của họ, như cách base và ui của NSGo được làm.
group: Viết thành phần
order: 100
---

Các trang này dành cho tác giả thư viện thành phần, hệ thống thiết kế hoặc một view phức tạp mà ứng dụng import dưới dạng package Go. Hãy đọc [Thành phần và trạng thái](../components.md) và [Kiểu dáng và chủ đề](../styles.md) trước.

## Một thành phần

Thành phần là một kiểu có phương thức `Render`. Hãy để giá trị zero của mỗi trường là trường hợp thông dụng, vì ứng dụng thường để trống các trường:

```go
package chips

import "github.com/nsgo-dev/nsgo/core"

// Chip is a short label in a pill.
type Chip struct {
	Text string
}

// Render implements core.Node.
func (c Chip) Render(*core.Scope) core.Node {
	return core.View{Class: "self-start rounded-full px-3 py-1", Children: []core.Node{
		core.Text{Content: c.Text, Class: "text-sm"},
	}}
}
```

Ứng dụng dùng nó như mọi phần tử: `chips.Chip{Text: "New"}`.

## Hành vi và giao diện

NSGo giữ mỗi điều khiển ở hai lớp, và thư viện cũng có thể làm vậy:

- Thành phần **không kiểu dáng** lo việc nhấn, bàn phím, focus và trợ năng, và lấy kiểu dáng của từng phần từ ứng dụng, như `base.Switch` ([Phần và trạng thái](parts.md)).
- Thành phần **có kiểu dáng** bọc nó và chỉ chọn kiểu dáng từ chủ đề, như `ui.Switch` ([Giao diện và chủ đề](looks.md)).

Thành phần không có hành vi, như huy hiệu, có thể chỉ có dạng có kiểu dáng.

## Một package

- Mỗi tệp một thành phần, đặt tên theo nó (`chip.go`).
- Thành phần phức tạp có package riêng, với API bỏ tên của nó, như `dock.Area` trong `base/dock`.
- Từ ngữ nằm trong `locales/` của package ([Từ ngữ, kiểm thử và phát hành](shipping.md)).
- Đừng tự thay đổi gì theo thiết bị: kích thước cho điện thoại là trường do ứng dụng đặt.
