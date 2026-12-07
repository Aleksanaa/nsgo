---
title: NSGo 0.3.0 发布
description: 全平台音频与画中画、摄像头与传感器、应用商店发布与多格式打包、终端渲染目标、MCP 与 DevTools 增强，以及组件与内存回收升级。
date: 2026-11-23
category: release
author: NSGo Team
authorUrl: https://github.com/nsgo-dev
version: v0.3.0
tags: [release, 音视频, 发布, 终端, mcp, 组件]
---

NSGo 0.3.0 是一次全面跃升版本，在音视频、硬件传感器、商店发布、终端渲染目标、Agent 自动化调试、内置组件及内存生命周期回收方面带来了大量新能力。

## 核心亮点

- **全平台音频与画中画**：`audio.Sound` 与 `audio.Player` 覆盖 Windows、Linux、Android 与 Web，支持独立播放控制、无缝循环、音频时钟调度和 `audio.NewOutput` 拉模式 PCM 输出；Windows 与 Linux 新增麦克风录音；macOS、tvOS、Android 与 Web 支持原生画中画（Picture in Picture）。
- **摄像头、传感器与设备发现**：`Scope.ScanCode` 覆盖 macOS、Windows、Linux 与 Android；桌面端新增 `Scope.TakePhoto`；Android 与 Windows 新增语音识别；支持移动端浏览器运动传感、网络状态、热压力、屏幕刷新率、折叠屏铰链与局域网 DNS-SD 服务发现。
- **一站式打包与商店发布**：`nsgo publish` 支持上传至 App Store Connect（TestFlight）与 Google Play 并执行上传前校验；构建产物新增 Flatpak、签名 MSIX、AppImage 更新、Homebrew Cask、winget 清单、macOS 通用包、Android 双 ABI 包、Play Asset Delivery 与 Background Assets。
- **Agent 自动化与调试**：`nsgo dev -automation` 与 `nsgo mcp` 覆盖 Linux、Web 与小程序，并支持应用注册自定义 MCP 工具；`nsgo dev` 新增 `-debug`（Delve）、`-profile`、`-preview`、`-android-host`，DevTools 浮层同步覆盖次级窗口、面板、嵌入视图与弹窗。
- **终端应用与终端组件**：支持将 NSGo 应用直接运行在 macOS、Windows 与 Linux 终端中；`base/terminal` 新增 Kitty 图像协议、OSC 52 剪贴板、鼠标协议、搜索，以及基于 `libghostty-vt` 的浏览器远程会话。
- **组件、视觉保真与内存回收**：新增 `ui/editor`、多语言 `EmojiPicker`、`base/dragdrop`、纵向滑块/进度条；新增 Android 12+ 背景模糊、Android 着色器、Material 3 顶栏与桌面小组件、Web 端 Liquid Glass 与全平台 RTL 镜像；关闭的窗口、视图、浮层、导航栈和着色器现均完整释放内存。

完整变更列表请参阅 [GitHub v0.3.0 Release](https://github.com/nsgo-dev/nsgo/releases/tag/v0.3.0)。
