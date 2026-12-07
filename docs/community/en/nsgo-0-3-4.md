---
title: NSGo 0.3.4
description: Prebuilt nsgo CLI binaries and curl installer, Go-module project templates, themed ui/terminal, web FPS overlay, and Android touch and GPU fixes.
date: 2026-11-26
category: release
author: NSGo Team
authorUrl: https://github.com/nsgo-dev
version: v0.3.4
tags: [release, cli, web, android, gpu]
---

NSGo 0.3.4 streamlines getting started with prebuilt `nsgo` binaries and a one-line installer, adds themed terminal styling and web performance overlays, and fixes Android touch zoom and GPU correctness issues.

## Highlights

- **Prebuilt `nsgo` binaries & installer**: Every release now attaches checksum-verified `nsgo` binaries for macOS, Linux, and Windows (`arm64` and `amd64`), alongside `curl -fsSL https://nsgo.dev/install.sh | sh` on macOS and Linux.
- **Richer `nsgo init`**: Select named project templates directly from Go modules (`nsgo init -template <module>[@version]#<name>`, `-list`) and generate a complete `go.mod` / `go.sum` setup ready for immediate `nsgo dev`.
- **Themed terminal view**: New `ui/terminal` styles `base/terminal`'s context menu and touch key bar in `ui`'s theme and appearance.
- **Web performance overlay**: Pass `--nsgo-fps` or `?nsgo-fps` on web builds to inspect live frame timings, main-thread work, and batch hop latency.
- **Desktop launch file parsing**: `nsgo.LaunchFiles(parse)` lets Windows and Linux apps control which command-line arguments open as files, and arguments after `--` are no longer treated as files.

## Key fixes

- **Android zoom & embedded video**: Fixed pinch-to-zoom jumpiness and minimum finger distance on zoomed Android scroll views, prevented off-target clickable views from stealing touches, and kept embedded Android video playback alive while a retained view is hidden.
- **GPU & Metal correctness**: Freed closed GPU resources from scope cleanup and device restore lists, fixed software rasterizer triangle clipping and top-left edge fill, aligned Metal `vec3` struct padding to WGSL rules, and restored surface depth format matching for default depth attachments.
- **TSX & Windows reliability**: Reported `ErrBudget` when `Limits.Call` cuts a Go-settled promise slice, and preserved files/links sent over a named pipe by a second Windows launch before the listener starts.

For the full list of changes, see the [v0.3.4 release on GitHub](https://github.com/nsgo-dev/nsgo/releases/tag/v0.3.4).
