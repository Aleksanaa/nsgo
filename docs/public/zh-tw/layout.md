---
title: 版面配置
description: Flexbox、grid、尺寸和定位，以及安全區和鍵盤。
group: 核心概念
order: 21
---

## 盒子

每個元素都是 flexbox 中的一個盒子，預設縱向排列，與 React Native 相同。

```go
core.View{
	Style: core.Style{Direction: core.Row, Gap: 12, Padding: core.All(16), AlignItems: core.AlignCenter},
	Children: []core.Node{
		core.Text{Content: "一"},
		core.Text{Content: "二"},
	},
}
```

- `Direction`：`Column`、`Row` 或它們的 `Reverse` 形式；`Wrap` 讓子元素換行。
- `JustifyContent` 沿主軸排列子元素，`AlignItems` 沿交叉軸排列，`AlignSelf` 作用於單個子元素。
- `Gap` 設定間距。`Padding` 和 `Margin` 接受 `core.All`、`core.Symmetric` 或 `core.Edges`。

## 尺寸

`Width`、`Height` 及其 `Min`、`Max` 接受 `core.Pt`（點）或 `core.Pct`（父元素的百分比）。`FlexGrow` 佔用剩餘空間。

```go
core.View{Style: core.Style{Direction: core.Row, Gap: 16}, Children: []core.Node{
	core.View{Style: core.Style{Width: core.Pt(220)}},
	core.View{Style: core.Style{FlexGrow: 1}},
}}
```

- 不設尺寸時，盒子取內容的尺寸。
- 會伸展的盒子也會收縮，捲動檢視和包住它的盒子也是如此，所以清單放多深都能捲動。
- 要讓行內的文字換行，給它 `FlexGrow: 1` 或 `FlexShrink: core.Shrink(1)`。
- `AspectRatio` 是寬除以高。`AutoMargin` 把盒子推向一側。
- 填滿視窗的介面用 `FlexGrow: 1`。

## Grid

`DisplayGrid` 使用 CSS grid，軌道寫法與 CSS 相同：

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

`Absolute` 讓盒子脫離文件流，用 `Top`、`Right`、`Bottom` 和 `Left` 放在最近的定位祖先中。`Fixed` 放在視窗中，不隨捲動移動；`Sticky` 固定在最近的捲動檢視裡。

```go
core.View{Style: core.Style{Position: core.Absolute, Top: core.Pt(8), Right: core.Pt(8)}}
```

`ZIndex` 調整兄弟元素的層疊。`Overflow` 裁剪子元素。`DisplayNone` 把盒子從版面配置中隱藏。

## 安全區與鍵盤

`PaddingEnv` 在某一側加上安全區或鍵盤高度，讓內容避開劉海，並隨鍵盤動畫停在鍵盤上方。

```go
core.View{Style: core.Style{
	Padding: core.All(16),
	PaddingEnv: core.EnvEdges{Top: core.EnvSafeArea, Bottom: core.EnvSafeArea},
}}
```

`core.EnvAll(core.EnvSafeArea)` 覆蓋所有邊。`cx.Env().SafeArea()` 和 `cx.Env().KeyboardHeight()` 在程式碼中讀取這些值。

在摺疊屏上，`cx.Env().Geometry()` 列出摺痕把視窗分成的區域，以及裝置展開的程度。不會自動改變任何版面配置：由應用程式自己決定分欄。

## 從右到左

`LayoutDirection` 讓子樹從右到左版面配置。內邊距、外邊距和定位中的左右表示起止，會隨方向互換；`PhysicalEdges` 讓它們保持固定。

## Tailwind 類名

`Class` 接受 Tailwind 類名，斷點跟隨視窗寬度：

```go
core.View{Class: "flex flex-col gap-3 p-4 md:flex-row md:gap-6 dark:bg-zinc-900 rtl:flex-row-reverse"}
```

`sm:` 到 `2xl:` 在 40 到 96 rem 寬時生效。`dark:`、`rtl:`、`portrait:`、`ios:`、`android:`、`web:` 等跟隨環境。類名合併在 `Style` 之下。
