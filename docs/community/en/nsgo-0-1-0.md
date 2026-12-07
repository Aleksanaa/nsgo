---
title: NSGo 0.1.0
description: The initial release of NSGo — a cross-platform native UI framework in Go targeting mobile, desktop, TV, watch, web, and mini programs with native views.
date: 2026-11-16
category: release
author: NSGo Team
authorUrl: https://github.com/nsgo-dev
version: v0.1.0
tags: [release, announcement, cross-platform]
---

NSGo 0.1.0 is the first release of NSGo, a cross-platform native UI framework in Go ported from the design of NSH: write an app once in Go or TSX, and run it on phones, tablets, TVs, watches, desktops, and the web using each platform's own native views.

## What ships in 0.1.0

- **Every platform from one Mac**: Build for macOS, iOS (including App Clips), tvOS, watchOS, Windows, Linux, Android, and the web using only Go and Xcode — plus experimental targets for WeChat, QQ, Alipay, and Douyin mini programs.
- **Native views**: Text, input methods, scrolling, menus, and accessibility use each platform's native controls, while distinctive platform effects such as Liquid Glass are rendered consistently across targets.
- **Fine-grained reactivity & layout**: Signals update only the views that depend on them, paired with flexbox and grid layout, CSS-like styles, Tailwind classes, themes, and frame-clock animations.
- **Built-in components**: Unstyled `base` primitives (from buttons to a million-row `DataTable`, charts, flow diagrams, code and rich-text editors, and a terminal) paired with styled `ui` components in NSGo's look.
- **Platform services**: Navigation, notifications, permissions, file pickers, sharing, haptics, widgets, Live Activities, plus desktop windows, panels, menus, tray icons, and global shortcuts.
- **TSX, localization & embedding**: Write apps in TSX with state-preserving hot updates and signed sandboxed packages; localize with YAML catalogs, CLDR plurals, and RTL layout; and embed NSGo inside existing iOS, Android, Go desktop, and web apps.
- **The `nsgo` CLI & `nsgotest`**: Scaffold apps, run with hot reload and DevTools, test headless or on devices with `nsgotest`, and package for app stores, Flathub, and direct downloads.

Thanks to everyone who helped shape this first release. See the [v0.1.0 release on GitHub](https://github.com/nsgo-dev/nsgo/releases/tag/v0.1.0) or start building with [Getting started](../../public/en/getting-started.md).
