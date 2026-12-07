---
title: NSGo Game：纯 Go 的 2D/3D 游戏引擎与实时 3D 工具箱
description: 基于 NSGo 的纯 Go 2D 与 3D 游戏引擎及实时 3D 工具箱：141 个模块化 Go 包、27 套可运行模板、可视化场景编辑器与全 YAML 文本资产。
date: 2026-12-06
category: article
author: NSGo Team
authorUrl: https://github.com/nsgo-dev
tags: [nsgo-game, 2d, 3d, 游戏引擎, golang]
---

[NSGo Game](https://github.com/nsgo-dev/nsgo-game)（模块路径 `github.com/nsgo-dev/game`，官网 [nsgo.games](https://nsgo.games)）是构建在 [NSGo](https://github.com/nsgo-dev/nsgo) 之上的纯 Go 2D/3D 游戏引擎与实时 3D 工具箱，全程零手写 C 与 `cgo`。

## 画布渲染世界，原生承载 UI

传统游戏引擎常在画布内重造文本排版、输入法和无障碍支持，NSGo Game 则将两者自然分工：

- 游戏画面在单个 NSGo 视图（`Canvas`、像素缓冲、着色器或 GPU 视图）中按 60 fps 或屏幕刷新率渲染。
- HUD、暂停菜单、对话框、大厅与设置页仍是标准原生 NSGo 视图，天然具备原生字体渲染、系统输入法与无障碍能力。
- 所有包仅依赖 NSGo 公开 API 且彼此独立，未导入的子系统不会链接进最终产物。

一套 Go 代码即可构建 **macOS、iOS、Windows、Linux、Android 与 Web（WebAssembly）** 六个目标平台。

## 141 个模块化包与 27 套开箱模板

2D 与 3D 共享同一套底层基础（固定步长 `game.Loop`、输入动作映射、混音器、资源加载、存档与场景切换），可在同一应用中自由混用。141 个公开包均标明 `stable` 或 `experimental` 稳定性等级，覆盖：

- **2D 核心与视效**：`sprite`、`tilemap`、`lights2d`、`particles`、`postfx`、`skeletal`、`camera`、`cutscene`、`tween`。
- **3D 与 PBR 渲染**：`math3d`、`scene3d`、`render3d`、`gltf`、`ktx2`、`scenemodel`、`anim3d`、`world3d`、`voxel`、`physics3d`、`pathfind3d`、`vehicle3d`。
- **玩法与品类套件**：`platformer`、`dialogue`、`inventory`、`quest`、`loot`、`rpgdata`、`battle`、`cards`、`bullets`、`fighting`、`rts`、`rhythm`、`idle`、`vn`、`match3`、`farming`。
- **联机与在线服务**：`online/netplay`、`online/gameserver`、`online/cloudsave`、`online/leaderboard/selfhost`、`online/steamworks`、`online/eos`、`online/lan`、`modding`、`gameplugin`。

内置 **27 套带测试的起步模板**，覆盖 `starter`、`platformer2d`、`rpg2d`、`roguelike2d`、`towerdefense2d`、`rts2d`、`survivors2d`、`metroidvania2d`、`coop2d`、`action3d`、`fps3d`、`racing3d`、`rhythm`、`visualnovel` 等主流品类。

## 可视化编辑器、YAML 资产与游戏之外的 3D

- **2D/3D 可视化场景编辑器**：执行 `go tool game editor` 或安装独立桌面编辑器，提供实时视口、场景层级、属性检查器、变换手柄、资源浏览器与 Go 插件 API。
- **全文本 YAML 资产**：场景、预制体、材质、动画、数值表、弹幕配置、任务与键位映射均采用带 Schema 校验的 YAML，便于 Git 代码审查与人机协作编辑。
- **面向 AI Coding Agent 设计**：内置 `llms.txt` / `llms-full.txt`、JSON Schema、运行时场景检查 `game/mcp`、确定性状态差异 `statedump`，以及可安装的 Agent Skill（`bunx skills add nsgo-dev/game`）。
- **无头 3D 渲染能力**：支持以文本描述基础几何体、glTF 模型与 CSG 实体并沿时间轴播放，在 GPU 或无窗口 CPU 环境下离线出图——这也正是 [Kiln](https://github.com/nsgo-dev/kiln-app) 的底层引擎。

## 快速上手

需要 Go 1.27+ 与 NSGo `v0.4.0+`：

```sh
# 创建新项目（通过 -template <name> 从 27 套模板中选择）
go run github.com/nsgo-dev/game/cmd/game@latest new mygame

cd mygame
go tool nsgo dev              # 桌面端原生运行并热重载
go tool nsgo dev -target web  # 通过 WebAssembly 在浏览器运行
```

更多包目录、在线 Playground 与 9 章 *Star Catcher* 实战教程见 [nsgo.games](https://nsgo.games) 或 [github.com/nsgo-dev/nsgo-game](https://github.com/nsgo-dev/nsgo-game)。
