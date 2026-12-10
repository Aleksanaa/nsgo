---
title: 与其他框架对比
description: NSGo 与 NSH、MyGo 等 UI 框架相比处在什么位置，又放弃了什么。
order: 2
---

NSGo 做了三个选择：用 Go 编写应用，每个平台用自己的视图绘制，一套代码覆盖手机、桌面和 Web。

## 一览

| 框架 | 语言 | 绘制方式 | 目标平台 |
| --- | --- | --- | --- |
| NSGo | Go；TSX 用 NSGo TSX | 各平台自己的视图 | iOS、轻 App、tvOS、watchOS、Android、macOS、Windows、Linux、Web；鸿蒙、小程序和小游戏（试验性） |
| [NSH](https://nsh.dev) | Rust、TSX | 各平台自己的视图 | iOS、Android、macOS、Windows、Linux、Web、GPUI 应用、终端；鸿蒙和微信小程序靠社区实现 |
| [MyGo](https://github.com/egoist/mygo) | Go、网页 | 自己的 GPU 渲染器，或系统 WebView | macOS、Windows、Linux、iOS、Android、Web |
| [Fyne](https://fyne.io)、[Gio](https://gioui.org) | Go | 自己的渲染器 | 桌面、手机、Web |
| [Wails](https://wails.io) | Go、网页 | 系统 WebView | 桌面；v3 试验性支持 iOS、Android 和 Web 服务端构建 |
| [Flutter](https://flutter.dev) | Dart | 自己的渲染器 | 手机、桌面、Web |
| [Compose Multiplatform](https://www.jetbrains.com/compose-multiplatform/) | Kotlin | 自己的渲染器；Android 上为 Compose | 手机、桌面、Web |
| [React Native](https://reactnative.dev) | JavaScript、TSX | 各平台自己的视图 | iOS、Android；其他平台靠社区实现 |
| [.NET MAUI](https://dotnet.microsoft.com/apps/maui) | C# | 各平台自己的控件 | iOS、Android、macOS、Windows |
| [Avalonia](https://avaloniaui.net) | C# | 自己的渲染器 | 桌面、手机、Web |
| [Qt](https://www.qt.io) | C++、QML | 自己的渲染器 | 桌面、手机、Web（WebAssembly）、嵌入式设备 |
| [Electron](https://www.electronjs.org)、[Tauri](https://tauri.app) | 网页；Tauri 另用 Rust | 内置的 Chromium；Tauri 用系统 WebView | 桌面；Tauri 也支持手机 |

## 优势

- **原生视图**：文本、输入、选择、滚动、无障碍和菜单都是平台自己的。
- **小而快**：在[性能测试](https://nsgo.dev/benchmarks/)中，计数器应用在桌面上打包约 8 MB，启动最快。
- **只有 Go**：没有 C、没有 cgo，也没有 JavaScript 引擎。
- **一台 Mac 构建所有平台**：Go 和 Xcode 就能构建每个目标，不需要 Android SDK 或 Windows 工具链。
- **一条命令生成所有发布文件**：签名的安装程序、商店包和[自动更新](building/publishing.md#自动更新)（[构建](building/index.md)）。
- **可嵌入**现有的 iOS、Android、桌面和 Web 应用（[嵌入](embedding.md)）。
- **迭代快**：保存即重新构建并重启应用（[运行与调试](debugging.md)）。
- **一套测试**像用户一样操作，可无窗口运行，也可在各平台运行（[测试](testing.md)）。
- **内置**[本地化](localization.md)、[用 Go 写着色器](canvas.md#着色器)，以及通过 [NSGo TSX](https://github.com/nsgo-dev/nsgo-tsx) 使用 TSX。
- **2D 与 3D 游戏**：通过 [NSGo Game](https://nsgo.dev/game/) 用 Go 开发跨平台 2D 和 3D 游戏，覆盖 macOS、iOS、Windows、Linux、Android、Web 以及微信和抖音[小游戏](building/mini-games.md)。
- **小程序**：支持微信、QQ、支付宝和抖音，自动将大型 WebAssembly 模块拆分到多个分包以符合 2 MB 主包限制（[小程序](building/mini-programs.md)）。

## 劣势

- **生态还小**：组件、示例和问答都不多。
- **各平台略有差异**，原生视图都是这样，所以要在每个平台上检查应用。
- **TSX 是解释执行的**，比 React Native 或 Electron 的引擎慢。

## NSH

NSGo 移植了 NSH 的设计（[现状](index.md#现状)）。

- **选 NSGo**：想用 Go 而不是 Rust 或 TSX，想在一台 Mac 上构建所有平台，或者需要 NSGo 新增的能力：Go 着色器、图标、终端、窗口、托盘图标和带样式的 `ui`。
- **选 NSH**：想要更成熟的项目、它的 GPUI 后端，或 32 位 Android。

## MyGo

两者都是不用 cgo 的 Go，并覆盖桌面、手机和 Web。MyGo 每帧在 GPU 上自己绘制界面，或在系统 WebView 中承载网页；NSGo 更新平台原生视图。

- **选 MyGo**：希望用 GPU 绘制出各处完全一致的界面，或者需要调用 Go 的网页视图。
- **选 NSGo**：需要平台原生视图以及系统的文本、输入和无障碍体验，需要[小程序](building/mini-programs.md)和[小游戏](building/mini-games.md)，或者想用 [NSGo Game](https://nsgo.dev/game/) 开发多平台 2D 和 3D 游戏。

## 其他框架

- **Fyne 和 Gio**（Go）自己绘制一切，看起来不像原生。
- **Wails**（Go）在桌面上用系统网页视图显示网页，v3 试验性支持 iOS、Android 和 Web 服务端构建。
- **Flutter 和 Compose Multiplatform** 自己绘制每个像素：成熟，各处一致，但不是原生。
- **React Native** 同样驱动原生视图，生态最大，以手机和 JavaScript 为中心。
- **.NET MAUI** 用 C# 封装原生控件，不支持 Linux 和 Web。**Avalonia** 自己绘制。
- **Qt** 成熟，覆盖桌面、手机、Web（WebAssembly）和嵌入式设备，使用 C++ 或 QML。
- **Electron 和 Tauri** 显示网页，代价是内存和网页的手感。

## 如何选择

想用一套 Go 代码在手机、桌面和 Web 上做原生应用，并且能接受早期项目，就选 NSGo。如果需要尽快在稳定的 API 上发布，选成熟的框架：手机用 Flutter 或 React Native，桌面用 Wails 或 Tauri。
