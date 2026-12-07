---
title: NSGo 0.4.0
description: Copyable component registry (`nsgo add`, `diff`, `remove`), watchOS Digital Crown and App Store packaging, macOS QuickLook extensions, HarmonyOS tab bar, and variable fonts and 3D GPU textures.
date: 2026-11-28
category: release
author: NSGo Team
authorUrl: https://github.com/nsgo-dev
version: v0.4.0
tags: [release, cli, watchos, macos, harmonyos, gpu]
---

NSGo 0.4.0 introduces the copy-component workflow (`nsgo add`, `nsgo diff`, and `nsgo remove`), expands watchOS, macOS, and HarmonyOS platform support, and brings richer typography and GPU rendering capabilities.

## Highlights

- **Copyable components & registries**: Copy components directly into your app and keep them updated with `nsgo add`, `nsgo diff`, and `nsgo remove`, using the built-in registry index (`nsgo add -list`) or custom team registries, with metadata tracked in `nsgo-copy.yaml` and license notices written to `THIRD_PARTY_NOTICES.txt`.
- **watchOS App Store & Digital Crown**: Package watch-only App Store `.ipa` bundles via `nsgo build -target watchos`, route Digital Crown rotation to panning and increment/decrement views alongside native `ScrollView` scrolling, pin sticky headers, and speak text.
- **macOS QuickLook & Finder thumbnails**: Ship QuickLook preview extensions (`quicklook` in `nsgo.yaml` and `nsgo.RunQuickLook`) and Finder thumbnails directly alongside macOS apps.
- **HarmonyOS improvements**: Native tab bar support and persistent WebView cookies and settings.
- **Typography & GPU rendering**: Support for variable fonts and OpenType features, canvas shaders, resolution-scaled canvases, and 3D GPU textures.

## Key breaking changes

- **Strict `nsgo.yaml` keys**: Unknown keys in `nsgo.yaml` are now rejected instead of silently ignored. Run `nsgo check` to locate and fix or remove them.
- **Standalone `nsgo game` tool**: `nsgo game` is no longer built in and `NSGO_GAME_VERSION` has been removed. Declare the game tool in your module with `go get -tool github.com/nsgo-dev/game/packages/game/cmd/game@v0.1.0` or install `nsgo-game` on `PATH`.
- **`nsgo test` package patterns**: Non-app directories now follow standard Go package pattern semantics; pass `./dir/...` to test subtrees recursively.
- **`base/toast` `Manager.Visible`**: `Visible()` no longer takes a limit argument — configure `Manager.Limit` once on the manager instead.

For the full list of changes and migration notes, see the [v0.4.0 release on GitHub](https://github.com/nsgo-dev/nsgo/releases/tag/v0.4.0).
