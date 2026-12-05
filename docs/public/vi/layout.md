---
title: Bố cục
description: Flexbox, grid, kích thước và vị trí, cùng vùng an toàn và bàn phím.
group: Khái niệm cốt lõi
order: 21
---

## Hộp

Mỗi phần tử là một hộp trong flexbox, mặc định là cột, như trong React Native.

```go
core.View{
	Style: core.Style{Direction: core.Row, Gap: 12, Padding: core.All(16), AlignItems: core.AlignCenter},
	Children: []core.Node{
		core.Text{Content: "One"},
		core.Text{Content: "Two"},
	},
}
```

- `Direction`: `Column`, `Row` hoặc dạng `Reverse` của chúng; `Wrap` cho con xuống nhiều dòng.
- `JustifyContent` đặt con dọc theo trục, `AlignItems` theo chiều ngang trục, `AlignSelf` cho một con.
- `Gap` tách chúng ra. `Padding` và `Margin` nhận `core.All`, `core.Symmetric` hoặc `core.Edges`.

## Kích thước

`Width`, `Height` cùng `Min` và `Max` của chúng nhận `core.Pt` cho point hoặc `core.Pct` cho phần trăm của cha. `FlexGrow` lấy phần trống.

```go
core.View{Style: core.Style{Direction: core.Row, Gap: 16}, Children: []core.Node{
	core.View{Style: core.Style{Width: core.Pt(220)}},
	core.View{Style: core.Style{FlexGrow: 1}},
}}
```

- Không có kích thước, hộp lấy kích thước của nội dung.
- Hộp giãn ra thì cũng co lại được, scroll view và các hộp quanh nó cũng vậy, nên danh sách cuộn được dù nằm sâu đến đâu.
- Để văn bản trong một hàng xuống dòng, cho nó `FlexGrow: 1` hoặc `FlexShrink: core.Shrink(1)`.
- `AspectRatio` là rộng chia cao. `AutoMargin` đẩy hộp về một phía.
- Màn hình lấp đầy cửa sổ dùng `FlexGrow: 1`.

## Grid

`DisplayGrid` dùng CSS grid, với cú pháp track của CSS:

```go
core.View{Style: core.Style{
	Display: core.DisplayGrid,
	GridTemplateColumns: "repeat(3, 1fr)",
	GridAutoRows: "44px",
	Gap: 12,
}, Children: []core.Node{
	core.View{Style: core.Style{GridColumn: core.GridLines{Start: core.GridSpan(2)}}},
}}
```

`repeat(auto-fill, minmax(160px, 1fr))` tạo nhiều cột nhất có thể.

## Vị trí

`Absolute` đưa hộp ra khỏi luồng và đặt nó bằng `Top`, `Right`, `Bottom` và `Left` trong tổ tiên có vị trí gần nhất. `Fixed` đặt nó trong cửa sổ, bất kể cái gì cuộn; `Sticky` ghim nó trong scroll view gần nhất.

```go
core.View{Style: core.Style{Position: core.Absolute, Top: core.Pt(8), Right: core.Pt(8)}}
```

`ZIndex` xếp chồng các anh em. `Overflow` cắt các con. `DisplayNone` bỏ hộp khỏi bố cục.

## Vùng an toàn và bàn phím

`PaddingEnv` thêm vùng an toàn hoặc bàn phím vào một cạnh, để nội dung tránh tai thỏ và luôn nằm trên bàn phím khi nó di chuyển.

```go
core.View{Style: core.Style{
	Padding: core.All(16),
	PaddingEnv: core.EnvEdges{Top: core.EnvSafeArea, Bottom: core.EnvSafeArea},
}}
```

`core.EnvAll(core.EnvSafeArea)` phủ mọi cạnh. `cx.Env().SafeArea()` và `cx.Env().KeyboardHeight()` đọc giá trị trong mã.

Trên máy gập, `cx.Env().Geometry()` liệt kê các vùng mà nếp gập chia cửa sổ, và thiết bị đang mở bao nhiêu. Không gì tự thay đổi: ứng dụng tự chọn các khung của mình.

## Phải sang trái

`LayoutDirection` bố cục một cây con từ phải sang trái. Trái và phải trong padding, margin và vị trí nghĩa là đầu và cuối, nên chúng đổi chỗ; `PhysicalEdges` giữ cố định.

## Class Tailwind

`Class` nhận class Tailwind, với breakpoint theo cửa sổ:

```go
core.View{Class: "flex flex-col gap-3 p-4 md:flex-row md:gap-6 dark:bg-zinc-900 rtl:flex-row-reverse"}
```

`sm:` đến `2xl:` áp dụng từ 40 đến 96 rem chiều rộng. `dark:`, `rtl:`, `portrait:`, `ios:`, `android:`, `web:` và các biến thể khác theo môi trường. Class được hợp nhất bên dưới `Style`.
