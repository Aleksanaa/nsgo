---
title: Scroll
description: Scroll view của nền tảng, có phân trang, bắt điểm, thu phóng và làm mới.
group: Thành phần
order: 49
---

`core.Scroll` là scroll view của chính nền tảng. Nó lấp đầy vùng chứa và nội dung của nó cuộn.

```go preview=scroll/basic height=240
core.Scroll{Style: core.Style{FlexGrow: 1}, Children: []core.Node{
	core.View{Style: core.Style{Padding: core.All(16), Gap: 12}, Children: rows},
}}
```

Đặt padding cho nội dung, để thanh cuộn nằm sát mép.

## Hành vi

`Behavior` đặt phân trang, bắt điểm, độ nảy và lúc ẩn bàn phím:

```go preview=scroll/paging height=240
core.Scroll{
	Behavior: core.ScrollBehavior{
		Paging:                    true,
		KeyboardDismissMode:       core.KeyboardDismissOnDrag,
		KeyboardShouldPersistTaps: core.KeyboardTapsHandled,
	},
	Children: pages,
}
```

- `Horizontal` cuộn ngang.
- `MinZoomScale` và `MaxZoomScale` cho phép phóng to bằng hai ngón.
- `HideIndicator` ẩn thanh cuộn; `Bar` vẽ thanh cuộn riêng.

## Kéo để làm mới

Đặt `OnRefresh`, và `Refreshing` khi công việc đang chạy:

```go
refreshing := core.NewSignal(cx, false)
core.Scroll{
	Refreshing: refreshing.Get,
	OnRefresh:  func() { refreshing.Set(true); reload(cx) },
	Children:   content,
}
```

## Cuộn từ mã

`Ref` cuộn bằng `ScrollTo` và `ScrollToEnd`. `ScrollBy` dời độ dịch một khoảng chênh mà không dừng thao tác kéo hay quán tính, để bù cho một hàng phía trên đo được cao hơn ước tính. Một view bên trong tự cuộn vào tầm nhìn bằng `Reveal`:

```go
row.Reveal(core.RevealOptions{Vertical: core.ScrollAlignCenter, Animated: true})
```

`OnScroll` báo độ dịch; `OffsetValues` theo nó mỗi khung hình, cho thanh tiêu đề thu gọn khi cuộn.

`AnchorContent` giữ vị trí người đọc khi nội dung được thêm phía trên, như khi tải tin nhắn chat cũ.

## Mép

Mỗi nền tảng giữ hiệu ứng mép riêng: dây chun trên macOS và iOS, kéo giãn trên Android, dừng lại trên Windows và Linux.
