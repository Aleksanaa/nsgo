---
title: "NSGo Game: Pure-Go 2D & 3D Game Engine and Real-Time 3D Toolkit"
description: Build 2D and 3D games and headless 3D tools in pure Go on top of NSGo — with 141 modular packages, 27 starter templates, a visual scene editor, and YAML-first assets.
date: 2026-12-06
category: article
author: NSGo Team
authorUrl: https://github.com/nsgo-dev
tags: [nsgo-game, 2d, 3d, game-engine, golang]
---

[NSGo Game](https://github.com/nsgo-dev/nsgo-game) (`github.com/nsgo-dev/game`, website [nsgo.games](https://nsgo.games)) is a pure-Go 2D and 3D game engine and real-time 3D toolkit built directly on [NSGo](https://github.com/nsgo-dev/nsgo), with zero hand-written C or `cgo`.

## Drawn world, native UI

Instead of re-implementing text fields, input methods, menus, and accessibility inside a game canvas, NSGo Game splits rendering cleanly:

- Your game world renders at 60 fps or display refresh rate into a single NSGo view (`Canvas`, pixel buffer, shader, or GPU view).
- HUDs, pause menus, dialogues, lobbies, and settings remain ordinary native NSGo views with native typography, IME support, and accessibility.
- Every package imports independently using only NSGo's public API — unused subsystems are never linked into your binary.

One Go codebase targets **macOS, iOS, Windows, Linux, Android, and Web (WebAssembly)**.

## Modular architecture: 141 packages, 27 templates

2D and 3D share one foundation — fixed-step `game.Loop`, input action maps, sound mixer, asset loading, saves, and scene transitions — so 2D and 3D views mix cleanly in the same app. Across 141 documented packages (each marked `stable` or `experimental`), NSGo Game covers:

- **Core 2D & rendering**: `sprite`, `tilemap`, `lights2d`, `particles`, `postfx`, `skeletal`, `camera`, `cutscene`, `tween`.
- **3D & PBR**: `math3d`, `scene3d`, `render3d`, `gltf`, `ktx2`, `scenemodel`, `anim3d`, `world3d`, `voxel`, `physics3d`, `pathfind3d`, `vehicle3d`.
- **Gameplay & genre kits**: `platformer`, `dialogue`, `inventory`, `quest`, `loot`, `rpgdata`, `battle`, `cards`, `bullets`, `fighting`, `rts`, `rhythm`, `idle`, `vn`, `match3`, `farming`.
- **Multiplayer & online**: `online/netplay`, `online/gameserver`, `online/cloudsave`, `online/leaderboard/selfhost`, `online/steamworks`, `online/eos`, `online/lan`, `modding`, and `gameplugin`.

To start fast, scaffold any of **27 tested starter templates** — spanning `starter`, `platformer2d`, `rpg2d`, `roguelike2d`, `towerdefense2d`, `rts2d`, `survivors2d`, `metroidvania2d`, `coop2d`, `action3d`, `fps3d`, `racing3d`, `rhythm`, and `visualnovel`.

## Visual editor, YAML formats, and 3D beyond games

- **Visual 2D & 3D scene editor**: Run `go tool game editor` or install the standalone desktop editor for a live viewport, scene hierarchy, inspector, transform gizmos, asset browser, and Go plugin API.
- **Plain-text YAML everything**: Scenes, prefabs, materials, animations, data tables, bullet patterns, quests, and input maps are schema-validated YAML — easy to diff in Git and edit by hand or with AI coding agents.
- **Built for agents**: Ships `llms.txt` / `llms-full.txt`, JSON Schemas, runtime scene inspection via `game/mcp`, deterministic `statedump` diffs, and an installable skill (`bunx skills add nsgo-dev/game`).
- **Headless 3D beyond games**: Describe scenes with primitives, glTF models, and CSG solids, animate them on seekable cutscene timelines, and render frames on the GPU or headless on CPU — the same foundation powers [Kiln](https://github.com/nsgo-dev/kiln-app).

## Quick start

Requires Go 1.27+ and NSGo `v0.4.0+`:

```sh
# Scaffold a new project (pass -template <name> to pick from 27 templates)
go run github.com/nsgo-dev/game/cmd/game@latest new mygame

cd mygame
go tool nsgo dev              # native desktop with hot reload
go tool nsgo dev -target web  # run in the browser via WebAssembly
```

Explore the interactive package catalog, playground, and 9-chapter *Star Catcher* tutorial at [nsgo.games](https://nsgo.games) or visit [github.com/nsgo-dev/nsgo-game](https://github.com/nsgo-dev/nsgo-game).
