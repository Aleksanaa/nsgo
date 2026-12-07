---
title: Thành phần và trạng thái
description: Phần tử, thành phần, signal và kiểu dáng.
group: Khái niệm cốt lõi
order: 20
---

## Phần tử

Màn hình là một cây phần tử, vốn là các struct Go thông thường. `core` có các phần tử cơ bản như `View`, `Text`, `Image`, `Scroll` và `Input`. `ui` có các điều khiển có kiểu dáng như `Button` và `Select`.

```go
core.View{
	Style: core.Style{Padding: core.All(24), Gap: 12},
	Children: []core.Node{
		core.Text{Content: "Hello"},
	},
}
```

Các phần tử khác hiển thị [trang web, video và camera](web-views.md).

## Thành phần

Thành phần là một hàm nhận scope và trả về phần tử. Nó chạy **một lần**; signal điều khiển những gì thay đổi sau đó.

```go
func Greeting(cx *core.Scope) core.Node {
	return core.Text{Content: "Hello from NSGo"}
}
```

Thành phần có props là một kiểu có phương thức `Render`:

```go
type Badge struct{ Text string }

func (b Badge) Render(*core.Scope) core.Node {
	return core.Text{Content: b.Text}
}
```

## Signal

Signal giữ một giá trị. Hàm đọc nó, như `ContentFunc`, chạy lại khi nó đổi, và chỉ phần đó của màn hình cập nhật.

```go
count := core.NewSignal(cx, 0)

core.Text{ContentFunc: func() string {
	n := count.Get()
	if n == 1 {
		return "Pressed 1 time"
	}
	return fmt.Sprintf("Pressed %d times", n)
}}

ui.Button{Text: "Press me", OnPress: func() { count.Update(func(n int) int { return n + 1 }) }}
```

Với danh sách, `core.NewCollection` giữ mỗi mục trong signal riêng, nên đổi một mục chỉ cập nhật một dòng:

```go
todos := core.NewCollection(cx, func(t Todo) int { return t.ID }, nil)

core.List{Count: todos.Len, Key: func(i int) any { return todos.KeyAt(i) },
	Row: func(cx *core.Scope, row core.ListRow) core.Node {
		return core.Text{ContentFunc: func() string { t, _ := todos.At(row.Index()); return t.Title }}
	}}

todos.Update(id, func(t Todo) Todo { t.Done = true; return t })
```

Các dạng trạng thái khác xây trên signal:

- `core.NewSelector`: khóa nào đang được chọn, chỉ cập nhật các dòng thay đổi.
- `core.NewHistory`: giá trị có hoàn tác và làm lại.
- `core.NewPersisted`: giá trị lưu trong bộ nhớ của ứng dụng.
- `core.From`: giá trị từ bên ngoài, như một subscription trên goroutine khác.

## Tra cứu giá trị ngữ cảnh

`core.NewKey` tạo một khóa ngữ cảnh. `key.Provide(cx, value)` cung cấp giá trị cho scope đang chạy và mọi thứ bên dưới nó; `key.Use(cx)` trả về giá trị gần nhất phía trên scope đang chạy, hoặc phía trên `cx` khi không có scope nào chạy, nếu không thì trả về giá trị mặc định của khóa.

Một hàm nhận scope khác, chẳng hạn scope của một tiện ích mở rộng, có thể chạy khi một phần khác của cây đang render. Để tra cứu từ scope đó, gọi `Use` bên trong `Run` của nó:

```go
var sessionKey = core.NewKey("session", "")

func session(owner *core.Scope) string {
	var s string
	owner.Run(func() { s = sessionKey.Use(owner) })
	return s
}
```

`Run` không theo dõi việc đọc: nếu khóa chứa một signal, hãy gọi `Get` của nó sau khi `Run` trả về để nơi gọi cập nhật khi nó thay đổi.

## Kiểu dáng

`core.Style` theo CSS: flexbox và grid, padding, bo góc, viền, đổ bóng và hơn thế. Phần tử cũng nhận class Tailwind:

```go
core.Text{Content: "Done", Class: "self-start rounded-full bg-zinc-100 px-3 py-1 text-sm"}
```

Xem [Bố cục](layout.md) và [Kiểu dáng và chủ đề](styles.md).

## Ứng dụng máy tính

`nsgo.Run(Root)` hiển thị một cửa sổ. Ứng dụng máy tính tự mở cửa sổ, panel và icon khay hệ thống thì truyền vào một hàm của ứng dụng: xem [Cửa sổ và panel](windows.md).

## Terminal

`base/terminal` chạy một terminal: xem [Terminal](terminal.md).
