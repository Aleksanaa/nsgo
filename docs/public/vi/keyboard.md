---
title: Bàn phím và con trỏ
description: Phím tắt và cách ghi lại, đọc trạng thái phím, nút chuột và khóa con trỏ.
group: Tính năng nền tảng
order: 66
---

## Phím tắt

Một vai trò chỉnh sửa trong menu ứng dụng nhận trình soạn thảo đang có tiêu điểm trước khi dùng `OnSelect` dự phòng của nó. Trên macOS, Undo và Redo theo lịch sử của trình soạn thảo đó, và Cut theo vùng chọn của nó, kể cả khi ứng dụng không hoạt động; khi không có trình soạn thảo, mục dự phòng vẫn được bật.

Trên iOS, hãy cung cấp cho `cx.OnKeyWith` một hàm `core.KeyOptions.Title` để đưa phím tắt vào menu bàn phím của hệ thống trong khi binding có thể kích hoạt. `Group` đặt tên cho menu của nó trên iPadOS 26 trở lên. Các hàm này có thể đọc catalog của ứng dụng để tiêu đề phím tắt theo ngôn ngữ. Dùng `app.KeyCommands()` trong kiểm thử để xem danh sách hiện tại.

```go
cx.OnKey("mod+k", func() { palette.Set(true) })
```

Một trình ghi phím tắt cho phép người dùng chọn một phím như vậy. `OnKeyDown` của một view `Focusable` nghe mỗi phím được nhấn xuống trong khi nó có tiêu điểm, trước các binding của ứng dụng, cùng các phím bổ trợ đang giữ, kể cả một phím bổ trợ được nhấn một mình; trả về `true` sẽ giữ phím khỏi các binding, nên việc ghi Command+S không lưu. `KeyEvent.Shortcut` viết lần nhấn theo dạng mà `OnKey` và `RegisterHotKey` nhận, mỗi phím bổ trợ theo tên ("ctrl+shift+k", "alt+space", "shift+meta+k" cho Command+Shift+K), và "" cho một phím bổ trợ đơn lẻ. `OnKeyUp` của nó nghe mỗi phím đó được nhả ra, kể cả sau khi `OnKeyDown` đã tiêu thụ nó hoặc tiêu điểm đã chuyển đi, cùng các phím bổ trợ vẫn đang giữ. Cả hai hoạt động trên macOS, Windows, Linux, web (nơi trình duyệt giữ các phím tắt mà nó không trao cho trang nào), Apple TV và trong `nsgotest`; Android gửi sự kiện bàn phím phần cứng tới các view có tiêu điểm một cách bất đồng bộ, nên giá trị trả về của `OnKeyDown` không thể tiêu thụ phím. iPhone và iPad hỗ trợ thăm dò phím phần cứng. Một phím tắt mà ứng dụng đã đăng ký toàn cục sẽ nhận phím trước view, nên một trình ghi sẽ hủy đăng ký nó trong khi ghi.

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

Một trò chơi hoặc một canvas thì thăm dò các phím. `core.KeysDown(cx)` liệt kê các phím đang được giữ trên cửa sổ và `core.KeyHeld(cx, "left")` cho biết một phím có đang được giữ không: đây là các lần đọc được theo dõi, mà một vòng lặp `RequestAnimationFrame` cũng đọc. Lần đọc đầu tiên khiến nền tảng báo cáo mọi phím từ đó trở đi, nên một phím đã được giữ từ trước vẫn không được biết cho đến khi được nhấn lại; các phím được gõ vào một trường hoặc một web view, hoặc trong khi một bộ gõ đang soạn, không bao giờ được coi là đang giữ, và một phím vẫn đang giữ khi cửa sổ mất tiêu điểm sẽ được coi là nhả ra lúc đó. Chúng hoạt động ở nơi `OnKeyUp` hoạt động và trên iPhone và iPad có bàn phím phần cứng.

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

Với một điều khiển gắn với vị trí vật lý, hãy đọc `KeyEvent.Code`, `core.KeyCodesDown(cx)` hoặc `core.KeyCodeHeld(cx, "KeyW")`. Mã dùng các tên của `KeyboardEvent.code`: trên AZERTY, vị trí W của QWERTY có `Code: "KeyW"` và `Key: "z"`. `core.KeyCodeLabel(cx, "KeyW")` cho nhãn hiển thị của bố cục đang dùng để làm lời nhắc. Trên iOS, Android, HarmonyOS và các trình duyệt không có bản đồ bố cục, nó dùng tên phím cuối cùng được báo cáo tại vị trí đó và trả về chuỗi rỗng cho đến khi thấy một phím. HarmonyOS đặt tên cả vị trí lẫn phím từ `KeyCode` của InputKit, vì ArkUI không báo cáo scan code, nên ở đó tên phím chưa theo một bố cục không phải QWERTY.

Với các nút chuột, `View.OnMouseDown` và `View.OnMouseUp` gửi một `core.MouseButtonEvent` cho mọi nút (`core.MouseButtonLeft`, `core.MouseButtonRight`, `core.MouseButtonMiddle`, `core.MouseButtonBack`, `core.MouseButtonForward`) trên macOS, Windows, Linux, web và `nsgotest`, mà không biến view thành một điểm dừng tiêu điểm bàn phím. `core.MouseButtonsDown(cx)` và `core.MouseButtonHeld(cx, core.MouseButtonRight)` là các lần đọc được theo dõi của các nút đang giữ trên cửa sổ, tự động xóa khi cửa sổ mất tiêu điểm.

## Khóa con trỏ

Trong camera của một trò chơi hoặc một thao tác kéo cần tiếp tục ở mép màn hình, hãy gọi `ref.LockPointer()` từ một lần nhấn trên view giữ ref đó. Con trỏ ở yên một chỗ và bị ẩn trong khi view nhận chuyển động tương đối trong `OnPointerDelta(dx, dy)`. Giá trị dương di chuyển sang phải và xuống dưới.

Gọi hàm được trả về để giải phóng khóa. Escape, cửa sổ mất tiêu điểm, hoặc ẩn hay gỡ view cũng giải phóng nó. Kiểm tra `cx.Env().CanLockPointer()` để xem surface có hỗ trợ không. Web yêu cầu một cử chỉ của người dùng như một lần nhấn. Linux trên Wayland yêu cầu một compositor hỗ trợ pointer constraints và relative motion.
