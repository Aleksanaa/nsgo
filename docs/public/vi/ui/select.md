---
title: Select
description: Một giá trị từ danh sách, trong menu thả xuống hoặc sheet.
group: Thành phần
order: 46
---

`ui.Select` chọn một giá trị từ danh sách, mở dạng sheet trong dạng cảm ứng của [`ui.SetAdapt`](../ui.md).

```go preview=select/basic height=280
size := core.NewSignal(cx, "m")
ui.Select[string]{
	Options: []ui.Option[string]{{Value: "s", Label: "Small"}, {Value: "m", Label: "Medium"}, {Value: "l", Label: "Large"}},
	Value:   size.Get,
	OnChange: size.Set,
	Label:   "Size",
}
```

## Tùy chọn và tìm kiếm

- Mỗi `ui.Option` có `Value` và `Label`, và tùy chọn `Group`, `Icon` hoặc `Disabled`.
- `OptionsFunc` theo signal.
- `Searchable` lọc khi gõ; `OnClear` thêm nút xóa.

```go preview=select/searchable height=400
ui.Select[string]{
	Options:  languages,
	Value:    language.Get,
	OnChange: language.Set,
	Searchable: true,
	SearchPlaceholder: "Search languages",
	OnClear:  func() { language.Set("") },
	Placeholder: "Choose a language",
}
```

## Kích thước

Select rộng 200 point trừ khi `Style` nói khác. Chiều cao và phông chữ theo `Style`, để nó thẳng hàng với nút nhỏ:

```go
ui.Select[string]{Options: sizes, Value: size.Get, OnChange: size.Set, Label: "Size",
	Style: core.Style{Height: core.Pt(ui.SizeSmall.Height()), FontSize: 12}}
```

## Bàn phím

Return, Space và phím mũi tên mở nó; gõ chữ nhảy tới một tùy chọn. Escape đóng nó mà không thay đổi.

Cần nút kích hoạt hoặc giao diện riêng? Dùng [`base.Select`](../authoring/base.md#select).
