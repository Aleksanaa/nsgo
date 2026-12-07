---
title: NSGo 0.1.0 发布
description: NSGo 首个正式发布版本：使用 Go 编写跨平台原生 UI，覆盖移动端、桌面端、电视、手表、Web 与小程序。
date: 2026-11-16
category: release
author: NSGo Team
authorUrl: https://github.com/nsgo-dev
version: v0.1.0
tags: [release, 公告, 跨平台]
---

NSGo 0.1.0 是 NSGo 的首个发布版本。借鉴 NSH 的架构设计，你可以用 Go 或 TSX 编写一次应用，在手机、平板、电视、手表、桌面与 Web 上以各平台自己的原生视图运行。

## 0.1.0 核心能力

- **一台 Mac 构建全平台**：仅需 Go 与 Xcode，即可构建 macOS、iOS（含 App Clips）、tvOS、watchOS、Windows、Linux、Android 与 Web，并实验性支持微信、QQ、支付宝与抖音小程序。
- **真正的原生视图**：文本、输入法、滚动、菜单与无障碍均采用平台原生控件；像 Liquid Glass 这类平台特性也会在其余平台上保持一致表现。
- **细粒度响应式与布局**：信号系统仅更新读取变化的节点，配合 Flexbox / Grid 布局、类 CSS 样式、Tailwind 类名、主题与帧时钟动画。
- **丰富的内置组件**：`base` 提供无样式基础组件（从按钮到百万行 `DataTable`、图表、流程图、代码与富文本编辑器、终端），`ui` 在此之上提供统一视觉风格。
- **平台能力与桌面特性**：内建导航、通知、权限、文件选择器、分享、触觉反馈、小组件与实时活动，以及桌面多窗口、面板、菜单栏、托盘图标和全局快捷键。
- **TSX、多语言与嵌入集成**：支持保留状态的热更新与签名沙箱 TSX 包；内置 YAML 多语言目录、CLDR 复数与 RTL 布局；支持嵌入现有 iOS、Android、Go 桌面和 Web 应用。
- **`nsgo` 工具链与 `nsgotest`**：覆盖项目脚手架、热重载与 DevTools、无头与真机自动化测试，以及应用商店、Flathub 与直链安装包构建。

感谢所有参与和贡献首个版本的社区成员！完整致谢与说明请参阅 [GitHub v0.1.0 Release](https://github.com/nsgo-dev/nsgo/releases/tag/v0.1.0)，或从[快速开始文档](../../public/zh/getting-started.md)上手体验。
