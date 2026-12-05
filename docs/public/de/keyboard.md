---
title: Tastatur und Zeiger
description: Tastaturkürzel, Kürzel-Rekorder, Tastenabfrage, Maustasten und Zeigersperre.
group: Plattformfunktionen
order: 64
---

## Kürzel

`cx.OnKey` bindet ein Kürzel, solange sein Besitzer angezeigt wird. Folgen von Anschlägen funktionieren auch:

```go
cx.OnKey("mod+k", func() { palette.Set(true) })
stop := cx.OnKeySequence([]string{"ctrl+k", "ctrl+c"}, commentLine)
```

- `mod` ist auf Apple-Plattformen die Befehlstaste und anderswo Strg.
- `cx.OnKeyWith` nimmt Optionen, etwa einen `Title`, der das Kürzel im Tastaturmenü des iPad listet.
- `cx.KeyLabel` schreibt ein Kürzel auf die Art der Plattform, etwa `⌘K` oder `Ctrl+K`.
- Die Bearbeiten-Einträge des App-Menüs wirken auf das fokussierte Feld.

## Ein Kürzel aufzeichnen

Das `OnKeyDown` einer `Focusable`-View hört jede Taste zuerst; `true` zurückzugeben hält sie von den Bindungen der App fern. `KeyEvent.Shortcut()` schreibt den Druck so, wie `OnKey` ihn nimmt:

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

## Tasten und Maustasten

Spiele fragen Tasten stattdessen ab: `core.KeyHeld(cx, "left")` und `core.KeysDown(cx)` lesen in einer Frame-Schleife, was gehalten wird:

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

- `core.KeyCodeHeld(cx, "KeyW")` liest eine physische Position, unabhängig vom Layout; `core.KeyCodeLabel` liefert ihre Beschriftung auf der Tastatur des Nutzers.
- `View.OnMouseDown` und `OnMouseUp` melden jede Maustaste auf Desktops und im Web; `core.MouseButtonHeld` fragt sie ab.

## Zeigersperre

Für eine Spielkamera rufe `ref.LockPointer()` aus einem Druck auf. Der Zeiger verschwindet und bleibt stehen, und `OnPointerDelta(dx, dy)` meldet Bewegungen. Rufe die zurückgegebene Funktion auf, um ihn freizugeben; Escape gibt ihn ebenfalls frei und ruft `OnPointerUnlock` auf. `cx.Env().CanLockPointer()` sagt, ob es unterstützt wird.
