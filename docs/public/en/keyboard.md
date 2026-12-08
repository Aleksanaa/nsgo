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
- Ordinary shortcuts use the most recently bound eligible match. With `core.KeyOptions{FocusWithin: ref}`, a shortcut only takes part while the referenced view or a descendant has focus in its own surface. It wins over ordinary shortcuts even if they were bound later. `When`, menu, visibility and modal rules still apply, and `AllSurfaces` does not extend a focus-local binding to other windows.
- Write `+` for the plus key alone and `mod++` or `shift++` with modifiers. `Mod + +` is the same shortcut as `mod++`.
  A literal plus is not shorthand for the US layout's `shift+=`.
- `cx.OnKeyWith` takes options, such as a `Title` that lists the shortcut in iPad's keyboard menu.
- `cx.KeyLabel` writes a shortcut the platform's way, such as `⌘K` or `Ctrl+K`, localizing named word keys (such as Space, and Enter, Esc, Tab and Backspace outside Apple glyphs) through `desktop/locales`.
- `cx.Env().HardwareKeyboard()` reports (tracked) whether a physical keyboard is attached, so apps can show shortcut hints or keyboard-only UI on iPads, tablets and phones without guessing from the idiom: always true on desktops, following connect and disconnect on iOS, iPadOS, tvOS and Android, and true on the web where `navigator.keyboard` is available or after a non-virtual `keydown` has been seen. Set `core.Environment.HardwareKeyboard` in `nsgotest.Environment` to test both states.
- `core.NormalizeShortcut(key, apple)` compares spellings by resolving `mod` and normalizing aliases; pass `cx.Env().AppleKeys()` for the current keyboard.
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
