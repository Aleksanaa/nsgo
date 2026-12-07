---
title: Component reference
description: The most-used components, their variants, states and accessibility.
group: Components
order: 40
---

These are `ui`'s components: styled, themed and accessible. Each page starts with the shortest example. The [gallery](https://nsgo.dev/gallery/) demos every component in the browser.

## Adapt to devices and windows

Components show one size, form and look on every device. `ui.SetAdapt` at the root adapts them, each way on its own:

```go
func Root(cx *core.Scope) core.Node {
	ui.SetAdapt(cx, ui.Adapt{Touch: ui.TouchAuto, Compact: ui.CompactAuto, System: ui.SystemAuto})
	// ...
}
```

- `Touch` lets buttons, menus' and popovers' triggers and pickers' fields take presses 44 points across without growing, and makes form rows at least 48 points tall. `ui.TouchAuto` applies it on touch screens, in a phone's browser too.
- `Compact` opens dialogs, menus and pickers as sheets from the bottom. `ui.CompactAuto` applies it while the window is narrower than 600 points.
- `System` shows the platform's own switch. `ui.SystemAuto` applies it on macOS and iOS; `ui.SystemOn` adds Android.
- Each way is off unless set; `ui.TouchOn` and `ui.CompactOn` apply it on every device. A deeper `SetAdapt` sets its own subtree's; change `ui.AdaptOf(cx)` to change one way.

## Actions

- [Button](ui/button.md): push buttons, icon buttons and links.

## Text and input

- [Text](ui/text.md): paragraphs, spans and links.
- [Input](ui/input.md): text fields.
- [Checkbox](ui/checkbox.md), [Switch](ui/switch.md), [Select](ui/select.md) and [Slider](ui/slider.md).

## Collections

- [List](ui/list.md): any number of rows, with selection.
- [Scroll](ui/scroll.md): scroll views with paging, snapping, zoom and refresh.

## Navigation

- [Tabs](ui/tabs.md): tab lists, segmented controls and the system tab bar.

## Overlays

- [Dialog](ui/dialog.md): modals, sheets and alerts.
- [Menu](ui/menu.md): menus and context menus.

## Toasts

`ui.Toaster` shows short messages that leave on their own. `Limit` queues them, `ToastContent.Action` adds a button, and `Toasts.Style` restyles them all.

## More in the gallery

Tables, charts, a code editor, rich text, a terminal, a dock, a command palette, and color, date and emoji pickers.

Some larger components can be copied into your app to edit: chat, code editor, commit graph, diff view, file picker, flow diagram, rich editor and terminal. See [Copying components](copying-components.md).
