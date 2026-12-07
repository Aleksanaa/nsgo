---
title: NSGo 0.3.4 发布
description: 提供预编译 nsgo 二进制与一键安装脚本、支持 Go 模块模板初始化、新增主题化 ui/terminal、Web FPS 性能面板，以及 Android 触控与 GPU 修复。
date: 2026-11-26
category: release
author: NSGo Team
authorUrl: https://github.com/nsgo-dev
version: v0.3.4
tags: [release, cli, web, android, gpu]
---

NSGo 0.3.4 围绕开箱体验、开发者诊断工具与底层稳定性带来一系列改进：正式提供跨平台预编译 `nsgo` 二进制与安装脚本，新增主题化终端组件和 Web 性能面板，并修复了 Android 缩放手势及 GPU 渲染细节问题。

## 核心亮点

- **预编译二进制与一键安装**：每个版本均随附 macOS、Linux、Windows（`arm64` / `amd64`）预编译 `nsgo` 及 `checksums.txt`，macOS 与 Linux 支持通过 `curl -fsSL https://nsgo.dev/install.sh | sh` 安装并自动校验哈希。
- **`nsgo init` 模板与模块完善**：支持从任意 Go 模块选择命名模板（`nsgo init -template <module>[@version]#<name>` 与 `-list`），初始化后自动写全 `go.mod` 与 `go.sum`，可直接执行 `nsgo dev`。
- **主题化终端组件**：新增 `ui/terminal`（`View`），使 `base/terminal` 的右键菜单与触控快捷键栏自动跟随 `ui` 主题与明暗外观。
- **Web 性能诊断面板**：Web 构建支持 `--nsgo-fps` / `?nsgo-fps` 实时显示帧率、主线程耗时与批处理延迟。
- **桌面端命令行文件解析控制**：Windows 与 Linux 新增 `nsgo.LaunchFiles(parse)` 以自定义哪些参数按文件打开，且不再将 `--` 之后的参数当作文件。

## 重要修复

- **Android 缩放与嵌入视频**：修复放大滚动视图中双指捏合跳动和最小间距限制，阻止非命中区域拦截点击，并支持嵌入 Android 宿主在视图隐藏时保持视频播放与回调。
- **GPU 与 Metal 一致性**：关闭 GPU 资源时同步解除作用域清理与设备恢复列表引用避免增长；修复软件光栅化裁剪与共享边覆盖、Metal `vec3` 按 WGSL 对齐填充以及默认深度缓冲格式匹配。
- **TSX 与 Windows 单实例传递**：修复 `Limits.Call` 中断 Go 侧 Promise 续体时的 `ErrBudget` 报告，以及 Windows 二次启动提前写完管道时丢失文件与链接的问题。

完整变更列表请参阅 [GitHub v0.3.4 Release](https://github.com/nsgo-dev/nsgo/releases/tag/v0.3.4)。
