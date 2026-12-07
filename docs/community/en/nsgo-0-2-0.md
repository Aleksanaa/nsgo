---
title: NSGo 0.2.0
description: HarmonyOS preview target, Apple StoreKit 2 in-app purchases, transparent and click-through desktop windows, raw RGBA image sources, and WebView cookies.
date: 2026-11-19
category: release
author: NSGo Team
authorUrl: https://github.com/nsgo-dev
version: v0.2.0
tags: [release, harmonyos, storekit, desktop, webview]
---

NSGo 0.2.0 introduces HarmonyOS preview support, StoreKit 2 in-app purchases on Apple platforms, advanced desktop window controls for overlays and HUDs, and a wave of rendering and interaction refinements.

## Highlights

- **HarmonyOS preview target**: Build, run, and test HarmonyOS apps (`nsgo build`, `nsgo run`, `nsgo test -target harmonyos`) through an ArkTS host that runs the engine in ArkWeb and renders with native ArkUI views.
- **Apple StoreKit 2 in-app purchases**: Query products and prices, process purchases with signed transactions, observe external updates, read current entitlements, and restore purchases on macOS, iOS, and tvOS in Go, TSX, and `nsgotest` via `apple.purchases` in `nsgo.yaml`.
- **Desktop overlays & floating windows**: Adds transparent frameless windows (`WindowOptions.Transparent`, `NoShadow`, `SkipTaskbar`), auto-fitting transparent panels (`PanelOptions.Transparent`, `FitContent`), click-through pointer events (`SetWindowPointerEvents`), cross-Space/virtual-desktop placement (`SetWindowWorkspaces`), and active foreground app tracking (`desktop.FrontmostApp`).
- **Live pixel buffers & WebView cookies**: `ImageSource.Pixels` swaps `image.RGBA` frames in place without re-encoding on Apple, Windows, and Linux; `Scope.SetWebCookies` writes cookies (including `HttpOnly`) into the shared WebView store, alongside `WebView.PinchZoom` and structured `WebError` codes.

## Notable improvements & fixes

- **Live Windows resize**: Windows now lays out and redraws continuously during drag-resizing instead of stretching the previous frame.
- **Rendering & layout accuracy**: Apple outer shadows and outlines stay outside `Overflow: Hidden` clips; `Select` and `DatePicker` fields honor `Style` sizing; cached inline image bytes stay alive across canvas and shader draws; and `Video.OnError` reports `MediaErrorAlphaUnsupported` when a backend cannot preserve local video alpha.
- **Chat, terminal & CLI polish**: Added `chat.Composer.AutoFocus`, `chat.QuotaRow.Pace`, configurable `chat.Conversation.ContentWidth`, continuous output following in `base/terminal`, and unified OS/arch target spelling across `nsgo check`, `build`, and `test`.

For the full list of changes, see the [v0.2.0 release on GitHub](https://github.com/nsgo-dev/nsgo/releases/tag/v0.2.0).
