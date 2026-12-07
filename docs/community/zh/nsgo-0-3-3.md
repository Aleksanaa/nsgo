---
title: NSGo 0.3.3 发布
description: 支持桌面端 HDR 输出与零拷贝 GPU 纹理导入、纯 Go Windows 安装包、CLI 扩展机制、14 语言官网与文档，以及 Android 远程终端。
date: 2026-11-25
category: release
author: NSGo Team
authorUrl: https://github.com/nsgo-dev
version: v0.3.3
tags: [release, hdr, gpu, windows, cli, 多语言]
---

NSGo 0.3.3 是继 `v0.3.0` 之后的首个正式发布版本，汇总了未正式发布的 `v0.3.1`、`v0.3.2` 标签中的全部变更；自此发布流程改为所有测试全部通过后才创建版本标签。

## 核心亮点

- **HDR 显示与零拷贝 GPU 纹理**：`core.DisplayInfo` 新增 HDR 能力与亮度信息，并在 macOS、Windows 与 Linux 上支持 HDR 交换链输出；`Device.ImportTexture` 支持在 Windows（D3D11 共享纹理）和 Linux（DMA-BUF）上零拷贝采样硬件解码帧。
- **纯 Go 构建 Windows 安装程序**：`nsgo build` 使用纯 Go 与原生 Windows 对话框直接生成安装与签名卸载程序，不再依赖 NSIS（`makensis`），且支持原位升级旧版安装。
- **CLI 扩展与版本委派**：支持将 `nsgo <cmd>` 自动解析为模块内的 `go tool` 或 `PATH` 中的 `nsgo-<cmd>`；全局 `nsgo` 自动委派到项目锁定的 `go tool nsgo` 版本，并新增 `nsgo version`。
- **官网与公开文档扩展至 14 种语言**：在英文和简体中文之外，新增繁体中文、日、韩、西、法、德、葡、俄、意、越、印尼、土耳其语，覆盖首页、导航、性能页、文档与分享卡片。
- **跨平台服务补齐**：新增 Linux 背景模糊滤镜、Linux（GeoClue 2）与 Windows（WinRT）定位、`core.PermissionLocalNetwork` 局域网权限、`desktop.UserDir` 用户目录、iOS App Group 分享收件箱、Android arm64 远程终端（Ghostty），以及鸿蒙显示刷新率、物理键位、方向与 WebView 脚本注入。

## 工具链与运行时改进

- **按需链接后端能力**：各平台仅在应用实际使用时才链接着色器、画布、视频、WebView 与原生控件代码，减小产物体积。
- **测试与渲染完善**：新增 `nsgo test -json`、`targets` 包、`nsgotest.App.FrameAt` 与按键盘布局映射的物理键位测试，并在软件 GPU 上补齐全部 WGSL 数学内置函数。
- **布局与裁剪一致性**：全平台 `Overflow: Hidden` 统一按 CSS 规则裁剪至边框内侧内边距盒，并新增 `core.Zero` 用于显式清除继承边距或圆角。

完整变更列表请参阅 [GitHub v0.3.3 Release](https://github.com/nsgo-dev/nsgo/releases/tag/v0.3.3)。
