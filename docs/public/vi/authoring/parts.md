---
title: Phần và trạng thái
description: Không giữ trạng thái của ứng dụng, tạo kiểu cho từng phần và cho công nghệ hỗ trợ biết thành phần là gì.
group: Viết thành phần
order: 101
---

Trang này dựng `Toggle`, một viên thuốc bật hoặc tắt, theo cách `base` dựng các điều khiển của nó.

## Giá trị được kiểm soát

Điều khiển không giữ giá trị nào của ứng dụng: ứng dụng truyền nó dưới dạng hàm và đặt nó trong callback.

```go
// Toggle is a pill that is on or off. Its parts are the pill and a dot
// inside it, then its children, the label.
type Toggle struct {
	On       func() bool
	Disabled func() bool
	// OnChange receives the value a press asks for, the opposite of On's.
	OnChange func(on bool)

	Class        string
	Style        core.Style
	StyleFunc    func() core.Style
	DotClass     string
	DotStyle     core.Style
	DotStyleFunc func() core.Style
	Children     []core.Node
	Label        string
}
```

Ứng dụng giữ giá trị trong signal: `chips.Toggle{On: bold.Get, OnChange: bold.Set, Label: "Bold"}`.

## Phần

Mỗi phần nhận `Class`, `Style` và `StyleFunc`, đặt tên theo nó (`DotClass`, `DotStyle`, `DotStyleFunc`). Một phần nhận trạng thái của điều khiển qua `PartStates`, nên class `checked:` áp dụng cho nó trong khi trình đọc màn hình chỉ thấy một điều khiển:

```go
func (t Toggle) Render(*core.Scope) core.Node {
	on := func() bool { return t.On != nil && t.On() }
	off := func() bool { return t.Disabled != nil && t.Disabled() }
	shows := func() core.PartStates { return core.PartStates{Checked: on(), Disabled: off()} }
	dot := core.View{Class: t.DotClass, Style: t.DotStyle, StyleFunc: t.DotStyleFunc, PartStates: shows}
	return core.View{
		Class: t.Class, Style: t.Style, StyleFunc: t.StyleFunc,
		Role: core.RoleSwitch, Label: t.Label, Checked: on, Disabled: t.Disabled,
		OnPress: func(core.PressEvent) {
			if t.OnChange != nil {
				t.OnChange(!on())
			}
		},
		Children: append([]core.Node{dot}, t.Children...),
	}
}
```

Ứng dụng có thể tạo kiểu cho nó chỉ bằng class:

```go
chips.Toggle{
	On: bold.Get, OnChange: bold.Set, Label: "Bold",
	Class:    "flex-row items-center gap-2 rounded-full border border-zinc-300 px-3 py-1 checked:bg-blue-50",
	DotClass: "size-2 rounded-full bg-zinc-300 checked:bg-blue-500",
	Children: []core.Node{core.Text{Content: "Bold"}},
}
```

## Trợ năng

Gốc của điều khiển cho biết nó là gì: `Role`, `Label`, `Hint`, và `Checked`, `Selected`, `Disabled`, `Invalid` hoặc `Expanded`. Các phần của nó im lặng. Điều khiển được duyệt bằng phím mũi tên là một điểm dừng Tab. Xem [Trợ năng](../accessibility.md).

## Chuyển tiếp gì

Chuyển `OnLayout`, `Tooltip` và `TestID` cho view gốc, để ứng dụng đo, giải thích và kiểm thử được nó. Giữ callback là tùy chọn: `OnChange` bằng nil thì chỉ hiển thị giá trị mà không đổi nó.
