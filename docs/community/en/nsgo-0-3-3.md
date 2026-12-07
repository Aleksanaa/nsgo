---
title: NSGo 0.3.3
description: HDR display output, zero-copy GPU texture import, pure-Go Windows installer, CLI extensions, 14-language website and docs, and Android remote terminal.
date: 2026-11-25
category: release
author: NSGo Team
authorUrl: https://github.com/nsgo-dev
version: v0.3.3
tags: [release, hdr, gpu, windows, cli, localization]
---

NSGo 0.3.3 is the first formal release after `v0.3.0` (including the changes from the unreleased `v0.3.1` and `v0.3.2` tags, after which the release pipeline was updated to run every test before tagging).

## Highlights

- **HDR displays & zero-copy GPU textures**: `core.DisplayInfo` now reports display HDR headroom and luminance with HDR swapchain support (`FormatRGB10A2Unorm`, `Device.SurfaceColorSpace`) on macOS, Windows, and Linux; `Device.ImportTexture` samples Direct3D 11 shared textures on Windows and DMA-BUFs on Linux without copying.
- **Pure-Go Windows installer**: `nsgo build` now creates the Windows setup and signed uninstaller with Go alone and native Windows dialogs — no NSIS (`makensis`) required — while upgrading previous NSIS installations in place.
- **CLI extensions & version delegation**: Unknown `nsgo <cmd>` subcommands resolve to `go tool` or `nsgo-<cmd>` on `PATH`, and `nsgo` delegates automatically to the module's pinned `go tool nsgo` version (with `nsgo version` reporting which ran).
- **14-language website & docs**: Localized `nsgo.dev` and `docs/public/` into 12 additional languages (`zh-tw`, `ja`, `ko`, `es`, `fr`, `de`, `pt`, `ru`, `it`, `vi`, `id`, `tr`) alongside English and Simplified Chinese.
- **Platform parity & services**: Added Linux backdrop filters, Linux (GeoClue 2) and Windows (WinRT) geolocation, `core.PermissionLocalNetwork` on Apple platforms, `desktop.UserDir`, iOS App Group share-sheet inbox, Android arm64 remote `base/terminal` via packaged Ghostty, and HarmonyOS display/key/orientation/WebView script support.

## Notable developer & runtime improvements

- **Selective backend linking**: Platform backends link shaders, canvases, videos, web views, and native widgets only into apps that construct them, trimming binary size.
- **Testing & tooling**: Added `nsgo test -json`, `targets` package, `nsgotest.App.FrameAt`, physical keycode testing (`KeyCode` / `KeyCodeDown` / `KeyCodeUp`) with keyboard-layout awareness, and full software-GPU WGSL math builtin evaluation.
- **Layout & clipping**: `Overflow: Hidden` now clips children to the padding box inside borders across Apple, Android, Windows, Linux, watchOS, and terminal targets, and `core.Zero` lets styles explicitly clear inherited spacing or corner radii.

For the full list of changes, see the [v0.3.3 release on GitHub](https://github.com/nsgo-dev/nsgo/releases/tag/v0.3.3).
