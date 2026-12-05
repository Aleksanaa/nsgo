---
title: 文字
description: 段落、span、連結、字型和文件。
group: 元件
order: 42
---

`ui.Text` 和 `ui.Textf` 用字串或函式生成一行 `ui` 字型的文字。

```go preview=text/basic
ui.Text("設定", 20, ui.Bold, colors.Text)
ui.Textf(func() string { return fmt.Sprintf("%d 個檔案", n.Get()) }, 13, ui.Regular, colors.Muted)
```

它們返回 `core.Text`，同樣接受 `Style` 和 `Spans`：

```go
core.Text{ContentFunc: func() string {
	n := count.Get()
	if n == 1 {
		return "Pressed 1 time"
	}
	return fmt.Sprintf("Pressed %d times", n)
},
	MaxLines: 2, EllipsizeMode: core.EllipsizeTail, Style: core.Style{FontSize: 15}}
```

## Span 與連結

`Spans` 在一個段落中混合多種樣式。帶 `OnPress` 的 span 就是連結。

```go preview=text/spans
core.Text{Style: core.Style{FontSize: 15}, Spans: []core.Span{
	{Content: "開始前請閱讀"},
	{Content: "指南", Style: core.Style{TextDecoration: core.TextDecorationUnderline}, OnPress: openGuide},
	{Content: "。"},
}}
```

## 字型

```go
core.Text{Content: "fn main() {}", Style: core.Style{FontFamily: core.FontMonospace, FontSize: 13}}
```

用 `nsgo.Fonts` 註冊自己的字型（[文字](../text.md#字型)）。

## 文件

`textview.TextView` 顯示 Markdown 或 HTML：

```go preview=text/document height=240
textview.TextView{Markdown: "## 筆記\n\n一份 **原生** 文件。", Styles: ui.TextViewStyles(cx),
	OnLinkPress: func(e textview.LinkPressEvent) { open(e.URL) }}
```

選擇、搜尋、流式內容等見[文字](../text.md)。
