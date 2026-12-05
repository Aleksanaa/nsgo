---
title: 텍스트
description: 문단, 스팬, 링크, 글꼴, 문서.
group: 컴포넌트
order: 42
---

`ui.Text`와 `ui.Textf`는 문자열이나 함수로 `ui` 서체의 텍스트 한 줄을 만듭니다.

```go preview=text/basic
ui.Text("Settings", 20, ui.Bold, colors.Text)
ui.Textf(func() string { return fmt.Sprintf("%d files", n.Get()) }, 13, ui.Regular, colors.Muted)
```

둘 다 `core.Text`를 반환하므로 `Style`과 `Spans`도 씁니다.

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

## 스팬과 링크

`Spans`는 한 문단에서 스타일을 섞습니다. `OnPress`가 있는 스팬은 링크입니다.

```go preview=text/spans
core.Text{Style: core.Style{FontSize: 15}, Spans: []core.Span{
	{Content: "Read the "},
	{Content: "guide", Style: core.Style{TextDecoration: core.TextDecorationUnderline}, OnPress: openGuide},
	{Content: " before you start."},
}}
```

## 글꼴

```go
core.Text{Content: "fn main() {}", Style: core.Style{FontFamily: core.FontMonospace, FontSize: 13}}
```

자신의 글꼴은 `nsgo.Fonts`로 등록합니다([텍스트](../text.md#글꼴)).

## 문서

`textview.TextView`는 Markdown이나 HTML을 보여 줍니다.

```go preview=text/document height=240
textview.TextView{Markdown: "## Notes\n\nA **native** document.", Styles: ui.TextViewStyles(cx),
	OnLinkPress: func(e textview.LinkPressEvent) { open(e.URL) }}
```

선택, 검색, 스트리밍 등은 [텍스트](../text.md)를 보세요.
