---
title: "Extending NSGo: TSX Apps, Native Math Formulas, and Mermaid Diagrams"
description: Standalone modules in the NSGo ecosystem — nsgo-tsx for Node-free TSX apps and signed sandboxes, and nsgo-rich for native TeX/Typst math formulas and Mermaid diagrams.
date: 2026-12-05
category: article
author: NSGo Team
authorUrl: https://github.com/nsgo-dev
tags: [nsgo-tsx, nsgo-rich, plugins, ecosystem]
---

To keep the core `nsgo` module lean and fast to compile, major optional capabilities live in dedicated repositories under `nsgo-dev`. Apps only link what they import.

## NSGo TSX: TSX + Tailwind with no Node, plus signed sandboxes

[NSGo TSX](https://github.com/nsgo-dev/nsgo-tsx) (`github.com/nsgo-dev/nsgo-tsx`) lets teams write NSGo apps in TSX, styled with Tailwind classes and drawn by each platform's native views — compiled ahead of time without installing Node.

- **Same native targets**: Supports iOS, tvOS, watchOS, Android, HarmonyOS, macOS, Windows, Linux, terminal, and web (mini programs remain Go-only).
- **Signed, sandboxed packages**: A Go host app can download, verify, and run signed TSX packages while confining each package to the exact capabilities, memory budget, and call budget it declares.
- **Standalone Go module**: Managed beside `nsgo` as a module tool pinned in `go.mod`.

## NSGo Rich: Native Math Formulas and Mermaid Diagrams

[NSGo Rich](https://github.com/nsgo-dev/nsgo-rich) (`github.com/nsgo-dev/nsgo-rich`) brings native math typesetting and Mermaid diagram rendering to NSGo apps without WebViews or browser engines.

`formula` and `diagram` do not import each other, so apps link only the renderer they import:

- Import `github.com/nsgo-dev/nsgo-rich` (`rich.Plugins()`) to enable both plugins together.
- Import `github.com/nsgo-dev/nsgo-rich/formula` alone to link Untie and the embedded 1.4 MB math font without `limu`.
- Import `github.com/nsgo-dev/nsgo-rich/diagram` alone to link `limu` without Untie or the math font.

### Math formulas (`nsgo-rich/formula`)

- **Native canvas rendering**: Uses [Untie](https://github.com/caelyreth/untie) to lay out TeX and Typst formulas and paints them on a canvas in embedded New Computer Modern Math (1.4 MB, linked only when imported).
- **Typography & accessibility**: Inline formulas sit on the surrounding text baseline, display formulas wrap cleanly at relations and operators, assistive technology reads formulas aloud in English or Chinese, and users can copy formulas as TeX or Presentation MathML.
- **Streaming-ready `TextView` plugin**: Plug directly into `base/textview` or `ui.TextView` via `Plugins: []textview.Plugin{formula.Plugin()}` (or use `formula.View` standalone). While AI/chat replies stream in, `StreamingFunc` renders valid prefixes without flashing syntax errors on incomplete tokens.

### Mermaid diagrams (`nsgo-rich/diagram`)

- **Native canvas rendering**: Renders Mermaid diagrams natively onto an NSGo canvas using [limu](https://github.com/firede/limu) — no browser engine required.
- **Broad diagram coverage**: Flowcharts, sequence, class, state, entity-relationship, Gantt charts, pie charts, mind maps, timelines, and more.
- **Interactive & theme-aware**: Paints in the platform's native font, adapts to light and dark appearance or custom palettes via `ThemeFunc`, opens linked nodes on press, and displays tooltips on hover.
- **Drop-in `TextView` plugin**: Combine formulas and diagrams in any Markdown view with a single line:

```go
textview.TextView{
	Markdown: source,
	Plugins:  rich.Plugins(),
}
```

For TSX hosts, import `github.com/nsgo-dev/nsgo-rich/tsx` (or `formula/tsx` / `diagram/tsx` individually) to register `Formula` and `Diagram` under the unified `"nsgo-rich"` TSX module.

Formulas and diagrams moved out of the core repository in [NSGo 0.5.0](nsgo-0-5-0.md) so apps that do not render math or diagrams pay zero binary size cost.
