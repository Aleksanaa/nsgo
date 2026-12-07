---
title: NSGo 0.5.0
description: WeChat and Douyin mini games, moejs TSX runtime, MCP test recording, desktop drag-out, and modularized formula and diagram packages.
date: 2026-12-04
category: release
author: NSGo Team
authorUrl: https://github.com/nsgo-dev
version: v0.5.0
tags: [release, mini-games, tsx, mcp, desktop]
---

NSGo 0.5.0 brings two new experimental targets for mini games, a faster JavaScript runtime for TSX apps, recorded `nsgo mcp` test generation, desktop drag-out and window upgrades, and leaner core packages.

## Highlights

- **WeChat and Douyin mini games**: New `minigame_wechat` and `minigame_douyin` targets render views onto the game canvas with group opacity, blending, tinted and rounded images, spread shadows, sound, shaders, networking, keyboard input, subpackages, and `nsgo publish miniprogram`.
- **moejs for TSX apps**: TSX applications now run on `moejs` instead of `goja` — running two to seven times faster with far fewer allocations, and enforcing `tsx.Limits.Memory` across objects, closures, and sized built-ins.
- **Record `nsgo mcp` sessions into `nsgotest`**: Agents driving a live app through `nsgo mcp` can record steps, turn `view:` references into stable selectors, and export a replayable headless `_test.go` test file.
- **Desktop integration**: Apps can drag files out to Finder, Explorer, and Linux file managers (`core.View.Desktop.DragFiles` and `OnDragFilesEnd`), copy files to the clipboard, blend desktop title bars with the app by default, and restore saved window frames without jumping.
- **Modularized plugins**: Formulas and Mermaid diagrams now live in standalone modules — [NSGo Formula](https://github.com/nsgo-dev/nsgo-formula) and [NSGo Diagram](https://github.com/nsgo-dev/nsgo-diagram) — integrated with `TextView` via `textview.Plugin`.

## Notable additions

- **Battery and camera APIs**: `Env.Battery` and `Scope.OnBatteryChange` expose charge and charging state across desktop, mobile, watchOS, and web; `core.CameraPreview`, `Env.Cameras`, and `Env.CanPreviewCamera` bring live camera previews to macOS.
- **Multi-stroke key sequences**: `core.Scope.OnKeySequence` and `OnKeySequenceWith` add ordered shortcut sequences with timeout expiry, cancellation, and conflict resolution across all backends.
- **Performance and scrolling**: macOS mouse wheel scrolling now steps 40 points per notch to match Safari and Chrome, Windows scroll views ease wheel notches smoothly, Apple text layout avoids reflection and reduces allocations, and the headless software GPU renderer runs across all CPU cores.

## Key breaking changes

- **Desktop title bar default**: Desktop windows blend their title bar with the app by default. To keep the system's opaque strip, call `desktop.SetTitleBar(cx, desktop.TitleBarSystem, 0)`.
- **`core.Style.FlexShrink`**: Now typed as `core.FlexShrink`. Growing boxes, `core.Scroll`, and `core.List` shrink by default; use `core.NoShrink` where a view must preserve its size.
- **`TextView` formula and diagram plugins**: Replace `RenderMath` / `RenderDiagram` with `Plugins: []textview.Plugin{formula.Plugin(), diagram.Plugin()}` after adding `github.com/nsgo-dev/nsgo-formula` and `github.com/nsgo-dev/nsgo-diagram`.
- **`core.SuggestOptions` triggers**: Pass triggers through `Triggers: []core.SuggestTrigger{{Text: "#", AllowSpaces: true}}`.

For the full list of changes, security fixes, and migration steps, see the [v0.5.0 release on GitHub](https://github.com/nsgo-dev/nsgo/releases/tag/v0.5.0) or get started with the [documentation](../../public/en/getting-started.md).
