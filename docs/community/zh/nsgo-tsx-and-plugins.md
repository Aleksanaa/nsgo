---
title: 扩展 NSGo：TSX 应用、原生数学公式与 Mermaid 图表
description: 介绍 NSGo 生态中的三个独立扩展模块：无 Node 的 nsgo-tsx、原生 TeX/Typst 数学排版 nsgo-formula，以及原生 Mermaid 绘图 nsgo-diagram。
date: 2026-12-05
category: article
author: NSGo Team
authorUrl: https://github.com/nsgo-dev
tags: [nsgo-tsx, nsgo-formula, nsgo-diagram, 插件, 生态]
---

为了让核心仓库 `nsgo` 保持精简与高速编译，多项重量级可选能力以独立 Go 模块形式维护在 `nsgo-dev` 组织下，应用按需导入、按需链接。

## NSGo TSX：无需 Node 的 TSX 原生应用与签名沙箱

[NSGo TSX](https://github.com/nsgo-dev/nsgo-tsx)（`github.com/nsgo-dev/nsgo-tsx`）让开发者可以用 TSX 与 Tailwind 类名编写 NSGo 应用，提前编译且完全不需要安装 Node，最终依然由各平台原生视图绘制。

- **覆盖绝大多数原生目标**：支持 iOS、tvOS、watchOS、Android、鸿蒙、macOS、Windows、Linux、终端与 Web（小程序目标保持纯 Go）。
- **签名沙箱包**：Go 宿主应用可校验并运行远程下载的签名 TSX 包，将其严格限制在声明的权限、内存与调用预算内。
- **独立模块工具链**：与 `nsgo` 一同通过 `go.mod` 的 `tool` 声明锁定版本。

## NSGo Formula：原生 TeX 与 Typst 数学公式排版

[NSGo Formula](https://github.com/nsgo-dev/nsgo-formula)（`github.com/nsgo-dev/nsgo-formula`）无需 WebView 或 MathJax，即可在 NSGo 应用中高质量渲染数学公式。

- **原生画布排版**：基于 [Untie](https://github.com/caelyreth/untie) 解析并排布 TeX 与 Typst 公式，使用内置的 New Computer Modern Math 字体（1.4 MB，仅导入时链接）直接在画布绘制。
- **字体融合与无障碍**：行内公式自动对齐正文基线并跟随字号与颜色，超宽行间公式在关系符与运算符处智能折行；支持中英文朗读无障碍输出，以及复制为 TeX 或 Presentation MathML。
- **流式输出友好**：通过 `Plugins: []textview.Plugin{formula.Plugin()}` 接入 `base/textview` / `ui.TextView`（也可单独使用 `formula.View`）；配合 `StreamingFunc`，在对话流式输出公式尚未闭合时只渲染已解析部分而不闪烁报错。

## NSGo Diagram：原生 Mermaid 图表渲染

[NSGo Diagram](https://github.com/nsgo-dev/nsgo-diagram)（`github.com/nsgo-dev/nsgo-diagram`）基于 [limu](https://github.com/firede/limu) 将 Mermaid 图表直接绘制到原生画布上，无需内嵌浏览器。

- **完整图表类型**：支持流程图、时序图、类图、状态图、ER 图、甘特图、饼图、思维导图与时间线等。
- **原生交互与主题跟随**：使用平台原生字体绘制，自动适配浅色/深色外观或通过 `ThemeFunc` 接入应用自定义调色板，支持节点点击跳转与悬停提示。
- **一行接入 `TextView`**：公式与图表插件可同时注入 Markdown 文本视图：

```go
textview.TextView{
	Markdown: source,
	Plugins:  []textview.Plugin{formula.Plugin(), diagram.Plugin()},
}
```

这两个插件已于 [NSGo 0.5.0](nsgo-0-5-0.md) 从核心库拆出，不需要数学或图表渲染的应用可彻底免去额外体积开销。
