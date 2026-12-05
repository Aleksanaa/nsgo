---
title: Giao diện và chủ đề
description: Lấy màu từ chủ đề, và cho thành phần biến thể và kích thước.
group: Viết thành phần
order: 102
---

Thành phần có kiểu dáng bọc thành phần không kiểu dáng, trong package riêng như `chipsui`, và chỉ chọn kiểu dáng.

## Màu từ chủ đề

Đọc màu trong `StyleFunc`, hàm chạy lại khi chủ đề hoặc chế độ hiển thị đổi. Đừng bao giờ viết cứng màu: nó hỏng ở chế độ tối.

```go
// Toggle is chips.Toggle in the theme's colors.
type Toggle struct {
	On       func() bool
	OnChange func(bool)
	Label    string
}

func (t Toggle) Render(cx *core.Scope) core.Node {
	colors := ui.ColorsOf(cx)
	on := func() bool { return t.On != nil && t.On() }
	return chips.Toggle{On: t.On, OnChange: t.OnChange, Label: t.Label,
		Class: "flex-row items-center gap-2 rounded-full px-3 py-1",
		StyleFunc: func() core.Style {
			if on() {
				return core.Style{Background: colors.Accent()}
			}
			return core.Style{Background: colors.Inset()}
		},
		DotClass: "size-2 rounded-full",
		DotStyleFunc: func() core.Style {
			if on() {
				return core.Style{Background: colors.OnAccent()}
			}
			return core.Style{Background: colors.Faint()}
		},
		Children: []core.Node{ui.Text(t.Label, 13, ui.Medium, colors.Text)},
	}
}
```

## Vai trò riêng

Màu mà bảng màu thiếu đặt vào `Palette.Colors` với tên riêng, ở cả hai chế độ. Ứng dụng có thể ghi đè nó:

```go
theme := core.DefaultTheme()
theme.Light.SetColor("chip", core.RGB(0xeef5ff))
theme.Dark.SetColor("chip", core.RGB(0x1b2a3d))
cx.SetTheme(theme)
```

Đọc nó bằng `cx.Palette().Color("chip")`, hàm cho biết chủ đề có màu đó không, để bạn lùi về một vai trò.

## Biến thể

Nhiều giao diện được chọn bằng `Variant`, một kiểu riêng của thành phần có giá trị zero là mặc định, không bao giờ dùng boolean hay một kiểu màu dùng chung:

```go
// ToggleVariant is a toggle's look.
type ToggleVariant uint8

const (
	// ToggleSolid fills the pill with the accent when on.
	ToggleSolid ToggleVariant = iota
	// ToggleOutline draws its edge in the accent instead.
	ToggleOutline
)
```

## Kích thước

Hầu hết thành phần cần một kích thước. Thành phần cần nhiều hơn nhận `Size`, một `ui.Size` mặc định, nhỏ hoặc lớn, khớp với `ui.Button`; `Size.Height()` cho chiều cao của nó. Hình như avatar nhận `Size` theo point.
