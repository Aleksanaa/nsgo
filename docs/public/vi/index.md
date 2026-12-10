---
title: Giới thiệu
description: NSGo là gì, chạy trên đâu và bắt đầu từ đâu.
order: 1
---

NSGo là framework giao diện native đa nền tảng viết bằng Go. Bạn viết ứng dụng một lần, bằng Go, và mỗi nền tảng vẽ nó bằng các view của chính mình.

```go
func Root(cx *core.Scope) core.Node {
	count := core.NewSignal(cx, 0)
	return core.View{Style: core.Style{Padding: core.All(24), Gap: 12}, Children: []core.Node{
		core.Text{TestID: "presses", ContentFunc: func() string {
			n := count.Get()
			if n == 1 {
				return "Pressed 1 time"
			}
			return fmt.Sprintf("Pressed %d times", n)
		}},
		ui.Button{Text: "Press me", OnPress: func() { count.Update(func(n int) int { return n + 1 }) }},
	}}
}
```

Một ứng dụng là một package main của Go. Thành phần trả về các phần tử, như view, văn bản và các điều khiển của `ui`. Trạng thái nằm trong signal, và khi signal thay đổi, chỉ phần đọc nó mới cập nhật. Cùng ứng dụng đó cũng có thể viết bằng TSX với class Tailwind, nhờ [NSGo TSX](https://github.com/nsgo-dev/nsgo-tsx).

## Chạy trên đâu

| Nền tảng | Vẽ bằng |
| --- | --- |
| iOS và App Clip | UIKit và Core Text |
| tvOS | UIKit, điều khiển bằng focus của remote |
| watchOS | SwiftUI và Core Graphics |
| Android | View của Android |
| macOS | AppKit và Core Text |
| Windows | Direct2D và DirectWrite |
| Linux | GTK 4, Pango và Cairo |
| Web | Phần tử DOM, từ WebAssembly |
| HarmonyOS, thử nghiệm | ArkUI |
| [Mini program](building/mini-programs.md), thử nghiệm | View của WeChat, QQ, Alipay và Douyin |
| [Mini game](building/mini-games.md), thử nghiệm | Một canvas mà Go vẽ các view lên |

Mọi target đều build trên máy Mac có Go; target của Apple cần thêm Xcode. Công cụ `nsgo` tạo, chạy, kiểm thử và đóng gói ứng dụng. Trên mini program, `nsgo build` tự động chia nhỏ các mô-đun WebAssembly lớn sang các subpackage để đáp ứng giới hạn gói chính 2 MB.

Với game 2D và 3D, [NSGo Game](https://nsgo.dev/game/) xây dựng game đa nền tảng bằng Go cho macOS, iOS, Windows, Linux, Android, web cùng [mini game](building/mini-games.md) WeChat và Douyin.

Một engine Go sở hữu ứng dụng: trạng thái, kiểu dáng, bố cục và văn bản. Mỗi lần cập nhật tạo ra một lô thay đổi, và một backend mỏng áp dụng nó lên view của nền tảng.

## Trạng thái

Các kế hoạch tiếp theo nằm trong [lộ trình](https://github.com/nsgo-dev/nsgo/blob/main/docs/roadmap.md). NSGo đưa thiết kế của [Native Shell](https://github.com/longbridge/nsh) sang Go.

## Bắt đầu từ đâu

Đọc theo thứ tự này; mỗi bước chỉ cần các bước trước.

1. **[Cài đặt](getting-started.md)**: cài `nsgo`, tạo ứng dụng và chạy nó.
2. **[Ứng dụng việc cần làm](tutorials/todo.md)**: trạng thái, danh sách và kiểm thử, trong khoảng mười phút. Sau đó là [ứng dụng ghi chú](tutorials/notes.md) và [danh sách tải từ mạng](tutorials/repos.md).
3. **Khái niệm cốt lõi**: trước hết là [thành phần và trạng thái](components.md), [bố cục](layout.md) và [kiểu dáng](styles.md), phần còn lại khi cần.
4. **[Thành phần](ui.md)**: các điều khiển của `ui`, có demo trực tiếp. `base` chứa cùng các điều khiển nhưng không có giao diện, dành cho người viết thành phần.
5. **[Chạy và gỡ lỗi](debugging.md)** và **[kiểm thử](testing.md)**.
6. **Tính năng nền tảng**, như [tệp](files.md), [mạng](networking.md) và [thông báo](notifications.md), khi ứng dụng cần.
7. **[Build và phát hành](building/index.md)**: gói, ký, cửa hàng và web.

Viết thành phần cho ứng dụng của người khác có trong [Viết thành phần](authoring/index.md), còn làm việc trên chính NSGo có trong [Đóng góp](contributing.md). [Demo trực tiếp](https://nsgo.dev/gallery/) hiển thị mọi thành phần trong trình duyệt.

Trong các ví dụ, `cx` là `*core.Scope` mà thành phần nhận được, và một khối mã là đoạn trích của thành phần trừ khi trang nói khác.
