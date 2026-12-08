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

`ui.TabShell` keeps an app's top-level sections beside a tab bar, at the bottom or along a side. When every tab is a section with `SystemIcon` or `Icon`, it uses the system's bar on iOS and Android, and draws its own elsewhere. Switching sections keeps each one's state.

- `ShellTab.TestID` identifies the tab or action button in the drawn bar (and each item on the system bars), so `app.Press("id:...")` presses the button and `Props.Selected` reports whether it is selected. Use `ShellTab.SectionTestID` to identify the section's container view.
- Set `ShellTab.OnPress` on an item to put an action button in the bar (such as a centre `+` that opens a sheet): it runs the callback without changing `Selected`, takes the button accessibility role, and supports `Variant: ui.ShellTabAccent` and `Label`/`LabelFunc` for icon-only actions. Because system tab bars only hold selectable tabs, a `TabShell` containing an action item falls back to the drawn bar on iOS and Android too.

```go
ui.TabShell{
	Tabs: []ui.ShellTab{
		{Text: "Home", Icon: lucide.House, TestID: "tab-home", Content: home},
		{Icon: lucide.Plus, Label: "New", Variant: ui.ShellTabAccent, TestID: "tab-new", OnPress: openSheet},
		{Text: "More", Icon: lucide.Menu, TestID: "tab-more", Content: more},
	},
	Selected: selected.Get,
	OnChange: selected.Set,
}
```

`mobile.TabBar` is just the system tab bar on iOS and Android; elsewhere it takes no room. Set `TabBarItem.TestID` to assign an identifier to each native item.

See [Navigation](../navigation.md#tabs).

## Keyboard

The tab list is one Tab stop; the arrow keys move between tabs.

Need your own look? Use [`base.Tabs`](../authoring/base.md#tabs).
