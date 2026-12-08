---
title: List
description: Any number of rows, built only in view, with selection.
group: Components
order: 48
---

`ui.List` shows rows on a native scroll view and builds only those near the screen.

```go preview=list/basic height=280
ui.List{
	Count:         func() int { return len(items) },
	Key:           func(i int) any { return items[i].ID },
	EstimatedSize: 44,
	Row: func(cx *core.Scope, row core.ListRow) core.Node {
		item := items[row.Index()]
		return ui.Text(item.Title, 13, ui.Regular, colors.Text)
	},
}
```

## Rows

`Count` says how many, `Row` builds one, and `Key` gives each row an identity. Use an ID, not the index, when rows can move:

```go
ui.List{Count: count, Key: func(i int) any { return items[i].ID }, Row: func(cx *core.Scope, row core.ListRow) core.Node {
	return ui.Text(items[row.Index()].Title, 13, ui.Regular, colors.Text)
}}
```

Rows may differ in height; `EstimatedSize` is a guess for the ones not built yet.

`Header`, `Footer` and `Empty` add content around the rows; `Gap` and `Columns` lay them out.

## Selection

`ui.NewSelection(cx, multiple)` makes a selection. Arrow keys move it, Shift extends it, and Return or a double click calls `OnActivate`.

```go preview=list/selection height=320
selected := ui.NewSelection(cx, true)
ui.List{
	Count: count, Key: func(i int) any { return items[i].ID },
	Selection: selected,
	OnActivate: func(i int) { open(items[i]) },
	RowLabel:   func(i int) string { return items[i].Title },
	Row: func(cx *core.Scope, row core.ListRow) core.Node { return rowContent(cx, items[row.Index()]) },
}
```

- `OnSelectionChange` runs when the user changes the selection, not when the app does.
- `TapSelects` makes a tap select instead of open, on phones.
- `RowLabel` names a row for screen readers and typeahead.

## Loading and scrolling

`OnLoadMore` runs near the end. `Ref` scrolls with `ScrollToIndex` and `ScrollToEnd`. More in [Lists and scrolling](../lists.md).

## Swipe actions

Wrap a row in `ui.SwipeActions` (or `base.SwipeActions` for custom styling) to reveal leading or trailing actions on horizontal swipe, with full-swipe execution for `ui.SwipeActionDanger` (or `FullSwipeLeading` / `FullSwipeTrailing`), custom accessibility actions for VoiceOver and TalkBack, and a secondary-click / long-press context menu unless `NoContextMenu` is set:

```go
group := ui.NewSwipeActionsGroup()
core.List{
	Count: count, Key: func(i int) any { return items[i].ID },
	Row: func(cx *core.Scope, row core.ListRow) core.Node {
		return ui.SwipeActions{
			Group:    group,
			ResetKey: func() any { return items[row.Index()].ID },
			TrailingFunc: func() []ui.SwipeAction {
				item := items[row.Index()]
				return []ui.SwipeAction{{
					Label:   "Delete",
					Icon:    lucide.Trash,
					Variant: ui.SwipeActionDanger,
					OnPress: func() { remove(item.ID) },
				}}
			},
			Child: rowContent(cx, row),
		}
	},
}
```

Share one `ui.NewSwipeActionsGroup()` across a list so revealing one row closes any other open row, and pass `ResetKey` inside recycled `core.List` cells so a reused cell snaps closed. In tests, drive swipe rows with `app.SwipeAction(selector, name)` or `app.AccessibilityAction(selector, name)`.
