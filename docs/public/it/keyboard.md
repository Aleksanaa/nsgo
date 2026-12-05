---
title: Tastiera e puntatore
description: Scorciatoie da tastiera, registratori di scorciatoie, lettura dei tasti, pulsanti del mouse e blocco del puntatore.
group: Funzionalità di piattaforma
order: 64
---

## Scorciatoie

`cx.OnKey` collega una scorciatoia finché il suo proprietario è visibile. Funzionano anche le sequenze di tasti:

```go
cx.OnKey("mod+k", func() { palette.Set(true) })
stop := cx.OnKeySequence([]string{"ctrl+k", "ctrl+c"}, commentLine)
```

- `mod` è Cmd sulle piattaforme Apple e Ctrl altrove.
- `cx.OnKeyWith` accetta opzioni, come un `Title` che elenca la scorciatoia nel menu tastiera dell'iPad.
- `cx.KeyLabel` scrive una scorciatoia alla maniera della piattaforma, come `⌘K` o `Ctrl+K`.
- Le voci Modifica del menu dell'app agiscono sul campo con il focus.

## Registrare una scorciatoia

L'`OnKeyDown` di una vista `Focusable` sente ogni tasto per primo; restituire `true` lo sottrae ai collegamenti dell'app. `KeyEvent.Shortcut()` scrive la pressione come la accetta `OnKey`:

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

## Tasti e pulsanti del mouse

I giochi leggono invece i tasti: `core.KeyHeld(cx, "left")` e `core.KeysDown(cx)` leggono cosa è premuto, in un loop di frame:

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

- `core.KeyCodeHeld(cx, "KeyW")` legge una posizione fisica, qualunque sia il layout; `core.KeyCodeLabel` dà la sua etichetta sulla tastiera dell'utente.
- `View.OnMouseDown` e `OnMouseUp` riportano ogni pulsante del mouse su desktop e web; `core.MouseButtonHeld` li legge.

## Blocco del puntatore

Per una telecamera di gioco, chiama `ref.LockPointer()` da una pressione. Il puntatore si nasconde e resta fermo, e `OnPointerDelta(dx, dy)` riporta il movimento. Chiama la funzione restituita per rilasciarlo; anche Esc lo rilascia, chiamando `OnPointerUnlock`. `cx.Env().CanLockPointer()` dice se è supportato.
