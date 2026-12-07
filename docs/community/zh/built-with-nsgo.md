---
title: 基于 NSGo 构建：桌面、移动与 3D 原生应用巡礼
description: 盘点 nsgo-dev 开源生态中基于 NSGo 与 NSGo Game 打造的真实应用与游戏：Hando、Reel、Kiln、Pet、NSGo Umapp、AGY Monitor、星环学院与 Ember Vigil。
date: 2026-12-02
category: article
author: NSGo Team
authorUrl: https://github.com/nsgo-dev
tags: [案例, 应用, 桌面端, 移动端, 游戏]
---

了解一个 UI 框架在真实产品中的表现，最直接的方式是看它已经写出了什么。在 `nsgo-dev` 开源组织下，多个实际应用正在持续验证 NSGo 的多窗口、状态栏面板、移动端、音视频与 3D 渲染能力。

## 跨平台与桌面原生工具

### Hando —— 兼容 LocalSend 协议的原生局域网传输工具

[Hando](https://github.com/nsgo-dev/nsgo-hando) 是一款运行在 **macOS、Windows、Linux、iOS 与 Android** 上的局域网文件、文件夹与消息互传应用，无需账号和中心服务器，遵循 LocalSend 协议，可直接与官方 LocalSend 客户端互通。

### Reel —— 轻量级菜单栏录屏与剪辑工具

[Reel](https://github.com/nsgo-dev/reel-app)（[reel.nsgo.dev](https://reel.nsgo.dev)）定位于系统自带截屏条与 OBS 之间，专注快速录制高质量演示视频：

- 常驻菜单栏，一键选取区域、窗口或全屏，以 30/60 fps 录制 H.264/HEVC MP4。
- 录制时提供极简悬浮控制条，结束后弹出裁剪与导出面板，支持**点击自动缩放**、可编辑缩放轨道（`1.25×` / `1.5×` / `2×`）以及 MP4 与 GIF 导出。
- 内置 16 种界面语言，macOS 率先可用，Windows 与 Linux 移植持续推进中。

### NSGo Umapp、Pet 与 AGY Monitor

- **[NSGo Umapp](https://github.com/nsgo-dev/nsgo-umapp)**：面向 Umami 统计服务的 macOS 菜单栏与 iPhone 原生客户端，实时查看在线访客、访问趋势、热门页面、来源与地区分布。
- **[Pet](https://github.com/nsgo-dev/pet-app)**：基于透明无边框窗口打造的 macOS / Linux 桌面宠物应用及其可嵌入宠物引擎。
- **[AGY Monitor](https://github.com/nsgo-dev/agy-monitor)**：零 cgo 的本地 Antigravity 会话遥测监控与系统托盘 HUD。

## 基于 NSGo Game 的 3D 工具与游戏

### Kiln —— 面向 Agent 的无头 3D 建模与渲染工具

[Kiln](https://github.com/nsgo-dev/kiln-app) 展示了 [NSGo Game](nsgo-game.md) 在非游戏场景中的能力：Agent 用 YAML 编写 3D 场景与过场动画时间轴，Kiln 完全在 CPU 上无窗口、无 GPU 完成校验与出图：

- `kiln check`：逐帧解算姿态，自动检测悬空部件、单位错误、越界 IK 目标与未闭合循环，并定位到具体文件、行号与修复建议。
- `kiln inspect`、`kiln render`、`kiln frames` 与 `kiln schema`：输出结构化 JSON、静帧、缩略图总览、像素哈希清单以及 GIF / MP4，让 Agent 形成「渲染—检查—修正」闭环。

### 可玩的纯 Go 游戏

- **[星环学院（Orbit Academy）](https://github.com/nsgo-dev/orbit-academy-game)**：俯视角二次元环绕武器竞技场生存游戏，支持直接在浏览器中游玩。
- **[Ember Vigil](https://github.com/nsgo-dev/game-ember-vigil)**：12 分钟快节奏 2D 幸存者类游戏，在灰烬森林中守护最后的余烬直至黎明。

## 分享你的作品

如果你也用 NSGo 构建了开源应用、库或游戏，欢迎提交到 [Awesome NSGo](https://awesomensgo.dev/)，或在 [`docs/community/`](https://github.com/nsgo-dev/nsgo/tree/main/docs/community) 提 PR 分享技术文章。
