---
title: NSGo 0.5.0 发布
description: 新增微信与抖音小游戏目标、TSX 切换至 moejs 运行时、MCP 录制导出 nsgotest 测试、桌面文件拖出，以及公式与图表模块化拆分。
date: 2026-12-04
category: release
author: NSGo Team
authorUrl: https://github.com/nsgo-dev
version: v0.5.0
tags: [release, 小游戏, tsx, mcp, desktop]
---

NSGo 0.5.0 带来了微信与抖音小游戏两个实验性构建目标、更快的 TSX 运行时、`nsgo mcp` 测试录制与导出、更完善的桌面端窗口与文件交互，以及更精简的核心包结构。

## 核心亮点

- **微信与抖音小游戏目标**：新增 `minigame_wechat` 与 `minigame_douyin`，可将全部视图绘制到小游戏画布上，支持分组透明与混合、圆角与着色图片、扩散阴影、音频、着色器、网络、键盘、分包以及 `nsgo publish miniprogram` 发布流程。
- **TSX 运行时迁移至 moejs**：TSX 应用由 `goja` 切换为 `moejs`，执行速度提升 2 至 7 倍并大幅降低内存分配；`tsx.Limits.Memory` 现在能够覆盖对象、闭包与定长内置对象的内存上限控制。
- **将 `nsgo mcp` 操作录制为 `nsgotest` 测试**：Agent 通过 `nsgo mcp` 驱动运行中的应用时，可逐步记录操作并将 `view:` 引用转为稳定选择器，最终导出可通过 `go tool nsgo test` 无头回放的 `_test.go` 测试文件。
- **桌面端能力增强**：支持通过 `core.View.Desktop.DragFiles` 与 `OnDragFilesEnd` 向 Finder、资源管理器或 Linux 文件管理器拖出文件，支持剪贴板文件写入、默认与应用融合的桌面标题栏，以及无跳动恢复窗口尺寸位置。
- **公式与图表插件化拆分**：数学公式和 Mermaid 图表迁出为独立模块 [NSGo Formula](https://github.com/nsgo-dev/nsgo-formula) 与 [NSGo Diagram](https://github.com/nsgo-dev/nsgo-diagram)，通过 `textview.Plugin` 接入 `TextView`。

## 其他重要改进

- **电量与摄像头预览 API**：`Env.Battery` 与 `Scope.OnBatteryChange` 覆盖桌面、移动、watchOS 与 Web 的电量状态；macOS 新增 `core.CameraPreview`、`Env.Cameras` 与 `Env.CanPreviewCamera` 用于应用内实时摄像头画面预览。
- **多键序列快捷键**：`core.Scope.OnKeySequence` 与 `OnKeySequenceWith` 为全平台提供带超时、取消与冲突处理的有序多键快捷键支持。
- **滚动与渲染性能**：macOS 鼠标滚轮单格滚动调整为 40 点以对齐 Safari/Chrome，Windows 滚轮增加平滑缓动；Apple 平台文本排版移除反射并减少内存分配；无头软件 GPU 渲染器利用全部 CPU 核心，3D 光照场景渲染速度提升约 7 倍。

## 主要破坏性变更

- **桌面标题栏默认样式**：默认与内容区域融合；如需保留系统不透明标题栏，请调用 `desktop.SetTitleBar(cx, desktop.TitleBarSystem, 0)`。
- **`core.Style.FlexShrink` 类型变更**：改为 `core.FlexShrink`，可伸缩容器、`core.Scroll` 与 `core.List` 默认允许收缩；需禁止收缩处请改为 `core.NoShrink`。
- **`TextView` 公式与图表插件**：引入 `github.com/nsgo-dev/nsgo-formula` 与 `github.com/nsgo-dev/nsgo-diagram` 后，用 `Plugins: []textview.Plugin{formula.Plugin(), diagram.Plugin()}` 替代原有的 `RenderMath` / `RenderDiagram`。
- **`core.SuggestOptions` 触发器字段**：改为 `Triggers: []core.SuggestTrigger{{Text: "#", AllowSpaces: true}}`。

完整变更列表、安全修复与迁移说明请参阅 [GitHub v0.5.0 Release](https://github.com/nsgo-dev/nsgo/releases/tag/v0.5.0)，或查阅[快速开始文档](../../public/zh/getting-started.md)。
