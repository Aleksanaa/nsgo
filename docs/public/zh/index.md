---
title: 简介
description: NSGo 是什么、运行在哪些平台上，以及从哪里开始。
order: 1
---

NSGo 是一个用 Go 编写的跨平台原生 UI 框架。用 Go 写一次应用，每个平台都用自己的视图来绘制它。

```go
func Root(cx *core.Scope) core.Node {
	count := core.NewSignal(cx, 0)
	return core.View{Style: core.Style{Padding: core.All(24), Gap: 12}, Children: []core.Node{
		core.Text{TestID: "presses", ContentFunc: func() string {
			n := count.Get()
			if n == 1 {
				return "Pressed 1 time"
			}
			return fmt.Sprintf("Pressed %d times", n)
		}},
		ui.Button{Text: "Press me", OnPress: func() { count.Update(func(n int) int { return n + 1 }) }},
	}}
}
```

应用是一个 Go main 包。组件返回元素，比如视图、文本和 `ui` 中的控件。状态存放在 signal 里，signal 变化时只有读取它的地方会更新。同一个应用也可以借助 [NSGo TSX](https://github.com/nsgo-dev/nsgo-tsx) 用 TSX 和 Tailwind 类名编写。

## 运行在哪里

| 平台 | 绘制方式 |
| --- | --- |
| iOS 与轻 App（App Clip） | UIKit 与 Core Text |
| tvOS | UIKit，由遥控器焦点驱动 |
| watchOS | SwiftUI 与 Core Graphics |
| Android | Android View |
| macOS | AppKit 与 Core Text |
| Windows | Direct2D 与 DirectWrite |
| Linux | GTK 4、Pango 与 Cairo |
| Web | 由 WebAssembly 驱动的 DOM 元素 |
| 鸿蒙，试验性 | ArkUI |
| [小程序](building/mini-programs.md)，试验性 | 微信、QQ、支付宝和抖音各自的视图 |
| [小游戏](building/mini-games.md)，试验性 | 由 Go 绘制视图的画布 |

每个目标都能在装有 Go 的 Mac 上构建，Apple 平台另需 Xcode。`nsgo` 工具负责创建、运行、测试和打包应用。针对小程序，`nsgo build` 会自动将大型 WebAssembly 模块拆分到多个分包，以符合 2 MB 的主包限制。

对于 2D 和 3D 游戏，[NSGo Game](https://nsgo.dev/game/) 支持用 Go 开发多平台游戏，覆盖 macOS、iOS、Windows、Linux、Android、Web 以及微信和抖音[小游戏](building/mini-games.md)。

Go 引擎掌管应用的状态、样式、布局和文本。每次更新产生一批变化，由一层很薄的后端应用到平台的视图上。

## 现状

接下来的计划记录在[路线图](https://github.com/nsgo-dev/nsgo/blob/main/docs/roadmap.md)中。NSGo 把 [Native Shell](https://github.com/longbridge/nsh) 的设计移植到了 Go。

## 从哪里开始

按这个顺序读，每一步只需要前面几步的知识。

1. **[环境准备](getting-started.md)**：安装 `nsgo`，创建并运行一个应用。
2. **[待办应用](tutorials/todo.md)**：状态、列表和测试，大约十分钟。之后是[笔记应用](tutorials/notes.md)和[从网络加载的列表](tutorials/repos.md)。
3. **核心概念**：先读[组件与状态](components.md)、[布局](layout.md)和[样式](styles.md)，其余的用到时再看。
4. **[组件](ui.md)**：`ui` 中的控件，附在线演示。`base` 是同一批控件的无外观形式，供组件作者使用。
5. **[运行与调试](debugging.md)** 和 **[测试](testing.md)**。
6. **平台功能**：应用需要时再看，比如[文件](files.md)、[网络](networking.md)和[通知](notifications.md)。
7. **[构建与发布](building/index.md)**：安装包、签名、应用商店和 Web。

为别人的应用编写组件见[编写组件](authoring/index.md)，参与 NSGo 本身的开发见[参与项目](contributing.md)。[在线体验](https://nsgo.dev/gallery/)可以在浏览器中查看全部组件。

代码示例中，`cx` 是组件收到的 `*core.Scope`；除非页面另有说明，代码块都是组件中的片段。
