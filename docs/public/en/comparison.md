---
title: Compared with other frameworks
description: Where NSGo fits beside NSH, MyGo and other UI frameworks, and what it gives up.
order: 2
---

NSGo makes three choices: apps are written in Go, each platform draws them with its own views, and one codebase covers phones, desktops and the web.

## At a glance

| Framework | Language | Draws with | Targets |
| --- | --- | --- | --- |
| NSGo | Go; TSX with NSGo TSX | Each platform's views | iOS, App Clips, tvOS, watchOS, Android, macOS, Windows, Linux, web; HarmonyOS, mini programs and mini games, experimentally |
| [NSH](https://nsh.dev) | Rust, TSX | Each platform's views | iOS, Android, macOS, Windows, Linux, web, GPUI apps, terminals; HarmonyOS and WeChat mini programs through community platforms |
| [MyGo](https://github.com/egoist/mygo) | Go, web pages | Its own GPU renderer, or the system webview | macOS, Windows, Linux, iOS, Android, web |
| [Fyne](https://fyne.io), [Gio](https://gioui.org) | Go | Their own renderer | Desktops, phones, web |
| [Wails](https://wails.io) | Go, web pages | The system webview | Desktops; experimental iOS, Android and web server builds in v3 |
| [Flutter](https://flutter.dev) | Dart | Its own renderer | Phones, desktops, web |
| [Compose Multiplatform](https://www.jetbrains.com/compose-multiplatform/) | Kotlin | Its own renderer; Android's Compose | Phones, desktops, web |
| [React Native](https://reactnative.dev) | JavaScript, TSX | Each platform's views | iOS, Android; others through community platforms |
| [.NET MAUI](https://dotnet.microsoft.com/apps/maui) | C# | Each platform's controls | iOS, Android, macOS, Windows |
| [Avalonia](https://avaloniaui.net) | C# | Its own renderer | Desktops, phones, web |
| [Qt](https://www.qt.io) | C++, QML | Its own renderer | Desktops, phones, web (WebAssembly), embedded devices |
| [Electron](https://www.electronjs.org), [Tauri](https://tauri.app) | Web pages; Rust for Tauri | A bundled Chromium; the system webview for Tauri | Desktops; phones for Tauri |

## Strengths

- **Native views.** Text, input, selection, scrolling, accessibility and menus are the platform's own.
- **Small and fast.** In the [benchmarks](https://nsgo.dev/benchmarks/), a counter app packs to about 8 MB on desktops and starts fastest.
- **Only Go.** No C, no cgo and no JavaScript engine.
- **Every platform from one Mac.** Go and Xcode build every target, with no Android SDK or Windows toolchain.
- **One command for every release file**: signed installers, store packages and [updates](building/publishing.md#updates) ([building](building/index.md)).
- **Embeddable** in existing iOS, Android, desktop and web apps ([embedding](embedding.md)).
- **A fast loop.** Saving rebuilds and restarts the app ([running and debugging](debugging.md)).
- **One set of tests** that act as users do, headless or on each platform ([testing](testing.md)).
- **Built in**: [localization](localization.md), [shaders in Go](canvas.md#shaders), and TSX through [NSGo TSX](https://github.com/nsgo-dev/nsgo-tsx).
- **2D and 3D games.** [NSGo Game](https://nsgo.dev/game/) builds multi-platform 2D and 3D games in Go for macOS, iOS, Windows, Linux, Android, the web, and WeChat and Douyin [mini games](building/mini-games.md).
- **Mini programs.** Build for WeChat, QQ, Alipay and Douyin, with automatic WebAssembly splitting across subpackages to stay within the 2 MB main-package limit ([mini programs](building/mini-programs.md)).

## Weaknesses

- **A small ecosystem** of components, examples and answers.
- **Platforms differ a little**, as native views do, so check your app on each.
- **TSX is interpreted**, slower than React Native's or Electron's engines.

## NSH

NSGo ports NSH's design ([status](index.md#status)).

- **Choose NSGo** for Go instead of Rust or TSX, building everything from a Mac, or what NSGo adds: Go shaders, icons, a terminal, windows, tray icons and the styled `ui`.
- **Choose NSH** for a more mature project, its GPUI backend or 32-bit Android.

## MyGo

Both are Go without cgo and cover desktops, phones and the web. MyGo draws its own UI on the GPU each frame or hosts web pages in the system webview; NSGo updates native platform views.

- **Choose MyGo** for apps that look identical everywhere on the GPU, or web-page views calling Go.
- **Choose NSGo** for native platform views with system text, input and accessibility, [mini programs](building/mini-programs.md) and [mini games](building/mini-games.md), or multi-platform 2D and 3D games with [NSGo Game](https://nsgo.dev/game/).

## Others

- **Fyne and Gio** (Go) draw everything themselves and do not look native.
- **Wails** (Go) shows a web page in the system webview on desktops, with experimental iOS, Android and web server builds in v3.
- **Flutter and Compose Multiplatform** draw every pixel: mature and identical everywhere, but not native.
- **React Native** also drives native views, with the largest ecosystem, centered on phones and JavaScript.
- **.NET MAUI** wraps native controls in C#, without Linux or the web. **Avalonia** draws itself.
- **Qt** is mature and reaches desktops, phones, the web (WebAssembly) and embedded devices, in C++ or QML.
- **Electron and Tauri** show web pages, at the cost of memory and a web feel.

## Choosing

Choose NSGo for a native app on phones, desktops and the web from one Go codebase, if an early project is fine. To ship soon on a stable API, pick a mature framework: Flutter or React Native for phones, Wails or Tauri for desktops.
