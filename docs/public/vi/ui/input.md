---
title: Input
description: Ô văn bản của nền tảng, với focus và bàn phím.
group: Thành phần
order: 43
---

`ui.Input` là ô văn bản của nền tảng. Với `Value` và `OnChange`, ứng dụng giữ văn bản của nó.

```go preview=input/basic
name := core.NewSignal(cx, "")
ui.Input{
	Value:       name.Get,
	OnChange:    name.Set,
	Placeholder: "Your name",
	TestID:      "name",
}
```

`OnSubmit` chạy khi nhấn Return. Đặt giá trị thành `""` để xóa ô:

```go preview=input/submit
draft := core.NewSignal(cx, "")
ui.Input{Value: draft.Get, OnChange: draft.Set, Placeholder: "New task",
	OnSubmit: func(string) { add(); draft.Set("") }}
```

Với `DefaultValue` thay cho `Value`, ô tự giữ văn bản của mình.

## Tùy chọn

- `Multiline` xuống dòng và giãn ra; `Masked` ẩn ký tự.
- `Readonly` cho chọn nhưng không cho sửa; `Disabled` vô hiệu hóa nó.
- `MaxLength` giới hạn độ dài.
- `KeyboardType`, `ReturnKeyType` và `AutoComplete` tinh chỉnh bàn phím điện thoại và tự điền.
- `InputSource` đổi bố cục bàn phím khi đang focus, như sang tiếng Anh cho ô mã.

```go
ui.Input{Masked: true, Value: password.Get, OnChange: password.Set,
	AutoComplete: core.AutoCompletePassword}
```

## Kiểu dáng

`Style` chỉ thay những gì nó đặt: chiều cao, phông chữ, màu. `ui.Field` là ô không có khung riêng, cho văn bản trông đơn giản nhưng sửa được:

```go
ui.Input{Placeholder: "Filter", Style: core.Style{Height: core.Pt(ui.SizeSmall.Height()), FontSize: 12}}
ui.Field{DefaultValue: "Untitled", Style: core.Style{FontSize: 24, FontWeight: ui.Bold,
	Background: core.Transparent, BorderWidth: core.Zero}}
```

## Focus và sự kiện

`Ref` đưa focus vào và ra khỏi ô. `OnFocus`, `OnBlur`, `OnKeyPress`, `OnPaste` và `OnSelectionChange` theo dõi thao tác của người dùng.

```go
email := &core.Ref{}
ui.Input{Ref: email, Placeholder: "you@example.com"}
email.Focus()
```

Giữ nội dung phía trên bàn phím điện thoại bằng `core.EnvKeyboard` ([Biểu mẫu](../forms.md#focus-và-bàn-phím)).

## Kiểm tra hợp lệ

Ứng dụng sở hữu quy tắc ([Biểu mẫu](../forms.md#kiểm-tra-hợp-lệ)):

```go preview=input/validation
err := core.NewSignal(cx, "")
core.View{Style: core.Style{Gap: 4}, Children: []core.Node{
	ui.Input{Value: email.Get, OnChange: email.Set, Label: "Email",
		OnSubmit: func(string) {
			if !strings.Contains(email.Get(), "@") {
				err.Set("Enter an email address.")
			} else {
				err.Set("")
			}
		}},
	ui.Textf(err.Get, 12, ui.Regular, colors.Danger),
}}
```

## Trợ năng

Cho ô không có nhãn hiển thị một `Label`: placeholder không phải là nhãn.
