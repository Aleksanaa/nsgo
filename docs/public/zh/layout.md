---
title: 布局
description: Flexbox、grid、尺寸和定位，以及安全区和键盘。
group: 核心概念
order: 21
---

## 盒子

每个元素都是 flexbox 中的一个盒子，默认纵向排列，与 React Native 相同。

```go
core.View{
	Style: core.Style{Direction: core.Row, Gap: 12, Padding: core.All(16), AlignItems: core.AlignCenter},
	Children: []core.Node{
		core.Text{Content: "一"},
		core.Text{Content: "二"},
	},
}
```

- `Direction`：`Column`、`Row` 或它们的 `Reverse` 形式；`Wrap` 让子元素换行。
- `JustifyContent` 沿主轴排列子元素，`AlignItems` 沿交叉轴排列，`AlignSelf` 作用于单个子元素。
- `Gap` 设置间距。`Padding` 和 `Margin` 接受 `core.All`、`core.Symmetric` 或 `core.Edges`。

## 尺寸

`Width`、`Height` 及其 `Min`、`Max` 接受 `core.Pt`（点）或 `core.Pct`（父元素的百分比）。`FlexGrow` 占用剩余空间。

```go
core.View{Style: core.Style{Direction: core.Row, Gap: 16}, Children: []core.Node{
	core.View{Style: core.Style{Width: core.Pt(220)}},
	core.View{Style: core.Style{FlexGrow: 1}},
}}
```

- 不设尺寸时，盒子取内容的尺寸。
- 会伸展的盒子也会收缩，滚动视图和包住它的盒子也是如此，所以列表放多深都能滚动。
- 要让行内的文本换行，给它 `FlexGrow: 1` 或 `FlexShrink: core.Shrink(1)`。
- `AspectRatio` 是宽除以高。`AutoMargin` 把盒子推向一侧。
- 填满窗口的界面用 `FlexGrow: 1`。

## Grid

`DisplayGrid` 使用 CSS grid，轨道写法与 CSS 相同：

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

`repeat(auto-fill, minmax(160px, 1fr))` 能放多少列就放多少列。

## 定位

`Absolute` 让盒子脱离文档流，用 `Top`、`Right`、`Bottom` 和 `Left` 放在最近的定位祖先中。`Fixed` 放在窗口中，不随滚动移动；`Sticky` 固定在最近的滚动视图里。

```go
core.View{Style: core.Style{Position: core.Absolute, Top: core.Pt(8), Right: core.Pt(8)}}
```

`ZIndex` 调整兄弟元素的层叠。`Overflow` 裁剪子元素。`DisplayNone` 把盒子从布局中隐藏。

## 安全区与键盘

`PaddingEnv` 在某一侧加上安全区或键盘高度，让内容避开刘海，并随键盘动画停在键盘上方。

```go
core.View{Style: core.Style{
	Padding: core.All(16),
	PaddingEnv: core.EnvEdges{Top: core.EnvSafeArea, Bottom: core.EnvSafeArea},
}}
```

`core.EnvAll(core.EnvSafeArea)` 覆盖所有边。`cx.Env().SafeArea()` 和 `cx.Env().KeyboardHeight()` 在代码中读取这些值。

在折叠屏上，`cx.Env().Geometry()` 列出折痕把窗口分成的区域，以及设备展开的程度。不会自动改变任何布局：由应用自己决定分栏。

## 从右到左

`LayoutDirection` 让子树从右到左布局。内边距、外边距和定位中的左右表示起止，会随方向互换；`PhysicalEdges` 让它们保持固定。

## Tailwind 类名

`Class` 接受 Tailwind 类名，断点跟随窗口宽度：

```go
core.View{Class: "flex flex-col gap-3 p-4 md:flex-row md:gap-6 dark:bg-zinc-900 rtl:flex-row-reverse"}
```

`sm:` 到 `2xl:` 在 40 到 96 rem 宽时生效。`dark:`、`rtl:`、`portrait:`、`ios:`、`android:`、`web:` 等跟随环境。类名合并在 `Style` 之下。
