---
title: 文本
description: 段落、span、链接、字体和文档。
group: 组件
order: 42
---

`ui.Text` 和 `ui.Textf` 用字符串或函数生成一行 `ui` 字体的文字。

```go preview=text/basic
ui.Text("设置", 20, ui.Bold, colors.Text)
ui.Textf(func() string { return fmt.Sprintf("%d 个文件", n.Get()) }, 13, ui.Regular, colors.Muted)
```

它们返回 `core.Text`，同样接受 `Style` 和 `Spans`：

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

## Span 与链接

`Spans` 在一个段落中混合多种样式。带 `OnPress` 的 span 就是链接。

```go preview=text/spans
core.Text{Style: core.Style{FontSize: 15}, Spans: []core.Span{
	{Content: "开始前请阅读"},
	{Content: "指南", Style: core.Style{TextDecoration: core.TextDecorationUnderline}, OnPress: openGuide},
	{Content: "。"},
}}
```

## 字体

```go
core.Text{Content: "fn main() {}", Style: core.Style{FontFamily: core.FontMonospace, FontSize: 13}}
```

用 `nsgo.Fonts` 注册自己的字体（[文本](../text.md#字体)）。

## 文档

`textview.TextView` 显示 Markdown 或 HTML：

```go preview=text/document height=240
textview.TextView{Markdown: "## 笔记\n\n一份 **原生** 文档。", Styles: ui.TextViewStyles(cx),
	OnLinkPress: func(e textview.LinkPressEvent) { open(e.URL) }}
```

选择、搜索、流式内容等见[文本](../text.md)。
