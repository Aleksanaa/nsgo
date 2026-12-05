---
title: Biểu mẫu
description: Ô văn bản, focus, bàn phím, lựa chọn và kiểm tra hợp lệ.
group: Khái niệm cốt lõi
order: 28
---

## Ô văn bản

`ui.Input` là ô văn bản của nền tảng. Với `Value` và `OnChange`, ứng dụng giữ văn bản:

```go
name, email := core.NewSignal(cx, ""), &core.Ref{}

ui.Input{
	Value:         name.Get,
	OnChange:      name.Set,
	Placeholder:   "Your name",
	ReturnKeyType: core.ReturnKeyNext,
	OnSubmit:      func(string) { email.Focus() },
}
```

- `Masked` ẩn ký tự; `Multiline` xuống dòng và giãn ra.
- `Readonly` cho chọn nhưng không cho sửa; `Disabled` vô hiệu hóa nó.
- `KeyboardType` chọn bàn phím điện thoại, như `core.KeyboardEmail`.
- `AutoComplete` cho hệ thống biết cần tự điền gì.
- `MaxLength` giới hạn độ dài.
- `OnKeyPress` và `OnPaste` nghe phím và thao tác dán.
- `Suggest` với `ui.SuggestList` gợi ý sau `@` hoặc ký tự kích hoạt khác.

## Focus và bàn phím

`Ref.Focus()` đưa focus vào ô; `cx.DismissKeyboard()` đóng bàn phím điện thoại. `OnFocus` và `OnBlur` theo dõi focus.

```go
email := &core.Ref{}
ui.Input{Ref: email, Placeholder: "you@example.com"}
email.Focus()
```

Giữ nội dung phía trên bàn phím điện thoại bằng `core.EnvKeyboard`; nó di chuyển theo hoạt ảnh của bàn phím:

```go
core.View{Style: core.Style{
	Padding:    core.All(16),
	PaddingEnv: core.EnvEdges{Bottom: core.EnvKeyboard},
	Gap:        12,
}, Children: form}
```

Scroll view có thể ẩn bàn phím khi kéo:

```go
core.Scroll{Behavior: core.ScrollBehavior{
	KeyboardDismissMode:       core.KeyboardDismissOnDrag,
	KeyboardShouldPersistTaps: core.KeyboardTapsHandled,
}, Children: []core.Node{form}}
```

## Lựa chọn

- `ui.Switch`: cài đặt có hiệu lực ngay.
- `ui.Checkbox`: đã chọn, chưa chọn hoặc hỗn hợp.
- `ui.RadioGroup` và `ui.Radio`: một trong vài lựa chọn.
- `ui.Select`: một trong nhiều lựa chọn, trong menu thả xuống hoặc sheet.
- `ui.NumberInput`: một số với `Min`, `Max`, `Step` và `Precision`.
- `ui.DatePicker`, `ui.TimeField`, `ui.ColorPicker`, `ui.TagInput` và `ui.OtpInput`.

```go
notifications := core.NewSignal(cx, true)
ui.Switch{Checked: notifications.Get, OnChange: notifications.Set, Label: "Notifications"}

size := core.NewSignal(cx, "m")
ui.Select[string]{
	Options:  []ui.Option[string]{{Value: "s", Label: "Small"}, {Value: "m", Label: "Medium"}, {Value: "l", Label: "Large"}},
	Value:    size.Get,
	OnChange: size.Set,
	Label:    "Size",
}
```

```go
gravity := core.NewSignal(cx, 9.81)
ui.NumberInput{Value: gravity.Get, OnChange: gravity.Set, Min: 0, Max: 100, Step: 0.1, Precision: 0.01, Label: "Gravity"}
```

## Dòng theo nhóm

`ui.FormSection` đặt các dòng lên một thẻ, có tiêu đề phía trên, chân phía dưới và đường phân cách giữa các dòng. `ui.FormRow` là một dòng: tiêu đề, chi tiết, icon hoặc điều khiển.

- `CardStyle` đổi thẻ; `DividerInset` chỉnh đường phân cách.
- `LeadingWidth`, `TileSize` và `MinHeight` định kích thước một dòng.
- Với lựa chọn đơn, bọc mục trong `base.RadioGroup` và cho các dòng `Role: core.RoleRadio`.

## Kiểm tra hợp lệ

Ứng dụng sở hữu quy tắc: giữ lỗi trong một signal, đặt nó trong `OnSubmit` hoặc `OnBlur`, và hiển thị bằng `core.Show`:

```go
address := core.NewSignal(cx, "")
err := core.NewSignal(cx, "")
colors := ui.ColorsOf(cx)
core.View{Style: core.Style{Gap: 4}, Children: []core.Node{
	ui.Input{
		Value:    address.Get,
		OnChange: func(v string) { address.Set(v); err.Set("") },
		Label:    "Email",
		OnSubmit: func(string) {
			if !strings.Contains(address.Get(), "@") {
				err.Set("Enter an email address.")
			}
		},
	},
	core.Show{
		When: func() bool { return err.Get() != "" },
		Then: func(*core.Scope) core.Node { return ui.Textf(err.Get, 12, ui.Regular, colors.Danger) },
	},
}}
```

`cx.AnimateLayout` tạo hoạt ảnh khi thông báo xuất hiện.
