---
title: NSGo 0.4.0 发布
description: 新增组件拷贝工具链（nsgo add / diff / remove）、watchOS 表冠与 App Store 打包、macOS QuickLook 扩展、鸿蒙原生标签栏，以及可变字体与 3D GPU 纹理。
date: 2026-11-28
category: release
author: NSGo Team
authorUrl: https://github.com/nsgo-dev
version: v0.4.0
tags: [release, cli, watchos, macos, 鸿蒙, gpu]
---

NSGo 0.4.0 引入了源码级组件拷贝与更新工具链（`nsgo add` / `nsgo diff` / `nsgo remove`），补齐了 watchOS、macOS 与鸿蒙多项原生能力，并扩展了排版与 GPU 绘制能力。

## 核心亮点

- **组件拷贝与注册表**：通过 `nsgo add`、`nsgo diff` 与 `nsgo remove` 将内置索引（`nsgo add -list`）或团队自定义注册表中的组件拷贝进应用并追踪上游更新，自动重写导入路径、生成多语言目录、校验许可证并记录至 `nsgo-copy.yaml` 与 `THIRD_PARTY_NOTICES.txt`。
- **watchOS 数码表冠与 App Store 打包**：`nsgo build -target watchos` 支持打包独立手表 App Store `.ipa`；支持将数码表冠旋转路由至自定义平移与增减视图，同时保留原生 `ScrollView` 滚动、吸顶标题和语音播报。
- **macOS QuickLook 预览与缩略图**：支持通过 `nsgo.yaml` 的 `quicklook` 与 `nsgo.RunQuickLook` 为文档提供 QuickLook 预览与 Finder 缩略图扩展。
- **鸿蒙能力增强**：新增原生标签栏支持，并在 WebView 中保持 Cookie 与配置状态。
- **字体与 GPU 渲染**：支持可变字体与 OpenType 特性、画布着色器、按分辨率缩放画布以及 3D GPU 纹理。

## 主要破坏性变更

- **严格校验 `nsgo.yaml` 字段**：不再忽略未知配置键，运行 `nsgo check` 即可定位拼写错误或多余配置。
- **`nsgo game` 拆分为独立工具**：不再内置 `nsgo game` 且移除 `NSGO_GAME_VERSION`，改为通过 `go get -tool github.com/nsgo-dev/game/packages/game/cmd/game@v0.1.0` 声明模块工具，或在 `PATH` 中安装 `nsgo-game`。
- **`nsgo test` 遵循 Go 包路径模式**：非应用目录默认仅测试当前包，递归测试子目录请显式传入 `./dir/...`。
- **`base/toast` 的 `Manager.Visible` 移除上限参数**：改为在管理器上统一设置 `Manager.Limit`，调用 `Visible()` 即可。

完整变更与迁移说明请参阅 [GitHub v0.4.0 Release](https://github.com/nsgo-dev/nsgo/releases/tag/v0.4.0)。
