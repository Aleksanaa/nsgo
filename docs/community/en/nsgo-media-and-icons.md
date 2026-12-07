---
title: Media Playback, Native Icons, and Copyable Components in NSGo
description: Explore nsgo-media for FFmpeg video playback, nsgo-icons-kubai and nsgo-icons-flags for zero-JS native icons, and NSGo's built-in nsgo add component registry.
date: 2026-12-03
category: article
author: NSGo Team
authorUrl: https://github.com/nsgo-dev
tags: [nsgo-media, icons, components, cli, ecosystem]
---

Beyond core UI primitives, `nsgo-dev` maintains focused Go libraries for media playback, icons, and copyable rich components that integrate directly into NSGo's native rendering pipeline.

## NSGo Media: FFmpeg video player core

[NSGo Media](https://github.com/nsgo-dev/nsgo-media) (`github.com/nsgo-dev/nsgo-media`) provides a headless, composable video player core for NSGo apps on **macOS, Windows, Linux, and iOS**.

- **Decoupled from chrome**: Handles FFmpeg decoding, audio-video synchronization, seeking, subtitles, and hardware decoding, then paints video frames into `player.View` — leaving playback controls, transport bars, and layout entirely to your app.
- **Simple integration**:

```go
func Root(cx *core.Scope) core.Node {
	p := player.New(cx)
	p.Open("movie.mkv")
	return core.View{Children: []core.Node{
		player.View{Player: p},
		ui.Button{Text: "Play", OnPress: p.Play},
	}}
}
```

The repository also includes **NSGo Player**, a reference desktop player packaged directly with `nsgo build`.

## Native icon packs with zero runtime JavaScript

- **[NSGo Kubai Icons](https://github.com/nsgo-dev/nsgo-icons-kubai)**: 2,945 layered [Kubai Icons](https://github.com/kubai087/kubai-icons) tinted in your app's accent color with gradients, shadows, and badges. Hover animations are compiled ahead of time to native drawing instructions — zero JavaScript at runtime, animated smoothly on each platform's own frame clock.
- **[NSGo Flag Icons](https://github.com/nsgo-dev/nsgo-icons-flags)**: 271 country flags from `flag-icons` in both `4:3` and `1:1` ratios, drawn natively from SVG across every platform NSGo supports.

## Copyable complex components (`nsgo add`)

Starting in [NSGo 0.4.0](nsgo-0-4-0.md), `nsgo` ships a built-in component registry (`cmd/nsgo/registry.yaml`) for rich components that teams frequently customize in-house:

| Component | Built on | Purpose |
| --- | --- | --- |
| `chat` | `ui/chat` | Conversation view, composer, turn actions, and find bar |
| `code-editor` | `base/editor` | Styled code editor in `ui`'s look |
| `commit-graph` | `base/commitgraph` | Git commit list beside a revision graph |
| `diff-view` | `base/diff` | Unified/split diff viewer with line annotations |
| `file-picker` | `ui` | Modal file and folder picker with sidebar and breadcrumbs |
| `flow-diagram` | `base/flow` | Interactive directed flow diagram and cards |
| `rich-editor` | `base/richeditor` | Styled rich-text editor |
| `terminal` | `base/terminal` | Styled terminal emulator view |

Copy any component into your own source tree, inspect upstream diffs, or remove it cleanly with:

```sh
nsgo add -list
nsgo add code-editor
nsgo diff
nsgo remove code-editor
```

See [Copying components](../../public/en/copying-components.md) for registry configuration and license tracking details.
