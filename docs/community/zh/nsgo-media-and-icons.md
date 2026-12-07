---
title: NSGo 生态中的媒体播放、原生图标库与可拷贝组件
description: 介绍基于 FFmpeg 的播放器核心 nsgo-media、零 JS 原生图标库 nsgo-icons-kubai 与 nsgo-icons-flags，以及内置 nsgo add 组件注册表。
date: 2026-12-03
category: article
author: NSGo Team
authorUrl: https://github.com/nsgo-dev
tags: [nsgo-media, 图标, 组件, cli, 生态]
---

在核心 UI 基础控件之外，`nsgo-dev` 还维护了多组专注细分场景的纯 Go 库与源码级组件注册表，均直接接入 NSGo 的原生渲染管线。

## NSGo Media：基于 FFmpeg 的视频播放器核心

[NSGo Media](https://github.com/nsgo-dev/nsgo-media)（`github.com/nsgo-dev/nsgo-media`）为 **macOS、Windows、Linux 与 iOS** 上的 NSGo 应用提供可组合的视频播放核心。

- **解耦画面与控制栏**：负责 FFmpeg 解码、音画同步、进度跳转、字幕与硬件解码，并通过 `player.View` 直接绘制画面，所有播放按钮、进度条和皮肤样式完全交由应用自由构建。
- **简洁接入**：

```go
func Root(cx *core.Scope) core.Node {
	p := player.New(cx)
	p.Open("movie.mkv")
	return core.View{Children: []core.Node{
		player.View{Player: p},
		ui.Button{Text: "Play", OnPress: p.Play},
	}}
}
```

仓库内同时提供基于 `nsgo build` 打包的桌面参考播放器 **NSGo Player**。

## 零运行时 JS 的原生图标库

- **[NSGo Kubai Icons](https://github.com/nsgo-dev/nsgo-icons-kubai)**：收录 2,945 枚分层 [Kubai 图标](https://github.com/kubai087/kubai-icons)，支持跟随应用强调色着色、渐变、阴影与角标；悬停动效在编译期展开，运行时零 JavaScript，直接沿平台帧时钟流畅播放。
- **[NSGo Flag Icons](https://github.com/nsgo-dev/nsgo-icons-flags)**：收录 271 面来自 `flag-icons` 的国家与地区旗帜，提供 `4:3` 与 `1:1` 两种比例，在 NSGo 全平台原生绘制 SVG。

## 内置可拷贝复杂组件（`nsgo add`）

自 [NSGo 0.4.0](nsgo-0-4-0.md) 起，`nsgo` 内置了一套组件注册表（`cmd/nsgo/registry.yaml`），适合团队按业务深度定制的复杂界面模块：

| 组件名 | 基于模块 | 用途 |
| --- | --- | --- |
| `chat` | `ui/chat` | 对话列表、输入框、消息操作栏与页内查找 |
| `code-editor` | `base/editor` | `ui` 风格代码编辑器 |
| `commit-graph` | `base/commitgraph` | 带提交历史分支图的列表视图 |
| `diff-view` | `base/diff` | 支持行级批注的代码差异视图 |
| `file-picker` | `ui` | 带侧边栏与面包屑的弹窗文件选择器 |
| `flow-diagram` | `base/flow` | 可交互有向流程图与节点卡片 |
| `rich-editor` | `base/richeditor` | `ui` 风格富文本编辑器 |
| `terminal` | `base/terminal` | `ui` 风格终端模拟器视图 |

可直接将源码拷贝至项目目录，并随时对比上游变更或安全移除：

```sh
nsgo add -list
nsgo add code-editor
nsgo diff
nsgo remove code-editor
```

自定义注册表与许可证追踪说明请参阅[拷贝组件文档](../../public/zh/copying-components.md)。
