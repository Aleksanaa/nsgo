---
title: NSGo 0.3.0
description: Cross-platform audio and Picture in Picture, cameras and sensors, app-store publishing, terminal targets, expanded MCP/DevTools, and major component and memory upgrades.
date: 2026-11-23
category: release
author: NSGo Team
authorUrl: https://github.com/nsgo-dev
version: v0.3.0
tags: [release, media, publishing, terminal, mcp, components]
---

NSGo 0.3.0 is a major release expanding NSGo across media, hardware sensors, store publishing, terminal rendering, agent automation, components, and resource cleanup.

## Highlights

- **Sound & media across desktops, phones, and web**: `audio.Sound` and `audio.Player` now play on Windows, Linux, Android, and the web with per-playback control, gapless loops, scheduled playback, and pull-based PCM via `audio.NewOutput`; microphone recording arrives on Windows and Linux, and native Picture in Picture lands on macOS, tvOS, Android, and the web.
- **Cameras, sensors & device discovery**: `Scope.ScanCode` scans barcodes on macOS, Windows, Linux, and Android; `Scope.TakePhoto` opens desktop cameras; speech recognition reaches Android and Windows; and apps can inspect mobile browser motion, network state, thermal pressure, display refresh rates, foldable hinges, and local DNS-SD services.
- **Store & package publishing**: `nsgo publish` uploads directly to App Store Connect (TestFlight) and Google Play with pre-upload checks; `nsgo build` emits Flatpak bundles, signed MSIX packages, AppImage updates, Homebrew casks, winget manifests, universal macOS and dual-ABI Android builds, Play Asset Delivery, and Background Assets packs.
- **Agents & debugging**: `nsgo dev -automation` and `nsgo mcp` now drive Linux, web, and mini program targets and support app-registered MCP tools; `nsgo dev` gains `-debug` (Delve), `-profile`, `-preview`, `-android-host`, and multi-surface DevTools overlays across windows, panels, embedded views, and sheets.
- **Terminal targets & views**: NSGo apps can now render directly inside terminal cells on macOS, Windows, and Linux, while `base/terminal` gains Kitty images, OSC 52 clipboard support, mouse protocols, search, and browser remote sessions via `libghostty-vt`.
- **Components & platform fidelity**: Adds `ui/editor`, localized `EmojiPicker`, `base/dragdrop`, vertical sliders/progress bars, Android 12+ backdrop filters, Android shader effects, Material 3 app bars and launcher widgets, Liquid Glass on the web, RTL control mirroring across desktops and phones, and lifecycle memory reclamation for closed windows, views, overlays, and shaders.

For the complete changelog, see the [v0.3.0 release on GitHub](https://github.com/nsgo-dev/nsgo/releases/tag/v0.3.0).
