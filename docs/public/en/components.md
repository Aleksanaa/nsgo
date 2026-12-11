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

`cx.Batch` groups writes so downstream effects run once each after the batch finishes. Batching defers flushes; it does not roll back `Signal.Set` calls executed before a panic. If a handler or effect panics partway through updating several signals, writes made before the panic stay committed and surviving subscribers still flush. For coupled state transitions, compute and validate the next values before committing writes, or keep coupled fields in a single signal. When isolating failures with `core.Catch`, keep boundary-local state inside `Try` so disposal discards it on panic, or reset shared signals in `Fallback` before calling `reset`.

## Goroutines and Scope.Post

The reactive graph belongs to the engine goroutine and does not lock. Reading or writing a `core.Signal`, `core.Memo`, `core.Collection`, `core.Scope`, `core.Tree` or `core.Ref` from another goroutine is a data race; development and test builds check ownership and panic with a `Scope.Post` diagnostic.

Only these `core` APIs are safe to call off the engine goroutine:

- `Scope.Post`: schedules a callback on the engine goroutine under that scope in one batch, skipping it if the scope is disposed first.
- `Scope.Disposed`: reports whether the scope has been disposed.
- The `context.Context` returned by `Scope.Context()` (call `cx.Context()` on the engine goroutine before spawning the worker).
- The `stop` function returned by `Scope.AfterFunc`.

Capture plain Go value snapshots (`GetUntracked`) and `cx.Context()` on the engine goroutine before spawning background work, then post results back through `cx.Post`:

```go
func startSearch(cx *core.Scope, query *core.Signal[string], results *core.Signal[[]string]) {
	q := query.GetUntracked()
	ctx := cx.Context()
	go func() {
		items, err := fetchItems(ctx, q)
		if err != nil || cx.Disposed() {
			return
		}
		cx.Post(func() { results.Set(items) })
	}()
}
```

For request/response loading tied to a reactive source, prefer `core.NewResource`; for external push streams, use `core.From`.

## Look up a context value

`core.NewKey` makes a context key. `key.Provide(cx, value)` gives the value to the scope running now and everything under it; `key.Use(cx)` returns the nearest value above the scope running now, or above `cx` when none is, else the key's default.

A function handed another scope, such as an extension's, may run while another part of the tree renders. To look up from that scope, call `Use` inside its `Run`:

```go
var sessionKey = core.NewKey("session", "")

func session(owner *core.Scope) string {
	var s string
	owner.Run(func() { s = sessionKey.Use(owner) })
	return s
}
```

`Run` tracks no reads: if the key holds a signal, call its `Get` after `Run` returns so the caller updates when it changes.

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
