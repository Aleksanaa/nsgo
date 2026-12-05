---
title: Writing components
description: Make components other people put in their apps, as NSGo's own base and ui are made.
group: Writing components
order: 100
---

These pages are for authors of component libraries, design systems or one complex view that apps import as a Go package. Read [Components and state](../components.md) and [Styles and themes](../styles.md) first.

## A component

A component is a type with a `Render` method. Make each field's zero value the usual case, since apps leave fields unset:

```go
package chips

import "github.com/nsgo-dev/nsgo/core"

// Chip is a short label in a pill.
type Chip struct {
	Text string
}

// Render implements core.Node.
func (c Chip) Render(*core.Scope) core.Node {
	return core.View{Class: "self-start rounded-full px-3 py-1", Children: []core.Node{
		core.Text{Content: c.Text, Class: "text-sm"},
	}}
}
```

An app uses it as any element: `chips.Chip{Text: "New"}`.

## Behavior and look

NSGo keeps each control in two layers, and a library can too:

- An **unstyled** component owns presses, the keyboard, focus and accessibility, and takes each part's style from the app, as `base.Switch` does ([Parts and states](parts.md)).
- A **styled** component wraps it and only chooses styles from the theme, as `ui.Switch` does ([Looks and themes](looks.md)).

A component with no behavior, such as a badge, can be styled alone.

## A package

- One component to a file, named after it (`chip.go`).
- A complex component gets its own package, whose API drops its name, as `dock.Area` in `base/dock`.
- Words go in the package's `locales/` ([Words, tests and publishing](shipping.md)).
- Change nothing by device on your own: a size for phones is a field the app sets.
