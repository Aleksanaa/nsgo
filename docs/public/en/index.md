---
title: Introduction
description: What NSGo is, what it runs on and where to start.
order: 1
---

NSGo is a cross-platform native UI framework written in Go. You write an app once, in Go, and each platform draws it with its own views.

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

An app is a Go main package. Components return elements, such as views, text and `ui`'s controls. State lives in signals, and only what reads a signal updates when it changes. The same app can also be written in TSX with Tailwind classes, with [NSGo TSX](https://github.com/nsgo-dev/nsgo-tsx).

## Where it runs

| Platform | Draws with |
| --- | --- |
| iOS and App Clips | UIKit and Core Text |
| tvOS | UIKit, driven by the remote's focus |
| watchOS | SwiftUI and Core Graphics |
| Android | Android Views |
| macOS | AppKit and Core Text |
| Windows | Direct2D and DirectWrite |
| Linux | GTK 4, Pango and Cairo |
| Web | DOM elements, from WebAssembly |
| HarmonyOS, experimental | ArkUI |
| [Mini programs](building/mini-programs.md), experimental | WeChat's, QQ's, Alipay's and Douyin's views |
| [Mini games](building/mini-games.md), experimental | A canvas Go paints its views onto |

Every target builds on a Mac with Go; Apple's also need Xcode. The `nsgo` tool creates, runs, tests and packages apps. On mini programs, `nsgo build` automatically splits large WebAssembly modules across subpackages to stay within the 2 MB main-package limit.

For 2D and 3D games, [NSGo Game](https://nsgo.dev/game/) builds multi-platform games in Go for macOS, iOS, Windows, Linux, Android, the web, and WeChat and Douyin [mini games](building/mini-games.md).

A Go engine owns the app: its state, styles, layout and text. Each update makes one batch of changes, which a thin backend applies to the platform's views.

## Status

What is planned next is in the [roadmap](https://github.com/nsgo-dev/nsgo/blob/main/docs/roadmap.md). NSGo ports the design of [Native Shell](https://github.com/longbridge/nsh) to Go.

## Where to start

Read in this order; each step needs only the ones before it.

1. **[Setup](getting-started.md)**: install `nsgo`, create an app and run it.
2. **[A todo app](tutorials/todo.md)**: state, a list and a test, in about ten minutes. Then [a notes app](tutorials/notes.md) and [a list loaded from the network](tutorials/repos.md).
3. **Core concepts**: [components and state](components.md), [layout](layout.md) and [styles](styles.md) first, then the rest as you need them.
4. **[Components](ui.md)**: the controls of `ui`, with live demos. `base` holds the same controls without a look, for authors of components.
5. **[Running and debugging](debugging.md)** and **[testing](testing.md)**.
6. **Platform features**, such as [files](files.md), [networking](networking.md) and [notifications](notifications.md), when your app needs them.
7. **[Build and release](building/index.md)**: packages, signing, stores and the web.

Writing components for other people's apps is in [Writing components](authoring/index.md), and working on NSGo itself in [Contributing](contributing.md). The [live demo](https://nsgo.dev/gallery/) shows every component in your browser.

In code examples, `cx` is the `*core.Scope` a component receives, and a block is a fragment of a component unless its page says otherwise.
