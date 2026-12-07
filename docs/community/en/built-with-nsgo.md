---
title: "Built with NSGo: Native Desktop, Mobile, and 3D Apps in the Wild"
description: A tour of open-source apps and games built with NSGo and NSGo Game — Hando, Reel, Kiln, Pet, NSGo Umapp, AGY Monitor, Orbit Academy, and Ember Vigil.
date: 2026-12-02
category: article
author: NSGo Team
authorUrl: https://github.com/nsgo-dev
tags: [showcase, apps, desktop, mobile, games]
---

The best way to see how NSGo holds up in real products is to inspect the open-source applications built with it. Across `nsgo-dev`, these projects exercise native windows, tray panels, mobile targets, hardware media, and 3D pipelines.

## Desktop & cross-platform utilities

### Hando — LocalSend-compatible native file sharing

[Hando](https://github.com/nsgo-dev/nsgo-hando) is a native LAN file, folder, and message sharing app running on **macOS, Windows, Linux, iOS, and Android** with no server or account. Because it speaks the LocalSend protocol, it interoperates directly with official LocalSend clients across your local network.

### Reel — Lightweight menu-bar screen recorder

[Reel](https://github.com/nsgo-dev/reel-app) ([reel.nsgo.dev](https://reel.nsgo.dev)) sits between the built-in macOS screenshot bar and full streaming suites like OBS:

- Starts region, window, or full-display recordings right from the menu bar, encoding H.264/HEVC MP4 at 30 or 60 fps.
- Includes a floating recording bar and a post-capture trim editor with **auto-zoom on clicks**, an editable zoom track (`1.25×`, `1.5×`, `2×`), and MP4 or GIF export.
- Localized into 16 languages and designed for macOS first, with Windows and Linux ports underway.

### NSGo Umapp, Pet, and AGY Monitor

- **[NSGo Umapp](https://github.com/nsgo-dev/nsgo-umapp)**: Native macOS menu-bar app and iPhone app for monitoring Umami analytics — online visitors, pageviews, charts, top pages, referrers, and countries.
- **[Pet](https://github.com/nsgo-dev/pet-app)**: Transparent, frameless desktop pet for macOS and Linux, plus the reusable pet engine behind it.
- **[AGY Monitor](https://github.com/nsgo-dev/agy-monitor)**: Zero-cgo desktop telemetry monitor and system-tray HUD for local Antigravity sessions.

## 3D tooling & games built on NSGo Game

### Kiln — Headless 3D modeling and animation for agents

[Kiln](https://github.com/nsgo-dev/kiln-app) demonstrates [NSGo Game](nsgo-game.md) outside games. An agent authors a scene and cutscene timeline in YAML, and Kiln validates and renders it entirely on the CPU — no window or GPU needed:

- `kiln check`: Poses every frame and reports floating parts, bad units, out-of-reach IK targets, or broken loops with exact file, line, and fix suggestions.
- `kiln inspect`, `kiln render`, `kiln frames`, and `kiln schema`: Emit structured JSON telemetry, stills, contact sheets, pixel-hash manifests, GIFs, and MP4s so agents can inspect and iterate in a tight loop.

### Playable games in Go

- **[Orbit Academy (星环学院)](https://github.com/nsgo-dev/orbit-academy-game)**: Top-down anime arena survival game with orbiting weapons, playable directly in the browser.
- **[Ember Vigil](https://github.com/nsgo-dev/game-ember-vigil)**: A 12-minute survivors-like 2D game about keeping the last ember alive in an ash-choked forest until dawn.

## Share what you build

Have an open-source app, library, or game built with NSGo? Submit it to [Awesome NSGo](https://awesomensgo.dev/) or write a post in [`docs/community/`](https://github.com/nsgo-dev/nsgo/tree/main/docs/community).
