---
title: Bàn phím và con trỏ
description: Phím tắt, ghi phím tắt, đọc phím, nút chuột và khóa con trỏ.
group: Tính năng nền tảng
order: 64
---

## Phím tắt

`cx.OnKey` gắn phím tắt khi chủ sở hữu của nó còn hiển thị. Chuỗi phím cũng dùng được:

```go
cx.OnKey("mod+k", func() { palette.Set(true) })
stop := cx.OnKeySequence([]string{"ctrl+k", "ctrl+c"}, commentLine)
```

- `mod` là Command trên nền tảng Apple và Control ở nơi khác.
- `cx.OnKeyWith` nhận tùy chọn, như `Title` để liệt kê phím tắt trong menu bàn phím của iPad.
- `cx.KeyLabel` viết phím tắt theo cách của nền tảng, như `⌘K` hoặc `Ctrl+K`.
- Các mục Sửa trong menu ứng dụng tác động lên ô đang focus.

## Ghi phím tắt

`OnKeyDown` của view `Focusable` nghe mọi phím trước tiên; trả về `true` giữ phím khỏi các gắn kết của ứng dụng. `KeyEvent.Shortcut()` viết lần nhấn theo dạng `OnKey` nhận:

```go
core.View{
	Focusable: func() bool { return true },
	OnKeyDown: func(e core.KeyEvent) bool {
		if s := e.Shortcut(); s != "" {
			shortcut.Set(s)
		}
		return true
	},
	OnKeyUp: func(core.KeyEvent) { recording.Set(false) },
	Children: []core.Node{core.Text{ContentFunc: shortcut.Get}},
}
```

## Phím và nút chuột

Game thì đọc phím: `core.KeyHeld(cx, "left")` và `core.KeysDown(cx)` đọc phím đang giữ, trong vòng lặp khung hình:

```go
var loop func(time.Time)
loop = func(time.Time) {
	if core.KeyHeld(cx, "left") {
		x.Update(func(x float32) float32 { return x - 4 })
	}
	if core.KeyHeld(cx, "right") {
		x.Update(func(x float32) float32 { return x + 4 })
	}
	cx.RequestAnimationFrame(loop)
}
cx.RequestAnimationFrame(loop)
```

- `core.KeyCodeHeld(cx, "KeyW")` đọc vị trí vật lý, bất kể bố cục; `core.KeyCodeLabel` cho nhãn của nó trên bàn phím người dùng.
- `View.OnMouseDown` và `OnMouseUp` báo mọi nút chuột trên máy tính và web; `core.MouseButtonHeld` đọc chúng.

## Khóa con trỏ

Với camera trong game, gọi `ref.LockPointer()` từ một lần nhấn. Con trỏ ẩn đi và đứng yên, và `OnPointerDelta(dx, dy)` báo chuyển động. Gọi hàm được trả về để giải phóng nó; Escape cũng giải phóng, gọi `OnPointerUnlock`. `cx.Env().CanLockPointer()` cho biết có hỗ trợ không.
