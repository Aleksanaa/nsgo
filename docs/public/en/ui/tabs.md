---
title: Tabs
description: Tab lists, segmented controls and tab bars.
group: Components
order: 50
---

`ui.Tabs` picks one of a few values, as a segmented control or a tab list. The app shows the content for the chosen value.

```go preview=tabs/basic
section := core.NewSignal(cx, "overview")
ui.Tabs[string]{
	Options: []ui.Option[string]{
		{Value: "overview", Label: "Overview"},
		{Value: "activity", Label: "Activity"},
		{Value: "settings", Label: "Settings"},
	},
	Value:    section.Get,
	OnChange: section.Set,
	Label:    "Sections",
}
```

## Variants and sizes

- `Variant`: `TabsSegmented` (default) or `TabsUnderline`.
- `Size`: `SizeDefault`, `SizeSmall` or `SizeLarge`.
- `Equal` makes tabs the same width.
- An option can have an `Icon`, `Disabled` or its own `Content`.

```go preview=tabs/underline
ui.Tabs[string]{Variant: ui.TabsUnderline, Equal: true, Size: ui.SizeSmall, Options: tabs, Value: section.Get, OnChange: section.Set}
```

## Tab bars

`ui.TabShell` keeps an app's top-level sections beside a tab bar, at the bottom or along a side. With system icons, it uses the system's bar on iOS and Android, and draws its own elsewhere. Switching sections keeps each one's state.

`mobile.TabBar` is just the system tab bar on iOS and Android; elsewhere it takes no room.

See [Navigation](../navigation.md#tabs).

## Keyboard

The tab list is one Tab stop; the arrow keys move between tabs.

Need your own look? Use [`base.Tabs`](../authoring/base.md#tabs).
