---
title: 文字
description: 用 span、字型、選擇和文件顯示文字。
group: 核心概念
order: 23
---

## 一段文字

`core.Text` 是一個段落，由平台的文字引擎排版，在盒子內自動換行。

```go
core.Text{Content: "Hello from NSGo", Style: core.Style{
	FontSize:   15,
	LineHeight: 22,
	FontWeight: core.FontWeightSemibold,
}}
```

- `Content` 是固定內容；`ContentFunc` 跟隨 訊號。
- `MaxLines` 限制行數，`EllipsizeMode` 決定省略號的位置。
- `AdjustsFontSizeToFit` 縮小文字以放得下，最小到 `MinimumFontScale`。
- 文字像 CSS 一樣繼承外層檢視的 `FontSize`、`Color`、`LineHeight` 等文字欄位。

## Span 與連結

`Spans` 用多段內容組成一段文字，每段有自己的樣式。帶 `OnPress` 的 span 就是連結。

```go
core.Text{Style: core.Style{FontSize: 15}, Spans: []core.Span{
	{Content: "繼續即表示你同意"},
	{Content: "服務條款", Style: core.Style{TextDecoration: core.TextDecorationUnderline}, OnPress: openTerms},
	{Content: "和"},
	{Content: "隱私政策", Style: core.Style{TextDecoration: core.TextDecorationUnderline}, OnPress: openPrivacy},
	{Content: "。"},
}}
```

- `SpansFunc` 隨 訊號 重建 span，只更新變化的部分。
- span 的 `Background` 和 `CornerRadius` 在文字後面畫一個框。
- `Attachment` 把一個檢視（比如圖示）放進行內：

```go
core.Text{Style: core.Style{FontSize: 17, LineHeight: 24}, Spans: []core.Span{
	{Content: "用 "},
	{Attachment: core.Icon{SVG: lucide.Search, Style: core.Style{FontSize: 17}}},
	{Content: " 搜尋 NSGo"},
}}
```

## 字型

`FontFamily` 接受字型族名或 CSS 風格的清單，後面的字型補上前面缺少的字元。`core.FontMonospace` 是系統的等寬字型。`FontAxes` 和 `FontFeatures` 設定可變字型軸和 OpenType 特性。

把字型放在 `resources/` 下並在啟動時註冊，或之後註冊位元組：

```go
func main() { nsgo.Run(Root, nsgo.Fonts("fonts/Inter-Regular.ttf", "fonts/Inter-Bold.ttf")) }

cx.RegisterFont(data) // 一個 TrueType 或 OpenType 字型
```

`Language` 設定文字的語言，用於選擇地區字形，比如日文漢字：

```go
core.Text{Spans: []core.Span{
	{Content: "日本語: "},
	{Content: "直 骨 角", Style: core.Style{Language: "ja"}},
}}
```

文字跟隨使用者的文字大小，除非設定了 `NoFontScaling`；`MaxFontSizeMultiplier` 限制放大倍數。

## 選擇

`SelectableOn` 讓使用者選擇和複製一段文字。設定了 `Selectable` 的 `View` 會讓其中的文字像網頁一樣一起選擇。`OnTextSelection` 以純文字、Markdown 和 HTML 報告選區。

`cx.MeasureText` 測量一段文字在某個字型下的尺寸。

## 文件

`base/textview` 顯示 Markdown 或 HTML：標題、清單、表格、程式碼、圖片、公式和連結。

```go
textview.TextView{
	Markdown: "## NSGo\n\n用 **Go** 寫的原生檢視。",
	Styles:   ui.TextViewStyles(cx),
	OnLinkPress: func(e textview.LinkPressEvent) {
		if strings.HasPrefix(e.URL, "#") {
			return
		}
		cx.OpenURL(e.URL, nil)
	},
}
```

- **公式和圖表**：把 [NSGo Rich](https://github.com/nsgo-dev/nsgo-rich)（同時啟用兩者用 `rich.Plugins()`，或按需單獨匯入 `nsgo-rich/formula` / `nsgo-rich/diagram` 以隔離連結體積）加入 `Plugins`，即可繪製 TeX 和 Mermaid。任何 `textview.Plugin` 都可以繪製一種程式碼語言。
- **流式內容**：`Options.Streaming` 顯示分段到達的文件（比如聊天回覆），不會閃現寫了一半的 Markdown。`FadeIn` 讓新字元淡入。
- **搜尋**：`textview.Search` 在多個檢視中查詢並高亮文字：

```go
search := textview.NewSearch(cx)
textview.ProvideSearch(cx, search)
search.SetQuery("readme")
search.Open()
```

## 富文字編輯

`ui/richeditor.View` 以主題外觀編輯富文字；`base/richeditor` 是無樣式形式。在手機上，長按選擇文字，系統編輯選單提供複製、剪下和貼上。

自定義文字控制項可以用 `Ref.OpenEditMenu` 在聚焦的 `core.Input` 上開啟系統編輯選單。
