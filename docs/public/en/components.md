---
title: Components and state
description: Elements, components, signals and styles.
group: Core concepts
order: 20
---

## Elements

The screen is a tree of elements, which are plain Go structs. `core` has the primitives, such as `View`, `Text`, `Image`, `Scroll` and `Input`. `ui` has the styled controls, such as `Button` and `Select`.

```go
core.View{
	Style: core.Style{Padding: core.All(24), Gap: 12},
	Children: []core.Node{
		core.Text{Content: "Hello"},
	},
}
```

Other elements show [web pages, video and the camera](web-views.md).

## Components

A component is a function that takes a scope and returns an element. It runs **once**; signals drive what changes later.

```go
func Greeting(cx *core.Scope) core.Node {
	return core.Text{Content: "Hello from NSGo"}
}
```

A component with props is a type with a `Render` method:

```go
type Badge struct{ Text string }

func (b Badge) Render(*core.Scope) core.Node {
	return core.Text{Content: b.Text}
}
```

## Signals

A signal holds a value. A function that reads it, such as `ContentFunc`, reruns when it changes, and only that part of the screen updates.

```go
count := core.NewSignal(cx, 0)

core.Text{ContentFunc: func() string {
	n := count.Get()
	if n == 1 {
		return "Pressed 1 time"
	}
	return fmt.Sprintf("Pressed %d times", n)
}}

ui.Button{Text: "Press me", OnPress: func() { count.Update(func(n int) int { return n + 1 }) }}
```

For a list, `core.NewCollection` keeps each item in its own signal, so changing one item updates one row:

```go
todos := core.NewCollection(cx, func(t Todo) int { return t.ID }, nil)

core.List{Count: todos.Len, Key: func(i int) any { return todos.KeyAt(i) },
	Row: func(cx *core.Scope, row core.ListRow) core.Node {
		return core.Text{ContentFunc: func() string { t, _ := todos.At(row.Index()); return t.Title }}
	}}

todos.Update(id, func(t Todo) Todo { t.Done = true; return t })
```

More state built on signals:

- `core.NewSelector`: which key is selected, updating only the rows that change.
- `core.NewHistory`: a value with undo and redo.
- `core.NewPersisted`: a value saved in the app's storage.
- `core.From`: a value from outside, such as a subscription on another goroutine.

## Look up a context value

Create a context key with `core.NewKey`. `key.Provide(cx, value)` provides its value to the running owner and its descendants. `key.Use(cx)` starts at the running owner, or at `cx` when none is running, and returns the nearest provided value or the key's default.

A Go host function that receives a plugin bundle's scope can run while a different part of the tree is rendering. To read the bundle's value, switch scopes inside the function:

```go
var sessionKey = core.NewKey("session", "")

func who(bundle *core.Scope) string {
	var session string
	bundle.Run(func() { session = sessionKey.Use(bundle) })
	return session
}
```

`Scope.Run` does not track reads. If the key holds a signal, look it up inside `Run` and call `Get` after `Run` returns so the caller can track the signal.

## Styles

`core.Style` follows CSS: flexbox and grid, padding, corners, borders, shadows and more. Elements also take Tailwind classes:

```go
core.Text{Content: "Done", Class: "self-start rounded-full bg-zinc-100 px-3 py-1 text-sm"}
```

See [Layout](layout.md) and [Styles and themes](styles.md).

## Desktop apps

`nsgo.Run(Root)` shows one window. A desktop app that opens its own windows, panels and tray icons passes a function of the app instead: see [Windows and panels](windows.md).

## Terminal

`base/terminal` runs a terminal: see [Terminal](terminal.md).
