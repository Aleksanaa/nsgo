---
title: NSGo 0.2.0 发布
description: 新增鸿蒙预览目标、Apple StoreKit 2 应用内购买、透明与鼠标穿透桌面窗口、RGBA 原始像素图像源与 WebView Cookie 写入。
date: 2026-11-19
category: release
author: NSGo Team
authorUrl: https://github.com/nsgo-dev
version: v0.2.0
tags: [release, 鸿蒙, storekit, desktop, webview]
---

NSGo 0.2.0 引入了鸿蒙实验性目标、Apple 平台 StoreKit 2 应用内购买、适用于悬浮窗与桌面工具的高级窗口控制能力，以及多项渲染与交互细节优化。

## 核心亮点

- **鸿蒙预览目标**：支持通过 `nsgo build`、`nsgo run` 与 `nsgo test -target harmonyos` 构建和运行鸿蒙应用，由 ArkTS 宿主在 ArkWeb 中运行引擎并驱动原生 ArkUI 视图渲染。
- **Apple StoreKit 2 应用内购买**：在 `nsgo.yaml` 中启用 `apple.purchases` 后，可在 macOS、iOS 与 tvOS 上查询商品价格、发起购买并获取签名交易、监听外部更新、读取当前权益与恢复购买，同时覆盖 Go、TSX 与 `nsgotest`。
- **透明、悬浮与穿透桌面窗口**：支持无边框透明窗口（`WindowOptions.Transparent` / `NoShadow` / `SkipTaskbar`）、自适应内容尺寸的透明面板（`PanelOptions.Transparent` / `FitContent`）、鼠标事件穿透（`SetWindowPointerEvents`）、跨桌面空间显示（`SetWindowWorkspaces`）以及前台应用监听（`desktop.FrontmostApp`）。
- **实时像素图像与 WebView Cookie**：`ImageSource.Pixels` 支持在 Apple、Windows 与 Linux 上直接更新 `image.RGBA` 像素帧而无需重复编解码；`Scope.SetWebCookies` 支持向共享 WebView 存储写入包含 `HttpOnly` 在内的 Cookie，并新增 `WebView.PinchZoom` 与结构化 `WebError`。

## 其他改进与修复

- **Windows 拖拽缩放实时重绘**：窗口拖拽调整尺寸时逐帧重新布局绘制，不再拉伸旧帧。
- **渲染与组件细节**：Apple 平台外阴影与描边遵循 CSS 规则保留在 `Overflow: Hidden` 裁剪外；`Select` 与 `DatePicker` 输入区对齐 `Style` 尺寸；修复画布与着色器内联图像缓存复用问题；本地带透明通道视频在后端不支持时通过 `MediaErrorAlphaUnsupported` 明确回调。
- **聊天、终端与 CLI 优化**：新增 `chat.Composer.AutoFocus`、`chat.QuotaRow.Pace`、可配置 `ContentWidth`，修复 `base/terminal` 高速输出自动跟随，并统一 `nsgo check`、`build` 与 `test` 的目标平台写法。

完整变更列表请参阅 [GitHub v0.2.0 Release](https://github.com/nsgo-dev/nsgo/releases/tag/v0.2.0)。
