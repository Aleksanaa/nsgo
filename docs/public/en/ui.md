---
title: Component reference
description: The most-used components, their variants, states and accessibility.
group: Components
order: 40
---

These are `ui`'s components: styled, themed and accessible. Each page starts with the shortest example. The [gallery](https://nsgo.dev/gallery/) demos every component in the browser.

## Touch sizes and forms

Components show one size and form on every device. `ui.SetAdapt` at the root gives touch devices larger controls and sheets:

```go
func Root(cx *core.Scope) core.Node {
	ui.SetAdapt(cx, ui.AdaptAuto)
	// ...
}
```

- `ui.AdaptNone`, the default, keeps the desktop form everywhere; `ui.AdaptAuto` takes the touch form on phones and tablets, in a browser too; `ui.AdaptTouch` takes it on every device.
- The touch form makes buttons 40, 44 and 48 points tall, fields as tall as a default button and form rows at least 48 points, and opens dialogs, menus and pickers as sheets from the bottom.
- A deeper `SetAdapt` sets its own subtree's.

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
