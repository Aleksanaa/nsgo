---
title: List
description: Bao nhiêu dòng cũng được, chỉ dựng khi hiện ra, có chọn.
group: Thành phần
order: 48
---

`ui.List` hiển thị dòng trên scroll view native và chỉ dựng những dòng gần màn hình.

```go preview=list/basic height=280
ui.List{
	Count:         func() int { return len(items) },
	Key:           func(i int) any { return items[i].ID },
	EstimatedSize: 44,
	Row: func(cx *core.Scope, row core.ListRow) core.Node {
		item := items[row.Index()]
		return ui.Text(item.Title, 13, ui.Regular, colors.Text)
	},
}
```

## Dòng

`Count` cho biết số dòng, `Row` dựng một dòng, và `Key` cho mỗi dòng một danh tính. Dùng ID, không dùng chỉ số, khi dòng có thể di chuyển:

```go
ui.List{Count: count, Key: func(i int) any { return items[i].ID }, Row: func(cx *core.Scope, row core.ListRow) core.Node {
	return ui.Text(items[row.Index()].Title, 13, ui.Regular, colors.Text)
}}
```

Dòng có thể cao khác nhau; `EstimatedSize` là ước lượng cho các dòng chưa dựng.

`Header`, `Footer` và `Empty` thêm nội dung quanh các dòng; `Gap` và `Columns` bố cục chúng.

## Chọn

`ui.NewSelection(cx, multiple)` tạo vùng chọn. Phím mũi tên di chuyển nó, Shift mở rộng nó, và Return hoặc nhấp đúp gọi `OnActivate`.

```go preview=list/selection height=320
selected := ui.NewSelection(cx, true)
ui.List{
	Count: count, Key: func(i int) any { return items[i].ID },
	Selection: selected,
	OnActivate: func(i int) { open(items[i]) },
	RowLabel:   func(i int) string { return items[i].Title },
	Row: func(cx *core.Scope, row core.ListRow) core.Node { return rowContent(cx, items[row.Index()]) },
}
```

- `OnSelectionChange` chạy khi người dùng đổi vùng chọn, không phải khi ứng dụng đổi.
- `TapSelects` làm thao tác chạm sẽ chọn thay vì mở, trên điện thoại.
- `RowLabel` đặt tên dòng cho trình đọc màn hình và tìm nhanh khi gõ.

## Tải và cuộn

`OnLoadMore` chạy khi gần cuối. `Ref` cuộn bằng `ScrollToIndex` và `ScrollToEnd`. Xem thêm [Danh sách và cuộn](../lists.md).
