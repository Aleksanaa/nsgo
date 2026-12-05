---
title: Keyboard and pointer
description: Keyboard shortcuts, shortcut recorders, polling keys, mouse buttons and pointer lock.
group: Platform features
order: 64
---

## Shortcuts

`cx.OnKey` binds a shortcut while its owner shows. Sequences of strokes work too:

```go
cx.OnKey("mod+k", func() { palette.Set(true) })
stop := cx.OnKeySequence([]string{"ctrl+k", "ctrl+c"}, commentLine)
```

- `mod` is Command on Apple platforms and Control elsewhere.
- `cx.OnKeyWith` takes options, such as a `Title` that lists the shortcut in iPad's keyboard menu.
- `cx.KeyLabel` writes a shortcut the platform's way, such as `⌘K` or `Ctrl+K`.
- The application menu's edit items act on the focused field.

## Recording a shortcut

A `Focusable` view's `OnKeyDown` hears each key first; returning `true` keeps it from the app's bindings. `KeyEvent.Shortcut()` writes the press as `OnKey` takes it:

```go
core.View{
	Focusable: func() bool { return true },
	OnKeyDown: func(e core.KeyEvent) bool {
		if s := e.Shortcut(); s != "" {
			shortcut.Set(s)
		}
		return true
	},
	OnKeyUp: func(core.KeyEvent) { recording.Set(false) },
	Children: []core.Node{core.Text{ContentFunc: shortcut.Get}},
}
```

## Keys and mouse buttons

Games poll keys instead: `core.KeyHeld(cx, "left")` and `core.KeysDown(cx)` read what is held, in a frame loop:

```go
var loop func(time.Time)
loop = func(time.Time) {
	if core.KeyHeld(cx, "left") {
		x.Update(func(x float32) float32 { return x - 4 })
	}
	if core.KeyHeld(cx, "right") {
		x.Update(func(x float32) float32 { return x + 4 })
	}
	cx.RequestAnimationFrame(loop)
}
cx.RequestAnimationFrame(loop)
```

- `core.KeyCodeHeld(cx, "KeyW")` reads a physical position, whatever the layout; `core.KeyCodeLabel` gives its label on the user's keyboard.
- `View.OnMouseDown` and `OnMouseUp` report every mouse button on desktops and the web; `core.MouseButtonHeld` polls them.

## Pointer lock

For a game camera, call `ref.LockPointer()` from a press. The pointer hides and stays put, and `OnPointerDelta(dx, dy)` reports movement. Call the returned function to release it; Escape releases it too, calling `OnPointerUnlock`. `cx.Env().CanLockPointer()` says whether it is supported.
